package judge

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/NoranAhmeddd/code-it/backend/internal/model"
)

func TestCppOnlyRuntimeRegistry(t *testing.T) {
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

	for _, unsupported := range []string{"Python", "Java"} {
		if _, err := reg.Resolve(unsupported); err == nil {
			t.Fatalf("Resolve(%q) should be unsupported", unsupported)
		}
	}
}

func TestCppExecutionVerdictsAndCleanup(t *testing.T) {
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

func TestExecutorDoesNotAcceptSubmissionWithoutTestCases(t *testing.T) {
	executor := NewExecutor(&fakeRunner{}, nil, DefaultRuntimeRegistry(), nil, DefaultSecurityPolicy())
	outcome, err := executor.Execute(context.Background(), JudgeJob{
		SubmissionID: 1,
		Language:     "C++",
		SourceCode:   "int main() { return 0; }",
	})
	if err != nil {
		t.Fatalf("Execute returned unexpected error: %v", err)
	}
	if outcome.Verdict == VerdictAC {
		t.Fatal("a submission without test cases must not be accepted")
	}
	if len(executor.runner.(*fakeRunner).calls) != 0 {
		t.Fatal("an empty-test submission must not start a Docker container")
	}
}

func TestOutputComparisonDoesNotAllowAlternativeOutputs(t *testing.T) {
	runner := &fakeRunner{
		handler: func(req CommandRequest) CommandResult {
			if strings.Contains(strings.Join(req.Args, " "), "g++") {
				return CommandResult{ExitCode: 0}
			}
			return CommandResult{ExitCode: 0, Stdout: "2\n1\n"}
		},
	}
	cleanup, err := NewCleanupManager(runner, t.TempDir())
	if err != nil {
		t.Fatalf("NewCleanupManager failed: %v", err)
	}
	executor := NewExecutor(runner, nil, DefaultRuntimeRegistry(), cleanup, DefaultSecurityPolicy())
	outcome, err := executor.Execute(context.Background(), JudgeJob{
		SubmissionID: 1,
		Language:     "C++",
		SourceCode:   "int main() { return 0; }",
		TestCases: []TestCaseInput{{
			TestCaseID:     1,
			ExpectedOutput: "1\n2\n",
		}},
	})
	if err != nil {
		t.Fatalf("Execute returned unexpected error: %v", err)
	}
	if outcome.Verdict != VerdictWA {
		t.Fatalf("alternative output was accepted; verdict=%s want %s", outcome.Verdict, VerdictWA)
	}
}

func TestHTTPResultReporterAuthenticatesCallback(t *testing.T) {
	var authorized bool
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authorized = r.Header.Get("Authorization") == "Bearer callback-secret-must-be-at-least-32-characters"
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	reporter := NewHTTPResultReporter(server.URL, "callback-secret-must-be-at-least-32-characters", server.Client())
	if err := reporter.ReportJudgeResult(context.Background(), 42, model.JudgeSubmissionRequest{
		Verdict:         VerdictAC,
		PassedTestCases: 1,
		TotalTestCases:  1,
	}); err != nil {
		t.Fatalf("ReportJudgeResult failed: %v", err)
	}
	if !authorized {
		t.Fatal("judge callback must include the shared bearer token")
	}

	reporter = NewHTTPResultReporter(server.URL, "", server.Client())
	if err := reporter.ReportJudgeResult(context.Background(), 42, model.JudgeSubmissionRequest{Verdict: VerdictAC}); err == nil {
		t.Fatal("reporting without the callback token must fail")
	}
}

type stubWorkerStore struct {
	job        *model.QueuedSubmissionJob
	requeuedID int64
	savedSubID int64
	savedTests []model.SubmissionTestResultInput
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
			Language:      "C++",
			SourceCode:    "#include <iostream>\nint main(){ std::cout << 42; }\n",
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

func TestDockerIntegrationCppOnly(t *testing.T) {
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
		input    string
		expected string
		want     string
	}{
		{
			name:     "C++ AC",
			language: "C++",
			code: `#include <iostream>
int main(){ long long a,b; if(std::cin>>a>>b) std::cout<<(a+b)<<"\n"; return 0; }`,
			input:    "17 25\n",
			expected: "42\n",
			want:     VerdictAC,
		},
		{
			name:     "C++ Two Sum submitted solution",
			language: "C++",
			code: `#include <bits/stdc++.h>
using namespace std;
int main() {
    int n, target;
    cin >> n >> target;
    vector<int> a(n);
    for (int i = 0; i < n; i++) cin >> a[i];
    for (int i = 0; i < n; i++) {
        for (int j = i + 1; j < n; j++) {
            if (a[i] + a[j] == target) {
                cout << i << " " << j << '\n';
                return 0;
            }
        }
    }
    return 0;
}`,
			input:    "4 9\n2 7 11 15\n",
			expected: "0 1\n",
			want:     VerdictAC,
		},
		{
			name:     "C++ CE",
			language: "C++",
			code:     "invalid cpp code",
			input:    "17 25\n",
			expected: "42\n",
			want:     VerdictCE,
		},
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
					{TestCaseID: 1, InputData: lc.input, ExpectedOutput: lc.expected, DisplayOrder: 1},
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
