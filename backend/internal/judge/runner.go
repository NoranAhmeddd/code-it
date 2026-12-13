package judge

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os/exec"
	"strings"
	"time"
)

const (
	// DefaultMaxOutputBytes bounds stdout/stderr captured from any container run.
	DefaultMaxOutputBytes = 256 * 1024
)

// CommandRequest describes a single OS/Docker CLI invocation.
type CommandRequest struct {
	Name           string
	Args           []string
	Stdin          string
	Dir            string
	MaxStdoutBytes int
	MaxStderrBytes int
}

// CommandResult captures bounded output, exit status, and timing for a command execution.
type CommandResult struct {
	Stdout          string
	Stderr          string
	ExitCode        int
	Duration        time.Duration
	TimedOut        bool
	StdoutTruncated bool
	StderrTruncated bool
	Err             error
}

// CommandRunner abstracts subprocess execution so Docker operations can be tested without a daemon.
type CommandRunner interface {
	Run(ctx context.Context, req CommandRequest) CommandResult
}

// ExecCommandRunner invokes real OS commands via os/exec with bounded output buffers.
type ExecCommandRunner struct{}

// NewExecCommandRunner creates a CommandRunner backed by os/exec.
func NewExecCommandRunner() *ExecCommandRunner {
	return &ExecCommandRunner{}
}

// Run executes req under ctx and returns bounded stdout/stderr, exit code, and timeout metadata.
func (r *ExecCommandRunner) Run(ctx context.Context, req CommandRequest) CommandResult {
	maxOut := req.MaxStdoutBytes
	if maxOut <= 0 {
		maxOut = DefaultMaxOutputBytes
	}
	maxErr := req.MaxStderrBytes
	if maxErr <= 0 {
		maxErr = DefaultMaxOutputBytes
	}

	cmd := exec.CommandContext(ctx, req.Name, req.Args...)
	if req.Dir != "" {
		cmd.Dir = req.Dir
	}
	if req.Stdin != "" {
		cmd.Stdin = strings.NewReader(req.Stdin)
	}

	outBuf := newLimitedBuffer(maxOut)
	errBuf := newLimitedBuffer(maxErr)
	cmd.Stdout = outBuf
	cmd.Stderr = errBuf

	start := time.Now()
	err := cmd.Run()
	elapsed := time.Since(start)

	res := CommandResult{
		Stdout:          outBuf.String(),
		Stderr:          errBuf.String(),
		Duration:        elapsed,
		StdoutTruncated: outBuf.Truncated(),
		StderrTruncated: errBuf.Truncated(),
		TimedOut:        errors.Is(ctx.Err(), context.DeadlineExceeded),
	}

	if err == nil {
		res.ExitCode = 0
		return res
	}

	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		res.ExitCode = exitErr.ExitCode()
		return res
	}

	res.ExitCode = -1
	res.Err = err
	return res
}

type limitedBuffer struct {
	buf       bytes.Buffer
	limit     int
	truncated bool
}

func newLimitedBuffer(limit int) *limitedBuffer {
	return &limitedBuffer{limit: limit}
}

func (b *limitedBuffer) Write(p []byte) (int, error) {
	if b.limit <= 0 {
		if len(p) > 0 {
			b.truncated = true
		}
		return len(p), nil
	}
	remaining := b.limit - b.buf.Len()
	if remaining <= 0 {
		if len(p) > 0 {
			b.truncated = true
		}
		return len(p), nil
	}
	if len(p) > remaining {
		_, _ = b.buf.Write(p[:remaining])
		b.truncated = true
		return len(p), nil
	}
	_, _ = b.buf.Write(p)
	return len(p), nil
}

func (b *limitedBuffer) String() string {
	return b.buf.String()
}

func (b *limitedBuffer) Truncated() bool {
	return b.truncated
}

var _ io.Writer = (*limitedBuffer)(nil)
