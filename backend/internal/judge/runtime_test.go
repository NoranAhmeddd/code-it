package judge

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/NoranAhmeddd/code-it/backend/internal/model"
)

func TestCrossLanguageRuntimeRegistry(t *testing.T) {
	reg := DefaultRuntimeRegistry()

	cases := []struct {
		alias        string
		wantKey      string
		wantFile     string
		wantCompile  bool
		wantImageKey string
	}{
		{"C++", "cpp", "main.cpp", true, "cpp"},
		{"GNU G++17", "cpp", "main.cpp", true, "cpp"},
		{"Python", "python", "main.py", false, "python"},
		{"Python 3.11", "python", "main.py", false, "python"},
		{"Java", "java", "Main.java", true, "java"},
		{"Java 17", "java", "Main.java", true, "java"},
	}

	for _, tc := range cases {
		rt, err := reg.Resolve(tc.alias)
		if err != nil {
			t.Fatalf("Resolve(%q) unexpected error: %v", tc.alias, err)
		}
		if rt.Key() != tc.wantKey || rt.SourceFileName() != tc.wantFile ||
			rt.RequiresCompilation() != tc.wantCompile || rt.ImageKey() != tc.wantImageKey {
			t.Fatalf("Resolve(%q) mismatch: got (%s, %s, %v, %s)",
				tc.alias, rt.Key(), rt.SourceFileName(), rt.RequiresCompilation(), rt.ImageKey())
		}
	}

	// Verify Python isolated flags (-I -B).
	pyRt, _ := reg.Resolve("Python")
	pyCmd := strings.Join(pyRt.RunCommand(256), " ")
	if !strings.Contains(pyCmd, "python3 -I -B /work/main.py") {
		t.Fatalf("expected isolated Python flags, got %q", pyCmd)
	}

	// Verify Java memory heap headroom.
	javaRt, _ := reg.Resolve("Java")
	javaCmd := strings.Join(javaRt.RunCommand(256), " ")
	if !strings.Contains(javaCmd, "-Xmx192m") {
		t.Fatalf("expected -Xmx192m for 256MB Java limit, got %q", javaCmd)
	}
}

