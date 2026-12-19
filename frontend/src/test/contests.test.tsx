import React from "react";
import { describe, it, expect, vi, beforeEach, afterEach } from "vitest";
import { render, screen, waitFor, fireEvent } from "@testing-library/react";
import { MemoryRouter, Route, Routes } from "react-router-dom";
import { AppProvider } from "../app/context/AppContext";
import ContestsPage from "../app/pages/ContestsPage";
import ContestDetailPage from "../app/pages/ContestDetailPage";
import api from "../app/services/api";

function jsonResponse(data: unknown, status = 200) {
  return Promise.resolve(
    new Response(JSON.stringify(data), {
      status,
      headers: { "Content-Type": "application/json" },
    }),
  );
}

describe("Contest frontend Stage 1 REST integration", () => {
  const originalFetch = globalThis.fetch;

  beforeEach(() => {
    vi.restoreAllMocks();
    localStorage.clear();
  });

  afterEach(() => {
    globalThis.fetch = originalFetch;
    localStorage.clear();
  });

  it("sends Authorization Bearer token on contest register and unregister", async () => {
    localStorage.setItem("codearena_token", "jwt-test-token");
    const fetchMock = vi.fn(() => jsonResponse({ success: true }));
    globalThis.fetch = fetchMock as unknown as typeof fetch;

    await api.registerContest("DEMO-CF-001");
    await api.unregisterContest("DEMO-CF-001");

    expect(fetchMock).toHaveBeenCalledTimes(2);
    expect(fetchMock.mock.calls[0][0]).toBe("/api/contests/DEMO-CF-001/register");
    expect((fetchMock.mock.calls[0][1] as RequestInit).method).toBe("POST");
    expect(
      ((fetchMock.mock.calls[0][1] as RequestInit).headers as Record<string, string>).Authorization,
    ).toBe("Bearer jwt-test-token");

    expect(fetchMock.mock.calls[1][0]).toBe("/api/contests/DEMO-CF-001/register");
    expect((fetchMock.mock.calls[1][1] as RequestInit).method).toBe("DELETE");
    expect(
      ((fetchMock.mock.calls[1][1] as RequestInit).headers as Record<string, string>).Authorization,
    ).toBe("Bearer jwt-test-token");
  });

  it("loads and renders ContestsPage with real upcoming/past contests and registration toggle", async () => {
    localStorage.setItem("codearena_token", "jwt-test-token");
    const futureStart = new Date(Date.now() + 3600_000).toISOString();
    const futureEnd = new Date(Date.now() + 7200_000).toISOString();
    let isRegistered = false;

    const fetchMock = vi.fn((url: string, init?: RequestInit) => {
      if (url.startsWith("/api/contests/UP-001/register")) {
        isRegistered = init?.method === "POST";
        return jsonResponse({ success: true });
      }
      if (url.startsWith("/api/contests")) {
        return jsonResponse({
          items: [
            {
              contest_id: 10,
              contest_code: "UP-001",
              contest_name: "CodeArena Spring Round",
              description: "Official upcoming round",
              contest_type: "Div. 2",
              start_time: futureStart,
              end_time: futureEnd,
              duration_minutes: 120,
              is_rated: true,
              scoring_type: "ICPC",
              review_status: "approved",
              status: "upcoming",
              participant_count: isRegistered ? 15 : 14,
              problems: ["A", "B"],
              registered: isRegistered,
            },
            {
              contest_id: 9,
              contest_code: "PAST-001",
              contest_name: "CodeArena Winter Finals",
              contest_type: "Div. 1",
              start_time: "2026-01-01T12:00:00Z",
              end_time: "2026-01-01T14:00:00Z",
              duration_minutes: 120,
              is_rated: true,
              scoring_type: "ICPC",
              review_status: "approved",
              status: "past",
              participant_count: 120,
              problems: ["A"],
              registered: true,
              your_rank: 4,
              rating_change: 42,
            },
          ],
        });
      }
      return jsonResponse({ error: { message: "Not found" } }, 404);
    });
    globalThis.fetch = fetchMock as unknown as typeof fetch;

    render(
      <AppProvider>
        <MemoryRouter initialEntries={["/contests"]}>
          <Routes>
            <Route path="/contests" element={<ContestsPage />} />
          </Routes>
        </MemoryRouter>
      </AppProvider>,
    );

    expect(await screen.findByText("CodeArena Spring Round")).toBeInTheDocument();
    expect(screen.getByText("CodeArena Winter Finals")).toBeInTheDocument();

    fireEvent.click(screen.getByRole("button", { name: "Register" }));

    await waitFor(() => {
      expect(screen.getByRole("button", { name: "Unregister" })).toBeInTheDocument();
    });
  });

  it("hides problems, standings, and submissions before start_time and shows them once started", async () => {
    const futureStart = new Date(Date.now() + 3600_000).toISOString();
    const futureEnd = new Date(Date.now() + 7200_000).toISOString();

    const fetchMock = vi.fn((url: string) => {
      if (url.startsWith("/api/contests/UP-001/participants")) {
        return jsonResponse({
          items: [
            {
              user_id: 7,
              username: "ahmed_cp",
              rating: 1720,
              registered_at: "2026-12-10T10:00:00Z",
            },
          ],
        });
      }
      if (url.startsWith("/api/contests/UP-001")) {
        return jsonResponse({
          contest: {
            contest_id: 2,
            contest_code: "UP-001",
            contest_name: "Upcoming Round #2",
            contest_type: "Div. 2",
            start_time: futureStart,
            end_time: futureEnd,
            duration_minutes: 120,
            is_rated: true,
            scoring_type: "ICPC",
            review_status: "approved",
            status: "upcoming",
            registered: false,
          },
          problems: [],
          standings: [],
          submissions: [],
        });
      }
      return jsonResponse({ error: { message: "Not found" } }, 404);
    });
    globalThis.fetch = fetchMock as unknown as typeof fetch;

    render(
      <AppProvider>
        <MemoryRouter initialEntries={["/contests/UP-001"]}>
          <Routes>
            <Route path="/contests/:id" element={<ContestDetailPage />} />
          </Routes>
        </MemoryRouter>
      </AppProvider>,
    );

    expect(await screen.findByText("Upcoming Round #2")).toBeInTheDocument();
    expect(screen.getByText("ahmed_cp")).toBeInTheDocument();
    expect(screen.queryByRole("button", { name: /Contest Problems/i })).not.toBeInTheDocument();
    expect(screen.queryByRole("button", { name: /Standings/i })).not.toBeInTheDocument();
    expect(screen.queryByRole("button", { name: /Contest Submissions/i })).not.toBeInTheDocument();
  });

  it("loads ContestDetailPage with real problems, standings, and participants once started", async () => {
    const pastStart = new Date(Date.now() - 1800_000).toISOString();
    const futureEnd = new Date(Date.now() + 5400_000).toISOString();

    const fetchMock = vi.fn((url: string) => {
      if (url.startsWith("/api/contests/DEMO-CF-001/participants")) {
        return jsonResponse({
          items: [
            {
              user_id: 7,
              username: "ahmed_cp",
              rating: 1720,
              registered_at: "2026-12-10T10:00:00Z",
            },
          ],
        });
      }
      if (url.startsWith("/api/contests/DEMO-CF-001")) {
        return jsonResponse({
          contest: {
            contest_id: 1,
            contest_code: "DEMO-CF-001",
            contest_name: "Demo CodeArena Round #1",
            contest_type: "Div. 2",
            start_time: pastStart,
            end_time: futureEnd,
            duration_minutes: 120,
            is_rated: true,
            scoring_type: "ICPC",
            review_status: "approved",
            status: "active",
            registered: false,
          },
          problems: [
            {
              problem_id: 11,
              problem_code: "DEMO001",
              label: "A",
              title: "Sum of Two Numbers",
              display_order: 1,
              max_score: 500,
              time_limit_ms: 1000,
              memory_limit_mb: 256,
              solved_count: 18,
            },
          ],
          standings: [
            {
              rank: 1,
              user_id: 7,
              username: "ahmed_cp",
              country_code: "EG",
              rating: 1720,
              solved: 1,
              penalty: 12,
              total_score: 500,
              problem_results: {
                A: {
                  attempts: 1,
                  wrong_attempts: 0,
                  score: 500,
                  time: "00:12",
                  penalty: 12,
                  verdict: "AC",
                  solved: true,
                },
              },
            },
          ],
          submissions: [],
        });
      }
      return jsonResponse({ error: { message: "Not found" } }, 404);
    });
    globalThis.fetch = fetchMock as unknown as typeof fetch;

    render(
      <AppProvider>
        <MemoryRouter initialEntries={["/contests/DEMO-CF-001"]}>
          <Routes>
            <Route path="/contests/:id" element={<ContestDetailPage />} />
          </Routes>
        </MemoryRouter>
      </AppProvider>,
    );

    expect(await screen.findByText("Demo CodeArena Round #1")).toBeInTheDocument();
    expect(screen.getByText("Sum of Two Numbers")).toBeInTheDocument();

    fireEvent.click(screen.getByRole("button", { name: /Participants \(1\)/i }));
    expect(await screen.findByText("ahmed_cp")).toBeInTheDocument();
    expect(screen.getByText("#7")).toBeInTheDocument();

    fireEvent.click(screen.getByRole("button", { name: /Standings/i }));
    expect(await screen.findByText("00:12")).toBeInTheDocument();
  });

  it("connects WebSocket with fresh ticket after start_time, updates standings live, and cleans up on unmount", async () => {
    localStorage.setItem("codearena_token", "jwt-ws-token");
    const pastStart = new Date(Date.now() - 1800_000).toISOString();
    const futureEnd = new Date(Date.now() + 5400_000).toISOString();

    const sockets: Array<{
      url: string;
      close: ReturnType<typeof vi.fn>;
      onopen?: () => void;
      onmessage?: (ev: { data: string }) => void;
      onclose?: () => void;
    }> = [];

    class MockWebSocket {
      static CONNECTING = 0;
      static OPEN = 1;
      static CLOSING = 2;
      static CLOSED = 3;
      readyState = MockWebSocket.OPEN;
      url: string;
      close = vi.fn(() => {
        this.readyState = MockWebSocket.CLOSED;
      });
      onopen?: () => void;
      onmessage?: (ev: { data: string }) => void;
      onerror?: () => void;
      onclose?: () => void;

      constructor(url: string) {
        this.url = url;
        sockets.push(this);
        setTimeout(() => {
          this.onopen?.();
        }, 0);
      }
    }

    const originalWS = globalThis.WebSocket;
    globalThis.WebSocket = MockWebSocket as unknown as typeof WebSocket;

    let ticketCount = 0;
    const fetchMock = vi.fn((url: string, init?: RequestInit) => {
      if (url === "/api/ws/ticket" && init?.method === "POST") {
        ticketCount += 1;
        return jsonResponse({ ticket: `ticket-${ticketCount}`, expires_in: 60 });
      }
      if (url.startsWith("/api/contests/LIVE-001/participants")) {
        return jsonResponse({ items: [] });
      }
      if (url.startsWith("/api/contests/LIVE-001")) {
        return jsonResponse({
          contest: {
            contest_id: 5,
            contest_code: "LIVE-001",
            contest_name: "Live Arena Contest",
            contest_type: "Div. 2",
            start_time: pastStart,
            end_time: futureEnd,
            duration_minutes: 120,
            is_rated: true,
            scoring_type: "ICPC",
            review_status: "approved",
            status: "active",
            registered: true,
          },
          problems: [
            {
              problem_id: 1,
              problem_code: "P1",
              label: "A",
              title: "Warmup",
              display_order: 1,
              max_score: 500,
              time_limit_ms: 1000,
              memory_limit_mb: 256,
              solved_count: 1,
            },
          ],
          standings: [],
          submissions: [],
        });
      }
      return jsonResponse({ error: { message: "Not found" } }, 404);
    });
    globalThis.fetch = fetchMock as unknown as typeof fetch;

    try {
      const { unmount } = render(
        <AppProvider>
          <MemoryRouter initialEntries={["/contests/LIVE-001"]}>
            <Routes>
              <Route path="/contests/:id" element={<ContestDetailPage />} />
            </Routes>
          </MemoryRouter>
        </AppProvider>,
      );

      expect(await screen.findByText("Live Arena Contest")).toBeInTheDocument();

      await waitFor(() => {
        expect(sockets.length).toBe(1);
      });
      expect(sockets[0].url).toBe("ws://localhost:8080/api/ws/contests/LIVE-001?ticket=ticket-1");

      fireEvent.click(screen.getByRole("button", { name: /Standings/i }));

      sockets[0].onmessage?.({
        data: JSON.stringify({
          type: "standings_snapshot",
          sequence: 1,
          standings: [
            {
              rank: 1,
              user_id: 7,
              username: "live_coder",
              country_code: "EG",
              rating: 1800,
              solved: 1,
              penalty: 10,
              total_score: 500,
              problem_results: {
                A: {
                  attempts: 1,
                  wrong_attempts: 0,
                  score: 500,
                  time: "00:10",
                  penalty: 10,
                  verdict: "AC",
                  solved: true,
                },
              },
            },
          ],
        }),
      });

      expect(await screen.findByText("live_coder")).toBeInTheDocument();
      expect(screen.getByText("00:10")).toBeInTheDocument();

      sockets[0].onmessage?.({
        data: JSON.stringify({
          type: "standings_update",
          sequence: 2,
          standings: [
            {
              rank: 1,
              user_id: 7,
              username: "live_coder",
              country_code: "EG",
              rating: 1800,
              solved: 1,
              penalty: 25,
              total_score: 500,
              problem_results: {
                A: {
                  attempts: 2,
                  wrong_attempts: 1,
                  score: 500,
                  time: "00:25",
                  penalty: 25,
                  verdict: "AC",
                  solved: true,
                },
              },
            },
          ],
        }),
      });

      expect(await screen.findByText("00:25")).toBeInTheDocument();

      unmount();
      expect(sockets[0].close).toHaveBeenCalledTimes(1);
    } finally {
      globalThis.WebSocket = originalWS;
    }
  });
});
