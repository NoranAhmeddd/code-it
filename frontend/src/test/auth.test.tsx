import React from "react";
import { describe, it, expect, vi, beforeEach, afterEach } from "vitest";
import { render, screen, waitFor, fireEvent } from "@testing-library/react";
import { MemoryRouter, Route, Routes } from "react-router-dom";
import App, { RequireAuth } from "../App";
import { AppProvider } from "../app/context/AppContext";
import AuthPage from "../app/pages/AuthPage";
import ContestsPage from "../app/pages/ContestsPage";
import { AUTH_TOKEN_KEY } from "../app/services/api";

function jsonResponse(data: unknown, status = 200) {
  return Promise.resolve(
    new Response(JSON.stringify(data), {
      status,
      headers: { "Content-Type": "application/json" },
    }),
  );
}

describe("Frontend authentication pages and route protection", () => {
  const originalFetch = globalThis.fetch;

  beforeEach(() => {
    vi.restoreAllMocks();
    localStorage.clear();
    window.history.pushState({}, "", "/");
  });

  afterEach(() => {
    globalThis.fetch = originalFetch;
    localStorage.clear();
  });

  it("redirects unauthenticated users opening / or /dashboard to /login", async () => {
    window.history.pushState({}, "", "/dashboard");
    render(<App />);

    expect(await screen.findByText("Welcome back")).toBeInTheDocument();
    expect(window.location.pathname).toBe("/login");
  });

  it("persists authentication across page refresh when stored token is valid", async () => {
    localStorage.setItem(AUTH_TOKEN_KEY, "valid-jwt-token");

    const fetchMock = vi.fn((url: string, init?: RequestInit) => {
      if (url === "/api/auth/me") {
        expect((init?.headers as Record<string, string>).Authorization).toBe(
          "Bearer valid-jwt-token",
        );
        return jsonResponse({
          user: {
            user_id: 7,
            username: "ahmed_cp",
            email: "ahmed@example.com",
            display_name: "Ahmed CP",
            role: "User",
            is_active: true,
            is_email_verified: true,
            rating: 1750,
            max_rating: 1800,
          },
        });
      }
      return jsonResponse({ items: [] });
    });
    globalThis.fetch = fetchMock as unknown as typeof fetch;

    render(
      <AppProvider>
        <MemoryRouter initialEntries={["/contests"]}>
          <Routes>
            <Route path="/login" element={<AuthPage initialMode="login" />} />
            <Route
              path="/contests"
              element={
                <RequireAuth>
                  <ContestsPage />
                </RequireAuth>
              }
            />
          </Routes>
        </MemoryRouter>
      </AppProvider>,
    );

    expect(await screen.findByText("Rated Contests Arena")).toBeInTheDocument();
  });

  it("clears invalid stored token and redirects to /login on 401 from /api/auth/me", async () => {
    localStorage.setItem(AUTH_TOKEN_KEY, "expired-jwt-token");

    const fetchMock = vi.fn((url: string) => {
      if (url === "/api/auth/me") {
        return jsonResponse({ error: { code: "unauthorized", message: "Invalid token" } }, 401);
      }
      return jsonResponse({});
    });
    globalThis.fetch = fetchMock as unknown as typeof fetch;

    render(
      <AppProvider>
        <MemoryRouter initialEntries={["/dashboard"]}>
          <Routes>
            <Route path="/login" element={<AuthPage initialMode="login" />} />
            <Route
              path="/dashboard"
              element={
                <RequireAuth>
                  <div>Protected Dashboard</div>
                </RequireAuth>
              }
            />
          </Routes>
        </MemoryRouter>
      </AppProvider>,
    );

    expect(await screen.findByText("Welcome back")).toBeInTheDocument();
    expect(screen.queryByText("Protected Dashboard")).not.toBeInTheDocument();
    expect(localStorage.getItem(AUTH_TOKEN_KEY)).toBeNull();
  });

  it("supports Sign Up validation, registration API, and email verification prompt", async () => {
    const fetchMock = vi.fn((url: string, init?: RequestInit) => {
      if (url === "/api/auth/register" && init?.method === "POST") {
        const body = JSON.parse(String(init.body));
        expect(body.role).toBeUndefined();
        expect(body.role_id).toBeUndefined();
        return jsonResponse(
          {
            user: {
              user_id: 12,
              username: body.username,
              email: body.email,
              display_name: body.display_name,
              role: "User",
              is_active: true,
              is_email_verified: false,
              rating: 1500,
              max_rating: 1500,
            },
          },
          201,
        );
      }
      return jsonResponse({});
    });
    globalThis.fetch = fetchMock as unknown as typeof fetch;

    render(
      <AppProvider>
        <MemoryRouter initialEntries={["/login"]}>
          <Routes>
            <Route path="/login" element={<AuthPage initialMode="login" />} />
            <Route path="/register" element={<AuthPage initialMode="register" />} />
          </Routes>
        </MemoryRouter>
      </AppProvider>,
    );

    fireEvent.click(screen.getByRole("tab", { name: "Sign Up" }));

    fireEvent.change(screen.getByLabelText("Username"), { target: { value: "new_coder" } });
    fireEvent.change(screen.getByLabelText(/Display Name/i), { target: { value: "New Coder" } });
    fireEvent.change(screen.getByLabelText("Email address"), {
      target: { value: "new@example.com" },
    });
    fireEvent.change(screen.getByLabelText("Password"), { target: { value: "password123" } });
    fireEvent.change(screen.getByLabelText("Confirm Password"), {
      target: { value: "password123" },
    });

    fireEvent.click(screen.getByRole("button", { name: /Sign Up$/i }));

    expect(await screen.findByText("Verify your email")).toBeInTheDocument();
    expect(screen.getByText("new@example.com")).toBeInTheDocument();
  });

  it("handles unverified email on login with resend option and logs in verified user", async () => {
    let verified = false;
    const fetchMock = vi.fn((url: string, init?: RequestInit) => {
      if (url === "/api/auth/login" && init?.method === "POST") {
        if (!verified) {
          return jsonResponse(
            {
              error: {
                code: "email_not_verified",
                message: "Please verify your email address before logging in",
              },
            },
            403,
          );
        }
        return jsonResponse({
          token: "fresh-jwt-token",
          user: {
            user_id: 12,
            username: "new_coder",
            email: "new@example.com",
            role: "User",
            is_active: true,
            is_email_verified: true,
            rating: 1500,
            max_rating: 1500,
          },
        });
      }
      if (url === "/api/auth/resend-verification" && init?.method === "POST") {
        return jsonResponse({
          message: "If an unverified account exists for that email, a verification link has been sent.",
        });
      }
      return jsonResponse({});
    });
    globalThis.fetch = fetchMock as unknown as typeof fetch;

    render(
      <AppProvider>
        <MemoryRouter initialEntries={["/login"]}>
          <Routes>
            <Route path="/login" element={<AuthPage initialMode="login" />} />
            <Route path="/dashboard" element={<div>Main Dashboard Loaded</div>} />
          </Routes>
        </MemoryRouter>
      </AppProvider>,
    );

    fireEvent.change(screen.getByLabelText("Email address"), {
      target: { value: "new@example.com" },
    });
    fireEvent.change(screen.getByLabelText("Password"), { target: { value: "password123" } });
    fireEvent.click(screen.getByRole("button", { name: /^Log In$/i }));

    expect(
      await screen.findByText("Please verify your email address before logging in"),
    ).toBeInTheDocument();

    fireEvent.click(screen.getByRole("button", { name: /Resend verification email/i }));
    expect(
      await screen.findByText(/a verification link has been sent/i),
    ).toBeInTheDocument();

    verified = true;
    fireEvent.click(screen.getByRole("button", { name: /^Log In$/i }));

    expect(await screen.findByText("Main Dashboard Loaded")).toBeInTheDocument();
    await waitFor(() => {
      expect(localStorage.getItem(AUTH_TOKEN_KEY)).toBe("fresh-jwt-token");
    });
  });
});