func TestCrossLanguageExecutionVerdictsAndCleanup(t *testing.T) {
	tests := []struct {
		name           string
		language       string
		sourceCode     string
		runnerBehavior func(req CommandRequest, workDirWritten *bool) CommandResult
		wantVerdict    string
		wantPassed     int
		wantMemKB      int64
	}{
		{
			name:       "Python AC with CRLF normalization and memory marker extraction",
			language:   "Python",
			sourceCode: "print(int(input()) * 2)",
			runnerBehavior: func(req CommandRequest, _ *bool) CommandResult {
				if req.Stdin == "5" {
					return CommandResult{
						ExitCode: 0,
						Stdout:   "10  \r\n\r\n",
						Stderr:   "__CODEARENA_MEM_KB__=12480\n",
						Duration: 45 * time.Millisecond,
					}
				}
				return CommandResult{
					ExitCode: 0,
					Stdout:   "20\n",
					Stderr:   "__CODEARENA_MEM_KB__=13100\n",
					Duration: 52 * time.Millisecond,
				}
			},
			wantVerdict: VerdictAC,
			wantPassed:  2,
			wantMemKB:   13100,
		},
		{
			name:       "C++ Compile Error short-circuits before test cases",
			language:   "C++",
			sourceCode: "int main() { broken syntax }",
			runnerBehavior: func(req CommandRequest, _ *bool) CommandResult {
				return CommandResult{ExitCode: 1, Stderr: "main.cpp:1:14: error: expected ';'"}
			},
			wantVerdict: VerdictCE,
			wantPassed:  0,
		},
		{
			name:       "Java AC after compile step",
			language:   "Java",
			sourceCode: "public class Main { public static void main(String[] a) {} }",
			runnerBehavior: func(req CommandRequest, _ *bool) CommandResult {
				joined := strings.Join(req.Args, " ")
				if strings.Contains(joined, "javac") {
					return CommandResult{ExitCode: 0}
				}
				if req.Stdin == "5" {
					return CommandResult{ExitCode: 0, Stdout: "10\n", Stderr: "__CODEARENA_MEM_KB__=32000\n", Duration: 120 * time.Millisecond}
				}
				return CommandResult{ExitCode: 0, Stdout: "20\n", Stderr: "__CODEARENA_MEM_KB__=34000\n", Duration: 130 * time.Millisecond}
			},
			wantVerdict: VerdictAC,
			wantPassed:  2,
			wantMemKB:   34000,
		},
		{
			name:       "Python WA stops on first failure",
			language:   "Python",
			sourceCode: "print(999)",
			runnerBehavior: func(req CommandRequest, _ *bool) CommandResult {
				if req.Stdin == "5" {
					return CommandResult{ExitCode: 0, Stdout: "10\n", Duration: 20 * time.Millisecond}
				}
				return CommandResult{ExitCode: 0, Stdout: "999\n", Duration: 20 * time.Millisecond}
			},
			wantVerdict: VerdictWA,
			wantPassed:  1,
		},
		{
			name:       "C++ TLE triggers container force removal",
			language:   "C++",
			sourceCode: "int main(){ while(true){} }",
			runnerBehavior: func(req CommandRequest, _ *bool) CommandResult {
				joined := strings.Join(req.Args, " ")
				if strings.Contains(joined, "g++") {
					return CommandResult{ExitCode: 0}
				}
				return CommandResult{TimedOut: true, Duration: 2200 * time.Millisecond}
			},
			wantVerdict: VerdictTLE,
			wantPassed:  0,
		},
		{
			name:       "Java MLE via exit code 137 (OOM kill)",
			language:   "Java",
			sourceCode: "public class Main {}",
			runnerBehavior: func(req CommandRequest, _ *bool) CommandResult {
				joined := strings.Join(req.Args, " ")
				if strings.Contains(joined, "javac") {
					return CommandResult{ExitCode: 0}
				}
				return CommandResult{ExitCode: 137, Duration: 180 * time.Millisecond}
			},
			wantVerdict: VerdictMLE,
			wantPassed:  0,
		},
		{
			name:       "Python Runtime Error strips internal metrics marker from error message",
			language:   "Python",
			sourceCode: "1/0",
			runnerBehavior: func(req CommandRequest, _ *bool) CommandResult {
				return CommandResult{
					ExitCode: 1,
					Stderr:   "ZeroDivisionError: division by zero\n__CODEARENA_MEM_KB__=9000\n",
					Duration: 30 * time.Millisecond,
				}
			},
			wantVerdict: VerdictRE,
			wantPassed:  0,
			wantMemKB:   9000,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			tempBase := t.TempDir()
			var forceRemoved []string
			var workVerified bool

			runner := &fakeRunner{
				handler: func(req CommandRequest) CommandResult {
					if len(req.Args) >= 2 && req.Args[0] == "rm" && req.Args[1] == "-f" {
						forceRemoved = append(forceRemoved, req.Args[2])
						return CommandResult{ExitCode: 0}
					}
					if len(req.Args) > 0 && req.Args[0] == "run" {
						workVerified = true
					}
					return tc.runnerBehavior(req, &workVerified)
				},
			}

			cm, err := NewCleanupManager(runner, tempBase)
			if err != nil {
				t.Fatalf("NewCleanupManager: %v", err)
			}
			exec := NewExecutor(runner, nil, DefaultRuntimeRegistry(), cm, DefaultSecurityPolicy())

			outcome, err := exec.Execute(context.Background(), JudgeJob{
				SubmissionID:  101,
				Language:      tc.language,
				SourceCode:    tc.sourceCode,
				TimeLimitMS:   2000,
				MemoryLimitMB: 256,
				TestCases: []TestCaseInput{
					{TestCaseID: 1, InputData: "5", ExpectedOutput: "10", DisplayOrder: 1},
					{TestCaseID: 2, InputData: "10", ExpectedOutput: "20", DisplayOrder: 2},
				},
			})
			if err != nil {
				t.Fatalf("Execute returned unexpected system error: %v", err)
			}
			if !workVerified {
				t.Fatal("expected at least one docker run invocation")
			}
			if outcome.Verdict != tc.wantVerdict {
				t.Fatalf("got verdict %q, want %q", outcome.Verdict, tc.wantVerdict)
			}
			if outcome.PassedTestCases != tc.wantPassed {
				t.Fatalf("got passed=%d, want %d", outcome.PassedTestCases, tc.wantPassed)
			}
			if tc.wantMemKB > 0 && outcome.MemoryUsedKB != tc.wantMemKB {
				t.Fatalf("got memKB=%d, want %d", outcome.MemoryUsedKB, tc.wantMemKB)
			}
			if tc.wantVerdict == VerdictRE && strings.Contains(outcome.Results[0].ErrorMessage, "__CODEARENA_MEM_KB__") {
				t.Fatalf("expected metrics marker stripped from error message, got %q", outcome.Results[0].ErrorMessage)
			}
			if len(forceRemoved) == 0 {
				t.Fatal("expected ForceRemoveContainer to be called for every container run")
			}

			// Verify temporary workspace was cleaned up completely.
			entries, _ := os.ReadDir(tempBase)
			if len(entries) != 0 {
				t.Fatalf("expected tempBase %q empty after execution, found %d entries", tempBase, len(entries))
			}
		})
	}
}

