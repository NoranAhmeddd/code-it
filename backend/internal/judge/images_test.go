package judge

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
)

type recordedCmd struct {
	req CommandRequest
	res CommandResult
}

type fakeRunner struct {
	calls   []CommandRequest
	handler func(req CommandRequest) CommandResult
}

func (f *fakeRunner) Run(_ context.Context, req CommandRequest) CommandResult {
	f.calls = append(f.calls, req)
	if f.handler != nil {
		return f.handler(req)
	}
	return CommandResult{ExitCode: 0}
}

func TestLoadImageManifestAndEnvOverrides(t *testing.T) {
	manifestPath := filepath.Join("..", "..", "docker", "judge", "versions.json")
	t.Setenv("JUDGE_IMAGE_TAG", "2.1.0")
	t.Setenv("JUDGE_PYTHON_IMAGE", "myregistry.azurecr.io/judge-python:custom")

	m, err := LoadImageManifest(manifestPath)
	if err != nil {
		t.Fatalf("LoadImageManifest failed: %v", err)
	}

	if got := m.Images["cpp"].Reference(); got != "codearena-judge-cpp:2.1.0" {
		t.Fatalf("unexpected cpp ref: got %q", got)
	}
	if got := m.Images["python"].Reference(); got != "myregistry.azurecr.io/judge-python:custom" {
		t.Fatalf("unexpected python override ref: got %q", got)
	}
	if got := m.Images["java"].Reference(); got != "codearena-judge-java:2.1.0" {
		t.Fatalf("unexpected java ref: got %q", got)
	}
}

func TestImageManagerBuildVerifyAndEnsure(t *testing.T) {
	t.Setenv("JUDGE_IMAGE_TAG", "")
	t.Setenv("JUDGE_CPP_IMAGE", "")
	t.Setenv("JUDGE_PYTHON_IMAGE", "")
	t.Setenv("JUDGE_JAVA_IMAGE", "")

	built := false
	runner := &fakeRunner{
		handler: func(req CommandRequest) CommandResult {
			if len(req.Args) >= 2 && req.Args[0] == "image" && req.Args[1] == "inspect" {
				if !built {
					return CommandResult{ExitCode: 1, Stderr: "Error: No such image"}
				}
				return CommandResult{ExitCode: 0, Stdout: "1.0.0\n"}
			}
			if len(req.Args) > 0 && req.Args[0] == "build" {
				built = true
				return CommandResult{ExitCode: 0}
			}
			return CommandResult{ExitCode: 0}
		},
	}

	mgr := NewImageManager(runner, DefaultImageManifest(), filepath.Join("..", "..", "docker", "judge"))

	if err := mgr.EnsureImage(context.Background(), "python", true); err != nil {
		t.Fatalf("EnsureImage autoBuild failed: %v", err)
	}
	if !built {
		t.Fatal("expected EnsureImage to trigger docker build when image was missing")
	}

	var sawBuildTag bool
	for _, c := range runner.calls {
		if len(c.Args) > 0 && c.Args[0] == "build" {
			joined := strings.Join(c.Args, " ")
			if strings.Contains(joined, "codearena-judge-python:1.0.0") && strings.Contains(joined, "IMAGE_VERSION=1.0.0") {
				sawBuildTag = true
			}
		}
	}
	if !sawBuildTag {
		t.Fatalf("expected build args with versioned tag, got calls: %+v", runner.calls)
	}
}

func TestImageManagerDetectsVersionMismatch(t *testing.T) {
	t.Setenv("JUDGE_IMAGE_TAG", "")
	t.Setenv("JUDGE_CPP_IMAGE", "")

	runner := &fakeRunner{
		handler: func(req CommandRequest) CommandResult {
			return CommandResult{ExitCode: 0, Stdout: "0.9.0\n"}
		},
	}

	mgr := NewImageManager(runner, DefaultImageManifest(), "")
	err := mgr.VerifyImage(context.Background(), "cpp")
	if err == nil || !strings.Contains(err.Error(), "version mismatch") {
		t.Fatalf("expected version mismatch error, got %v", err)
	}
}
