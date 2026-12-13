package judge

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

var memMarkerRe = regexp.MustCompile(`(?m)\n?__CODEARENA_MEM_KB__=(\d+)\r?\n?$`)

// TestCaseInput represents one test case loaded from dbo.test_cases.
type TestCaseInput struct {
	TestCaseID     int64
	InputData      string
	ExpectedOutput string
	DisplayOrder   int
}

// JudgeJob describes one submission to compile and evaluate against test cases.
type JudgeJob struct {
	SubmissionID      int64
	Language          string
	SourceCode        string
	TimeLimitMS       int
	MemoryLimitMB     int
	TestCases         []TestCaseInput
	ContinueOnFailure bool
}

// TestCaseOutcome captures per-test execution results for dbo.submission_test_results.
type TestCaseOutcome struct {
	TestCaseID      int64
	Verdict         string
	ExecutionTimeMS int
	MemoryUsedKB    int64
	ErrorMessage    string
}

// JudgeOutcome aggregates overall submission verdict, metrics, and per-test results.
type JudgeOutcome struct {
	Verdict         string
	ExecutionTimeMS int
	MemoryUsedKB    int64
	PassedTestCases int
	TotalTestCases  int
	CompileError    string
	Results         []TestCaseOutcome
}

// Executor compiles and runs untrusted submissions inside hardened Docker containers.
type Executor struct {
	runner   CommandRunner
	images   *ImageManager
	registry *RuntimeRegistry
	cleanup  *CleanupManager
	policy   SecurityPolicy
}

// NewExecutor wires the judge execution pipeline components together.
func NewExecutor(
	runner CommandRunner,
	images *ImageManager,
	registry *RuntimeRegistry,
	cleanup *CleanupManager,
	policy SecurityPolicy,
) *Executor {
	if runner == nil {
		runner = NewExecCommandRunner()
	}
	if images == nil {
		images = NewImageManager(runner, DefaultImageManifest(), "")
	}
	if registry == nil {
		registry = DefaultRuntimeRegistry()
	}
	return &Executor{
		runner:   runner,
		images:   images,
		registry: registry,
		cleanup:  cleanup,
		policy:   policy,
	}
}

// Execute compiles and evaluates job in an isolated workspace and removes all temporary artifacts on exit.
func (e *Executor) Execute(ctx context.Context, job JudgeJob) (JudgeOutcome, error) {
	totalTests := len(job.TestCases)
	if err := e.policy.ValidateSourceCode(job.SourceCode); err != nil {
		return JudgeOutcome{
			Verdict:        VerdictCE,
			TotalTestCases: totalTests,
			CompileError:   err.Error(),
		}, nil
	}

	rt, err := e.registry.Resolve(job.Language)
	if err != nil {
		return JudgeOutcome{}, err
	}
	imgSpec, ok := e.images.Spec(rt.ImageKey())
	if !ok {
		return JudgeOutcome{}, fmt.Errorf("missing Docker image configuration for key %q", rt.ImageKey())
	}
	imageRef := imgSpec.Reference()

	if e.cleanup == nil {
		cm, cmErr := NewCleanupManager(e.runner, "")
		if cmErr != nil {
			return JudgeOutcome{}, cmErr
		}
		e.cleanup = cm
	}

	workDir, err := e.cleanup.CreateWorkspace(job.SubmissionID)
	if err != nil {
		return JudgeOutcome{}, err
	}
	defer func() {
		_ = e.cleanup.RemoveWorkspace(workDir)
	}()

	srcPath := filepath.Join(workDir, rt.SourceFileName())
	if err := os.WriteFile(srcPath, []byte(job.SourceCode), 0o644); err != nil {
		return JudgeOutcome{}, fmt.Errorf("write source file: %w", err)
	}

	clampedTimeMS := e.policy.ClampTimeLimitMS(job.TimeLimitMS)
	clampedMemMB := e.policy.ClampMemoryMB(job.MemoryLimitMB)

	if rt.RequiresCompilation() {
		compileErr, ceOccurred, sysErr := e.compile(ctx, job.SubmissionID, workDir, imageRef, rt, clampedMemMB)
		if sysErr != nil {
			return JudgeOutcome{}, sysErr
		}
		if ceOccurred {
			return JudgeOutcome{
				Verdict:        VerdictCE,
				TotalTestCases: totalTests,
				CompileError:   compileErr,
			}, nil
		}
	}

	if totalTests == 0 {
		return JudgeOutcome{
			Verdict:        VerdictAC,
			PassedTestCases: 0,
			TotalTestCases: 0,
		}, nil
	}

	outcome := JudgeOutcome{
		Verdict:        VerdictAC,
		TotalTestCases: totalTests,
		Results:        make([]TestCaseOutcome, 0, totalTests),
	}

	for idx, tc := range job.TestCases {
		if ctx.Err() != nil {
			return outcome, ctx.Err()
		}
		tcOutcome, sysErr := e.runTestCase(ctx, job.SubmissionID, idx+1, workDir, imageRef, rt, clampedTimeMS, clampedMemMB, tc)
		if sysErr != nil {
			return outcome, sysErr
		}

		outcome.Results = append(outcome.Results, tcOutcome)
		if tcOutcome.ExecutionTimeMS > outcome.ExecutionTimeMS {
			outcome.ExecutionTimeMS = tcOutcome.ExecutionTimeMS
		}
		if tcOutcome.MemoryUsedKB > outcome.MemoryUsedKB {
			outcome.MemoryUsedKB = tcOutcome.MemoryUsedKB
		}

		if tcOutcome.Verdict == VerdictAC {
			outcome.PassedTestCases++
			continue
		}

		if outcome.Verdict == VerdictAC {
			outcome.Verdict = tcOutcome.Verdict
		}
		if !job.ContinueOnFailure {
			break
		}
	}

	return outcome, nil
}

