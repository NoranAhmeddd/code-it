import { Link } from "@/app/router-compat";
import { TrendingUp, TrendingDown, Minus } from "lucide-react";
import { getRatingColor, getRankTitle } from "../../utils/helpers";

export default function UserRankRow({ user, rank, currentUser, showChange = true }) {
  if (!user) return null;
  const isCurrentUser = currentUser && currentUser.username === user.username;
  const ratingClass = getRatingColor(user.rating);

  let changeEl = null;
  if (showChange && user.rankChange !== undefined) {
    if (user.rankChange > 0) {
      changeEl = (
        <span className="flex items-center gap-0.5 text-green-400 text-xs font-semibold">
          <TrendingUp className="w-3 h-3" />▲{user.rankChange}
        </span>
      );
    } else if (user.rankChange < 0) {
      changeEl = (
        <span className="flex items-center gap-0.5 text-red-400 text-xs font-semibold">
          <TrendingDown className="w-3 h-3" />▼{Math.abs(user.rankChange)}
        </span>
      );
    } else {
      changeEl = (
        <span className="flex items-center gap-0.5 text-gray-500 text-xs">
          <Minus className="w-3 h-3" />—
        </span>
      );
    }
  }

  return (
    <tr
      className={`border-b border-[#c5c8be]/40 hover:bg-[#e7e9e2] transition-colors ${isCurrentUser ? "bg-[#d9e7cd]/45" : ""}`}
    >
      <td className="px-3 py-3 text-center font-mono arena-tabular">
        {rank === 1 && <span className="text-amber-800 font-bold">#1</span>}
        {rank === 2 && <span className="text-[#444841] font-bold">#2</span>}
        {rank === 3 && <span className="text-[#755754] font-bold">#3</span>}
        {rank > 3 && <span className="text-[#656960] text-sm">{rank}</span>}
      </td>
      <td className="px-3 py-3">
        <div className="flex items-center gap-2.5">
          <div className="w-8 h-8 rounded-full bg-white border border-[#c5c8be]/70 flex items-center justify-center text-xs font-semibold text-[#55624d] shrink-0">
            {(user.username || "?")[0].toUpperCase()}
          </div>
          <div>
            <Link
              to={`/profile/${user.username}`}
              className={`font-semibold hover:underline ${ratingClass}`}
            >
              {user.username}
            </Link>
            {isCurrentUser && (
              <span className="ml-1.5 text-[10px] font-mono bg-[#d9e7cd] text-[#2f3c29] border border-[#bdcbb2] px-2 py-0.5 rounded-full">
                You
              </span>
            )}
            <div className="text-[11px] text-[#656960]">{getRankTitle(user.rating)}</div>
          </div>
        </div>
      </td>
      <td className="px-3 py-3 text-sm text-[#444841]">{user.country || "—"}</td>
      <td className={`px-3 py-3 font-mono arena-tabular font-bold text-sm ${ratingClass}`}>
        {user.rating ?? "—"}
      </td>
      <td className="px-3 py-3 font-mono arena-tabular text-sm text-[#656960]">
        {user.maxRating ?? "—"}
      </td>
      <td className="px-3 py-3 font-mono arena-tabular text-sm text-[#191c18]">
        {user.problemsSolved?.toLocaleString() ?? "—"}
      </td>
      <td className="px-3 py-3 font-mono arena-tabular text-sm text-[#656960]">
        {user.contestsParticipated ?? "—"}
      </td>
      {showChange && <td className="px-3 py-3">{changeEl}</td>}
    </tr>
  );
}
