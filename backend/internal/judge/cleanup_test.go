package judge

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestCleanupWorkspaceLifecycleAndTraversalGuard(t *testing.T) {
	base := t.TempDir()
	cm, err := NewCleanupManager(&fakeRunner{}, base)
	if err != nil {
		t.Fatalf("NewCleanupManager failed: %v", err)
	}

	workDir, err := cm.CreateWorkspace(42)
	if err != nil {
		t.Fatalf("CreateWorkspace failed: %v", err)
	}
	if !strings.HasPrefix(workDir, base) {
		t.Fatalf("workspace %q is not under base %q", workDir, base)
	}
	if err := os.WriteFile(filepath.Join(workDir, "main.cpp"), []byte("int main() { return 0; }"), 0o644); err != nil {
		t.Fatalf("write temp file: %v", err)
	}
	if runtime.GOOS != "windows" {
		info, err := os.Stat(workDir)
		if err != nil {
			t.Fatalf("stat workspace: %v", err)
		}
		if info.Mode().Perm()&0o222 == 0 {
			t.Fatalf("workspace must be writable by the non-root judge user, mode=%v", info.Mode().Perm())
		}
		baseInfo, err := os.Stat(cm.BaseTempDir())
		if err != nil {
			t.Fatalf("stat workspace base: %v", err)
		}
		if baseInfo.Mode().Perm()&0o077 != 0 {
			t.Fatalf("workspace base must not be accessible to other host users, mode=%v", baseInfo.Mode().Perm())
		}
	}

	// Refuse deleting directories outside sandbox root.
	outside := t.TempDir()
	if err := cm.RemoveWorkspace(outside); err == nil {
		t.Fatal("expected RemoveWorkspace to refuse path outside BaseTempDir")
	}
	if err := cm.RemoveWorkspace(base); err == nil {
		t.Fatal("expected RemoveWorkspace to refuse deleting BaseTempDir itself")
	}

	if err := cm.RemoveWorkspace(workDir); err != nil {
		t.Fatalf("RemoveWorkspace failed: %v", err)
	}
	if _, err := os.Stat(workDir); !os.IsNotExist(err) {
		t.Fatalf("expected workspace %q to be deleted, stat err=%v", workDir, err)
	}
}

func TestCleanupForceRemovesContainerEvenWhenCallerCancelled(t *testing.T) {
	var rmArgs []string
	runner := &fakeRunner{
		handler: func(req CommandRequest) CommandResult {
			rmArgs = req.Args
			return CommandResult{ExitCode: 0}
		},
	}
	cm, err := NewCleanupManager(runner, t.TempDir())
	if err != nil {
		t.Fatalf("NewCleanupManager failed: %v", err)
	}

	if err := cm.ForceRemoveContainer("codearena-judge-10-t1-abcd"); err != nil {
		t.Fatalf("ForceRemoveContainer failed: %v", err)
	}
	if strings.Join(rmArgs, " ") != "rm -f codearena-judge-10-t1-abcd" {
		t.Fatalf("unexpected docker rm args: %v", rmArgs)
	}

	// Tolerate "No such container" because --rm auto-removes exited containers.
	runner.handler = func(req CommandRequest) CommandResult {
		return CommandResult{ExitCode: 1, Stderr: "Error response from daemon: No such container: codearena-judge-10-t1-abcd"}
	}
	if err := cm.ForceRemoveContainer("codearena-judge-10-t1-abcd"); err != nil {
		t.Fatalf("expected no-such-container to be ignored, got %v", err)
	}
}

func TestCleanupOrphansSweepsStaleContainersAndDirs(t *testing.T) {
	base := t.TempDir()
	now := time.Date(2026, 12, 12, 12, 0, 0, 0, time.UTC)

	staleDir := filepath.Join(base, "sub-1-old")
	freshDir := filepath.Join(base, "sub-2-new")
	for _, d := range []string{staleDir, freshDir} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatalf("mkdir %s: %v", d, err)
		}
	}
	oldTime := now.Add(-30 * time.Minute)
	newTime := now.Add(-1 * time.Minute)
	_ = os.Chtimes(staleDir, oldTime, oldTime)
	_ = os.Chtimes(freshDir, newTime, newTime)

	var removed []string
	runner := &fakeRunner{
		handler: func(req CommandRequest) CommandResult {
			if len(req.Args) > 0 && req.Args[0] == "ps" {
				return CommandResult{
					ExitCode: 0,
					Stdout: "codearena-judge-1-t1-aaaa\t2026-12-12 11:00:00 +0000 UTC\n" +
						"codearena-judge-2-t1-bbbb\t2026-12-12 11:58:00 +0000 UTC\n",
				}
			}
			if len(req.Args) >= 3 && req.Args[0] == "rm" && req.Args[1] == "-f" {
				removed = append(removed, req.Args[2])
			}
			return CommandResult{ExitCode: 0}
		},
	}

	cm, err := NewCleanupManager(runner, base)
	if err != nil {
		t.Fatalf("NewCleanupManager failed: %v", err)
	}
	cm.nowFn = func() time.Time { return now }

	cCount, dCount, err := cm.CleanupOrphans(context.Background(), 10*time.Minute)
	if err != nil {
		t.Fatalf("CleanupOrphans failed: %v", err)
	}
	if cCount != 1 || len(removed) != 1 || removed[0] != "codearena-judge-1-t1-aaaa" {
		t.Fatalf("expected 1 stale container removed, got count=%d removed=%v", cCount, removed)
	}
	if dCount != 1 {
		t.Fatalf("expected 1 stale dir removed, got %d", dCount)
	}
	if _, err := os.Stat(staleDir); !os.IsNotExist(err) {
		t.Fatalf("expected stale dir %q to be deleted", staleDir)
	}
	if _, err := os.Stat(freshDir); err != nil {
		t.Fatalf("expected fresh dir %q to remain, err=%v", freshDir, err)
	}
}
