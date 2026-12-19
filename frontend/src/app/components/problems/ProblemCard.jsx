import React from "react";
import { Link } from "@/app/router-compat";
import { CheckCircle } from "lucide-react";

function getDifficultyConfig(rating) {
  if (!rating) return { label: "?", color: "text-[#656960]", bg: "bg-[#e7e9e2]" };
  if (rating < 1200) return { label: "Newbie", color: "text-[#656960]", bg: "bg-[#e7e9e2]" };
  if (rating < 1400) return { label: "Pupil", color: "text-[#2f3c29]", bg: "bg-[#d9e7cd]" };
  if (rating < 1600) return { label: "Spec.", color: "text-teal-800", bg: "bg-teal-100" };
  if (rating < 1900) return { label: "Expert", color: "text-blue-800", bg: "bg-blue-100" };
  if (rating < 2100) return { label: "CandMas", color: "text-purple-800", bg: "bg-purple-100" };
  if (rating < 2300) return { label: "Master", color: "text-amber-900", bg: "bg-amber-100" };
  if (rating < 2600) return { label: "IGM", color: "text-orange-900", bg: "bg-orange-100" };
  return { label: "LGM", color: "text-[#93000a]", bg: "bg-[#ffdad6]" };
}

function formatAcceptRate(rate) {
  if (rate === null || rate === undefined) return "—";
  return `${Number(rate).toFixed(1)}%`;
}

export default function ProblemCard({ problem, showStatus = false, compact = false }) {
  if (!problem) return null;

  const diff = getDifficultyConfig(problem.rating || problem.difficulty);
  const tags = (problem.tags || []).slice(0, 2);
  const hasMoreTags = (problem.tags || []).length > 2;

  const acceptRate = problem.acceptRate ?? problem.accept_rate ?? null;
  const rateNum = acceptRate !== null ? parseFloat(acceptRate) : null;
  const rateColor =
    rateNum === null
      ? "text-[#656960]"
      : rateNum >= 50
        ? "text-[#2e6b3e]"
        : rateNum >= 30
          ? "text-[#9a5b13]"
          : "text-[#ba1a1a]";

  return (
    <Link
      to={`/problems/${problem.id}`}
      className={`cp-card block cursor-pointer focus-visible:outline-2 focus-visible:outline-[#55624d] focus-visible:outline-offset-2 ${compact ? "p-3.5" : "p-4"}`}
    >
      <div className="flex items-start justify-between gap-3">
        {/* Left: title + tags */}
        <div className="min-w-0 flex-1">
          <div className="flex items-center gap-2 flex-wrap">
            {problem.problemId && (
              <span className="text-xs text-[#656960] font-mono arena-tabular">
                {problem.problemId}
              </span>
            )}
            <span
              className={`font-semibold text-[#191c18] truncate ${compact ? "text-sm" : "text-base"}`}
            >
              {problem.title}
            </span>
            {showStatus && problem.status === "solved" && (
              <CheckCircle size={14} className="text-[#2e6b3e] flex-shrink-0" />
            )}
          </div>

          {!compact && (
            <div className="flex flex-wrap gap-1.5 mt-2.5">
              {tags.map((tag) => (
                <span
                  key={tag}
                  className="px-2.5 py-0.5 rounded-full text-[11px] bg-white border border-[#c5c8be]/70 text-[#444841]"
                >
                  {tag}
                </span>
              ))}
              {hasMoreTags && (
                <span className="px-2.5 py-0.5 rounded-full text-[11px] bg-[#e7e9e2] text-[#656960] font-mono">
                  +{(problem.tags || []).length - 2}
                </span>
              )}
            </div>
          )}
        </div>

        {/* Right: difficulty + rate */}
        <div className="flex flex-col items-end gap-1.5 flex-shrink-0">
          <span
            className={`px-2.5 py-0.5 rounded-full text-xs font-mono font-semibold arena-tabular ${diff.bg} ${diff.color}`}
          >
            {problem.rating || diff.label}
          </span>
          {rateNum !== null && (
            <span className={`text-xs font-mono arena-tabular ${rateColor}`}>
              {formatAcceptRate(rateNum)}
            </span>
          )}
        </div>
      </div>
    </Link>
  );
}
