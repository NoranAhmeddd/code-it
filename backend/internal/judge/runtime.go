package judge

import (
	"fmt"
	"strings"
	"time"
)

// Verdict constants matching dbo.submissions chk_submissions_verdict.
const (
	VerdictAC  = "AC"
	VerdictWA  = "WA"
	VerdictTLE = "TLE"
	VerdictMLE = "MLE"
	VerdictRE  = "RE"
	VerdictCE  = "CE"
)

// LanguageRuntime defines compilation and execution behavior for one supported language.
type LanguageRuntime interface {
	Key() string
	DisplayName() string
	ImageKey() string
	SourceFileName() string
	RequiresCompilation() bool
	CompileCommand() []string
	CompileTimeout() time.Duration
	RunCommand(memoryLimitMB int) []string
	MemoryMultiplier() float64
	ExtraTimeout() time.Duration
}

type staticRuntime struct {
	key            string
	displayName    string
	imageKey       string
	sourceFileName string
	compileCmd     []string
	compileTimeout time.Duration
	runCmdBuilder  func(memoryLimitMB int) []string
	memMultiplier  float64
	extraTimeout   time.Duration
}

func (r *staticRuntime) Key() string                   { return r.key }
func (r *staticRuntime) DisplayName() string           { return r.displayName }
func (r *staticRuntime) ImageKey() string              { return r.imageKey }
func (r *staticRuntime) SourceFileName() string        { return r.sourceFileName }
func (r *staticRuntime) RequiresCompilation() bool     { return len(r.compileCmd) > 0 }
func (r *staticRuntime) CompileTimeout() time.Duration { return r.compileTimeout }
func (r *staticRuntime) MemoryMultiplier() float64     { return r.memMultiplier }
func (r *staticRuntime) ExtraTimeout() time.Duration   { return r.extraTimeout }

func (r *staticRuntime) CompileCommand() []string {
	if len(r.compileCmd) == 0 {
		return nil
	}
	out := make([]string, len(r.compileCmd))
	copy(out, r.compileCmd)
	return out
}

func (r *staticRuntime) RunCommand(memoryLimitMB int) []string {
	return r.runCmdBuilder(memoryLimitMB)
}

// NewCPPRuntime constructs the GNU G++17/20 Docker runtime.
func NewCPPRuntime() LanguageRuntime {
	return &staticRuntime{
		key:            "cpp",
		displayName:    "C++",
		imageKey:       "cpp",
		sourceFileName: "main.cpp",
		compileCmd: []string{
			"g++", "-std=c++17", "-O2", "-pipe", "-Wall",
			"-o", "/work/main", "/work/main.cpp",
		},
		compileTimeout: 20 * time.Second,
		runCmdBuilder: func(_ int) []string {
			return []string{"/usr/local/bin/measure", "/work/main"}
		},
		memMultiplier: 1.0,
		extraTimeout:  200 * time.Millisecond,
	}
}

// RuntimeRegistry resolves database language names/aliases to LanguageRuntime instances.
type RuntimeRegistry struct {
	byAlias map[string]LanguageRuntime
}

// DefaultRuntimeRegistry exposes only the C++ runtime supported by this deployment.
func DefaultRuntimeRegistry() *RuntimeRegistry {
	reg := &RuntimeRegistry{
		byAlias: make(map[string]LanguageRuntime),
	}
	reg.Register(NewCPPRuntime(), "c++", "cpp", "g++", "gnu g++17", "c++17", "c++20")
	return reg
}

// Register binds runtime to its canonical key, display name, and any aliases.
func (r *RuntimeRegistry) Register(rt LanguageRuntime, aliases ...string) {
	if r == nil || rt == nil {
		return
	}
	r.byAlias[normalizeLangKey(rt.Key())] = rt
	r.byAlias[normalizeLangKey(rt.DisplayName())] = rt
	for _, a := range aliases {
		if norm := normalizeLangKey(a); norm != "" {
			r.byAlias[norm] = rt
		}
	}
}

// Resolve looks up a LanguageRuntime by name or alias.
func (r *RuntimeRegistry) Resolve(language string) (LanguageRuntime, error) {
	if r == nil {
		return nil, fmt.Errorf("runtime registry is nil")
	}
	rt, ok := r.byAlias[normalizeLangKey(language)]
	if !ok {
		return nil, fmt.Errorf("unsupported programming language %q", language)
	}
	return rt, nil
}

func normalizeLangKey(s string) string {
	return strings.ToLower(strings.TrimSpace(s))
}

// NormalizeOutput standardizes line endings and trims trailing whitespace per line
// and trailing empty lines for competitive programming output comparison.
func NormalizeOutput(raw string) string {
	s := strings.ReplaceAll(raw, "\r\n", "\n")
	s = strings.ReplaceAll(s, "\r", "\n")
	lines := strings.Split(s, "\n")
	for i := range lines {
		lines[i] = strings.TrimRight(lines[i], " \t")
	}
	for len(lines) > 0 && lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	return strings.Join(lines, "\n")
}
