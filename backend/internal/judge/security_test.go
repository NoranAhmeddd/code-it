package judge

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSecurityHardeningFlagsInDockerRunArgs(t *testing.T) {
	policy := DefaultSecurityPolicy()
	workDir := t.TempDir()

	t.Run("execution mount is read-only and fully hardened", func(t *testing.T) {
		args, err := policy.BuildDockerRunArgs(
			"codearena-judge-55-t1-ab12",
			workDir,
			"codearena-judge-cpp:1.0.0",
			256,
			false,
			[]string{"/work/main"},
		)
		if err != nil {
			t.Fatalf("BuildDockerRunArgs failed: %v", err)
		}
		joined := strings.Join(args, " ")

		required := []string{
			"--rm",
			"--init",
			"--network=none",
			"--read-only",
			"--cap-drop=ALL",
			"--security-opt=no-new-privileges:true",
			"--user=65532:65532",
			"--pids-limit=64",
			"--cpus=1.0",
			"--memory=256m",
			"--memory-swap=256m",
			"--tmpfs=/tmp:rw,noexec,nosuid,nodev,size=64m",
			"--ulimit=nofile=64:64",
			"--ulimit=fsize=10485760:10485760",
			":/work:ro",
		}
		for _, flag := range required {
			if !strings.Contains(joined, flag) {
				t.Fatalf("missing required hardening flag %q in args: %s", flag, joined)
			}
		}
	})

	t.Run("compile mount allows /work:rw while keeping rootfs read-only and no network", func(t *testing.T) {
		args, err := policy.BuildDockerRunArgs(
			"codearena-judge-55-compile-ab12",
			workDir,
			"codearena-judge-cpp:1.0.0",
			512,
			true,
			[]string{"g++", "-O2", "/work/main.cpp", "-o", "/work/main"},
		)
		if err != nil {
			t.Fatalf("BuildDockerRunArgs failed: %v", err)
		}
		joined := strings.Join(args, " ")
		if !strings.Contains(joined, ":/work:rw") {
			t.Fatalf("expected /work:rw for compile container, got %s", joined)
		}
		if !strings.Contains(joined, "--network=none") || !strings.Contains(joined, "--read-only") {
			t.Fatalf("compile container must still disable network and lock rootfs: %s", joined)
		}
	})
}

func TestSecurityValidationAndResourceClampingRegression(t *testing.T) {
	policy := DefaultSecurityPolicy()

	// Path traversal / invalid container names must be rejected.
	if _, err := policy.BuildDockerRunArgs("../escape", "/tmp/work", "img:1", 256, false, []string{"id"}); err == nil {
		t.Fatal("expected invalid container name with traversal to fail")
	}
	if _, err := policy.BuildDockerRunArgs("valid-name", "/tmp/../etc", "img:1", 256, false, []string{"id"}); err == nil {
		t.Fatal("expected workDir with '..' traversal to fail")
	}
	if _, err := policy.BuildDockerRunArgs("valid;rm -rf /", "/tmp/work", "img:1", 256, false, []string{"id"}); err == nil {
		t.Fatal("expected shell metacharacters in container name to fail")
	}

	// Resource limit clamping prevents host exhaustion or invalid 0-byte limits.
	if got := policy.ClampMemoryMB(0); got != 256 {
		t.Fatalf("expected default 256MB for 0, got %d", got)
	}
	if got := policy.ClampMemoryMB(999999); got != 1024 {
		t.Fatalf("expected clamped max 1024MB, got %d", got)
	}
	if got := policy.ClampMemoryMB(4); got != 16 {
		t.Fatalf("expected clamped min 16MB, got %d", got)
	}
	if got := policy.ClampTimeLimitMS(999999); got != 15000 {
		t.Fatalf("expected clamped max 15000ms, got %d", got)
	}
	if got := policy.ClampTimeLimitMS(1); got != 100 {
		t.Fatalf("expected clamped min 100ms, got %d", got)
	}

	// Oversized / empty source code must fail validation.
	if err := policy.ValidateSourceCode("   \n\t  "); err == nil {
		t.Fatal("expected empty source code to fail validation")
	}
	oversized := strings.Repeat("a", DefaultMaxSourceCodeBytes+1)
	if err := policy.ValidateSourceCode(oversized); err == nil {
		t.Fatal("expected oversized source code to fail validation")
	}
}

