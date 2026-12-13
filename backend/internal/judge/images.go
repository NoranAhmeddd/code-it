package judge

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// DefaultImageVersion is the pinned semantic version for judge sandbox images.
const DefaultImageVersion = "1.0.0"

// ImageSpec describes one versioned Docker judge runtime image.
type ImageSpec struct {
	Language   string `json:"language"`
	Repository string `json:"repository"`
	Version    string `json:"version"`
	BaseImage  string `json:"base_image"`
	Dockerfile string `json:"dockerfile"`
	Override   string `json:"-"`
}

// Reference returns the full image:tag reference (or explicit override if configured).
func (s ImageSpec) Reference() string {
	if strings.TrimSpace(s.Override) != "" {
		return strings.TrimSpace(s.Override)
	}
	ver := strings.TrimSpace(s.Version)
	if ver == "" {
		ver = DefaultImageVersion
	}
	return fmt.Sprintf("%s:%s", s.Repository, ver)
}

// ImageManifest mirrors backend/docker/judge/versions.json.
type ImageManifest struct {
	SchemaVersion  int                  `json:"schema_version"`
	RegistryPrefix string               `json:"registry_prefix"`
	Images         map[string]ImageSpec `json:"images"`
}

// DefaultImageManifest returns the built-in pinned image catalog with env overrides applied.
func DefaultImageManifest() ImageManifest {
	globalTag := strings.TrimSpace(os.Getenv("JUDGE_IMAGE_TAG"))
	applyTag := func(defaultVer string) string {
		if globalTag != "" {
			return globalTag
		}
		return defaultVer
	}

	return ImageManifest{
		SchemaVersion:  1,
		RegistryPrefix: "codearena-judge",
		Images: map[string]ImageSpec{
			"cpp": {
				Language:   "C++",
				Repository: "codearena-judge-cpp",
				Version:    applyTag(DefaultImageVersion),
				BaseImage:  "debian:bookworm-slim",
				Dockerfile: "cpp/Dockerfile",
				Override:   os.Getenv("JUDGE_CPP_IMAGE"),
			},
			"python": {
				Language:   "Python",
				Repository: "codearena-judge-python",
				Version:    applyTag(DefaultImageVersion),
				BaseImage:  "python:3.11-slim-bookworm",
				Dockerfile: "python/Dockerfile",
				Override:   os.Getenv("JUDGE_PYTHON_IMAGE"),
			},
			"java": {
				Language:   "Java",
				Repository: "codearena-judge-java",
				Version:    applyTag(DefaultImageVersion),
				BaseImage:  "eclipse-temurin:17-jdk-jammy",
				Dockerfile: "java/Dockerfile",
				Override:   os.Getenv("JUDGE_JAVA_IMAGE"),
			},
		},
	}
}

// LoadImageManifest reads a versions.json manifest from disk and applies env overrides.
func LoadImageManifest(path string) (ImageManifest, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return ImageManifest{}, fmt.Errorf("read image manifest %s: %w", path, err)
	}
	var m ImageManifest
	if err := json.Unmarshal(data, &m); err != nil {
		return ImageManifest{}, fmt.Errorf("parse image manifest %s: %w", path, err)
	}
	if len(m.Images) == 0 {
		return ImageManifest{}, fmt.Errorf("image manifest %s has no images", path)
	}

	defaults := DefaultImageManifest()
	for k, spec := range m.Images {
		if def, ok := defaults.Images[k]; ok && def.Override != "" {
			spec.Override = def.Override
		}
		if globalTag := strings.TrimSpace(os.Getenv("JUDGE_IMAGE_TAG")); globalTag != "" {
			spec.Version = globalTag
		}
		m.Images[k] = spec
	}
	return m, nil
}

// ImageManager handles building, inspecting, and verifying versioned judge Docker images.
type ImageManager struct {
	runner     CommandRunner
	manifest   ImageManifest
	contextDir string
}

// NewImageManager creates an ImageManager for the given manifest and Docker build context directory.
func NewImageManager(runner CommandRunner, manifest ImageManifest, contextDir string) *ImageManager {
	if runner == nil {
		runner = NewExecCommandRunner()
	}
	if len(manifest.Images) == 0 {
		manifest = DefaultImageManifest()
	}
	return &ImageManager{
		runner:     runner,
		manifest:   manifest,
		contextDir: contextDir,
	}
}