func (e *Executor) compile(
	ctx context.Context,
	submissionID int64,
	workDir string,
	imageRef string,
	rt LanguageRuntime,
	clampedMemMB int,
) (compileErr string, failed bool, sysErr error) {
	compileMem := clampedMemMB
	if compileMem < 512 {
		compileMem = 512
	}
	compileMem = e.policy.ClampMemoryMB(compileMem)

	containerName := NewContainerName(submissionID, "compile")
	args, err := e.policy.BuildDockerRunArgs(
		containerName,
		workDir,
		imageRef,
		compileMem,
		true,
		rt.CompileCommand(),
	)
	if err != nil {
		return "", false, err
	}

	timeout := rt.CompileTimeout()
	if timeout <= 0 {
		timeout = 20 * time.Second
	}
	compCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	defer func() {
		_ = e.cleanup.ForceRemoveContainer(containerName)
	}()

	res := e.runner.Run(compCtx, CommandRequest{
		Name: "docker",
		Args: args,
	})
	if res.TimedOut {
		return "Compilation timed out", true, nil
	}
	if res.Err != nil {
		return "", false, fmt.Errorf("docker compile execution failed: %w", res.Err)
	}
	if res.ExitCode != 0 {
		msg := strings.TrimSpace(res.Stderr)
		if msg == "" {
			msg = strings.TrimSpace(res.Stdout)
		}
		if msg == "" {
			msg = fmt.Sprintf("Compilation failed with exit code %d", res.ExitCode)
		}
		return truncateString(msg, 4096), true, nil
	}
	return "", false, nil
}

func (e *Executor) runTestCase(
	ctx context.Context,
	submissionID int64,
	testIndex int,
	workDir string,
	imageRef string,
	rt LanguageRuntime,
	clampedTimeMS int,
	clampedMemMB int,
	tc TestCaseInput,
) (TestCaseOutcome, error) {
	containerMemMB := e.policy.ClampMemoryMB(int(float64(clampedMemMB) * rt.MemoryMultiplier()))
	containerName := NewContainerName(submissionID, fmt.Sprintf("t%d", testIndex))

	args, err := e.policy.BuildDockerRunArgs(
		containerName,
		workDir,
		imageRef,
		containerMemMB,
		false,
		rt.RunCommand(clampedMemMB),
	)
	if err != nil {
		return TestCaseOutcome{}, err
	}

	runTimeout := time.Duration(clampedTimeMS)*time.Millisecond + rt.ExtraTimeout()
	runCtx, cancel := context.WithTimeout(ctx, runTimeout)
	defer cancel()
	defer func() {
		_ = e.cleanup.ForceRemoveContainer(containerName)
	}()

	res := e.runner.Run(runCtx, CommandRequest{
		Name:  "docker",
		Args:  args,
		Stdin: tc.InputData,
	})

	cleanStderr, memKB := extractMemoryMarker(res.Stderr)
	execMS := int(res.Duration.Milliseconds())
	if execMS < 0 {
		execMS = 0
	}

	out := TestCaseOutcome{
		TestCaseID:      tc.TestCaseID,
		ExecutionTimeMS: execMS,
		MemoryUsedKB:    memKB,
	}

	if res.TimedOut {
		out.Verdict = VerdictTLE
		if out.ExecutionTimeMS < clampedTimeMS {
			out.ExecutionTimeMS = clampedTimeMS
		}
		out.ErrorMessage = fmt.Sprintf("Exceeded time limit (%d ms)", clampedTimeMS)
		return out, nil
	}

	if res.Err != nil {
		return TestCaseOutcome{}, fmt.Errorf("docker run execution failed: %w", res.Err)
	}

	memLimitKB := int64(clampedMemMB) * 1024
	if isMemoryLimitExceeded(res.ExitCode, memKB, memLimitKB, cleanStderr) {
		out.Verdict = VerdictMLE
		out.ErrorMessage = fmt.Sprintf("Exceeded memory limit (%d MB)", clampedMemMB)
		return out, nil
	}

	if res.ExitCode != 0 {
		out.Verdict = VerdictRE
		msg := strings.TrimSpace(cleanStderr)
		if msg == "" {
			msg = fmt.Sprintf("Process exited with code %d", res.ExitCode)
		}
		out.ErrorMessage = truncateString(msg, 2048)
		return out, nil
	}

	if NormalizeOutput(res.Stdout) != NormalizeOutput(tc.ExpectedOutput) {
		out.Verdict = VerdictWA
		return out, nil
	}

	out.Verdict = VerdictAC
	return out, nil
}

func extractMemoryMarker(stderr string) (string, int64) {
	matches := memMarkerRe.FindStringSubmatch(stderr)
	if len(matches) != 2 {
		return stderr, 0
	}
	kb, err := strconv.ParseInt(matches[1], 10, 64)
	if err != nil || kb < 0 {
		kb = 0
	}
	cleaned := memMarkerRe.ReplaceAllString(stderr, "")
	return cleaned, kb
}

func isMemoryLimitExceeded(exitCode int, memKB, memLimitKB int64, stderr string) bool {
	if exitCode == 137 {
		return true
	}
	if memLimitKB > 0 && memKB > memLimitKB {
		return true
	}
	if exitCode != 0 {
		lower := strings.ToLower(stderr)
		if strings.Contains(lower, "outofmemoryerror") || strings.Contains(lower, "memoryerror") {
			return true
		}
	}
	return false
}

func truncateString(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen] + "...[truncated]"
}
