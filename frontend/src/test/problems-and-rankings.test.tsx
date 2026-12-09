import React from "react";
import { describe, it, expect, vi, beforeEach, afterEach } from "vitest";
import { render, screen, waitFor, fireEvent } from "@testing-library/react";
import { MemoryRouter, Route, Routes } from "react-router-dom";
import { AppProvider } from "../app/context/AppContext";
import ProblemsPage from "../app/pages/ProblemsPage";
import ProblemDetailPage from "../app/pages/ProblemDetailPage";
import RankingsPage from "../app/pages/RankingsPage";
import api from "../app/services/api";

function jsonResponse(data: unknown, status = 200) {
  return Promise.resolve(
    new Response(JSON.stringify(data), {
      status,
      headers: { "Content-Type": "application/json" },
    }),
  );
}

describe("Problemset & Rankings backend integration", () => {
  const originalFetch = globalThis.fetch;

  beforeEach(() => {
    vi.restoreAllMocks();
  });

  afterEach(() => {
    globalThis.fetch = originalFetch;
  });

  it("maps backend problemset and leaderboard payloads cleanly", async () => {
    const fetchMock = vi.fn((url: string) => {
      if (url.startsWith("/api/problems?")) {
        return jsonResponse({
          items: [
            {
              problem_id: 1,
              problem_code: "DEMO001",
              slug: "sum-of-two",
              title: "Sum of Two Numbers",
              statement: "Print a + b.",
              difficulty_rating: 800,
              time_limit_ms: 1000,
              memory_limit_mb: 256,
              status: "approved",
              tags: ["Math", "Implementation"],
              submissions_count: 10,
              accepted_count: 8,
              user_status: "solved",
            },
          ],
          pagination: { page: 1, limit: 20, total: 1, total_pages: 1 },
        });
      }
      if (url.startsWith("/api/leaderboard?")) {
        return jsonResponse({
          items: [
            {
              user_id: 4,
              username: "ahmed_cp",
              display_name: "Ahmed Hassan",
              role: "User",
              is_active: true,
              rating: 1820,
              max_rating: 1850,
              rank_title: "Expert",
              last_rating_change: 70,
              country_code: "EG",
              university: "Cairo University",
              global_rank: 1,
              problems_solved: 14,
              contests_participated: 3,
            },
          ],
          pagination: { page: 1, limit: 20, total: 1, total_pages: 1 },
        });
      }
      return jsonResponse({ error: { code: "not_found", message: "Not found" } }, 404);
    });

    globalThis.fetch = fetchMock as unknown as typeof fetch;

    const probRes = await api.getProblems({
      page: 1,
      limit: 20,
      difficulty: "easy",
      tag: "Math",
      user: "ahmed_cp",
      userStatus: "solved",
    });

    expect(probRes.items).toHaveLength(1);
    expect(probRes.items[0].id).toBe("DEMO001");
    expect(probRes.items[0].rating).toBe(800);
    expect(probRes.items[0].solvedByUser).toBe(true);
    expect(probRes.items[0].timeLimit).toBe("1.0s");

    const lbRes = await api.getRankings({ page: 1, country: "EG", rankTier: "expert" });
    expect(lbRes.items).toHaveLength(1);
    expect(lbRes.items[0].lastRatingChange).toBe(70);
    expect(lbRes.items[0].globalRank).toBe(1);
    expect(lbRes.items[0].country).toBe("EG");
  });

  it("renders ProblemsPage with live API data and filters", async () => {
    const fetchMock = vi.fn((url: string) => {
      if (url === "/api/tags") {
        return jsonResponse({
          items: [
            { tag_id: 1, tag_name: "Math", problem_count: 3 },
            { tag_id: 2, tag_name: "Graphs", problem_count: 2 },
          ],
        });
      }
      if (url.startsWith("/api/problems")) {
        return jsonResponse({
          items: [
            {
              problem_id: 1,
              problem_code: "DEMO001",
              slug: "sum-of-two",
              title: "Sum of Two Numbers",
              statement: "Read two integers and print their sum.",
              difficulty_rating: 800,
              time_limit_ms: 1000,
              memory_limit_mb: 256,
              status: "approved",
              tags: ["Math"],
              submissions_count: 20,
              accepted_count: 15,
              user_status: "solved",
            },
          ],
          pagination: { page: 1, limit: 20, total: 1, total_pages: 1 },
        });
      }
      return jsonResponse({}, 404);
    });

    globalThis.fetch = fetchMock as unknown as typeof fetch;

    render(
      <MemoryRouter>
        <AppProvider>
          <ProblemsPage />
        </AppProvider>
      </MemoryRouter>,
    );

    expect(await screen.findByText("Sum of Two Numbers")).toBeInTheDocument();
    expect(screen.getByText("DEMO001")).toBeInTheDocument();
    expect(screen.getByText(/Graphs/)).toBeInTheDocument();

    fireEvent.change(screen.getByLabelText("Difficulty filter"), {
      target: { value: "easy" },
    });

    await waitFor(() => {
      const calls = fetchMock.mock.calls.map(([u]) => String(u));
      expect(calls.some((u) => u.includes("/api/problems?") && u.includes("difficulty=easy"))).toBe(
        true,
      );
    });
  });

  it("renders ProblemDetailPage from /api/problems/{id}", async () => {
    globalThis.fetch = vi.fn((url: string) => {
      if (url.startsWith("/api/problems/DEMO001")) {
        return jsonResponse({
          problem_id: 1,
          problem_code: "DEMO001",
          slug: "sum-of-two",
          title: "Sum of Two Numbers",
          statement: "Given A and B, compute A + B.",
          input_format: "Two space-separated integers.",
          output_format: "Single integer.",
          constraints: "1 <= A, B <= 10^9",
          difficulty_rating: 800,
          time_limit_ms: 1500,
          memory_limit_mb: 256,
          tags: ["Math"],
          examples: [
            { example_id: 1, input_data: "2 3", expected_output: "5", explanation: "2+3=5" },
          ],
          submissions_count: 10,
          accepted_count: 9,
        });
      }
      return jsonResponse({}, 404);
    }) as unknown as typeof fetch;

    render(
      <MemoryRouter initialEntries={["/problems/DEMO001"]}>
        <AppProvider>
          <Routes>
            <Route path="/problems/:id" element={<ProblemDetailPage />} />
          </Routes>
        </AppProvider>
      </MemoryRouter>,
    );

    expect(
      await screen.findByRole("heading", { name: "DEMO001. Sum of Two Numbers" }),
    ).toBeInTheDocument();
    expect(screen.getByText("Two space-separated integers.")).toBeInTheDocument();
    expect(screen.getByText("1500ms")).toBeInTheDocument();
    expect(screen.getByText("256 MB")).toBeInTheDocument();
    expect(screen.getByText("2 3")).toBeInTheDocument();
  });

  it("renders RankingsPage with rating changes and opens rating history modal", async () => {
    globalThis.fetch = vi.fn((url: string) => {
      if (url.startsWith("/api/leaderboard")) {
        return jsonResponse({
          items: [
            {
              user_id: 4,
              username: "ahmed_cp",
              display_name: "Ahmed Hassan",
              role: "User",
              is_active: true,
              rating: 1820,
              max_rating: 1850,
              rank_title: "Expert",
              last_rating_change: 70,
              country_code: "EG",
              university: "Cairo University",
              global_rank: 1,
              problems_solved: 14,
              contests_participated: 3,
            },
          ],
          pagination: { page: 1, limit: 20, total: 1, total_pages: 1 },
        });
      }
      if (url === "/api/users/ahmed_cp/rating-history") {
        return jsonResponse({
          user_id: 4,
          username: "ahmed_cp",
          display_name: "Ahmed Hassan",
          country_code: "EG",
          rating: 1820,
          max_rating: 1850,
          rank_title: "Expert",
          max_rank_title: "Expert",
          global_rank: 1,
          last_rating_change: 70,
          contests_participated: 3,
          rating_history: [
            {
              contest_id: 1,
              contest_code: "DEMO-CF-001",
              contest_name: "CodeArena Alpha Round #1",
              date: "2026-04-10",
              old_rating: 1750,
              new_rating: 1820,
              change: 70,
              rank: 1,
            },
          ],
        });
      }
      return jsonResponse({}, 404);
    }) as unknown as typeof fetch;

    render(
      <MemoryRouter>
        <AppProvider>
          <RankingsPage />
        </AppProvider>
      </MemoryRouter>,
    );

    expect(await screen.findByText("ahmed_cp")).toBeInTheDocument();
    expect(screen.getByText("+70")).toBeInTheDocument();
    expect(screen.getByText("Egypt")).toBeInTheDocument();

    fireEvent.click(screen.getByTitle("View contest rating history"));

    expect(await screen.findByText("CodeArena Alpha Round #1")).toBeInTheDocument();
    expect(screen.getByText("1750 → 1820")).toBeInTheDocument();
  });
});
