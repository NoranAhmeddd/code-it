import React, { useCallback, useEffect, useMemo, useState } from "react";
import { Link } from "@/app/router-compat";
import api from "../services/api";
import { useApp } from "../context/AppContext";
import { getCountryFlag } from "../data/countries";
import { formatDate, formatDuration } from "../utils/helpers";
import { Search, Radio, ArrowRight, CheckCircle, AlertCircle, Loader2 } from "lucide-react";

export default function ContestsPage() {
  const { currentUser } = useApp();
  const [contests, setContests] = useState([]);
  const [activeStandingsByContest, setActiveStandingsByContest] = useState({});
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");
  const [actionError, setActionError] = useState("");
  const [busyContestId, setBusyContestId] = useState(null);
  const [participantSearch, setParticipantSearch] = useState("");

  const loadContests = useCallback(
    async (signal) => {
      setLoading(true);
      setError("");
      try {
        const list = await api.getContests({ user: currentUser?.username }, { signal });
        setContests(list);

        const active = list.filter((c) => c.status === "active");
        if (active.length > 0) {
          const entries = await Promise.all(
            active.map(async (c) => {
              try {
                const res = await api.getContestStandings(c.id, { signal });
                return [c.id, res?.standings || []];
              } catch {
                return [c.id, []];
              }
            }),
          );
          setActiveStandingsByContest(Object.fromEntries(entries));
        } else {
          setActiveStandingsByContest({});
        }
      } catch (err) {
        if (err.name === "AbortError" || signal?.aborted) return;
        setError(err.message || "Failed to load contests.");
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
    loadContests(controller.signal);
    return () => controller.abort();
  }, [loadContests]);

  const activeContests = useMemo(
    () => contests.filter((c) => c.status === "active"),
    [contests],
  );
  const upcomingContests = useMemo(
    () => contests.filter((c) => c.status === "upcoming"),
    [contests],
  );
  const pastContests = useMemo(
    () => contests.filter((c) => c.status === "past"),
    [contests],
  );

  const handleToggleRegistration = async (contest) => {
    setActionError("");
    setBusyContestId(contest.id);
    try {
      if (contest.registered) {
        await api.unregisterContest(contest.id);
      } else {
        await api.registerContest(contest.id);
      }
      await loadContests();
    } catch (err) {
      setActionError(
        err.status === 401
          ? "Please sign in with a valid account to manage contest registration."
          : err.message || "Failed to update contest registration.",
      );
    } finally {
      setBusyContestId(null);
    }
  };

  return (
    <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-8 space-y-8">
      {/* Page Title */}
      <div className="pb-2">
        <span className="lum-chip lum-chip-energy font-mono text-[10px] uppercase tracking-widest mb-2">
          Live Schedule · Rated Rounds
        </span>
        <h1
          className="lum-display text-3xl sm:text-4xl font-bold"
          style={{ color: "var(--lum-ink)" }}
        >
          Rated Contests Arena
        </h1>
        <p className="text-xs sm:text-sm mt-1" style={{ color: "var(--lum-ink-muted)" }}>
          Participate in algorithmic showdowns, compete against international coders, and adjust
          your global rating.
        </p>
      </div>

      {actionError && (
        <div className="flex items-center justify-between gap-3 p-3.5 rounded-2xl border border-[#e3beba] bg-[#ffdad6] text-xs text-[#5b403d]">
          <div className="flex items-center gap-2">
            <AlertCircle size={15} className="shrink-0 text-[#ba1a1a]" />
            <span>{actionError}</span>
          </div>
          <button
            type="button"
            onClick={() => setActionError("")}
            className="cursor-pointer text-[#755754] hover:underline font-semibold shrink-0"
          >
            Dismiss
          </button>
        </div>
      )}

      {loading ? (
        <div className="cp-card p-12 flex items-center justify-center gap-3 text-xs font-mono text-[#656960]">
          <Loader2 size={16} className="animate-spin text-[#55624d]" />
          <span>Loading contests...</span>
        </div>
      ) : error ? (
        <div className="cp-card p-8 text-center space-y-3">
          <p className="text-sm text-[#ba1a1a] font-semibold">{error}</p>
          <button
            type="button"
            onClick={() => loadContests()}
            className="arena-btn-primary px-5 py-2 text-xs"
          >
            Retry
          </button>
        </div>
      ) : (
        <>
          <section className="space-y-5">
            <div className="flex items-center space-x-2 text-xs font-bold uppercase tracking-[0.18em] text-[#55624d]">
              <span className="w-2 h-2 rounded-full bg-[#55624d]"></span>
              <span>Current &amp; Upcoming Contests</span>
            </div>

            {activeContests.length > 0 && (
              <div className="space-y-4">
                {activeContests.map((c) => {
                  const standings = activeStandingsByContest[c.id] || [];
                  const q = participantSearch.trim().toLowerCase();
                  const filteredStandings = standings.filter(
                    (s) =>
                      !q ||
                      s.username.toLowerCase().includes(q) ||
                      (s.country || "").toLowerCase().includes(q),
                  );

                  return (
                    <div
                      key={c.id}
                      className="rounded-3xl border border-[#e3beba] bg-[#fed7d2]/55 p-6 space-y-5"
                    >
                      <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-4 border-b border-[#e3beba] pb-4">
                        <div className="space-y-1.5">
                          <div className="flex flex-wrap items-center gap-2">
                            <div className="inline-flex items-center space-x-1.5 px-3 py-1 rounded-full bg-white/80 text-[#755754] border border-[#e3beba] text-[11px] font-mono font-semibold uppercase tracking-wider">
                              <Radio size={12} className="animate-pulse" />
                              <span>Live Contest Underway</span>
                            </div>
                            <span
                              className={`inline-flex items-center px-2.5 py-1 rounded-full text-[10px] font-mono font-semibold uppercase border ${
                                c.isRated
                                  ? "bg-[#d9e7cd] text-[#2f3c29] border-[#bdcbb2]"
                                  : "bg-white/70 text-[#656960] border-[#c5c8be]"
                              }`}
                            >
                              {c.isRated ? "Rated" : "Unrated"}
                            </span>
                          </div>
                          <h2 className="arena-display text-2xl font-extrabold text-[#2b1614] tracking-tight mt-1">
                            {c.name}
                          </h2>
                          <div className="text-xs text-[#5b403d] arena-tabular">
                            {c.scoringType} Scoring • {c.problems.length} Algorithmic Problems •{" "}
                            {formatDuration(c.duration)} Duration
                          </div>
                        </div>

                        <div className="flex items-center gap-2 self-start sm:self-auto shrink-0">
                          {!c.registered && (
                            <button
                              type="button"
                              onClick={() => handleToggleRegistration(c)}
                              disabled={busyContestId === c.id}
                              className="arena-btn-primary px-4 py-2.5 text-xs"
                            >
                              {busyContestId === c.id ? "Registering..." : "Register"}
                            </button>
                          )}
                          <Link
                            to={`/contests/${c.id}`}
                            className="cursor-pointer px-5 py-2.5 bg-[#755754] hover:bg-[#5b403d] text-white font-semibold text-xs rounded-full transition flex items-center space-x-1.5"
                          >
                            <span>Enter Contest Arena</span>
                            <ArrowRight size={14} />
                          </Link>
                        </div>
                      </div>

                      <div className="space-y-3">
                        <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-2">
                          <span className="text-xs font-bold text-[#5b403d] uppercase tracking-[0.14em]">
                            Live Standings Search
                          </span>
                          <div className="relative w-full sm:w-72">
                            <Search
                              size={14}
                              className="absolute left-3.5 top-1/2 -translate-y-1/2 text-[#757870]"
                            />
                            <input
                              type="text"
                              placeholder="Search contestant handle or country..."
                              value={participantSearch}
                              onChange={(e) => setParticipantSearch(e.target.value)}
                              className="arena-input rounded-full w-full pl-9 pr-3.5 py-1.5 text-xs"
                            />
                          </div>
                        </div>

                        <div className="bg-white rounded-2xl border border-[#c5c8be]/55 overflow-hidden max-h-52 overflow-y-auto">
                          <table className="cp-table text-xs">
                            <thead>
                              <tr>
                                <th className="w-12 text-center">Rank</th>
                                <th className="text-left">Contestant</th>
                                <th className="text-left">Country</th>
                                <th className="w-20 text-center">Solved</th>
                                <th className="w-24 text-center">Penalty</th>
                              </tr>
                            </thead>
                            <tbody>
                              {filteredStandings.length === 0 ? (
                                <tr>
                                  <td colSpan={5} className="text-center py-6 text-[#656960]">
                                    No contestants in live standings yet.
                                  </td>
                                </tr>
                              ) : (
                                filteredStandings.slice(0, 10).map((p) => (
                                  <tr key={p.userId}>
                                    <td className="text-center font-mono arena-tabular font-bold text-[#444841]">
                                      {p.rank}
                                    </td>
                                    <td>
                                      <Link
                                        to={`/profile/${p.username}`}
                                        className="font-semibold text-[#55624d] hover:underline"
                                      >
                                        {p.username}
                                      </Link>
                                    </td>
                                    <td className="text-[#444841]">
                                      {p.country ? `${getCountryFlag(p.country)} ${p.country}` : "—"}
                                    </td>
                                    <td className="text-center font-mono arena-tabular font-bold text-[#2e6b3e]">
                                      {p.solved}
                                    </td>
                                    <td className="text-center font-mono arena-tabular text-[#656960]">
                                      {p.penalty}
                                    </td>
                                  </tr>
                                ))
                              )}
                            </tbody>
                          </table>
                        </div>
                      </div>
                    </div>
                  );
                })}
              </div>
            )}

            {/* Upcoming Contests Bento Card Deck */}
            <div className="space-y-4">
              <div
                className="lum-display text-xs font-bold uppercase tracking-widest"
                style={{ color: "var(--lum-ink-muted)" }}
              >
                Upcoming Scheduled Contests
              </div>

              {upcomingContests.length === 0 ? (
                <div
                  className="lum-card p-8 text-center text-xs"
                  style={{ color: "var(--lum-ink-muted)" }}
                >
                  No upcoming contests scheduled right now.
                </div>
              ) : (
                <div className="grid grid-cols-1 md:grid-cols-2 gap-5">
                  {upcomingContests.map((c) => {
                    const canUnregister =
                      c.registered && new Date(c.startTime).getTime() > Date.now();
                    const isBusy = busyContestId === c.id;

                    return (
                      <div
                        key={c.id}
                        className="lum-card-elevated p-6 flex flex-col justify-between gap-5"
                      >
                        <div className="space-y-2.5">
                          <div className="flex items-center justify-between gap-2">
                            <div className="flex items-center gap-2">
                              <span className="lum-chip lum-chip-water font-mono text-[10px] uppercase">
                                {c.type}
                              </span>
                              <span
                                className={`inline-flex items-center px-2 py-0.5 rounded-full text-[10px] font-mono font-semibold uppercase border ${
                                  c.isRated
                                    ? "bg-[#d9e7cd] text-[#2f3c29] border-[#bdcbb2]"
                                    : "bg-slate-100 text-[#656960] border-[#c5c8be]"
                                }`}
                              >
                                {c.isRated ? "Rated" : "Unrated"}
                              </span>
                            </div>
                            <span
                              className="font-mono lum-tabular text-[11px]"
                              style={{ color: "var(--lum-ink-muted)" }}
                            >
                              {formatDuration(c.duration)}
                            </span>
                          </div>

                          <Link
                            to={`/contests/${c.id}`}
                            className="lum-display text-xl font-bold hover:underline block leading-snug"
                            style={{ color: "var(--lum-ink)" }}
                          >
                            {c.name}
                          </Link>

                          {c.description && (
                            <p
                              className="text-xs leading-relaxed"
                              style={{ color: "var(--lum-ink-muted)" }}
                            >
                              {c.description}
                            </p>
                          )}

                          <div
                            className="flex flex-wrap items-center gap-4 pt-1 text-xs font-mono lum-tabular"
                            style={{ color: "var(--lum-ink-muted)" }}
                          >
                            <span>Starts: {formatDate(c.startTime)}</span>
                            <span>{c.participantCount?.toLocaleString()} coders</span>
                          </div>
                        </div>

                        <div className="flex items-center gap-2.5">
                          {c.registered ? (
                            canUnregister ? (
                              <button
                                type="button"
                                onClick={() => handleToggleRegistration(c)}
                                disabled={isBusy}
                                className="lum-btn-secondary flex-1 py-2.5 text-xs"
                              >
                                {isBusy ? "Updating..." : "Unregister"}
                              </button>
                            ) : (
                              <span className="lum-chip lum-chip-energy flex-1 justify-center py-2.5 text-xs">
                                <CheckCircle size={13} />
                                <span>Registered</span>
                              </span>
                            )
                          ) : (
                            <button
                              type="button"
                              onClick={() => handleToggleRegistration(c)}
                              disabled={isBusy}
                              className="lum-btn-energy flex-1 py-2.5 text-xs"
                            >
                              {isBusy ? "Registering..." : "Register"}
                            </button>
                          )}
                          <Link
                            to={`/contests/${c.id}`}
                            className="lum-btn-secondary px-4 py-2.5 text-xs"
                          >
                            Details
                          </Link>
                        </div>
                      </div>
                    );
                  })}
                </div>
              )}
            </div>
          </section>

          <section className="space-y-4">
            <div className="flex items-center space-x-2 text-xs font-bold uppercase tracking-[0.18em] text-[#656960]">
              <span className="w-2 h-2 rounded-full bg-[#98a68e]"></span>
              <span>Previous Contests Archive &amp; Results</span>
            </div>

            <div className="cp-card overflow-hidden">
              <div className="overflow-x-auto">
                <table className="cp-table">
                  <thead>
                    <tr>
                      <th className="text-left">Contest Title</th>
                      <th className="text-center">Format</th>
                      <th className="text-center">Date</th>
                      <th className="text-center">Participants</th>
                      <th className="text-center">Your Rank</th>
                      <th className="text-center">Rating Δ</th>
                      <th className="text-right">Standings</th>
                    </tr>
                  </thead>
                  <tbody>
                    {pastContests.length === 0 ? (
                      <tr>
                        <td colSpan={7} className="text-center py-8 text-[#656960] text-xs">
                          No past contests recorded yet.
                        </td>
                      </tr>
                    ) : (
                      pastContests.map((c) => (
                        <tr key={c.id}>
                          <td>
                            <Link
                              to={`/contests/${c.id}`}
                              className="font-semibold text-[#191c18] hover:text-[#55624d] transition"
                            >
                              {c.name}
                            </Link>
                          </td>
                          <td className="text-center font-mono text-xs text-[#656960]">{c.type}</td>
                          <td className="text-center font-mono arena-tabular text-xs text-[#656960]">
                            {formatDate(c.startTime)}
                          </td>
                          <td className="text-center font-mono arena-tabular text-xs text-[#191c18]">
                            {c.participantCount?.toLocaleString()}
                          </td>
                          <td className="text-center font-mono arena-tabular font-bold text-xs text-[#191c18]">
                            {c.yourRank ? `#${c.yourRank}` : "—"}
                          </td>
                          <td className="text-center font-mono arena-tabular font-bold text-xs">
                            {!c.isRated ? (
                              <span className="text-[10px] font-semibold px-2 py-0.5 rounded-full bg-slate-100 text-[#656960] border border-[#c5c8be]">
                                Unrated
                              </span>
                            ) : c.ratingChange != null ? (
                              <span
                                className={
                                  c.ratingChange >= 0 ? "text-[#2e6b3e]" : "text-[#ba1a1a]"
                                }
                              >
                                {c.ratingChange >= 0 ? `+${c.ratingChange}` : c.ratingChange}
                              </span>
                            ) : c.registered && !c.ratingsFinalized ? (
                              <span className="text-[10px] font-semibold px-2 py-0.5 rounded-full bg-amber-50 text-amber-700 border border-amber-200">
                                Pending
                              </span>
                            ) : (
                              <span className="text-[#656960]">—</span>
                            )}
                          </td>
                          <td className="text-right">
                            <Link
                              to={`/contests/${c.id}`}
                              className="arena-btn-secondary px-3.5 py-1 text-xs"
                            >
                              Standings
                            </Link>
                          </td>
                        </tr>
                      ))
                    )}
                  </tbody>
                </table>
              </div>
            </div>
          </section>
        </>
      )}
    </div>
  );
}
