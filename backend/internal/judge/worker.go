package judge

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/NoranAhmeddd/code-it/backend/internal/model"
)

// SubmissionQueueStore abstracts database queue claiming and per-test persistence.
type SubmissionQueueStore interface {
	ClaimNextQueuedSubmission(ctx context.Context) (*model.QueuedSubmissionJob, error)
	RequeueSubmission(ctx context.Context, submissionID int64) error
	SaveTestCaseResults(ctx context.Context, submissionID int64, results []model.SubmissionTestResultInput) error
}

// ResultReporter reports final judged submission verdicts and metrics.
type ResultReporter interface {
	ReportJudgeResult(ctx context.Context, submissionID int64, req model.JudgeSubmissionRequest) error
}

// HTTPResultReporter posts final verdicts to the API server (`POST /api/submissions/{id}/judge`)
// so live WebSocket standings broadcasts are triggered immediately.
type HTTPResultReporter struct {
	baseURL       string
	callbackToken string
	client        *http.Client
}

// NewHTTPResultReporter creates a ResultReporter targeting the API server base URL.
func NewHTTPResultReporter(baseURL, callbackToken string, client *http.Client) *HTTPResultReporter {
	if client == nil {
		client = &http.Client{Timeout: 15 * time.Second}
	}
	return &HTTPResultReporter{
		baseURL:       strings.TrimRight(strings.TrimSpace(baseURL), "/"),
		callbackToken: strings.TrimSpace(callbackToken),
		client:        client,
	}
}

func (r *HTTPResultReporter) ReportJudgeResult(ctx context.Context, submissionID int64, req model.JudgeSubmissionRequest) error {
	if r.baseURL == "" {
		return fmt.Errorf("API base URL is empty")
	}
	body, err := json.Marshal(req)
	if err != nil {
		return err
	}
	url := fmt.Sprintf("%s/api/submissions/%d/judge", r.baseURL, submissionID)
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	if len(r.callbackToken) < MinimumJudgeCallbackTokenLength {
		return fmt.Errorf("judge callback token must be at least %d characters", MinimumJudgeCallbackTokenLength)
	}
	httpReq.Header.Set("Authorization", "Bearer "+r.callbackToken)

	resp, err := r.client.Do(httpReq)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		respBody, _ := io.ReadAll(io.LimitReader(resp.Body, 2048))
		return fmt.Errorf("judge callback HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(respBody)))
	}
	return nil
}

// FallbackResultReporter tries primary reporter first and falls back to secondary if primary fails.
type FallbackResultReporter struct {
	Primary   ResultReporter
	Secondary ResultReporter
}

func (r *FallbackResultReporter) ReportJudgeResult(ctx context.Context, submissionID int64, req model.JudgeSubmissionRequest) error {
	if r.Primary != nil {
		if err := r.Primary.ReportJudgeResult(ctx, submissionID, req); err == nil {
			return nil
		} else if r.Secondary == nil {
			return err
		} else {
			log.Printf("Judge worker: primary reporter failed for submission %d (%v); using direct DB fallback", submissionID, err)
		}
	}
	if r.Secondary != nil {
		return r.Secondary.ReportJudgeResult(ctx, submissionID, req)
	}
	return fmt.Errorf("no result reporter configured")
}

// WorkerConfig tunes polling, concurrency, and periodic orphan cleanup.
type WorkerConfig struct {
	Concurrency         int
	PollInterval        time.Duration
	OrphanSweepInterval time.Duration
	OrphanMaxAge        time.Duration
}

// DefaultWorkerConfig returns sensible defaults for local and VM worker deployments.
func DefaultWorkerConfig() WorkerConfig {
	return WorkerConfig{
		Concurrency:         2,
		PollInterval:        1 * time.Second,
		OrphanSweepInterval: 5 * time.Minute,
		OrphanMaxAge:        10 * time.Minute,
	}
}

// Worker polls queued submissions, executes them inside Docker containers, and reports verdicts.
type Worker struct {
	store    SubmissionQueueStore
	executor *Executor
	reporter ResultReporter
	cleanup  *CleanupManager
	cfg      WorkerConfig
}

// NewWorker constructs a judge Worker.
func NewWorker(
	store SubmissionQueueStore,
	executor *Executor,
	reporter ResultReporter,
	cleanup *CleanupManager,
	cfg WorkerConfig,
) *Worker {
	if cfg.Concurrency <= 0 {
		cfg.Concurrency = 1
	}
	if cfg.PollInterval <= 0 {
		cfg.PollInterval = 1 * time.Second
	}
	if cfg.OrphanSweepInterval <= 0 {
		cfg.OrphanSweepInterval = 5 * time.Minute
	}
	if cfg.OrphanMaxAge <= 0 {
		cfg.OrphanMaxAge = 10 * time.Minute
	}
	return &Worker{
		store:    store,
		executor: executor,
		reporter: reporter,
		cleanup:  cleanup,
		cfg:      cfg,
	}
}