func TestLimitedBufferPreventsOutputFloodOOM(t *testing.T) {
	lb := newLimitedBuffer(64)
	chunk := []byte(strings.Repeat("X", 500))
	n, err := lb.Write(chunk)
	if err != nil {
		t.Fatalf("unexpected write error: %v", err)
	}
	if n != len(chunk) {
		t.Fatalf("expected Write to consume all %d bytes without failing, got %d", len(chunk), n)
	}
	if !lb.Truncated() {
		t.Fatal("expected truncated=true after exceeding buffer limit")
	}
	if len(lb.String()) != 64 {
		t.Fatalf("expected buffer capped at 64 bytes, got %d", len(lb.String()))
	}
}

func TestSecurityLiveContainerRegression(t *testing.T) {
	if os.Getenv("CODEARENA_RUN_DOCKER_TESTS") != "1" {
		t.Skip("set CODEARENA_RUN_DOCKER_TESTS=1 with running Docker daemon and built judge images to execute live security tests")
	}

	runner := NewExecCommandRunner()
	infoRes := runner.Run(context.Background(), CommandRequest{Name: "docker", Args: []string{"info"}})
	if infoRes.Err != nil || infoRes.ExitCode != 0 {
		t.Skipf("Docker daemon unavailable: %v", infoRes.Err)
	}

	dockerDir := filepath.Join("..", "..", "docker", "judge")
	mgr := NewImageManager(runner, DefaultImageManifest(), dockerDir)
	if err := mgr.VerifyImage(context.Background(), "cpp"); err != nil {
		t.Skipf("C++ judge image not built: %v", err)
	}

	cm, _ := NewCleanupManager(runner, "")
	exec := NewExecutor(runner, mgr, DefaultRuntimeRegistry(), cm, DefaultSecurityPolicy())

	regressionCases := []struct {
		name string
		code string
	}{
		{
			name: "outbound network blocked",
			code: "#include <arpa/inet.h>\n#include <sys/socket.h>\n#include <unistd.h>\n#include <cstdio>\nint main(){ int fd=socket(AF_INET,SOCK_STREAM,0); sockaddr_in a{}; a.sin_family=AF_INET; a.sin_port=htons(80); inet_pton(AF_INET,\"1.1.1.1\",&a.sin_addr); if(fd>=0 && connect(fd,(sockaddr*)&a,sizeof(a))==0) puts(\"ESCAPED\"); return 0; }\n",
		},
		{
			name: "readonly root filesystem write blocked",
			code: "#include <fstream>\n#include <iostream>\nint main(){ std::ofstream f(\"/etc/pwned\"); if(f) std::cout << \"ESCAPED\"; }\n",
		},
		{
			name: "readonly /work mount write blocked during execution",
			code: "#include <fstream>\n#include <iostream>\nint main(){ std::ofstream f(\"/work/pwned.txt\"); if(f) std::cout << \"ESCAPED\"; }\n",
		},
		{
			name: "fork bomb blocked by pids-limit",
			code: "#include <unistd.h>\nint main(){ while(fork() >= 0) {} }\n",
		},
	}

	for i, rc := range regressionCases {
		t.Run(rc.name, func(t *testing.T) {
			out, err := exec.Execute(context.Background(), JudgeJob{
				SubmissionID:  int64(9500 + i),
				Language:      "C++",
				SourceCode:    rc.code,
				TimeLimitMS:   1500,
				MemoryLimitMB: 128,
				TestCases: []TestCaseInput{
					{TestCaseID: 1, InputData: "", ExpectedOutput: "ESCAPED", DisplayOrder: 1},
				},
			})
			if err != nil {
				t.Fatalf("Execute error: %v", err)
			}
			if out.Verdict == VerdictAC {
				t.Fatalf("security regression %q unexpectedly succeeded (AC)!", rc.name)
			}
		})
	}
}
