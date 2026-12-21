import { useState, useEffect } from "react";
import { Link } from "@/app/router-compat";
import { Clock, Users, Trophy, Calendar, CheckCircle } from "lucide-react";
import {
  formatDuration,
  formatDate,
  isContestActive,
  isContestUpcoming,
  getRatingColor,
} from "../../utils/helpers";

const TYPE_BADGE = {
  "Div. 1": "bg-[#ffdad6] text-[#93000a] border border-[#e3beba]",
  "Div. 2": "bg-[#d9e7cd] text-[#2f3c29] border border-[#bdcbb2]",
  "Div. 3": "bg-teal-100 text-teal-900 border border-teal-200",
  Educational: "bg-purple-100 text-purple-900 border border-purple-200",
  "ICPC Style": "bg-amber-100 text-amber-900 border border-amber-200",
};

function Countdown({ targetMs }) {
  const [remaining, setRemaining] = useState(Math.max(0, targetMs - Date.now()));
  useEffect(() => {
    const id = setInterval(() => setRemaining(Math.max(0, targetMs - Date.now())), 1000);
    return () => clearInterval(id);
  }, [targetMs]);
  const totalSecs = Math.floor(remaining / 1000);
  const d = Math.floor(totalSecs / 86400);
  const h = Math.floor((totalSecs % 86400) / 3600);
  const m = Math.floor((totalSecs % 3600) / 60);
  const s = totalSecs % 60;
  if (d > 0)
    return (
      <span>
        {d}d {h}h {m}m
      </span>
    );
  return (
    <span>
      {String(h).padStart(2, "0")}:{String(m).padStart(2, "0")}:{String(s).padStart(2, "0")}
    </span>
  );
}

export default function ContestCard({ contest, variant, showRegister = true }) {
  const [registered, setRegistered] = useState(contest?.registered || false);
  if (!contest) return null;

  const badgeClass =
    TYPE_BADGE[contest.type] || "bg-gray-500/20 text-gray-400 border border-gray-500/30";
  const startMs = new Date(contest.startTime).getTime();
  const endMs = startMs + (contest.duration || 0);

  if (variant === "upcoming") {
    return (
      <div className="cp-card p-5">
        <div className="flex items-start justify-between mb-3">
          <div className="flex-1 min-w-0">
            <h3 className="arena-display text-slate-50 font-bold text-lg truncate">
              {contest.name}
            </h3>
            <span
              className={`inline-block mt-1.5 text-[11px] px-2.5 py-0.5 rounded-md font-semibold ${badgeClass}`}
            >
              {contest.type}
            </span>
          </div>
        </div>

        <div className="space-y-2 mb-5">
          <div className="flex items-center gap-2 text-sm text-slate-400">
            <Clock className="w-4 h-4 text-amber-400 shrink-0" />
            <span>Starts in: </span>
            <span className="text-amber-300 font-mono font-semibold arena-tabular">
              <Countdown targetMs={startMs} />
            </span>
          </div>
          <div className="flex items-center gap-2 text-sm text-slate-400">
            <Calendar className="w-4 h-4 shrink-0" />
            <span>{formatDate(contest.startTime)}</span>
            <span className="text-slate-600">·</span>
            <span className="arena-tabular">Duration: {formatDuration(contest.duration)}</span>
          </div>
          <div className="flex items-center gap-2 text-sm text-slate-400">
            <Users className="w-4 h-4 shrink-0" />
            <span className="arena-tabular">
              {contest.participants?.toLocaleString() ?? 0} registered
            </span>
          </div>
        </div>

        <div className="flex flex-wrap gap-2">
          {showRegister && (
            <button
              type="button"
              onClick={() => setRegistered((r) => !r)}
              className={`cursor-pointer flex items-center gap-1.5 px-4 py-2 rounded-lg text-sm font-semibold transition-all ${
                registered
                  ? "bg-emerald-600 text-white"
                  : "bg-emerald-600 hover:bg-emerald-500 text-white"
              }`}
            >
              {registered ? (
                <>
                  <CheckCircle className="w-4 h-4" /> Registered ✓
                </>
              ) : (
                "Register"
              )}
            </button>
          )}
          <Link
            to={`/contests/${contest.id}`}
            className="arena-btn-secondary px-4 py-2 text-sm"
          >
            View Details
          </Link>
        </div>
      </div>
    );
  }

  if (variant === "active") {
    const elapsed = Math.max(0, Date.now() - startMs);
    const totalDur = contest.duration || 1;
    const progress = Math.min(100, (elapsed / totalDur) * 100);
    return (
      <div className="cp-card-elevated border-rose-500/45 p-5 hover:border-rose-400/70">
        <div className="flex flex-wrap items-center gap-3 mb-3">
          <span className="flex items-center gap-1.5 bg-rose-500/20 text-rose-300 border border-rose-500/40 text-[11px] font-mono px-2.5 py-0.5 rounded-md font-bold animate-pulse">
            <span className="w-1.5 h-1.5 rounded-full bg-rose-400" />
            LIVE
          </span>
          <h3 className="arena-display text-slate-50 font-bold text-lg truncate">{contest.name}</h3>
          <span className={`text-[11px] px-2.5 py-0.5 rounded-md font-semibold ${badgeClass}`}>
            {contest.type}
          </span>
        </div>
        <div className="mb-4">
          <div className="flex justify-between text-xs font-mono arena-tabular text-slate-400 mb-1.5">
            <span>Elapsed: {formatDuration(elapsed)}</span>
            <span>Remaining: {formatDuration(Math.max(0, endMs - Date.now()))}</span>
          </div>
          <div className="w-full bg-slate-800/90 rounded-full h-1.5 overflow-hidden">
            <div
              className="bg-gradient-to-r from-rose-500 to-amber-400 h-1.5 rounded-full transition-all"
              style={{ width: `${progress}%` }}
            />
          </div>
        </div>
        <div className="flex items-center gap-2 text-sm text-slate-400 mb-4">
          <Users className="w-4 h-4 shrink-0" />
          <span className="arena-tabular">
            {contest.participants?.toLocaleString() ?? 0} participants
          </span>
        </div>
        <Link to={`/contests/${contest.id}`} className="arena-btn-primary px-5 py-2.5 text-sm">
          Enter Contest →
        </Link>
      </div>
    );
  }

  // past
  return (
    <div className="cp-card p-4">
      <div className="flex items-center justify-between gap-3">
        <div>
          <Link
            to={`/contests/${contest.id}`}
            className="text-blue-400 hover:text-blue-300 font-semibold transition-colors"
          >
            {contest.name}
          </Link>
          <div className="flex items-center gap-2 mt-1.5">
            <span className={`text-[11px] px-2 py-0.5 rounded-md font-semibold ${badgeClass}`}>
              {contest.type}
            </span>
            <span className="text-xs text-slate-400 arena-tabular">
              {formatDate(contest.startTime)}
            </span>
          </div>
        </div>
        <div className="text-right">
          {contest.isRated === false ? (
            <span className="text-[11px] font-mono text-slate-400">Unrated</span>
          ) : (
            contest.ratingChange != null && (
              <span
                className={`font-mono arena-tabular font-bold text-sm ${contest.ratingChange >= 0 ? "text-emerald-400" : "text-rose-400"}`}
              >
                {contest.ratingChange >= 0 ? "+" : ""}
                {contest.ratingChange}
              </span>
            )
          )}
        </div>
      </div>
    </div>
  );
}