// Spec returns the ImageSpec for a normalized language key ("cpp", "python", "java").
func (m *ImageManager) Spec(key string) (ImageSpec, bool) {
	spec, ok := m.manifest.Images[strings.ToLower(strings.TrimSpace(key))]
	return spec, ok
}

// BuildImage builds and tags the Docker image for the given key.
func (m *ImageManager) BuildImage(ctx context.Context, key string) error {
	spec, ok := m.Spec(key)
	if !ok {
		return fmt.Errorf("unknown judge image key %q", key)
	}
	if m.contextDir == "" {
		return fmt.Errorf("docker context directory is required to build %s", spec.Reference())
	}

	dockerfilePath := filepath.Join(m.contextDir, filepath.FromSlash(spec.Dockerfile))
	ref := spec.Reference()
	args := []string{
		"build",
		"--build-arg", "IMAGE_VERSION=" + spec.Version,
		"-t", ref,
		"-f", dockerfilePath,
		m.contextDir,
	}
	res := m.runner.Run(ctx, CommandRequest{Name: "docker", Args: args})
	if res.Err != nil {
		return fmt.Errorf("docker build %s failed: %w", ref, res.Err)
	}
	if res.ExitCode != 0 {
		return fmt.Errorf("docker build %s failed (exit %d): %s", ref, res.ExitCode, strings.TrimSpace(res.Stderr))
	}
	return nil
}

// BuildAll builds every image defined in the manifest.
func (m *ImageManager) BuildAll(ctx context.Context) error {
	for _, key := range []string{"cpp", "python", "java"} {
		if _, ok := m.manifest.Images[key]; !ok {
			continue
		}
		if err := m.BuildImage(ctx, key); err != nil {
			return err
		}
	}
	return nil
}

// InspectImageVersion queries Docker for the image's com.codearena.judge-version label.
func (m *ImageManager) InspectImageVersion(ctx context.Context, key string) (string, error) {
	spec, ok := m.Spec(key)
	if !ok {
		return "", fmt.Errorf("unknown judge image key %q", key)
	}
	ref := spec.Reference()
	res := m.runner.Run(ctx, CommandRequest{
		Name: "docker",
		Args: []string{
			"image", "inspect",
			"--format", "{{index .Config.Labels \"com.codearena.judge-version\"}}",
			ref,
		},
	})
	if res.Err != nil {
		return "", fmt.Errorf("docker inspect %s failed: %w", ref, res.Err)
	}
	if res.ExitCode != 0 {
		return "", fmt.Errorf("image %s not found locally (exit %d): %s", ref, res.ExitCode, strings.TrimSpace(res.Stderr))
	}
	return strings.TrimSpace(res.Stdout), nil
}

// VerifyImage checks that the image exists locally and, when not overridden, matches the manifest version.
func (m *ImageManager) VerifyImage(ctx context.Context, key string) error {
	spec, ok := m.Spec(key)
	if !ok {
		return fmt.Errorf("unknown judge image key %q", key)
	}
	installedVer, err := m.InspectImageVersion(ctx, key)
	if err != nil {
		return err
	}
	if spec.Override == "" && spec.Version != "" && installedVer != "" && installedVer != spec.Version {
		return fmt.Errorf("image %s version mismatch: installed %q, expected %q", spec.Reference(), installedVer, spec.Version)
	}
	return nil
}

// EnsureImage verifies the image is present (and builds it if missing and autoBuild is true).
func (m *ImageManager) EnsureImage(ctx context.Context, key string, autoBuild bool) error {
	err := m.VerifyImage(ctx, key)
	if err == nil {
		return nil
	}
	if !autoBuild {
		return err
	}
	if buildErr := m.BuildImage(ctx, key); buildErr != nil {
		return buildErr
	}
	return m.VerifyImage(ctx, key)
}

// VerifyAll verifies every configured runtime image.
func (m *ImageManager) VerifyAll(ctx context.Context) error {
	for _, key := range []string{"cpp", "python", "java"} {
		if _, ok := m.manifest.Images[key]; !ok {
			continue
		}
		if err := m.VerifyImage(ctx, key); err != nil {
			return err
		}
	}
	return nil
}