type stubWorkerStore struct {
	job         *model.QueuedSubmissionJob
	requeuedID  int64
	savedSubID  int64
	savedTests  []model.SubmissionTestResultInput
}

func (s *stubWorkerStore) ClaimNextQueuedSubmission(_ context.Context) (*model.QueuedSubmissionJob, error) {
	j := s.job
	s.job = nil
	return j, nil
}

func (s *stubWorkerStore) RequeueSubmission(_ context.Context, submissionID int64) error {
	s.requeuedID = submissionID
	return nil
}

func (s *stubWorkerStore) SaveTestCaseResults(_ context.Context, submissionID int64, results []model.SubmissionTestResultInput) error {
	s.savedSubID = submissionID
	s.savedTests = results
	return nil
}

type stubReporter struct {
	err       error
	lastSubID int64
	lastReq   model.JudgeSubmissionRequest
}

func (s *stubReporter) ReportJudgeResult(_ context.Context, submissionID int64, req model.JudgeSubmissionRequest) error {
	if s.err != nil {
		return s.err
	}
	s.lastSubID = submissionID
	s.lastReq = req
	return nil
}

func TestWorkerProcessOneAndFallbackReporter(t *testing.T) {
	runner := &fakeRunner{
		handler: func(req CommandRequest) CommandResult {
			if len(req.Args) > 0 && req.Args[0] == "run" {
				return CommandResult{ExitCode: 0, Stdout: "42\n", Stderr: "__CODEARENA_MEM_KB__=8192\n", Duration: 15 * time.Millisecond}
			}
			return CommandResult{ExitCode: 0}
		},
	}
	cm, _ := NewCleanupManager(runner, t.TempDir())
	exec := NewExecutor(runner, nil, DefaultRuntimeRegistry(), cm, DefaultSecurityPolicy())

	store := &stubWorkerStore{
		job: &model.QueuedSubmissionJob{
			SubmissionID:  77,
			ProblemID:     1,
			Language:      "Python",
			SourceCode:    "print(42)",
			TimeLimitMS:   1000,
			MemoryLimitMB: 128,
			TestCases: []model.SubmissionTestCase{
				{TestCaseID: 11, InputData: "", ExpectedOutput: "42", DisplayOrder: 1},
			},
		},
	}

	secondary := &stubReporter{}
	reporter := &FallbackResultReporter{
		Primary:   &stubReporter{err: errors.New("API down")},
		Secondary: secondary,
	}

	w := NewWorker(store, exec, reporter, cm, DefaultWorkerConfig())
	processed, err := w.ProcessOne(context.Background())
	if err != nil {
		t.Fatalf("ProcessOne failed: %v", err)
	}
	if !processed {
		t.Fatal("expected ProcessOne to process queued job")
	}
	if store.savedSubID != 77 || len(store.savedTests) != 1 || store.savedTests[0].Verdict != VerdictAC {
		t.Fatalf("unexpected saved test results: subID=%d tests=%+v", store.savedSubID, store.savedTests)
	}
	if secondary.lastSubID != 77 || secondary.lastReq.Verdict != VerdictAC || secondary.lastReq.PassedTestCases != 1 {
		t.Fatalf("unexpected fallback report: subID=%d req=%+v", secondary.lastSubID, secondary.lastReq)
	}
}

