import React from "react";
import { describe, it, expect, vi, beforeEach, afterEach } from "vitest";
import { render, screen, fireEvent, waitFor } from "@testing-library/react";
import { MemoryRouter, Route, Routes } from "react-router-dom";
import { AppProvider } from "../app/context/AppContext";
import ProblemDetailPage from "../app/pages/ProblemDetailPage";

function jsonResponse(data: unknown, status = 200) {
  return Promise.resolve(
    new Response(JSON.stringify(data), {
      status,
      headers: { "Content-Type": "application/json" },
    }),
  );
}

describe("Problem submission & judge polling flow", () => {
  const originalFetch = globalThis.fetch;

  beforeEach(() => {
    vi.restoreAllMocks();
  });

  afterEach(() => {
    globalThis.fetch = originalFetch;
  });

  it("submits code to POST /api/submissions and polls until Docker judge finishes", async () => {
    let pollCount = 0;

    const fetchMock = vi.fn((url: string, init?: RequestInit) => {
      if (url.startsWith("/api/problems/DEMO002")) {
        return jsonResponse({
          problem_id: 2,
          problem_code: "DEMO002",
          slug: "max-element",
          title: "Maximum Element",
          statement: "Print max value.",
          difficulty_rating: 800,
          time_limit_ms: 1000,
          memory_limit_mb: 256,
          tags: ["Arrays"],
          examples: [],
        });
      }

      if (url === "/api/submissions" && init?.method === "POST") {
        return jsonResponse(
          {
            submission_id: 301,
            username: "ahmed_cp",
            problem_code: "DEMO002",
            problem_title: "Maximum Element",
            language: "Python",
            source_code: "#include <bits/stdc++.h>",
            verdict: "QUEUE",
            passed_test_cases: 0,
            total_test_cases: 3,
            submitted_at: "2026-12-12T10:00:00Z",
          },
          201,
        );
      }

      if (url.startsWith("/api/submissions?")) {
        pollCount += 1;
        // First call on mount returns empty; second call (after POST) returns judged RE verdict.
        if (pollCount === 1) {
          return jsonResponse({ items: [] });
        }
        return jsonResponse({
          items: [
            {
              submission_id: 301,
              username: "ahmed_cp",
              problem_code: "DEMO002",
              problem_title: "Maximum Element",
              language: "Python",
              source_code: "#include <bits/stdc++.h>",
              verdict: "RE",
              execution_time_ms: 35,
              memory_used_kb: 9216,
              passed_test_cases: 0,
              total_test_cases: 3,
              submitted_at: "2026-12-12T10:00:00Z",
              judged_at: "2026-12-12T10:00:01Z",
            },
          ],
        });
      }

      return jsonResponse({}, 404);
    });

    globalThis.fetch = fetchMock as unknown as typeof fetch;

    render(
      <MemoryRouter initialEntries={["/problems/DEMO002"]}>
        <AppProvider>
          <Routes>
            <Route path="/problems/:id" element={<ProblemDetailPage />} />
          </Routes>
        </AppProvider>
      </MemoryRouter>,
    );

    expect(
      await screen.findByRole("heading", { name: "DEMO002. Maximum Element" }),
    ).toBeInTheDocument();

    fireEvent.change(screen.getByLabelText("Submitter handle"), { target: { value: "ahmed_cp" } });
    fireEvent.click(screen.getByRole("button", { name: /submit solution/i }));

    expect(await screen.findByText(/Submission #301: QUEUE/i)).toBeInTheDocument();

    await waitFor(
      () => {
        expect(screen.getByText(/✗ RE \(0\/3 passed\)/i)).toBeInTheDocument();
      },
      { timeout: 3000 },
    );
  });
});
