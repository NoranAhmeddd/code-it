package judge

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

const (
	// ContainerAppLabel tags every sandbox container for orphan detection and cleanup.
	ContainerAppLabel = "app=codearena-judge"

	// DefaultMaxSourceCodeBytes limits uploaded solution size to 256 KB.
	DefaultMaxSourceCodeBytes = 256 * 1024

	// MinimumJudgeCallbackTokenLength rejects weak or placeholder callback secrets.
	MinimumJudgeCallbackTokenLength = 32
)

var validContainerNameRe = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_.-]{0,127}$`)

// SecurityPolicy defines container isolation and resource-clamping rules for sandbox execution.
type SecurityPolicy struct {
	NetworkMode        string
	ReadOnlyRootFS     bool
	CapDropAll         bool
	NoNewPrivileges    bool
	User               string
	PIDsLimit          int
	CPUs               string
	TmpfsSizeMB        int
	OpenFilesLimit     int
	FileSizeLimitBytes int64
	MaxSourceCodeBytes int
	MinMemoryLimitMB   int
	MaxMemoryLimitMB   int
	MinTimeLimitMS     int
	MaxTimeLimitMS     int
}

// DefaultSecurityPolicy returns strict defense-in-depth settings for untrusted code execution.
func DefaultSecurityPolicy() SecurityPolicy {
	return SecurityPolicy{
		NetworkMode:        "none",
		ReadOnlyRootFS:     true,
		CapDropAll:         true,
		NoNewPrivileges:    true,
		User:               "65532:65532",
		PIDsLimit:          64,
		CPUs:               "1.0",
		TmpfsSizeMB:        64,
		OpenFilesLimit:     64,
		FileSizeLimitBytes: 10 * 1024 * 1024, // 10 MB
		MaxSourceCodeBytes: DefaultMaxSourceCodeBytes,
		MinMemoryLimitMB:   16,
		MaxMemoryLimitMB:   1024,
		MinTimeLimitMS:     100,
		MaxTimeLimitMS:     15000,
	}
}

// ClampMemoryMB bounds memory limits to safe host-preserving values.
func (p SecurityPolicy) ClampMemoryMB(requested int) int {
	minMem := p.MinMemoryLimitMB
	if minMem <= 0 {
		minMem = 16
	}
	maxMem := p.MaxMemoryLimitMB
	if maxMem < minMem {
		maxMem = 1024
	}
	if requested <= 0 {
		requested = 256
	}
	if requested < minMem {
		return minMem
	}
	if requested > maxMem {
		return maxMem
	}
	return requested
}

// ClampTimeLimitMS bounds execution time limits to safe values.
func (p SecurityPolicy) ClampTimeLimitMS(requested int) int {
	minT := p.MinTimeLimitMS
	if minT <= 0 {
		minT = 100
	}
	maxT := p.MaxTimeLimitMS
	if maxT < minT {
		maxT = 15000
	}
	if requested <= 0 {
		requested = 2000
	}
	if requested < minT {
		return minT
	}
	if requested > maxT {
		return maxT
	}
	return requested
}

// ValidateSourceCode enforces non-empty, size-bounded submission source code.
func (p SecurityPolicy) ValidateSourceCode(source string) error {
	if strings.TrimSpace(source) == "" {
		return fmt.Errorf("source code is empty")
	}
	limit := p.MaxSourceCodeBytes
	if limit <= 0 {
		limit = DefaultMaxSourceCodeBytes
	}
	if len(source) > limit {
		return fmt.Errorf("source code exceeds max allowed size (%d > %d bytes)", len(source), limit)
	}
	return nil
}

// ValidateContainerName ensures container names contain only safe Docker identifier characters.
func ValidateContainerName(name string) error {
	if !validContainerNameRe.MatchString(name) {
		return fmt.Errorf("invalid container name %q", name)
	}
	return nil
}

// BuildDockerRunArgs constructs hardened `docker run` arguments for compiling or running code.
func (p SecurityPolicy) BuildDockerRunArgs(
	containerName string,
	workDir string,
	imageRef string,
	memoryLimitMB int,
	writableWork bool,
	containerCmd []string,
) ([]string, error) {
	if err := ValidateContainerName(containerName); err != nil {
		return nil, err
	}
	if strings.TrimSpace(imageRef) == "" {
		return nil, fmt.Errorf("image reference is required")
	}
	if len(containerCmd) == 0 {
		return nil, fmt.Errorf("container command is required")
	}
	absWork, err := filepath.Abs(workDir)
	if err != nil {
		return nil, fmt.Errorf("resolve workdir: %w", err)
	}
	if strings.Contains(workDir, "..") {
		return nil, fmt.Errorf("unsafe workdir path %q", workDir)
	}

	memMB := p.ClampMemoryMB(memoryLimitMB)
	pids := p.PIDsLimit
	if pids <= 0 {
		pids = 64
	}
	tmpfsMB := p.TmpfsSizeMB
	if tmpfsMB <= 0 {
		tmpfsMB = 64
	}
	nofile := p.OpenFilesLimit
	if nofile <= 0 {
		nofile = 64
	}
	fsize := p.FileSizeLimitBytes
	if fsize <= 0 {
		fsize = 10 * 1024 * 1024
	}
	netMode := strings.TrimSpace(p.NetworkMode)
	if netMode == "" {
		netMode = "none"
	}
	user := strings.TrimSpace(p.User)
	if user == "" {
		user = "65532:65532"
	}
	cpus := strings.TrimSpace(p.CPUs)
	if cpus == "" {
		cpus = "1.0"
	}

	mountOpt := "ro"
	if writableWork {
		mountOpt = "rw"
	}

	args := []string{
		"run",
		"--rm",
		"--init",
		"--name", containerName,
		"--label", ContainerAppLabel,
		"--network=" + netMode,
	}
	if p.ReadOnlyRootFS {
		args = append(args, "--read-only")
	}
	if p.CapDropAll {
		args = append(args, "--cap-drop=ALL")
	}
	if p.NoNewPrivileges {
		args = append(args, "--security-opt=no-new-privileges:true")
	}

	args = append(args,
		"--user="+user,
		"--pids-limit="+strconv.Itoa(pids),
		"--cpus="+cpus,
		fmt.Sprintf("--memory=%dm", memMB),
		fmt.Sprintf("--memory-swap=%dm", memMB),
		fmt.Sprintf("--tmpfs=/tmp:rw,noexec,nosuid,nodev,size=%dm", tmpfsMB),
		fmt.Sprintf("--ulimit=nofile=%d:%d", nofile, nofile),
		fmt.Sprintf("--ulimit=fsize=%d:%d", fsize, fsize),
		"-i",
		"-v", fmt.Sprintf("%s:/work:%s", absWork, mountOpt),
		"-w", "/work",
		imageRef,
	)
	args = append(args, containerCmd...)
	return args, nil
}