func TestDockerIntegrationCrossLanguage(t *testing.T) {
	if os.Getenv("CODEARENA_RUN_DOCKER_TESTS") != "1" {
		t.Skip("set CODEARENA_RUN_DOCKER_TESTS=1 with running Docker daemon and built judge images to execute live container tests")
	}

	runner := NewExecCommandRunner()
	infoRes := runner.Run(context.Background(), CommandRequest{Name: "docker", Args: []string{"info"}})
	if infoRes.Err != nil || infoRes.ExitCode != 0 {
		t.Skipf("Docker daemon unavailable: %v %s", infoRes.Err, infoRes.Stderr)
	}

	dockerDir := filepath.Join("..", "..", "docker", "judge")
	mgr := NewImageManager(runner, DefaultImageManifest(), dockerDir)
	if err := mgr.VerifyAll(context.Background()); err != nil {
		t.Skipf("Judge images not built: %v", err)
	}

	cm, err := NewCleanupManager(runner, "")
	if err != nil {
		t.Fatalf("NewCleanupManager: %v", err)
	}
	exec := NewExecutor(runner, mgr, DefaultRuntimeRegistry(), cm, DefaultSecurityPolicy())

	liveCases := []struct {
		name     string
		language string
		code     string
		want     string
	}{
		{"C++ AC", "C++", `#include <iostream>
int main(){ long long a,b; if(std::cin>>a>>b) std::cout<<(a+b)<<"\n"; return 0; }`, VerdictAC},
		{"Python AC", "Python", "a, b = map(int, input().split())\nprint(a + b)\n", VerdictAC},
		{"Java AC", "Java", `import java.util.*; public class Main { public static void main(String[] args){ Scanner sc=new Scanner(System.in); System.out.println(sc.nextLong()+sc.nextLong()); } }`, VerdictAC},
		{"Python TLE", "Python", "while True: pass\n", VerdictTLE},
		{"C++ CE", "C++", "invalid cpp code", VerdictCE},
	}

	for i, lc := range liveCases {
		t.Run(lc.name, func(t *testing.T) {
			out, err := exec.Execute(context.Background(), JudgeJob{
				SubmissionID:  int64(9000 + i),
				Language:      lc.language,
				SourceCode:    lc.code,
				TimeLimitMS:   1000,
				MemoryLimitMB: 256,
				TestCases: []TestCaseInput{
					{TestCaseID: 1, InputData: "17 25\n", ExpectedOutput: "42\n", DisplayOrder: 1},
				},
			})
			if err != nil {
				t.Fatalf("Execute error: %v", err)
			}
			if out.Verdict != lc.want {
				t.Fatalf("got verdict %q, want %q (compileErr=%q, results=%+v)", out.Verdict, lc.want, out.CompileError, out.Results)
			}
		})
	}
}
