import { afterEach, describe, expect, it, vi } from "vitest";
import api from "../app/services/api";

describe("profile API mapping", () => {
  afterEach(() => {
    vi.unstubAllGlobals();
  });

  it("maps profile, activity, rating, distribution, and contest data from the backend", async () => {
    const fetchMock = vi.fn().mockResolvedValue(
      new Response(
        JSON.stringify({
          user: {
            user_id: 7,
            username: "alice",
            display_name: "Alice",
            rating: 1516,
            max_rating: 1600,
            global_rank: 3,
            problems_solved: 2,
            contests_participated: 1,
            friends: ["bob"],
            followers: [],
          },
          rating_history: [
            {
              contest_id: 4,
              contest_code: "ROUND-4",
              contest_name: "Round 4",
              date: "2026-01-02",
              old_rating: 1500,
              new_rating: 1516,
              rank: 1,
              change: 16,
            },
          ],
          daily_activity: [{ date: "2026-01-02", count: 3, accepted_count: 1, problems_solved: 1 }],
          solved_rating_distribution: [{ rating: 1200, count: 2 }],
          past_contests: [
            {
              contest_id: 4,
              contest_code: "ROUND-4",
              contest_name: "Round 4",
              contest_type: "Rated",
              start_time: "2026-01-02T00:00:00Z",
              rank: 1,
              solved_count: 2,
              total_problems: 3,
              old_rating: 1500,
              new_rating: 1516,
              rating_change: 16,
            },
          ],
          favorites: ["PROB01"],
          submissions: [],
        }),
        { status: 200, headers: { "Content-Type": "application/json" } },
      ),
    );
    vi.stubGlobal("fetch", fetchMock);

    const profile = await api.getProfile("alice");

    expect(fetchMock).toHaveBeenCalledWith(
      "/api/users/alice",
      expect.objectContaining({ headers: { Accept: "application/json" } }),
    );
    expect(profile.user).toMatchObject({
      id: "7",
      username: "alice",
      displayName: "Alice",
      rank: "Specialist",
      globalRank: 3,
      problemsSolved: 2,
    });
    expect(profile.ratingHistory[0]).toMatchObject({ newRating: 1516, change: 16 });
    expect(profile.dailyActivity[0]).toMatchObject({
      date: "2026-01-02",
      count: 3,
      acceptedCount: 1,
    });
    expect(profile.solvedRatingDistribution).toEqual([{ rating: 1200, count: 2 }]);
    expect(profile.pastContests[0]).toMatchObject({
      id: 4,
      code: "ROUND-4",
      rank: 1,
      solvedCount: 2,
      ratingChange: 16,
    });
    expect(profile.favorites).toEqual(["PROB01"]);
  });
});
