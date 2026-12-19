import React, { useCallback, useEffect, useMemo, useState } from "react";
import { Link, useNavigate } from "@/app/router-compat";
import api from "../services/api";
import {
  getRatingColor,
  getRankTitle,
  formatDate,
  formatDuration,
} from "../utils/helpers";
import { useApp } from "../context/AppContext";
import LuminousRing from "../components/LuminousRing";
import {
  Search,
  MessageSquare,
  Trophy,
  Flame,
  ArrowRight,
  TrendingUp,
  Radio,
  AlertCircle,
  Loader2,
  RefreshCw,
} from "lucide-react";

function formatRemaining(targetIso) {
  if (!targetIso) return "00:00:00";
  const diffMs = Math.max(0, new Date(targetIso).getTime() - Date.now());
  const totalSecs = Math.floor(diffMs / 1000);
  const h = Math.floor(totalSecs / 3600);
  const m = Math.floor((totalSecs % 3600) / 60);
  const s = totalSecs % 60;
  return `${String(h).padStart(2, "0")}:${String(m).padStart(2, "0")}:${String(s).padStart(2, "0")}`;
}

export default function StudentDashboard() {
  const { currentUser } = useApp();
  const navigate = useNavigate();

  const [contests, setContests] = useState([]);
  const [blogs, setBlogs] = useState([]);
  const [topCoders, setTopCoders] = useState([]);
  const [dashboardStats, setDashboardStats] = useState(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");
  const [reloadTick, setReloadTick] = useState(0);
  const [, setTick] = useState(0);

  const [userQuery, setUserQuery] = useState("");
  const [searchError, setSearchError] = useState("");
  const [searchingUser, setSearchingUser] = useState(false);
  const [dockTab, setDockTab] = useState("rankings");

  const loadDashboard = useCallback(
    async (signal) => {
      setLoading(true);
      setError("");
      try {
        const [contestsRes, blogsRes, rankingsRes, statsRes] = await Promise.allSettled([
          api.getContests({ user: currentUser?.username }, { signal }),
          api.getBlogs({ limit: 5, status: "approved" }, { signal }),
          api.getRankings({ page: 1, limit: 7 }, { signal }),
          api.getDashboardStats({ signal }),
        ]);

        if (signal?.aborted) return;

        const allRejected =
          contestsRes.status === "rejected" &&
          blogsRes.status === "rejected" &&
          rankingsRes.status === "rejected";

        if (allRejected) {
          const firstErr = contestsRes.reason || blogsRes.reason || rankingsRes.reason;
          if (firstErr?.name === "AbortError") return;
          setError(firstErr?.message || "Failed to load dashboard data.");
          return;
        }

        if (contestsRes.status === "fulfilled") {
          setContests(Array.isArray(contestsRes.value) ? contestsRes.value : []);
        }
        if (blogsRes.status === "fulfilled") {
          setBlogs(Array.isArray(blogsRes.value?.items) ? blogsRes.value.items : []);
        }
        if (rankingsRes.status === "fulfilled") {
          setTopCoders(Array.isArray(rankingsRes.value?.items) ? rankingsRes.value.items : []);
        }
        if (statsRes.status === "fulfilled") {
          setDashboardStats(statsRes.value || null);
        }
      } catch (err) {
        if (err?.name === "AbortError" || signal?.aborted) return;
        setError(err.message || "Failed to load dashboard data.");
      } finally {
        if (!signal?.aborted) {
          setLoading(false);
        }
      }
    },
    [currentUser?.username],
  );

  useEffect(() => {
    const controller = new AbortController();
    loadDashboard(controller.signal);
    return () => controller.abort();
  }, [loadDashboard, reloadTick]);

  const activeContest = useMemo(
    () => contests.find((c) => c.status === "active") || null,
    [contests],
  );
  const upcomingContest = useMemo(
    () => contests.find((c) => c.status === "upcoming") || null,
    [contests],
  );
  const pastContests = useMemo(
    () => contests.filter((c) => c.status === "past").slice(0, 5),
    [contests],
  );

  useEffect(() => {
    if (!activeContest) return;
    const timer = setInterval(() => setTick((n) => n + 1), 1000);
    return () => clearInterval(timer);
  }, [activeContest]);

  const handleUserSearch = async (e) => {
    e.preventDefault();
    const q = userQuery.trim();
    if (!q) return;
    setSearchError("");
    setSearchingUser(true);
    try {
      const profile = await api.getProfile(q);
      if (profile?.user?.username) {
        navigate(`/profile/${profile.user.username}`);
      } else {
        setSearchError(`User "${q}" not found.`);
      }
    } catch {
      setSearchError(`User "${q}" not found.`);
    } finally {
      setSearchingUser(false);
    }
  };

  if (loading) {
    return (
      <div className="max-w-7xl mx-auto px-4 py-16 flex flex-col items-center justify-center space-y-4">
        <Loader2 size={28} className="animate-spin text-blue-500" />
        <div className="text-xs font-mono uppercase tracking-widest text-slate-400">
          Loading Arena Dashboard...
        </div>
      </div>
    );
  }

  if (error) {
    return (
      <div className="max-w-3xl mx-auto px-4 py-12">
        <div className="cp-card p-6 border-rose-500/40 bg-rose-950/20 flex flex-wrap items-center justify-between gap-4 text-xs text-rose-200">
          <div className="flex items-center gap-2">
            <AlertCircle size={16} className="text-rose-400 shrink-0" />
            <span>{error}</span>
          </div>
          <button
            type="button"
            onClick={() => setReloadTick((n) => n + 1)}
            className="inline-flex items-center gap-1.5 px-3.5 py-2 bg-rose-600 hover:bg-rose-500 text-white font-semibold rounded-lg transition"
          >
            <RefreshCw size={13} />
            <span>Retry</span>
          </button>
        </div>
      </div>
    );
  }

  const user = currentUser || {};
  const rating = dashboardStats?.rating ?? user.rating ?? 0;
  const globalRank = dashboardStats?.global_rank ?? user.globalRank ?? 0;
  const currentStreak = dashboardStats?.current_streak ?? user.streak ?? 0;
  const problemsSolved = dashboardStats?.problems_solved ?? user.problemsSolved ?? 0;
  const contestsParticipated =
    dashboardStats?.contests_participated ?? user.contestsParticipated ?? 0;
  const rankLabel = user.rank || getRankTitle(rating);

  return (
    <div className="w-full py-2 sm:py-4 space-y-8 lum-stagger">
      {/* ========================================================
          ROW 1: SPLIT COMMAND HERO (7/5 Asymmetric)
          Left: Greeting + Live Contest / Quick Launchpad
          Right: 2x2 Luminous Vitality Ring Cluster
          ======================================================== */}
      <section className="grid grid-cols-1 lg:grid-cols-12 gap-5 items-stretch">
        <div className="lg:col-span-7 lum-card-elevated p-7 sm:p-8 flex flex-col justify-between gap-6">
          <div className="space-y-3">
            <div className="lum-chip lum-chip-energy font-mono text-[10px] uppercase tracking-widest">
              <span
                className="w-1.5 h-1.5 rounded-full lum-live-dot"
                style={{ backgroundColor: "var(--lum-primary-glow)" }}
              />
              <span>Live Telemetry · Arena Command</span>
            </div>
            <h1
              className="lum-display text-3xl sm:text-5xl font-bold leading-[1.05]"
              style={{ color: "var(--lum-ink)" }}
            >
              Welcome back, <span className="lum-gradient-energy">{user.username || "Coder"}</span>
            </h1>
            <p className="text-sm max-w-xl" style={{ color: "var(--lum-ink-muted)" }}>
              Jump straight into the live judge console, inspect upcoming rated rounds, or track
              real-time Elo progression.
            </p>
          </div>

          {activeContest ? (
            <div
              className="rounded-2xl p-5 flex flex-col sm:flex-row sm:items-center justify-between gap-4"
              style={{ backgroundColor: "var(--lum-danger-bg)" }}
            >
              <div className="space-y-1">
                <span
                  className="inline-flex items-center gap-1.5 text-[10px] font-mono font-bold uppercase tracking-widest"
                  style={{ color: "var(--lum-danger)" }}
                >
                  <Radio size={12} className="lum-live-dot" />
                  Live Contest Underway
                </span>
                <div className="lum-display text-lg font-bold" style={{ color: "var(--lum-ink)" }}>
                  {activeContest.name}
                </div>
                <div
                  className="text-[11px] font-mono lum-tabular"
                  style={{ color: "var(--lum-ink-muted)" }}
                >
                  Remaining: {formatRemaining(activeContest.endTime)} ·{" "}
                  {activeContest.participantCount} competing
                </div>
              </div>
              <Link
                to={`/contests/${activeContest.id}`}
                className="cursor-pointer px-5 py-2.5 rounded-lg bg-rose-600 hover:bg-rose-500 text-white font-semibold text-xs transition inline-flex items-center gap-1.5 shrink-0"
              >
                <span>Enter Console</span>
                <ArrowRight size={14} />
              </Link>
            </div>
          ) : (
            <div className="flex flex-wrap items-center gap-3">
              <Link to="/problems" className="lum-btn-energy px-6 py-3 text-xs">
                <span>Solve Problems</span>
                <ArrowRight size={14} />
              </Link>
              <Link to="/contests" className="lum-btn-water px-5 py-3 text-xs">
                <span>Contest Calendar</span>
              </Link>
              <Link to="/rankings" className="lum-btn-secondary px-5 py-3 text-xs">
                <span>Global Standings</span>
              </Link>
            </div>
          )}
        </div>

        {/* Right 2x2 Vitality Ring Cluster */}
        <div className="lg:col-span-5 grid grid-cols-2 gap-4">
          <div className="lum-card p-4 sm:p-5 flex flex-col items-center justify-center text-center gap-2">
            <LuminousRing
              value={Math.min(rating, 3000)}
              max={3000}
              size={76}
              stroke={7}
              flow="energy"
            >
              <span className={`lum-display lum-tabular font-bold text-sm ${getRatingColor(rating)}`}>
                {rating}
              </span>
            </LuminousRing>
            <div>
              <div
                className="text-[10px] font-mono uppercase tracking-widest"
                style={{ color: "var(--lum-ink-muted)" }}
              >
                Rating
              </div>
              <div className="text-xs font-semibold truncate" style={{ color: "var(--lum-ink)" }}>
                {rankLabel}
              </div>
            </div>
          </div>

          <div className="lum-card p-4 sm:p-5 flex flex-col items-center justify-center text-center gap-2">
            <LuminousRing
              value={globalRank > 0 ? Math.max(15, 100 - Math.min(85, globalRank)) : 0}
              max={100}
              size={76}
              stroke={7}
              flow="water"
            >
              <span
                className="lum-display lum-tabular font-bold text-sm"
                style={{ color: "var(--lum-secondary)" }}
              >
                {globalRank > 0 ? `#${globalRank}` : "—"}
              </span>
            </LuminousRing>
            <div>
              <div
                className="text-[10px] font-mono uppercase tracking-widest"
                style={{ color: "var(--lum-ink-muted)" }}
              >
                Global Rank
              </div>
              <div className="text-xs font-semibold" style={{ color: "var(--lum-ink)" }}>
                {globalRank > 0 ? "Ranked" : "Unranked"}
              </div>
            </div>
          </div>

          <div className="lum-card p-4 sm:p-5 flex flex-col items-center justify-center text-center gap-2">
            <LuminousRing
              value={Math.min(currentStreak, 30)}
              max={30}
              size={76}
              stroke={7}
              flow="warning"
            >
              <Flame size={20} style={{ color: "var(--lum-warning)" }} />
            </LuminousRing>
            <div>
              <div
                className="text-[10px] font-mono uppercase tracking-widest"
                style={{ color: "var(--lum-ink-muted)" }}
              >
                Streak
              </div>
              <div className="text-xs font-semibold lum-tabular" style={{ color: "var(--lum-ink)" }}>
                {currentStreak} Days
              </div>
            </div>
          </div>

          <div className="lum-card p-4 sm:p-5 flex flex-col items-center justify-center text-center gap-2">
            <LuminousRing
              value={Math.min(problemsSolved, 500)}
              max={500}
              size={76}
              stroke={7}
              flow="energy"
            >
              <span
                className="lum-display lum-tabular font-bold text-sm"
                style={{ color: "var(--lum-primary)" }}
              >
                {problemsSolved}
              </span>
            </LuminousRing>
            <div>
              <div
                className="text-[10px] font-mono uppercase tracking-widest"
                style={{ color: "var(--lum-ink-muted)" }}
              >
                Solved
              </div>
              <div className="text-xs font-semibold lum-tabular" style={{ color: "var(--lum-ink)" }}>
                {contestsParticipated} rounds
              </div>
            </div>
          </div>
        </div>
      </section>

      {/* ========================================================
          ROW 2: HORIZONTAL 3-COLUMN EDITORIAL DECK
          ======================================================== */}
      <section className="space-y-4">
        <div className="flex items-center justify-between">
          <h2
            className="lum-display text-sm font-bold uppercase tracking-widest"
            style={{ color: "var(--lum-ink-muted)" }}
          >
            Official Announcements &amp; Editorials
          </h2>
          <Link
            to="/blogs"
            className="text-xs font-semibold hover:underline"
            style={{ color: "var(--lum-primary)" }}
          >
            View All Blogs &rarr;
          </Link>
        </div>

        {blogs.length === 0 ? (
          <div
            className="lum-card p-8 text-xs text-center"
            style={{ color: "var(--lum-ink-muted)" }}
          >
            No published announcements or blogs yet.
          </div>
        ) : (
          <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-5">
            {blogs.slice(0, 3).map((blog) => (
              <div
                key={blog.id}
                className="lum-card p-6 flex flex-col justify-between gap-4 hover:-translate-y-1"
              >
                <div className="space-y-3">
                  <div
                    className="flex items-center justify-between text-xs"
                    style={{ color: "var(--lum-ink-muted)" }}
                  >
                    <span className="lum-chip lum-chip-danger font-mono text-[10px] uppercase">
                      {blog.author}
                    </span>
                    <span className="font-mono text-[11px]">{formatDate(blog.date)}</span>
                  </div>

                  <Link
                    to={`/blogs/${blog.id}`}
                    className="lum-display text-lg font-bold hover:underline block leading-snug"
                    style={{ color: "var(--lum-ink)" }}
                  >
                    {blog.title}
                  </Link>

                  <p
                    className="text-xs leading-relaxed line-clamp-3"
                    style={{ color: "var(--lum-ink-muted)" }}
                  >
                    {blog.summary || blog.content}
                  </p>
                </div>

                <div className="pt-2 flex items-center justify-between text-xs">
                  <Link
                    to={`/blogs/${blog.id}`}
                    className="font-semibold flex items-center gap-1 hover:underline"
                    style={{ color: "var(--lum-primary)" }}
                  >
                    <span>Read Editorial</span>
                    <ArrowRight size={12} />
                  </Link>
                  <span
                    className="flex items-center gap-1 font-mono lum-tabular text-[11px]"
                    style={{ color: "var(--lum-ink-muted)" }}
                  >
                    <MessageSquare size={12} />
                    <span>{blog.commentsCount || (blog.comments || []).length}</span>
                  </span>
                </div>
              </div>
            ))}
          </div>
        )}
      </section>

      {/* ========================================================
          ROW 3: STAGGERED 5/7 TELEMETRY DOCK
          Left: Find Coder + Next Rated Round
          Right: Tabbed Top Ranked Coders / Recent Past Contests
          ======================================================== */}
      <section className="grid grid-cols-1 lg:grid-cols-12 gap-5 items-start">
        <div className="lg:col-span-5 space-y-5">
          <div className="lum-card p-6 space-y-4">
            <div
              className="lum-display text-xs font-bold uppercase tracking-widest flex items-center justify-between"
              style={{ color: "var(--lum-ink)" }}
            >
              <span>Next Rated Round</span>
              <Trophy size={14} style={{ color: "var(--lum-secondary)" }} />
            </div>

            {upcomingContest ? (
              <>
                <div className="space-y-1.5">
                  <Link
                    to={`/contests/${upcomingContest.id}`}
                    className="lum-display text-xl font-bold hover:underline leading-snug block"
                    style={{ color: "var(--lum-ink)" }}
                  >
                    {upcomingContest.name}
                  </Link>
                  <div className="text-xs" style={{ color: "var(--lum-ink-muted)" }}>
                    Start:{" "}
                    <strong style={{ color: "var(--lum-ink)" }}>
                      {formatDate(upcomingContest.startTime)}
                    </strong>
                  </div>
                  <div
                    className="text-[11px] font-mono lum-tabular"
                    style={{ color: "var(--lum-ink-muted)" }}
                  >
                    {upcomingContest.type} · {formatDuration(upcomingContest.duration)}
                  </div>
                </div>

                <Link
                  to={`/contests/${upcomingContest.id}`}
                  className="lum-btn-water w-full py-2.5 text-xs"
                >
                  {upcomingContest.registered ? "View Contest" : "Register for Contest"}
                </Link>
              </>
            ) : (
              <div className="text-xs" style={{ color: "var(--lum-ink-muted)" }}>
                No upcoming contests scheduled.
              </div>
            )}
          </div>

          <div className="lum-card p-6 space-y-4">
            <div
              className="lum-display text-xs font-bold uppercase tracking-widest flex items-center gap-2"
              style={{ color: "var(--lum-ink)" }}
            >
              <Search size={14} style={{ color: "var(--lum-primary)" }} />
              <span>Find Coder Profile</span>
            </div>

            <form onSubmit={handleUserSearch} className="flex gap-2">
              <input
                type="text"
                placeholder="Enter handle..."
                value={userQuery}
                onChange={(e) => setUserQuery(e.target.value)}
                className="lum-input flex-1 px-3.5 py-2.5 text-xs"
              />
              <button
                type="submit"
                disabled={searchingUser}
                className="lum-btn-energy px-4 py-2.5 text-xs shrink-0"
              >
                {searchingUser ? "..." : "Go"}
              </button>
            </form>
            {searchError && (
              <div className="text-[11px] font-medium" style={{ color: "var(--lum-danger)" }}>
                {searchError}
              </div>
            )}
          </div>
        </div>

        {/* Right 7 cols: Tabbed Telemetry Console */}
        <div className="lg:col-span-7 lum-card-elevated overflow-hidden">
          <div
            className="px-5 py-3.5 flex flex-wrap items-center justify-between gap-3"
            style={{ backgroundColor: "var(--lum-surface-container)" }}
          >
            <div className="flex items-center gap-1.5 text-xs">
              <button
                type="button"
                onClick={() => setDockTab("rankings")}
                className={`cursor-pointer px-3.5 py-1.5 rounded-full font-semibold transition ${
                  dockTab === "rankings" ? "lum-btn-energy !rounded-full" : "lum-chip"
                }`}
              >
                Top Ranked Coders
              </button>
              <button
                type="button"
                onClick={() => setDockTab("contests")}
                className={`cursor-pointer px-3.5 py-1.5 rounded-full font-semibold transition ${
                  dockTab === "contests" ? "lum-btn-water !rounded-full" : "lum-chip"
                }`}
              >
                Recent Past Contests
              </button>
            </div>
            <Link
              to={dockTab === "rankings" ? "/rankings" : "/contests"}
              className="text-xs font-semibold hover:underline"
              style={{ color: "var(--lum-primary)" }}
            >
              View All &rarr;
            </Link>
          </div>

          <div className="overflow-x-auto">
            {dockTab === "rankings" ? (
              <table className="lum-table">
                <thead>
                  <tr>
                    <th className="w-14 text-center">#</th>
                    <th className="text-left">Handle</th>
                    <th className="text-right">Rating</th>
                  </tr>
                </thead>
                <tbody>
                  {topCoders.length === 0 ? (
                    <tr>
                      <td
                        colSpan={3}
                        className="text-center py-8 text-xs"
                        style={{ color: "var(--lum-ink-muted)" }}
                      >
                        No ranked coders yet.
                      </td>
                    </tr>
                  ) : (
                    topCoders.map((u, i) => (
                      <tr key={u.id || u.username}>
                        <td
                          className="font-mono lum-tabular text-center"
                          style={{ color: "var(--lum-ink-muted)" }}
                        >
                          {u.globalRank || i + 1}
                        </td>
                        <td>
                          <Link
                            to={`/profile/${u.username}`}
                            className={`font-semibold hover:underline ${getRatingColor(u.rating)}`}
                          >
                            {u.username}
                          </Link>
                        </td>
                        <td
                          className="text-right font-mono lum-tabular lum-display font-bold"
                          style={{ color: "var(--lum-ink)" }}
                        >
                          {u.rating}
                        </td>
                      </tr>
                    ))
                  )}
                </tbody>
              </table>
            ) : (
              <table className="lum-table">
                <thead>
                  <tr>
                    <th className="text-left">Contest Name</th>
                    <th className="text-center">Type</th>
                    <th className="text-center">Date</th>
                    <th className="text-right">Results</th>
                  </tr>
                </thead>
                <tbody>
                  {pastContests.length === 0 ? (
                    <tr>
                      <td
                        colSpan={4}
                        className="text-center py-8 text-xs"
                        style={{ color: "var(--lum-ink-muted)" }}
                      >
                        No past contests available yet.
                      </td>
                    </tr>
                  ) : (
                    pastContests.map((c) => (
                      <tr key={c.id}>
                        <td>
                          <Link
                            to={`/contests/${c.id}`}
                            className="font-semibold hover:underline"
                            style={{ color: "var(--lum-ink)" }}
                          >
                            {c.name}
                          </Link>
                        </td>
                        <td
                          className="text-center font-mono text-xs"
                          style={{ color: "var(--lum-ink-muted)" }}
                        >
                          {c.type}
                        </td>
                        <td
                          className="text-center font-mono lum-tabular text-xs"
                          style={{ color: "var(--lum-ink-muted)" }}
                        >
                          {formatDate(c.startTime)}
                        </td>
                        <td className="text-right">
                          <Link
                            to={`/contests/${c.id}`}
                            className="lum-btn-secondary px-3 py-1 text-xs"
                          >
                            Standings
                          </Link>
                        </td>
                      </tr>
                    ))
                  )}
                </tbody>
              </table>
            )}
          </div>
        </div>
      </section>
    </div>
  );
}
