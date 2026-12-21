import React, { useCallback, useEffect, useMemo, useState } from "react";
import { useParams, Link, useNavigate } from "@/app/router-compat";
import api from "../services/api";
import { getCountryFlag } from "../data/countries";
import { useApp } from "../context/AppContext";
import { useContestStandingsWS } from "../hooks/useContestStandingsWS";
import { formatDate, getRatingColor, getRankTitle } from "../utils/helpers";
import CodeViewerModal from "../components/CodeViewerModal";
import {
  Trophy,
  Users,
  UserCheck,
  CheckCircle,
  XCircle,
  Clock,
  ArrowRight,
  Code2,
  FileCode,
  AlertCircle,
  Loader2,
  Award,
  TrendingUp,
} from "lucide-react";

function formatRemaining(targetIso) {
  const diffMs = Math.max(0, new Date(targetIso).getTime() - Date.now());
  const totalSecs = Math.floor(diffMs / 1000);
  const h = Math.floor(totalSecs / 3600);
  const m = Math.floor((totalSecs % 3600) / 60);
  const s = totalSecs % 60;
  return `${String(h).padStart(2, "0")}:${String(m).padStart(2, "0")}:${String(s).padStart(2, "0")}`;
}

export default function ContestDetailPage() {
  const { id } = useParams();
  const navigate = useNavigate();
  const { currentUser } = useApp();

  const [contest, setContest] = useState(null);
  const [participants, setParticipants] = useState([]);
  const [ratingUpdates, setRatingUpdates] = useState([]);
  const [ratingsFinalized, setRatingsFinalized] = useState(false);
  const [finalizeBusy, setFinalizeBusy] = useState(false);
  const [finalizeError, setFinalizeError] = useState("");
  const [loading, setLoading] = useState(true);
  const [notFound, setNotFound] = useState(false);
  const [error, setError] = useState("");
  const [regError, setRegError] = useState("");
  const [regBusy, setRegBusy] = useState(false);

  const [activeTab, setActiveTab] = useState("problems"); // 'problems' | 'standings' | 'participants' | 'submissions'
  const [friendsOnly, setFriendsOnly] = useState(false);
  const [selectedSubmissionCode, setSelectedSubmissionCode] = useState(null);
  const [, setTick] = useState(0);

  const loadContestData = useCallback(
    async (signal) => {
      setLoading(true);
      setError("");
      setNotFound(false);
      try {
        const [detail, parts] = await Promise.all([
          api.getContest(id, { user: currentUser?.username, signal }),
          api.getContestParticipants(id, { signal }),
        ]);
        if (!detail) {
          setContest(null);
          setParticipants([]);
          setRatingUpdates([]);
          setRatingsFinalized(false);
          setNotFound(true);
          return;
        }
        setContest(detail);
        setParticipants(Array.isArray(parts) ? parts : []);

        const endMsVal = new Date(detail.endTime).getTime();
        const endedNow =
          detail.status !== "cancelled" &&
          (detail.status === "past" || (Number.isFinite(endMsVal) && Date.now() >= endMsVal));

        if (detail.isRated && endedNow) {
          try {
            const ratingRes = await api.getContestRatings(id, { signal });
            const updates = Array.isArray(ratingRes?.updates) ? ratingRes.updates : [];
            setRatingUpdates(updates);
            setRatingsFinalized(Boolean(ratingRes?.ratingsFinalized || detail.ratingsFinalized || updates.length > 0));
          } catch (rErr) {
            if (rErr?.name === "AbortError" || signal?.aborted) return;
            setRatingUpdates([]);
            setRatingsFinalized(Boolean(detail.ratingsFinalized));
          }
        } else {
          setRatingUpdates([]);
          setRatingsFinalized(false);
        }
      } catch (err) {
        if (err.name === "AbortError" || signal?.aborted) return;
        setError(err.message || "Failed to load contest details.");
      } finally {
        if (!signal?.aborted) {
          setLoading(false);
        }
      }
    },
    [id, currentUser?.username],
  );

  useEffect(() => {
    const controller = new AbortController();
    loadContestData(controller.signal);
    return () => controller.abort();
  }, [loadContestData]);

  useEffect(() => {
    if (!contest || contest.status === "past" || contest.status === "cancelled") return;
    const timer = setInterval(() => setTick((n) => n + 1), 1000);
    return () => clearInterval(timer);
  }, [contest]);

  const wsEnabled = Boolean(
    contest &&
      contest.reviewStatus === "approved" &&
      contest.status !== "cancelled" &&
      Date.now() >= new Date(contest.startTime).getTime(),
  );

  const handleLiveStandings = useCallback((nextStandings) => {
    setContest((prev) => (prev ? { ...prev, standings: nextStandings } : prev));
  }, []);

  const { status: wsStatus, error: wsError } = useContestStandingsWS({
    contestId: contest?.id,
    enabled: wsEnabled,
    onStandings: handleLiveStandings,
  });

  const problems = contest?.problems || [];
  const standings = contest?.standings || [];
  const submissions = contest?.submissions || [];

  const getProblemStatus = (problem) => {
    const viewerLower = String(currentUser?.username || "").toLowerCase();
    const subs = submissions.filter((s) => {
      const matchesProblem =
        s.problem_code === problem.problemCode ||
        s.problem_id === problem.problemId ||
        String(s.problem_code || "").toLowerCase() === String(problem.id || "").toLowerCase();
      if (!matchesProblem) return false;
      if (!viewerLower) return true;
      return String(s.username || "").toLowerCase() === viewerLower;
    });

    if (subs.some((s) => s.verdict === "AC")) {
      return { status: "solved", label: "Accepted" };
    }

    if (viewerLower && problem.label) {
      const userStanding = standings.find(
        (row) => String(row.username || "").toLowerCase() === viewerLower,
      );
      const cell = userStanding?.problemResults?.[problem.label];
      if (cell?.verdict === "AC") {
        return { status: "solved", label: "Accepted" };
      }
    }

    if (subs.some((s) => s.verdict === "QUEUE" || s.verdict === "PENDING")) {
      return { status: "queue", label: "In Queue" };
    }
    const wrongSub = subs.find((s) => ["WA", "TLE", "MLE", "RE", "CE"].includes(s.verdict));
    if (wrongSub) {
      return {
        status: "wrong",
        label:
          wrongSub.verdict === "WA"
            ? "Wrong Answer"
            : wrongSub.verdict === "TLE"
              ? "Time Limit"
              : wrongSub.verdict,
      };
    }
    return { status: "unattempted", label: "Not Attempted" };
  };

  const filteredStandings = useMemo(() => {
    if (!friendsOnly) return standings;
    const friendHandles = currentUser?.friends || [];
    return standings.filter(
      (row) => row.username === currentUser?.username || friendHandles.includes(row.username),
    );
  }, [friendsOnly, standings, currentUser]);

  const standingColumns = useMemo(() => {
    if (problems.length > 0) return problems.map((p) => p.label);
    const labels = new Set();
    standings.forEach((row) => {
      Object.keys(row.problemResults || {}).forEach((k) => labels.add(k));
    });
    return Array.from(labels).sort();
  }, [problems, standings]);

  const ratingByUserId = useMemo(() => {
    const map = new Map();
    ratingUpdates.forEach((u) => {
      map.set(u.userId, u);
    });
    return map;
  }, [ratingUpdates]);

  const handleFinalizeRatings = async () => {
    if (!contest) return;
    setFinalizeError("");
    setFinalizeBusy(true);
    try {
      const res = await api.finalizeContestRatings(contest.id);
      const updates = Array.isArray(res?.updates) ? res.updates : [];
      setRatingUpdates(updates);
      setRatingsFinalized(true);
      await loadContestData();
    } catch (err) {
      setFinalizeError(err.message || "Failed to finalize contest ratings.");
    } finally {
      setFinalizeBusy(false);
    }
  };

  const handleToggleRegistration = async () => {
    if (!contest) return;
    setRegError("");
    setRegBusy(true);
    try {
      if (contest.registered) {
        await api.unregisterContest(contest.id);
      } else {
        await api.registerContest(contest.id);
      }
      await loadContestData();
    } catch (err) {
      setRegError(
        err.status === 401
          ? "Please sign in with a valid account to manage contest registration."
          : err.message || "Failed to update registration.",
      );
    } finally {
      setRegBusy(false);
    }
  };

  if (loading) {
    return (
      <div className="max-w-7xl mx-auto px-4 py-12">
        <div className="cp-card p-10 flex items-center justify-center gap-3 text-xs text-slate-400">
          <Loader2 size={16} className="animate-spin text-blue-400" />
          <span>Loading contest arena...</span>
        </div>
      </div>
    );
  }

  if (notFound) {
    return (
      <div className="max-w-7xl mx-auto px-4 py-12">
        <div className="cp-card p-10 text-center space-y-3">
          <h1 className="text-xl font-bold text-white">Contest Not Found</h1>
          <p className="text-xs text-slate-400">
            The requested contest does not exist or is unavailable.
          </p>
          <Link
            to="/contests"
            className="inline-block px-4 py-2 bg-blue-600 hover:bg-blue-500 text-white text-xs font-semibold rounded-lg transition"
          >
            Back to Contests
          </Link>
        </div>
      </div>
    );
  }

  if (error || !contest) {
    return (
      <div className="max-w-7xl mx-auto px-4 py-12">
        <div className="cp-card p-8 text-center space-y-3">
          <p className="text-sm text-rose-400 font-semibold">
            {error || "Failed to load contest."}
          </p>
          <button
            onClick={() => loadContestData()}
            className="px-4 py-2 bg-blue-600 hover:bg-blue-500 text-white text-xs font-semibold rounded-lg transition"
          >
            Retry
          </button>
        </div>
      </div>
    );
  }

  const nowMs = Date.now();
  const startMs = new Date(contest.startTime).getTime();
  const endMs = new Date(contest.endTime).getTime();
  const hasStarted = Number.isFinite(startMs) && nowMs >= startMs;
  const effectiveStatus =
    contest.status === "cancelled"
      ? "cancelled"
      : Number.isFinite(endMs) && nowMs >= endMs
        ? "past"
        : hasStarted
          ? "active"
          : contest.status || "upcoming";
  const effectiveTab = !hasStarted && activeTab !== "participants" ? "participants" : activeTab;

  const hasEnded = effectiveStatus === "past";
  const hasFinalizedRatings = Boolean(
    hasEnded &&
      contest.isRated &&
      (ratingsFinalized ||
        contest.ratingsFinalized ||
        ratingUpdates.length > 0 ||
        standings.some((row) => row.ratingChange != null)),
  );
  const canFinalizeRatings = Boolean(
    currentUser &&
      ["admin", "problem setter"].includes(String(currentUser.role || "").trim().toLowerCase()),
  );
  const showRatingsColumns = hasFinalizedRatings;

  const canRegister =
    !contest.registered &&
    contest.reviewStatus === "approved" &&
    effectiveStatus !== "cancelled" &&
    effectiveStatus !== "past" &&
    nowMs < endMs;
  const canUnregister =
    contest.registered && effectiveStatus === "upcoming" && nowMs < startMs;

  return (
    <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-6 lg:py-8 space-y-6">
      {/* Contest Console Header */}
      <div className="cp-card p-6 flex flex-col sm:flex-row sm:items-center justify-between gap-4">
        <div className="space-y-1.5">
          <div className="flex flex-wrap items-center gap-2 text-[11px] font-mono text-blue-400 font-semibold uppercase tracking-wider">
            <span>{contest.type || "Contest"}</span>
            <span className="text-slate-600">•</span>
            <span>{contest.scoringType} Rules</span>
            <span className="text-slate-600">•</span>
            <span
              className={`inline-flex items-center gap-1 px-2 py-0.5 rounded-full border text-[10px] ${
                contest.isRated
                  ? "bg-emerald-500/10 text-emerald-300 border-emerald-500/30"
                  : "bg-slate-800/80 text-slate-400 border-slate-700"
              }`}
            >
              {contest.isRated ? <Award size={11} /> : null}
              <span>{contest.isRated ? "Rated" : "Unrated"}</span>
            </span>
            <span className="text-slate-600">•</span>
            <span className="uppercase">{effectiveStatus}</span>
          </div>
          <h1 className="arena-display text-2xl sm:text-3xl font-bold text-slate-50">
            {contest.name}
          </h1>
          <div className="text-xs text-slate-400 arena-tabular">
            {hasStarted ? (
              <>
                {problems.length} Algorithmic Problem{problems.length !== 1 ? "s" : ""} •{" "}
              </>
            ) : null}
            {participants.length} Registered Participant{participants.length !== 1 ? "s" : ""}
          </div>
        </div>

        <div className="flex flex-col sm:items-end gap-3 shrink-0">
          {/* Live Timer */}
          <div className="bg-[#0b1120] border border-slate-800 px-4 py-3 rounded-xl text-left sm:text-right">
            <div className="text-[11px] text-slate-400 font-mono uppercase tracking-wider">
              {effectiveStatus === "upcoming"
                ? "Starts In"
                : effectiveStatus === "active"
                  ? "Contest Remaining Time"
                  : "Contest Status"}
            </div>
            <div className="arena-display arena-tabular text-2xl font-bold font-mono text-rose-400 mt-0.5">
              {effectiveStatus === "upcoming"
                ? formatRemaining(contest.startTime)
                : effectiveStatus === "active"
                  ? formatRemaining(contest.endTime)
                  : effectiveStatus === "cancelled"
                    ? "Cancelled"
                    : "Ended"}
            </div>
          </div>

          {/* Registration / Unregistration Control */}
          <div className="flex items-center gap-2">
            {canRegister && (
              <button
                type="button"
                onClick={handleToggleRegistration}
                disabled={regBusy}
                className="arena-btn-primary px-4 py-2 text-xs"
              >
                {regBusy ? "Registering..." : "Register for Contest"}
              </button>
            )}
            {canUnregister && (
              <button
                type="button"
                onClick={handleToggleRegistration}
                disabled={regBusy}
                className="cursor-pointer px-4 py-2 bg-[#192338] hover:bg-rose-600/80 border border-slate-700/70 disabled:opacity-50 text-slate-200 hover:text-white text-xs font-semibold rounded-lg transition"
              >
                {regBusy ? "Updating..." : "Unregister"}
              </button>
            )}
            {contest.registered && !canUnregister && (
              <span className="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-lg bg-emerald-500/12 text-emerald-300 border border-emerald-500/30 text-xs font-semibold">
                <CheckCircle size={13} />
                <span>Registered</span>
              </span>
            )}
          </div>
        </div>
      </div>

      {regError && (
        <div className="flex items-center justify-between gap-3 p-3.5 rounded-xl border border-rose-500/30 bg-rose-950/40 text-xs text-rose-300">
          <div className="flex items-center gap-2">
            <AlertCircle size={15} className="shrink-0" />
            <span>{regError}</span>
          </div>
          <button
            onClick={() => setRegError("")}
            className="text-rose-200 hover:underline font-semibold shrink-0"
          >
            Dismiss
          </button>
        </div>
      )}

      {/* Main Tabs Navigation */}
      <div className="flex flex-wrap items-center justify-between border-b border-slate-800 gap-4">
        <div className="flex flex-wrap space-x-2 text-xs font-semibold">
          {hasStarted && (
            <button
              onClick={() => setActiveTab("problems")}
              className={`px-4 py-2.5 rounded-t-lg transition flex items-center space-x-1.5 ${
                effectiveTab === "problems"
                  ? "bg-blue-600 text-white shadow-sm font-bold"
                  : "text-slate-400 hover:text-slate-200 hover:bg-slate-900"
              }`}
            >
              <Code2 size={14} />
              <span>Contest Problems ({problems.length})</span>
            </button>
          )}

          {hasStarted && (
            <button
              onClick={() => setActiveTab("standings")}
              className={`px-4 py-2.5 rounded-t-lg transition flex items-center space-x-1.5 ${
                effectiveTab === "standings"
                  ? "bg-blue-600 text-white shadow-sm font-bold"
                  : "text-slate-400 hover:text-slate-200 hover:bg-slate-900"
              }`}
            >
              <Trophy size={14} />
              <span>Standings {friendsOnly && "(Friends Only)"}</span>
            </button>
          )}

          <button
            onClick={() => setActiveTab("participants")}
            className={`px-4 py-2.5 rounded-t-lg transition flex items-center space-x-1.5 ${
              effectiveTab === "participants"
                ? "bg-blue-600 text-white shadow-sm font-bold"
                : "text-slate-400 hover:text-slate-200 hover:bg-slate-900"
            }`}
          >
            <Users size={14} />
            <span>Participants ({participants.length})</span>
          </button>

          {hasStarted && (
            <button
              onClick={() => setActiveTab("submissions")}
              className={`px-4 py-2.5 rounded-t-lg transition flex items-center space-x-1.5 ${
                effectiveTab === "submissions"
                  ? "bg-blue-600 text-white shadow-sm font-bold"
                  : "text-slate-400 hover:text-slate-200 hover:bg-slate-900"
              }`}
            >
              <FileCode size={14} />
              <span>Contest Submissions ({submissions.length})</span>
            </button>
          )}
        </div>

        {hasStarted && effectiveTab === "standings" && (
          <div className="flex items-center space-x-2 pb-1 text-xs">
            <button
              onClick={() => setFriendsOnly(!friendsOnly)}
              className={`px-3 py-1.5 rounded-lg border font-semibold flex items-center space-x-1.5 transition ${
                friendsOnly
                  ? "bg-emerald-950/60 text-emerald-400 border-emerald-500/40 shadow-sm"
                  : "bg-slate-900 text-slate-400 border-slate-800 hover:text-white"
              }`}
            >
              {friendsOnly ? <UserCheck size={14} /> : <Users size={14} />}
              <span>{friendsOnly ? "Showing Friends Standings ✓" : "Friends Standings"}</span>
            </button>
          </div>
        )}
      </div>

      {!hasStarted && (
        <div className="p-3.5 rounded-xl border border-slate-800 bg-slate-900/60 text-xs text-slate-400">
          Contest has not started yet. Problems, standings, and submissions will become available
          at <span className="font-mono text-slate-200">{formatDate(contest.startTime)}</span>.
        </div>
      )}

      {/* VIEW 1: PROBLEMS TABLE */}
      {hasStarted && effectiveTab === "problems" && (
        <div className="space-y-4">
          <div className="cp-card overflow-hidden">
            <div className="p-4 border-b border-slate-800 flex justify-between items-center text-xs">
              <span className="font-bold text-slate-200 uppercase tracking-wider font-mono">
                Problems Set ({problems.length} challenges)
              </span>
              <span className="text-slate-400 text-xs">
                Click any problem to open the editor directly and start coding
              </span>
            </div>

            <div className="overflow-x-auto">
              <table className="cp-table">
                <thead>
                  <tr>
                    <th className="w-16 text-center">Status</th>
                    <th className="w-16 text-center">#</th>
                    <th>Problem Name</th>
                    <th className="w-28 text-center">Score</th>
                    <th className="w-32 text-center">Solved</th>
                    <th className="w-32 text-right">Action</th>
                  </tr>
                </thead>
                <tbody>
                  {problems.length === 0 ? (
                    <tr>
                      <td colSpan={6} className="text-center py-8 text-slate-400 text-xs">
                        No problems have been assigned to this contest yet.
                      </td>
                    </tr>
                  ) : (
                    problems.map((p) => {
                      const st = getProblemStatus(p);

                      return (
                        <tr
                          key={p.label || p.id}
                          onClick={() => navigate(`/contests/${contest.id}/problems/${p.id}`)}
                          className="cursor-pointer hover:bg-slate-800/40 transition group"
                        >
                          <td className="text-center" onClick={(e) => e.stopPropagation()}>
                            {st.status === "solved" && (
                              <div
                                className="inline-flex items-center justify-center p-1.5 rounded-full bg-emerald-950/80 text-emerald-400 border border-emerald-500/40"
                                title="Solved / Accepted (AC)"
                              >
                                <CheckCircle size={17} />
                              </div>
                            )}

                            {st.status === "queue" && (
                              <div
                                className="inline-flex items-center justify-center p-1.5 rounded-full bg-amber-950/80 text-amber-400 border border-amber-500/40"
                                title="In Queue / Running tests..."
                              >
                                <Clock size={17} className="animate-spin" />
                              </div>
                            )}

                            {st.status === "wrong" && (
                              <div
                                className="inline-flex items-center justify-center p-1.5 rounded-full bg-rose-950/80 text-rose-400 border border-rose-500/40"
                                title={st.label}
                              >
                                <XCircle size={17} />
                              </div>
                            )}

                            {st.status === "unattempted" && (
                              <span className="text-slate-600 font-mono text-sm">—</span>
                            )}
                          </td>

                          <td className="text-center font-mono font-bold text-slate-300">
                            {p.label}
                          </td>

                          <td>
                            <div className="flex items-center space-x-2">
                              <span className="font-bold text-white group-hover:text-blue-400 transition text-sm">
                                {p.title}
                              </span>
                              {st.status !== "unattempted" && (
                                <span
                                  className={`text-[10px] font-mono px-2 py-0.5 rounded font-bold uppercase ${
                                    st.status === "solved"
                                      ? "bg-emerald-950/60 text-emerald-400 border border-emerald-500/30"
                                      : st.status === "queue"
                                        ? "bg-amber-950/60 text-amber-400 border border-amber-500/30"
                                        : "bg-rose-950/60 text-rose-400 border border-rose-500/30"
                                  }`}
                                >
                                  {st.label}
                                </span>
                              )}
                            </div>
                            <span className="text-[11px] text-slate-500 font-mono">
                              Time: {(p.timeLimitMs / 1000).toFixed(1)}s • Memory: {p.memoryLimitMs}
                              MB
                            </span>
                          </td>

                          <td className="text-center font-mono font-bold text-blue-400 text-xs">
                            {p.score} pts
                          </td>

                          <td className="text-center font-mono text-xs text-slate-400">
                            x{p.solvedCount.toLocaleString()}
                          </td>

                          <td className="text-right">
                            <Link
                              to={`/contests/${contest.id}/problems/${p.id}`}
                              className="inline-flex items-center space-x-1 px-3 py-1.5 bg-blue-600 group-hover:bg-blue-500 text-white rounded text-xs font-semibold transition shadow-sm"
                              onClick={(e) => e.stopPropagation()}
                            >
                              <span>Solve</span>
                              <ArrowRight size={12} />
                            </Link>
                          </td>
                        </tr>
                      );
                    })
                  )}
                </tbody>
              </table>
            </div>
          </div>
        </div>
      )}

      {/* VIEW 2: STANDINGS TABLE */}
      {hasStarted && effectiveTab === "standings" && (
        <div className="cp-card overflow-hidden">
          <div className="p-4 border-b border-slate-800 flex flex-wrap justify-between items-center gap-2 text-xs">
            <div className="flex items-center gap-3">
              <span className="font-bold text-slate-200 uppercase tracking-wider font-mono">
                {friendsOnly ? "Friends Standings Leaderboard" : "Global Contest Standings"}
              </span>
              {wsStatus === "connected" && (
                <span className="inline-flex items-center gap-1.5 px-2 py-0.5 rounded-full bg-emerald-950/60 text-emerald-400 border border-emerald-500/30 text-[10px] font-mono uppercase">
                  <span className="w-1.5 h-1.5 rounded-full bg-emerald-400 animate-pulse" />
                  <span>Live</span>
                </span>
              )}
              {(wsStatus === "connecting" || wsStatus === "reconnecting") && (
                <span className="text-[11px] font-mono text-amber-400">
                  {wsStatus === "reconnecting" ? "Reconnecting..." : "Connecting..."}
                </span>
              )}
              {wsStatus === "error" && wsError && (
                <span className="text-[11px] text-rose-400">{wsError}</span>
              )}
            </div>
            <span className="text-slate-400 font-mono">
              {filteredStandings.length} participant{filteredStandings.length !== 1 ? "s" : ""}{" "}
              listed
            </span>
          </div>

          {/* Rating Status Banner */}
          {contest.isRated && !hasEnded && (
            <div className="px-4 py-2.5 border-b border-slate-800 bg-blue-950/20 text-[11px] text-blue-300 flex items-center gap-2">
              <TrendingUp size={13} className="shrink-0" />
              <span>
                Rated contest — rating changes are calculated from final contest rank and current
                rank tier, and will appear only after the contest ends.
              </span>
            </div>
          )}
          {!contest.isRated && (
            <div className="px-4 py-2.5 border-b border-slate-800 bg-slate-900/60 text-[11px] text-slate-400">
              Unrated contest — standings are recorded, and user ratings will not change.
            </div>
          )}
          {contest.isRated && hasEnded && !hasFinalizedRatings && (
            <div className="px-4 py-3 border-b border-slate-800 bg-amber-950/20 text-xs text-amber-300 flex flex-wrap items-center justify-between gap-3">
              <div className="flex items-center gap-2">
                <Clock size={14} className="shrink-0" />
                <span>
                  Contest ended — rating changes are pending admin confirmation.
                </span>
              </div>
              {canFinalizeRatings && (
                <button
                  type="button"
                  onClick={handleFinalizeRatings}
                  disabled={finalizeBusy}
                  className="cursor-pointer px-3.5 py-1.5 rounded-lg bg-emerald-600 hover:bg-emerald-500 disabled:opacity-50 text-white text-xs font-semibold transition"
                >
                  {finalizeBusy ? "Confirming..." : "Confirm Rating Changes"}
                </button>
              )}
            </div>
          )}
          {finalizeError && (
            <div className="px-4 py-2.5 border-b border-rose-500/30 bg-rose-950/30 text-xs text-rose-300 flex items-center justify-between gap-2">
              <span>{finalizeError}</span>
              <button
                type="button"
                onClick={() => setFinalizeError("")}
                className="font-semibold hover:underline"
              >
                Dismiss
              </button>
            </div>
          )}

          <div className="overflow-x-auto">
            <table className="cp-table">
              <thead>
                <tr>
                  <th className="w-12 text-center">Rank</th>
                  <th>Competitor</th>
                  <th className="w-16 text-center">Solved</th>
                  <th className="w-20 text-center">Penalty</th>
                  {showRatingsColumns && (
                    <>
                      <th className="w-24 text-center">Rating Δ</th>
                      <th className="w-40 text-center">Rating</th>
                    </>
                  )}
                  {standingColumns.map((letter) => (
                    <th key={letter} className="w-16 text-center">
                      {letter}
                    </th>
                  ))}
                </tr>
              </thead>
              <tbody>
                {filteredStandings.length === 0 ? (
                  <tr>
                    <td
                      colSpan={4 + (showRatingsColumns ? 2 : 0) + standingColumns.length}
                      className="text-center py-8 text-slate-400 text-xs"
                    >
                      {friendsOnly ? (
                        <>
                          No friends found in this contest standings.
                          <button
                            onClick={() => setFriendsOnly(false)}
                            className="ml-2 text-blue-400 hover:underline font-bold"
                          >
                            Show All Standings
                          </button>
                        </>
                      ) : (
                        "No standings recorded for this contest yet."
                      )}
                    </td>
                  </tr>
                ) : (
                  filteredStandings.map((row) => {
                    const ratingInfo = ratingByUserId.get(row.userId);
                    const delta = showRatingsColumns
                      ? (row.ratingChange ?? ratingInfo?.change ?? null)
                      : null;
                    const oldRating = showRatingsColumns
                      ? (row.oldRating ?? ratingInfo?.oldRating ?? null)
                      : null;
                    const newRating = showRatingsColumns
                      ? (row.newRating ?? ratingInfo?.newRating ?? null)
                      : null;
                    const oldRankTitle =
                      row.oldRankTitle || ratingInfo?.oldRankTitle || (oldRating != null ? getRankTitle(oldRating) : "");
                    const newRankTitle =
                      row.newRankTitle || ratingInfo?.newRankTitle || (newRating != null ? getRankTitle(newRating) : "");
                    const rankChanged =
                      Boolean(row.rankChanged || ratingInfo?.rankChanged) &&
                      Boolean(oldRankTitle && newRankTitle && oldRankTitle !== newRankTitle);
                    const displayRankTitle = row.rankTitle || getRankTitle(row.rating);

                    return (
                    <tr
                      key={row.userId}
                      className={
                        row.username === currentUser?.username
                          ? "bg-blue-950/25 border-l-2 border-l-blue-500"
                          : ""
                      }
                    >
                      <td className="text-center font-mono font-bold text-slate-400">
                        #{row.rank}
                      </td>

                      <td>
                        <div className="flex flex-wrap items-center gap-2">
                          <Link
                            to={`/profile/${row.username}`}
                            className={`font-bold hover:underline ${getRatingColor(row.rating)}`}
                          >
                            {row.username}
                          </Link>
                          {displayRankTitle && (
                            <span
                              className={`text-[10px] font-mono px-1.5 py-0.5 rounded bg-slate-800/80 border border-slate-700/70 ${getRatingColor(row.rating)}`}
                            >
                              {displayRankTitle}
                            </span>
                          )}
                          {currentUser?.friends?.includes(row.username) && (
                            <span className="px-1.5 py-0.2 rounded bg-emerald-500/10 text-emerald-400 border border-emerald-500/20 text-[10px] font-mono">
                              Friend
                            </span>
                          )}
                          {row.country && (
                            <span className="text-[11px] text-slate-400 flex items-center gap-1 font-normal">
                              <span>{getCountryFlag(row.country)}</span>
                              <span>{row.country}</span>
                            </span>
                          )}
                        </div>
                      </td>

                      <td className="text-center font-bold font-mono text-emerald-400 text-sm">
                        {row.solved}
                      </td>

                      <td className="text-center font-mono text-xs text-slate-400">
                        {row.penalty}
                      </td>

                      {showRatingsColumns && (
                        <>
                          <td className="text-center font-mono font-bold text-xs">
                            {delta != null ? (
                              <span
                                className={
                                  delta > 0
                                    ? "text-emerald-400"
                                    : delta < 0
                                      ? "text-rose-400"
                                      : "text-slate-400"
                                }
                              >
                                {delta > 0 ? `+${delta}` : delta}
                              </span>
                            ) : (
                              <span className="text-slate-500">—</span>
                            )}
                          </td>
                          <td className="text-center font-mono text-[11px]">
                            {oldRating != null && newRating != null ? (
                              <div className="flex flex-col items-center gap-0.5">
                                <span>
                                  <span className={getRatingColor(oldRating)}>{oldRating}</span>
                                  <span className="text-slate-500 mx-1">→</span>
                                  <span className={`font-bold ${getRatingColor(newRating)}`}>
                                    {newRating}
                                  </span>
                                </span>
                                {rankChanged && (
                                  <span className="text-[10px] text-slate-400">
                                    <span className={getRatingColor(oldRating)}>
                                      {oldRankTitle}
                                    </span>
                                    <span className="mx-1">→</span>
                                    <span className={`font-semibold ${getRatingColor(newRating)}`}>
                                      {newRankTitle}
                                    </span>
                                  </span>
                                )}
                              </div>
                            ) : (
                              <span className="text-slate-500">—</span>
                            )}
                          </td>
                        </>
                      )}

                      {standingColumns.map((letter) => {
                        const res = row.problemResults?.[letter];
                        if (!res) {
                          return (
                            <td key={letter} className="text-center text-slate-600 font-mono">
                              —
                            </td>
                          );
                        }
                        if (res.solved || res.verdict === "AC") {
                          return (
                            <td
                              key={letter}
                              className="text-center font-mono text-xs bg-emerald-950/20 text-emerald-400"
                            >
                              <span className="font-bold block">
                                +{res.wrongAttempts > 0 ? res.wrongAttempts : ""}
                              </span>
                              <span className="text-[10px] text-slate-500 block">{res.time}</span>
                            </td>
                          );
                        }
                        return (
                          <td
                            key={letter}
                            className="text-center font-mono text-xs bg-rose-950/20 text-rose-400 font-bold"
                          >
                            -{res.attempts}
                          </td>
                        );
                      })}
                    </tr>
                  );
                  })
                )}
              </tbody>
            </table>
          </div>
        </div>
      )}

      {/* VIEW 3: REGISTERED PARTICIPANTS */}
      {effectiveTab === "participants" && (
        <div className="cp-card overflow-hidden">
          <div className="p-4 border-b border-slate-800 flex justify-between items-center text-xs">
            <span className="font-bold text-slate-200 uppercase tracking-wider font-mono">
              Registered Participants
            </span>
            <span className="text-slate-400 font-mono">
              {participants.length} registered user{participants.length !== 1 ? "s" : ""}
            </span>
          </div>

          <div className="overflow-x-auto">
            <table className="cp-table">
              <thead>
                <tr>
                  <th className="w-20 text-center">User ID</th>
                  <th>Username</th>
                  <th className="w-40 text-center">Rank Tier</th>
                  <th className="w-28 text-center">Rating</th>
                  <th className="text-right">Registered At</th>
                </tr>
              </thead>
              <tbody>
                {participants.length === 0 ? (
                  <tr>
                    <td colSpan={5} className="text-center py-8 text-slate-400 text-xs">
                      No participants registered for this contest yet.
                    </td>
                  </tr>
                ) : (
                  participants.map((p) => {
                    const rankTitle = p.rankTitle || getRankTitle(p.rating);
                    return (
                    <tr key={p.userId}>
                      <td className="text-center font-mono text-xs text-slate-400">#{p.userId}</td>
                      <td>
                        <Link
                          to={`/profile/${p.username}`}
                          className={`font-bold hover:underline ${getRatingColor(p.rating)}`}
                        >
                          {p.username}
                        </Link>
                      </td>
                      <td className="text-center">
                        <span
                          className={`text-[11px] font-mono font-semibold ${getRatingColor(p.rating)}`}
                        >
                          {rankTitle}
                        </span>
                      </td>
                      <td className="text-center font-mono text-xs text-slate-300">{p.rating}</td>
                      <td className="text-right font-mono text-xs text-slate-400">
                        {formatDate(p.registeredAt)}
                      </td>
                    </tr>
                    );
                  })
                )}
              </tbody>
            </table>
          </div>
        </div>
      )}

      {/* VIEW 4: CONTEST SUBMISSIONS */}
      {hasStarted && effectiveTab === "submissions" && (
        <div className="cp-card overflow-hidden">
          <div className="p-4 border-b border-slate-800 flex justify-between items-center text-xs">
            <span className="font-bold text-slate-200 uppercase tracking-wider font-mono">
              Submissions in this Contest
            </span>
          </div>

          <div className="overflow-x-auto">
            <table className="cp-table">
              <thead>
                <tr>
                  <th># ID</th>
                  <th>User</th>
                  <th>Problem</th>
                  <th>Lang</th>
                  <th className="text-center">Verdict</th>
                  <th className="text-center">Time</th>
                  <th className="text-center">Memory</th>
                  <th className="text-right">Action</th>
                </tr>
              </thead>
              <tbody>
                {submissions.length === 0 ? (
                  <tr>
                    <td colSpan={8} className="text-center py-8 text-slate-400 text-xs">
                      No contest submissions recorded yet.
                    </td>
                  </tr>
                ) : (
                  submissions.map((s) => {
                    const isAC = s.verdict === "AC";
                    const isQueue = s.verdict === "QUEUE" || s.verdict === "PENDING";
                    const isWrong = ["WA", "TLE", "MLE", "RE", "CE"].includes(s.verdict);
                    const subId = s.submission_id ?? s.id;
                    const probCode = s.problem_code || s.problemId;

                    return (
                      <tr key={subId}>
                        <td className="font-mono text-xs text-slate-400">{subId}</td>
                        <td className="text-xs font-semibold text-blue-400">{s.username}</td>
                        <td>
                          <Link
                            to={`/problems/${probCode}`}
                            className="font-bold text-slate-200 hover:text-blue-400 transition"
                          >
                            {probCode}
                            {s.problem_title ? `. ${s.problem_title}` : ""}
                          </Link>
                        </td>
                        <td className="font-mono text-xs text-slate-300">{s.language || "C++"}</td>
                        <td className="text-center">
                          {isAC && (
                            <span className="inline-flex items-center space-x-1 px-2.5 py-0.5 rounded-full text-xs font-bold bg-emerald-950/60 text-emerald-400 border border-emerald-500/30">
                              <CheckCircle size={12} />
                              <span>Accepted</span>
                            </span>
                          )}
                          {isQueue && (
                            <span className="inline-flex items-center space-x-1 px-2.5 py-0.5 rounded-full text-xs font-bold bg-amber-950/60 text-amber-400 border border-amber-500/30">
                              <Clock size={12} className="animate-spin" />
                              <span>In Queue</span>
                            </span>
                          )}
                          {isWrong && (
                            <span className="inline-flex items-center space-x-1 px-2.5 py-0.5 rounded-full text-xs font-bold bg-rose-950/60 text-rose-400 border border-rose-500/30">
                              <XCircle size={12} />
                              <span>{s.verdict}</span>
                            </span>
                          )}
                        </td>
                        <td className="text-center font-mono text-xs text-slate-300">
                          {s.execution_time_ms ?? s.time ?? 0} ms
                        </td>
                        <td className="text-center font-mono text-xs text-slate-300">
                          {s.memory_used_kb ?? s.memory ?? 0} KB
                        </td>
                        <td className="text-right">
                          <div className="flex items-center justify-end space-x-2">
                            <button
                              onClick={() => setSelectedSubmissionCode(s)}
                              className="px-2.5 py-1 bg-blue-600 hover:bg-blue-500 text-white rounded text-xs font-semibold transition shadow-sm"
                            >
                              View Code
                            </button>
                            <Link
                              to={`/problems/${probCode}`}
                              className="px-2.5 py-1 bg-slate-800 hover:bg-slate-700 text-slate-300 rounded text-xs font-semibold transition"
                            >
                              Open Problem
                            </Link>
                          </div>
                        </td>
                      </tr>
                    );
                  })
                )}
              </tbody>
            </table>
          </div>
        </div>
      )}

      {selectedSubmissionCode && (
        <CodeViewerModal
          submission={selectedSubmissionCode}
          onClose={() => setSelectedSubmissionCode(null)}
        />
      )}
    </div>
  );
}
