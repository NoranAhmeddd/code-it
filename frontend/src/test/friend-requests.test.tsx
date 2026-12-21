import React from "react";
import { describe, it, expect, vi, beforeEach, afterEach } from "vitest";
import { render, screen, fireEvent, waitFor } from "@testing-library/react";
import { MemoryRouter, Route, Routes } from "react-router-dom";
import { AppProvider } from "../app/context/AppContext";
import UserProfilePage from "../app/pages/UserProfilePage";
import { AUTH_TOKEN_KEY } from "../app/services/api";

function jsonResponse(data: unknown, status = 200) {
  return Promise.resolve(
    new Response(JSON.stringify(data), {
      status,
      headers: { "Content-Type": "application/json" },
    }),
  );
}

function makeProfile(username: string, role = "User") {
  return {
    user: {
      user_id: username === "admin_demo" ? 1 : 2,
      username,
      display_name: username === "admin_demo" ? "Admin Demo" : "Ahmed CP",
      email: `${username}@example.com`,
      role,
      rating: 1500,
      max_rating: 1550,
      global_rank: 1,
      problems_solved: 10,
      contests_participated: 2,
      friends: [],
      followers: [],
    },
    rating_history: [],
    daily_activity: [],
    solved_rating_distribution: [],
    past_contests: [],
    favorites: [],
    submissions: [],
  };
}

