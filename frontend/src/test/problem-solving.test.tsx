import React from "react";
import { describe, it, expect, vi, beforeEach, afterEach } from "vitest";
import { render, screen, waitFor, fireEvent } from "@testing-library/react";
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

describe("ProblemDetailPage submission & playground integration", () => {
  const originalFetch = globalThis.fetch;

  beforeEach(() => {
    vi.restoreAllMocks();
  });

  afterEach(() => {
    globalThis.fetch = originalFetch;
  });

  it("loads problem, runs custom input, submits code, and displays history", async () => {
    const fetchMock = vi.fn((url: string, init?: RequestInit) => {
      if (url.startsWith("/api/problems/DEMO001")) {
        return jsonResponse({
          problem_id: 1,
          problem_code: "DEMO001",
          title: "Sum of Two Numbers",
          statement: "Output a + b.",
          input_format: "Two integers.",
          output_format: "One integer.",
          difficulty_rating: 800,
          time_limit_ms: 1000,
          memory_limit_mb: 256,
          tags: ["Math"],
          examples: [{ input_data: "2 3", expected_output: "5" }],
        });
      }
      if (url === "/api/languages") {
        return jsonResponse({
          items: [
            { language_id: 1, language_name: "C++", language_version: "C++20 (GCC 14)" },
            { language_id: 2, language_name: "Python", language_version: "Python 3.11" },
          ],
        });
      }
      if (url.startsWith("/api/submissions?") && (!init?.method || init.method === "GET")) {
        return jsonResponse({
          items: [],
          pagination: { page: 1, limit: 20, total: 0, total_pages: 0 },
        });
      }
      if (url === "/api/playground/run" && init?.method === "POST") {
        return jsonResponse({
          status: "completed",
          stdout: "5",
          stderr: "",
          exit_code: 0,
          execution_time_ms: 14,
          memory_used_kb: 4096,
        });
      }
      if (url === "/api/submissions" && init?.method === "POST") {
        return jsonResponse(
          {
            submission_id: 99,
            user_id: 4,
            username: "tourist",
            problem_id: 1,
            problem_code: "DEMO001",
            problem_title: "Sum of Two Numbers",
            language_id: 2,
            language: "Python",
            source_code: "print(5)",
            verdict: "AC",
            execution_time_ms: 25,
            memory_used_kb: 8192,
            passed_test_cases: 10,
            total_test_cases: 10,
            submitted_at: "2026-12-14T00:00:00Z",
          },
          201,
        );
      }
      return jsonResponse({ error: { code: "not_found", message: "Not found" } }, 404);
    });

    globalThis.fetch = fetchMock as unknown as typeof fetch;

    render(
      <AppProvider>
        <MemoryRouter initialEntries={["/problems/DEMO001"]}>
          <Routes>
            <Route path="/problems/:id" element={<ProblemDetailPage />} />
          </Routes>
        </MemoryRouter>
      </AppProvider>,
    );

    await waitFor(() => {
      expect(screen.getByRole("heading", { name: /Sum of Two Numbers/ })).toBeInTheDocument();
    });

    fireEvent.change(screen.getByLabelText("Compiler:"), { target: { value: "Python" } });
    fireEvent.change(screen.getByLabelText("Code editor"), { target: { value: "print(5)" } });
    fireEvent.change(screen.getByLabelText("Custom Stdin:"), { target: { value: "2 3" } });

    fireEvent.click(screen.getByRole("button", { name: /Run Test/i }));
    await waitFor(() => {
      expect(screen.getByText(/Execution Result/i)).toBeInTheDocument();
    });

    fireEvent.click(screen.getByRole("button", { name: /Submit Solution/i }));
    await waitFor(() => {
      expect(screen.getByText(/Accepted \(AC\)/i)).toBeInTheDocument();
    });
  });
});