// Run starts the worker pool and orphan cleanup loop until ctx is cancelled.
func (w *Worker) Run(ctx context.Context) {
	if w.cleanup != nil {
		if c, d, err := w.cleanup.CleanupOrphans(ctx, w.cfg.OrphanMaxAge); err == nil && (c > 0 || d > 0) {
			log.Printf("Judge startup sweep removed %d orphan containers and %d temp workspaces", c, d)
		}
	}

	var wg sync.WaitGroup
	for i := 0; i < w.cfg.Concurrency; i++ {
		workerIdx := i + 1
		wg.Add(1)
		go func() {
			defer wg.Done()
			w.workerLoop(ctx, workerIdx)
		}()
	}

	if w.cleanup != nil {
		wg.Add(1)
		go func() {
			defer wg.Done()
			ticker := time.NewTicker(w.cfg.OrphanSweepInterval)
			defer ticker.Stop()
			for {
				select {
				case <-ctx.Done():
					return
				case <-ticker.C:
					c, d, err := w.cleanup.CleanupOrphans(ctx, w.cfg.OrphanMaxAge)
					if err != nil {
						log.Printf("Orphan cleanup error: %v", err)
					} else if c > 0 || d > 0 {
						log.Printf("Orphan cleanup removed %d containers and %d temp workspaces", c, d)
					}
				}
			}
		}()
	}

	wg.Wait()
}

func (w *Worker) workerLoop(ctx context.Context, workerIdx int) {
	for {
		if ctx.Err() != nil {
			return
		}
		processed, err := w.ProcessOne(ctx)
		if err != nil && ctx.Err() == nil {
			log.Printf("Judge worker-%d error: %v", workerIdx, err)
		}
		if processed {
			continue
		}

		timer := time.NewTimer(w.cfg.PollInterval)
		select {
		case <-ctx.Done():
			timer.Stop()
			return
		case <-timer.C:
		}
	}
}

// ProcessOne claims and judges at most one queued submission. Returns true if a job was claimed.
func (w *Worker) ProcessOne(ctx context.Context) (bool, error) {
	job, err := w.store.ClaimNextQueuedSubmission(ctx)
	if err != nil {
		return false, fmt.Errorf("claim submission: %w", err)
	}
	if job == nil {
		return false, nil
	}

	testCases := make([]TestCaseInput, len(job.TestCases))
	for i, tc := range job.TestCases {
		testCases[i] = TestCaseInput{
			TestCaseID:     tc.TestCaseID,
			InputData:      tc.InputData,
			ExpectedOutput: tc.ExpectedOutput,
			DisplayOrder:   tc.DisplayOrder,
		}
	}

	outcome, execErr := w.executor.Execute(ctx, JudgeJob{
		SubmissionID:  job.SubmissionID,
		Language:      job.Language,
		SourceCode:    job.SourceCode,
		TimeLimitMS:   job.TimeLimitMS,
		MemoryLimitMB: job.MemoryLimitMB,
		TestCases:     testCases,
	})
	if execErr != nil {
		requeueCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		_ = w.store.RequeueSubmission(requeueCtx, job.SubmissionID)
		cancel()
		return true, fmt.Errorf("execute submission %d: %w", job.SubmissionID, execErr)
	}
	if outcome.CompileError != "" {
		log.Printf("Judge worker: compilation failed for submission %d: %s",
			job.SubmissionID, truncateString(outcome.CompileError, 4096))
	}

	if len(outcome.Results) > 0 {
		perTest := make([]model.SubmissionTestResultInput, len(outcome.Results))
		for i, r := range outcome.Results {
			execMS := r.ExecutionTimeMS
			memKB := r.MemoryUsedKB
			var errMsg *string
			if strings.TrimSpace(r.ErrorMessage) != "" {
				msg := r.ErrorMessage
				errMsg = &msg
			}
			perTest[i] = model.SubmissionTestResultInput{
				TestCaseID:      r.TestCaseID,
				Verdict:         r.Verdict,
				ExecutionTimeMS: &execMS,
				MemoryUsedKB:    &memKB,
				ErrorMessage:    errMsg,
			}
		}
		if err := w.store.SaveTestCaseResults(ctx, job.SubmissionID, perTest); err != nil {
			log.Printf("Judge worker: failed to save per-test results for submission %d: %v", job.SubmissionID, err)
		}
	}

	execMS := outcome.ExecutionTimeMS
	memKB := outcome.MemoryUsedKB
	nowISO := time.Now().UTC().Format(time.RFC3339)

	reportReq := model.JudgeSubmissionRequest{
		Verdict:         outcome.Verdict,
		ExecutionTimeMS: &execMS,
		MemoryUsedKB:    &memKB,
		PassedTestCases: outcome.PassedTestCases,
		TotalTestCases:  outcome.TotalTestCases,
		JudgedAt:        &nowISO,
	}

	if err := w.reporter.ReportJudgeResult(ctx, job.SubmissionID, reportReq); err != nil {
		return true, fmt.Errorf("report judge result for submission %d: %w", job.SubmissionID, err)
	}

	log.Printf("Judged submission %d (%s): %s (%d/%d tests, %dms, %dKB)",
		job.SubmissionID, job.Language, outcome.Verdict,
		outcome.PassedTestCases, outcome.TotalTestCases, execMS, memKB,
	)
	return true, nil
}
