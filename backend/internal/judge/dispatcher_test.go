package judge

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/NoranAhmeddd/code-it/backend/internal/model"
)

func TestQueueDispatcher(t *testing.T) {
	d := NewQueueDispatcher(2)
	sub := &model.Submission{
		SubmissionID: 101,
		ProblemID:    5,
		ProblemCode:  "DEMO001",
		LanguageID:   1,
		Language:     "C++",
		SourceCode:   "int main(){return 0;}",
		SubmittedAt:  "2026-12-14T00:00:00Z",
	}

	if err := d.Enqueue(context.Background(), sub); err != nil {
		t.Fatalf("unexpected enqueue error: %v", err)
	}

	select {
	case job := <-d.Jobs():
		if job.SubmissionID != 101 || job.ProblemCode != "DEMO001" || job.Language != "C++" {
			t.Fatalf("unexpected judge job: %+v", job)
		}
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for queued job")
	}
}

func TestHTTPDispatcher(t *testing.T) {
	var received DispatchJob
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Fatalf("expected POST, got %s", r.Method)
		}
		if err := json.NewDecoder(r.Body).Decode(&received); err != nil {
			t.Fatalf("decode judge job: %v", err)
		}
		w.WriteHeader(http.StatusAccepted)
	}))
	defer srv.Close()

	d := NewHTTPDispatcher(srv.URL, 2*time.Second)
	err := d.Enqueue(context.Background(), &model.Submission{
		SubmissionID: 77,
		ProblemID:    9,
		ProblemCode:  "TWO-SUM",
		LanguageID:   2,
		Language:     "Python",
		SourceCode:   "print(1+2)",
	})
	if err != nil {
		t.Fatalf("unexpected HTTP dispatch error: %v", err)
	}
	if received.SubmissionID != 77 || received.Language != "Python" {
		t.Fatalf("unexpected received job: %+v", received)
	}
}
