package judge

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

const containerRemovalTimeout = 5 * time.Second

// CleanupManager handles temporary workspace lifecycle, forced container teardown, and orphan sweeps.
type CleanupManager struct {
	runner      CommandRunner
	baseTempDir string
	nowFn       func() time.Time
}

// NewCleanupManager constructs a CleanupManager rooted at baseTempDir (defaults to OS temp/codearena-judge).
func NewCleanupManager(runner CommandRunner, baseTempDir string) (*CleanupManager, error) {
	if runner == nil {
		runner = NewExecCommandRunner()
	}
	if strings.TrimSpace(baseTempDir) == "" {
		baseTempDir = filepath.Join(os.TempDir(), "codearena-judge")
	}
	absBase, err := filepath.Abs(baseTempDir)
	if err != nil {
		return nil, fmt.Errorf("resolve base temp dir: %w", err)
	}
	if err := os.MkdirAll(absBase, 0o700); err != nil {
		return nil, fmt.Errorf("create base temp dir %s: %w", absBase, err)
	}
	if runtime.GOOS != "windows" {
		if err := os.Chmod(absBase, 0o700); err != nil {
			return nil, fmt.Errorf("restrict base temp dir %s: %w", absBase, err)
		}
	}
	return &CleanupManager{
		runner:      runner,
		baseTempDir: absBase,
		nowFn:       time.Now,
	}, nil
}

// BaseTempDir returns the root directory used for judge submission workspaces.
func (c *CleanupManager) BaseTempDir() string {
	return c.baseTempDir
}

// CreateWorkspace creates an isolated temporary directory for one submission job.
func (c *CleanupManager) CreateWorkspace(submissionID int64) (string, error) {
	if submissionID < 0 {
		return "", fmt.Errorf("invalid submission id %d", submissionID)
	}
	suffix := randomHex(6)
	dirName := fmt.Sprintf("sub-%d-%s", submissionID, suffix)
	workDir := filepath.Join(c.baseTempDir, dirName)
	if err := os.Mkdir(workDir, 0o700); err != nil {
		return "", fmt.Errorf("create workspace %s: %w", workDir, err)
	}
	if err := os.Chmod(workDir, 0o777); err != nil {
		_ = os.Remove(workDir)
		return "", fmt.Errorf("make workspace writable by judge container: %w", err)
	}
	return workDir, nil
}

// RemoveWorkspace safely deletes workDir only if it lies strictly beneath BaseTempDir.
func (c *CleanupManager) RemoveWorkspace(workDir string) error {
	if strings.TrimSpace(workDir) == "" {
		return nil
	}
	absWork, err := filepath.Abs(workDir)
	if err != nil {
		return err
	}
	rel, err := filepath.Rel(c.baseTempDir, absWork)
	if err != nil {
		return err
	}
	if rel == "." || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return fmt.Errorf("refusing to remove directory outside sandbox root: %s", absWork)
	}
	return os.RemoveAll(absWork)
}

// NewContainerName generates a valid, unique container name for one compile/run invocation.
func NewContainerName(submissionID int64, phase string) string {
	safePhase := strings.Map(func(r rune) rune {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '-' {
			return r
		}
		return '-'
	}, strings.ToLower(strings.TrimSpace(phase)))
	if safePhase == "" {
		safePhase = "run"
	}
	return fmt.Sprintf("codearena-judge-%d-%s-%s", submissionID, safePhase, randomHex(4))
}

// ForceRemoveContainer runs `docker rm -f <containerName>` with an independent bounded timeout
// so containers are reliably cleaned up even when the caller context was cancelled or timed out.
func (c *CleanupManager) ForceRemoveContainer(containerName string) error {
	if err := ValidateContainerName(containerName); err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), containerRemovalTimeout)
	defer cancel()

	res := c.runner.Run(ctx, CommandRequest{
		Name: "docker",
		Args: []string{"rm", "-f", containerName},
	})
	if res.Err != nil {
		return res.Err
	}
	// Exit code 1 with "No such container" is expected because --rm normally removes exited containers.
	if res.ExitCode != 0 && !strings.Contains(strings.ToLower(res.Stderr), "no such container") {
		return fmt.Errorf("docker rm -f %s failed (exit %d): %s", containerName, res.ExitCode, strings.TrimSpace(res.Stderr))
	}
	return nil
}

// CleanupOrphans sweeps stale judge containers and stale temp workspaces older than maxAge.
// When maxAge <= 0, all labeled judge containers and workspaces are removed (ideal at worker startup).
func (c *CleanupManager) CleanupOrphans(ctx context.Context, maxAge time.Duration) (removedContainers int, removedDirs int, err error) {
	// 1. Sweep labeled containers.
	res := c.runner.Run(ctx, CommandRequest{
		Name: "docker",
		Args: []string{"ps", "-a", "--filter", "label=" + ContainerAppLabel, "--format", "{{.Names}}\t{{.CreatedAt}}"},
	})
	if res.Err == nil && res.ExitCode == 0 {
		for _, line := range strings.Split(strings.TrimSpace(res.Stdout), "\n") {
			line = strings.TrimSpace(line)
			if line == "" {
				continue
			}
			parts := strings.SplitN(line, "\t", 2)
			name := strings.TrimSpace(parts[0])
			if ValidateContainerName(name) != nil {
				continue
			}
			if maxAge > 0 && len(parts) == 2 {
				if createdAt, parseErr := parseDockerCreatedAt(parts[1]); parseErr == nil {
					if c.nowFn().Sub(createdAt) < maxAge {
						continue
					}
				}
			}
			if rmErr := c.ForceRemoveContainer(name); rmErr == nil {
				removedContainers++
			}
		}
	}

	// 2. Sweep stale temporary directories.
	entries, readErr := os.ReadDir(c.baseTempDir)
	if readErr != nil {
		return removedContainers, removedDirs, readErr
	}
	now := c.nowFn()
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		info, infoErr := entry.Info()
		if infoErr != nil {
			continue
		}
		if maxAge > 0 && now.Sub(info.ModTime()) < maxAge {
			continue
		}
		dirPath := filepath.Join(c.baseTempDir, entry.Name())
		if rmErr := c.RemoveWorkspace(dirPath); rmErr == nil {
			removedDirs++
		}
	}

	return removedContainers, removedDirs, nil
}

func parseDockerCreatedAt(raw string) (time.Time, error) {
	raw = strings.TrimSpace(raw)
	layouts := []string{
		"2006-01-02 15:04:05 -0700 MST",
		"2006-01-02 15:04:05 -0700 -0700",
		time.RFC3339,
	}
	for _, layout := range layouts {
		if t, err := time.Parse(layout, raw); err == nil {
			return t, nil
		}
	}
	return time.Time{}, fmt.Errorf("unrecognized docker timestamp %q", raw)
}

func randomHex(numBytes int) string {
	b := make([]byte, numBytes)
	if _, err := rand.Read(b); err != nil {
		return fmt.Sprintf("%d", time.Now().UnixNano())
	}
	return hex.EncodeToString(b)
}
