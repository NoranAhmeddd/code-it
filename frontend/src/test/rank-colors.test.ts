import { describe, expect, it } from "vitest";
import { getCodeforcesRankColor, getRankTitle } from "../app/utils/helpers";

describe("Codeforces rank colors", () => {
  it.each([
    [0, "text-gray-400"],
    [1200, "text-green-500"],
    [1400, "text-teal-400"],
    [1600, "text-blue-400"],
    [1900, "text-purple-400"],
    [2100, "text-orange-400"],
    [2400, "text-red-500"],
    [3000, "text-red-500 font-bold"],
  ])("maps rating %i to %s", (rating, expectedClass) => {
    expect(getCodeforcesRankColor(rating)).toBe(expectedClass);
  });

  it("uses max rating to determine the maximum rank", () => {
    expect(getRankTitle(1500)).toBe("Specialist");
    expect(getRankTitle(1700)).toBe("Expert");
  });
});