describe("UserProfilePage friend request flow", () => {
  const originalFetch = globalThis.fetch;

  beforeEach(() => {
    vi.restoreAllMocks();
    localStorage.clear();
  });

  afterEach(() => {
    globalThis.fetch = originalFetch;
    localStorage.clear();
  });

  it("shows an error instead of success when sending a request to a missing user", async () => {
    localStorage.setItem(AUTH_TOKEN_KEY, "user-token");

    const fetchMock = vi.fn((url: string, init?: RequestInit) => {
      if (url === "/api/auth/me") {
        return jsonResponse({ user: makeProfile("ahmed_cp").user });
      }
      if (url === "/api/users/ahmed_cp") {
        return jsonResponse(makeProfile("ahmed_cp"));
      }
      if (url === "/api/friends") {
        return jsonResponse({ username: "ahmed_cp", friends: [] });
      }
      if (url === "/api/friends/requests" && (!init?.method || init.method === "GET")) {
        return jsonResponse({ incoming: [], outgoing: [] });
      }
      if (url === "/api/friends/requests" && init?.method === "POST") {
        return jsonResponse({ error: { code: "not_found", message: "User not found" } }, 404);
      }
      return jsonResponse({});
    });
    globalThis.fetch = fetchMock as unknown as typeof fetch;

    render(
      <AppProvider>
        <MemoryRouter initialEntries={["/profile/ahmed_cp"]}>
          <Routes>
            <Route path="/profile/:username" element={<UserProfilePage />} />
          </Routes>
        </MemoryRouter>
      </AppProvider>,
    );

    const friendsTab = await screen.findByRole("button", { name: /Friends with Me/i });
    fireEvent.click(friendsTab);

    const input = await screen.findByPlaceholderText(/existing username/i);
    fireEvent.change(input, { target: { value: "does_not_exist" } });
    fireEvent.click(screen.getByRole("button", { name: /Add Friend/i }));

    const alert = await screen.findByRole("alert");
    expect(alert).toHaveTextContent("User not found");
    expect(screen.queryByText(/Friend request sent/i)).not.toBeInTheDocument();
  });

  it("shows incoming requests to admin and accepts them into the friends list", async () => {
    localStorage.setItem(AUTH_TOKEN_KEY, "admin-token");
    let accepted = false;

    const fetchMock = vi.fn((url: string, init?: RequestInit) => {
      if (url === "/api/auth/me") {
        return jsonResponse({ user: makeProfile("admin_demo", "Admin").user });
      }
      if (url === "/api/users/admin_demo") {
        return jsonResponse(makeProfile("admin_demo", "Admin"));
      }
      if (url === "/api/friends") {
        return jsonResponse({
          username: "admin_demo",
          friends: accepted
            ? [
                {
                  user_id: 2,
                  username: "ahmed_cp",
                  display_name: "Ahmed CP",
                  avatar_url: null,
                  rating: 1500,
                  rank_title: "Specialist",
                  since: "2026-12-21T00:00:00Z",
                },
              ]
            : [],
        });
      }
      if (url === "/api/friends/requests" && (!init?.method || init.method === "GET")) {
        return jsonResponse({
          incoming: accepted
            ? []
            : [
                {
                  friendship_id: 99,
                  requester_username: "ahmed_cp",
                  receiver_username: "admin_demo",
                  status: "pending",
                  direction: "incoming",
                  created_at: "2026-12-21T00:00:00Z",
                },
              ],
          outgoing: [],
        });
      }
      if (url === "/api/friends/requests/ahmed_cp/accept" && init?.method === "POST") {
        accepted = true;
        return jsonResponse({
          friendship_id: 99,
          requester_username: "ahmed_cp",
          receiver_username: "admin_demo",
          status: "accepted",
          direction: "incoming",
          created_at: "2026-12-21T00:00:00Z",
          accepted_at: "2026-12-21T00:01:00Z",
        });
      }
      return jsonResponse({});
    });
    globalThis.fetch = fetchMock as unknown as typeof fetch;

    render(
      <AppProvider>
        <MemoryRouter initialEntries={["/profile/admin_demo"]}>
          <Routes>
            <Route path="/profile/:username" element={<UserProfilePage />} />
          </Routes>
        </MemoryRouter>
      </AppProvider>,
    );

    const friendsTab = await screen.findByRole("button", { name: /Friends \(0\) • 1 req/i });
    fireEvent.click(friendsTab);

    expect(await screen.findByText(/Incoming Friend Requests \(1\)/i)).toBeInTheDocument();
    expect(screen.getByText("@ahmed_cp")).toBeInTheDocument();

    fireEvent.click(screen.getByRole("button", { name: /^Accept$/i }));

    await waitFor(() => {
      expect(screen.getByText(/You are now friends with @ahmed_cp/i)).toBeInTheDocument();
      expect(screen.queryByText(/Incoming Friend Requests/i)).not.toBeInTheDocument();
      expect(screen.getByText("ahmed_cp")).toBeInTheDocument();
    });
  });

  it("lists sent outgoing request and allows cancelling it", async () => {
    localStorage.setItem(AUTH_TOKEN_KEY, "user-token");
    let sent = false;

    const fetchMock = vi.fn((url: string, init?: RequestInit) => {
      if (url === "/api/auth/me") {
        return jsonResponse({ user: makeProfile("ahmed_cp").user });
      }
      if (url === "/api/users/ahmed_cp") {
        return jsonResponse(makeProfile("ahmed_cp"));
      }
      if (url === "/api/friends") {
        return jsonResponse({ username: "ahmed_cp", friends: [] });
      }
      if (url === "/api/friends/requests" && (!init?.method || init.method === "GET")) {
        return jsonResponse({
          incoming: [],
          outgoing: sent
            ? [
                {
                  friendship_id: 101,
                  requester_username: "ahmed_cp",
                  receiver_username: "admin_demo",
                  status: "pending",
                  direction: "outgoing",
                  created_at: "2026-12-21T00:00:00Z",
                },
              ]
            : [],
        });
      }
      if (url === "/api/friends/requests" && init?.method === "POST") {
        sent = true;
        return jsonResponse(
          {
            friendship_id: 101,
            requester_username: "ahmed_cp",
            receiver_username: "admin_demo",
            status: "pending",
            direction: "outgoing",
            created_at: "2026-12-21T00:00:00Z",
          },
          201,
        );
      }
      if (url === "/api/friends/requests/admin_demo" && init?.method === "DELETE") {
        sent = false;
        return jsonResponse({ success: true, status: "cancelled", target: "admin_demo" });
      }
      return jsonResponse({});
    });
    globalThis.fetch = fetchMock as unknown as typeof fetch;

    render(
      <AppProvider>
        <MemoryRouter initialEntries={["/profile/ahmed_cp"]}>
          <Routes>
            <Route path="/profile/:username" element={<UserProfilePage />} />
          </Routes>
        </MemoryRouter>
      </AppProvider>,
    );

    const friendsTab = await screen.findByRole("button", { name: /Friends with Me/i });
    fireEvent.click(friendsTab);

    const input = await screen.findByPlaceholderText(/existing username/i);
    fireEvent.change(input, { target: { value: "admin_demo" } });
    fireEvent.click(screen.getByRole("button", { name: /Add Friend/i }));

    expect(await screen.findByText(/Friend request sent to @admin_demo/i)).toBeInTheDocument();
    expect(await screen.findByText(/Sent Pending Requests \(1\)/i)).toBeInTheDocument();

    fireEvent.click(screen.getByRole("button", { name: /Cancel/i }));
    await waitFor(() => {
      expect(screen.queryByText(/Sent Pending Requests/i)).not.toBeInTheDocument();
      expect(screen.getByText(/Cancelled friend request to @admin_demo/i)).toBeInTheDocument();
    });
  });
});
