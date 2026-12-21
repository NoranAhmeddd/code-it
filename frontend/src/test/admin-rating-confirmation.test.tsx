import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { beforeEach, describe, expect, it, vi } from "vitest";
import api from "../app/services/api";
import AdminDashboard from "../app/pages/AdminDashboard";
import { AppProvider } from "../app/context/AppContext";
import { MemoryRouter } from "react-router-dom";

class ResizeObserverStub {
  constructor(_callback: ResizeObserverCallback) {}

  observe() {}

  unobserve() {}

  disconnect() {}
}

describe("Admin contest rating confirmation", () => {
  beforeEach(() => {
    localStorage.clear();
    vi.restoreAllMocks();
    vi.stubGlobal("ResizeObserver", ResizeObserverStub);
  });

  it("confirms rating changes for ended rated contests", async () => {
    const contest = {
      id: "ENDED-ROUND",
      contestCode: "ENDED-ROUND",
      name: "Ended Round",
      endTime: "2026-01-01T12:00:00Z",
      isRated: true,
      reviewStatus: "approved",
      status: "past",
      ratingsFinalized: false,
      participantCount: 3,
    };
    vi.spyOn(api, "getBlogs").mockResolvedValue({ items: [], pagination: {} });
    vi.spyOn(api, "getContests").mockResolvedValue([contest]);
    const confirmRatings = vi.spyOn(api, "finalizeContestRatings").mockResolvedValue({
      contestId: 1,
      contestCode: contest.contestCode,
      contestName: contest.name,
      isRated: true,
      ratingsFinalized: true,
      status: "past",
      updates: [{}, {}, {}],
    });

    render(
      <AppProvider>
        <MemoryRouter>
          <AdminDashboard />
        </MemoryRouter>
      </AppProvider>,
    );

    fireEvent.click(await screen.findByRole("button", { name: /Ratings \(1 Pending\)/i }));
    fireEvent.click(await screen.findByRole("button", { name: "Confirm ratings" }));

    await waitFor(() => {
      expect(confirmRatings).toHaveBeenCalledWith(contest.id);
    });
    expect(
      await screen.findByText("No ended rated contests are awaiting confirmation."),
    ).toBeInTheDocument();
  });
});
