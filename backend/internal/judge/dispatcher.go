package judge

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/NoranAhmeddd/code-it/backend/internal/model"
)

var (
	ErrNilSubmission = errors.New("submission is nil")
	ErrQueueFull     = errors.New("judge queue is full")
)

// DispatchJob represents the payload dispatched to the code execution judge system.
type DispatchJob struct {
	SubmissionID int64  `json:"submission_id"`
	ProblemID    int64  `json:"problem_id"`
	ProblemCode  string `json:"problem_code"`
	ContestID    *int64 `json:"contest_id,omitempty"`
	LanguageID   int    `json:"language_id"`
	Language     string `json:"language"`
	SourceCode   string `json:"source_code"`
	SubmittedAt  string `json:"submitted_at"`
}

// Dispatcher sends newly created submissions to the judge system.
type Dispatcher interface {
	Enqueue(ctx context.Context, sub *model.Submission) error
}

// HTTPDispatcher sends submission jobs over HTTP POST to an external judge service.
type HTTPDispatcher struct {
	endpoint string
	client   *http.Client
}

// NewHTTPDispatcher constructs an HTTPDispatcher targeting the given judge endpoint URL.
func NewHTTPDispatcher(endpoint string, timeout time.Duration) *HTTPDispatcher {
	if timeout <= 0 {
		timeout = 5 * time.Second
	}
	return &HTTPDispatcher{
		endpoint: strings.TrimRight(strings.TrimSpace(endpoint), "/"),
		client:   &http.Client{Timeout: timeout},
	}
}

func (d *HTTPDispatcher) Enqueue(ctx context.Context, sub *model.Submission) error {
	if sub == nil {
		return ErrNilSubmission
	}
	job := toJudgeJob(sub)
	body, err := json.Marshal(job)
	if err != nil {
		return fmt.Errorf("marshal judge job: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, d.endpoint, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("build judge request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := d.client.Do(req)
	if err != nil {
		return fmt.Errorf("dispatch to judge: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("judge returned unexpected status %d", resp.StatusCode)
	}
	return nil
}

// QueueDispatcher enqueues submission jobs into an in-memory buffered channel for local/async workers.
type QueueDispatcher struct {
	jobs chan DispatchJob
}

// NewQueueDispatcher creates a QueueDispatcher with the given buffer capacity.
func NewQueueDispatcher(capacity int) *QueueDispatcher {
	if capacity <= 0 {
		capacity = 256
	}
	return &QueueDispatcher{
		jobs: make(chan DispatchJob, capacity),
	}
}

func (d *QueueDispatcher) Enqueue(ctx context.Context, sub *model.Submission) error {
	if sub == nil {
		return ErrNilSubmission
	}
	job := toJudgeJob(sub)
	select {
	case d.jobs <- job:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	default:
		return ErrQueueFull
	}
}

// Jobs returns the read-only channel of queued judge jobs.
func (d *QueueDispatcher) Jobs() <-chan DispatchJob {
	return d.jobs
}

// NewDispatcherFromEnv returns an HTTPDispatcher if JUDGE_URL is set, or a QueueDispatcher otherwise.
func NewDispatcherFromEnv() Dispatcher {
	if endpoint := strings.TrimSpace(os.Getenv("JUDGE_URL")); endpoint != "" {
		return NewHTTPDispatcher(endpoint, 5*time.Second)
	}
	return NewQueueDispatcher(256)
}

func toJudgeJob(sub *model.Submission) DispatchJob {
	return DispatchJob{
		SubmissionID: sub.SubmissionID,
		ProblemID:    sub.ProblemID,
		ProblemCode:  sub.ProblemCode,
		ContestID:    sub.ContestID,
		LanguageID:   sub.LanguageID,
		Language:     sub.Language,
		SourceCode:   sub.SourceCode,
		SubmittedAt:  sub.SubmittedAt,
	}
}
