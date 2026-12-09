import React, { useEffect, useState } from "react";
import { Link } from "@/app/router-compat";
import api from "../services/api";
import { useApp } from "../context/AppContext";
import { getCountryFlag, getCountryName } from "../data/countries";
import { getRatingColor } from "../utils/helpers";
import {
  Search,
  ChevronLeft,
  ChevronRight,
  ArrowUpDown,
  AlertCircle,
  History,
  X,
} from "lucide-react";

const PAGE_LIMIT = 20;

export default function RankingsPage() {
  const { currentUser } = useApp();
  const currentUsername = currentUser?.username || "";

  const [searchInput, setSearchInput] = useState("");
  const [search, setSearch] = useState("");
  const [countryFilter, setCountryFilter] = useState("All");
  const [tierFilter, setTierFilter] = useState("All");
  const [sortBy, setSortBy] = useState("rating");
  const [sortOrder, setSortOrder] = useState("desc");
  const [page, setPage] = useState(1);

  const [users, setUsers] = useState([]);
  const [knownCountries, setKnownCountries] = useState([]);
  const [pagination, setPagination] = useState({
    page: 1,
    limit: PAGE_LIMIT,
    total: 0,
    total_pages: 0,
  });
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);
  const [reloadTick, setReloadTick] = useState(0);

  const [historyModal, setHistoryModal] = useState({
    open: false,
    loading: false,
    error: null,
    data: null,
  });

  useEffect(() => {
    const timer = setTimeout(() => {
      setSearch(searchInput);
      setPage(1);
    }, 200);
    return () => clearTimeout(timer);
  }, [searchInput]);

  useEffect(() => {
    const controller = new AbortController();
    setLoading(true);
    setError(null);

    api
      .getRankings(
        {
          page,
          limit: PAGE_LIMIT,
          search,
          country: countryFilter,
          rankTier: tierFilter,
          sort: sortBy,
          order: sortOrder,
        },
        { signal: controller.signal },
      )
      .then((res) => {
        setUsers(res.items);
        setPagination(res.pagination);
        setKnownCountries((prev) => {
          const next = new Set(prev);
          for (const item of res.items) {
            if (item.country) next.add(item.country.toUpperCase());
          }
          return Array.from(next).sort();
        });
        setLoading(false);
      })
      .catch((err) => {
        if (err.name === "AbortError") return;
        setError(err.message || "Failed to load leaderboard standings.");
        setLoading(false);
      });

    return () => controller.abort();
  }, [page, search, countryFilter, tierFilter, sortBy, sortOrder, reloadTick]);

  const handleOpenHistory = (username) => {
    setHistoryModal({ open: true, loading: true, error: null, data: null });
    api
      .getUserRatingHistory(username)
      .then((data) => {
        setHistoryModal({ open: true, loading: false, error: null, data });
      })
      .catch((err) => {
        setHistoryModal({
          open: true,
          loading: false,
          error: err.message || "Failed to load rating history.",
          data: null,
        });
      });
  };

  const handleSortChange = (nextSort) => {
    setSortBy(nextSort);
    setSortOrder(nextSort === "username" ? "asc" : "desc");
    setPage(1);
  };

  const totalPages = Math.max(1, pagination.total_pages || 1);
  const startIndex = pagination.total === 0 ? 0 : (pagination.page - 1) * pagination.limit + 1;
  const endIndex = Math.min(pagination.total, pagination.page * pagination.limit);

  const renderRatingDelta = (delta) => {
    if (delta === null || delta === undefined) {
      return <span className="text-xs font-mono text-slate-600">—</span>;
    }
    if (delta > 0) {
      return (
        <span className="text-xs font-mono font-semibold text-emerald-400">+{delta}</span>
      );
    }
    if (delta < 0) {
      return <span className="text-xs font-mono font-semibold text-rose-400">{delta}</span>;
    }
    return <span className="text-xs font-mono text-slate-400">0</span>;
  };

  return (
    <div className="max-w-7xl mx-auto px-4 py-8 space-y-6">
      {/* Title & Filter Bar */}
      <div className="flex flex-col lg:flex-row lg:items-center justify-between gap-4 border-b border-slate-800 pb-5">
        <div>
          <h1 className="text-2xl font-bold text-white tracking-tight">Global Rating Standings</h1>
          <p className="text-xs text-slate-400 mt-1">
            Official Elo competitive programming leaderboard updated after each rated round.
          </p>
        </div>

        <div className="flex flex-wrap items-center gap-2">
          <div className="relative">
            <Search size={14} className="absolute left-3 top-2.5 text-slate-500" />
            <input
              type="text"
              placeholder="Search handle..."
              value={searchInput}
              onChange={(e) => setSearchInput(e.target.value)}
              className="bg-slate-900 border border-slate-700 rounded-lg pl-8 pr-3 py-1.5 text-xs text-slate-200 placeholder-slate-500 focus:outline-none focus:border-blue-500"
            />
          </div>

          <select
            aria-label="Country filter"
            value={countryFilter}
            onChange={(e) => {
              setCountryFilter(e.target.value);
              setPage(1);
            }}
            className="bg-slate-900 border border-slate-700 rounded-lg px-3 py-1.5 text-xs text-slate-200 focus:outline-none focus:border-blue-500"
          >
            <option value="All">All Countries</option>
            {knownCountries.map((c) => (
              <option key={c} value={c}>
                {getCountryName(c)} ({c})
              </option>
            ))}
          </select>

          <select
            aria-label="Rank tier filter"
            value={tierFilter}
            onChange={(e) => {
              setTierFilter(e.target.value);
              setPage(1);
            }}
            className="bg-slate-900 border border-slate-700 rounded-lg px-3 py-1.5 text-xs text-slate-200 focus:outline-none focus:border-blue-500"
          >
            <option value="All">All Rank Tiers</option>
            <option value="newbie">Newbie (&lt;1200)</option>
            <option value="pupil">Pupil (1200–1399)</option>
            <option value="specialist">Specialist (1400–1599)</option>
            <option value="expert">Expert (1600–1899)</option>
            <option value="candidate master">Candidate Master (1900–2099)</option>
            <option value="master">Master (2100–2299)</option>
            <option value="grandmaster">Grandmaster (2400+)</option>
          </select>

          <select
            aria-label="Sort leaderboard"
            value={sortBy}
            onChange={(e) => handleSortChange(e.target.value)}
            className="bg-slate-900 border border-slate-700 rounded-lg px-3 py-1.5 text-xs text-slate-200 focus:outline-none focus:border-blue-500"
          >
            <option value="rating">Sort: Rating</option>
            <option value="max_rating">Sort: Max Rating</option>
            <option value="rating_change">Sort: Rating Change</option>
            <option value="problems_solved">Sort: Solved</option>
            <option value="contests">Sort: Contests</option>
            <option value="username">Sort: Handle</option>
          </select>

          <button
            type="button"
            onClick={() => {
              setSortOrder((prev) => (prev === "asc" ? "desc" : "asc"));
              setPage(1);
            }}
            title={`Order: ${sortOrder.toUpperCase()}`}
            className="inline-flex items-center gap-1 bg-slate-900 hover:bg-slate-800 border border-slate-700 rounded-lg px-2.5 py-1.5 text-xs text-slate-200 transition"
          >
            <ArrowUpDown size={13} />
            <span className="uppercase font-mono">{sortOrder}</span>
          </button>
        </div>
      </div>

      {/* Error State */}
      {error && (
        <div className="cp-card p-4 border-red-500/40 bg-red-950/20 flex items-center justify-between gap-4 text-xs text-red-200">
          <div className="flex items-center gap-2">
            <AlertCircle size={16} className="text-red-400 shrink-0" />
            <span>{error}</span>
          </div>
          <button
            type="button"
            onClick={() => setReloadTick((t) => t + 1)}
            className="px-3 py-1 bg-red-600 hover:bg-red-500 text-white rounded font-semibold transition shrink-0"
          >
            Retry
          </button>
        </div>
      )}

      {/* Modern High-Density Table */}
      <div className="cp-card overflow-hidden">
        <div className="overflow-x-auto">
          <table className="cp-table">
            <thead>
              <tr>
                <th className="w-16 text-center">Rank</th>
                <th>Coder Handle</th>
                <th>Country &amp; Affiliation</th>
                <th className="text-center">Current Rating</th>
                <th className="text-center">Last Change</th>
                <th className="text-center">Max Rating</th>
                <th className="text-center">Problems Solved</th>
                <th className="text-right">Contests</th>
              </tr>
            </thead>
            <tbody>
              {loading && (
                <tr>
                  <td colSpan={8} className="text-center py-10 text-xs text-slate-400 font-mono">
                    Loading rankings...
                  </td>
                </tr>
              )}

              {!loading && !error && users.length === 0 && (
                <tr>
                  <td colSpan={8} className="text-center py-10 text-xs text-slate-400">
                    No users match the selected filters.
                  </td>
                </tr>
              )}

              {!loading &&
                users.map((u) => (
                  <tr
                    key={u.id}
                    className={
                      currentUsername && u.username.toLowerCase() === currentUsername.toLowerCase()
                        ? "bg-blue-950/20"
                        : ""
                    }
                  >
                    <td className="text-center font-mono font-bold text-slate-400">
                      {u.globalRank === 1
                        ? "🥇 1"
                        : u.globalRank === 2
                          ? "🥈 2"
                          : u.globalRank === 3
                            ? "🥉 3"
                            : u.globalRank}
                    </td>

                    <td>
                      <Link
                        to={`/profile/${u.username}`}
                        className={`font-bold hover:underline ${getRatingColor(u.rating)}`}
                      >
                        {u.username}
                      </Link>
                      {u.displayName && (
                        <span className="text-[11px] text-slate-500 ml-2">({u.displayName})</span>
                      )}
                      {u.rankTitle && (
                        <span className="ml-2 text-[10px] px-1.5 py-0.5 rounded bg-slate-800 text-slate-400 border border-slate-700/80">
                          {u.rankTitle}
                        </span>
                      )}
                    </td>

                    <td className="text-xs text-slate-400">
                      <span className="inline-flex items-center gap-1.5">
                        <span>{getCountryFlag(u.country)}</span>
                        <span>{u.country ? getCountryName(u.country) : "International"}</span>
                      </span>
                      {u.university && <span className="text-slate-500"> • {u.university}</span>}
                    </td>

                    <td className="text-center font-mono font-bold text-sm">
                      <span className={getRatingColor(u.rating)}>{u.rating}</span>
                    </td>

                    <td className="text-center">
                      <button
                        type="button"
                        onClick={() => handleOpenHistory(u.username)}
                        title="View contest rating history"
                        className="inline-flex items-center gap-1 px-2 py-0.5 rounded hover:bg-slate-800 transition"
                      >
                        {renderRatingDelta(u.lastRatingChange)}
                        <History size={11} className="text-slate-500" />
                      </button>
                    </td>

                    <td className="text-center font-mono text-xs text-slate-400">{u.maxRating}</td>

                    <td className="text-center font-mono text-xs text-slate-200">
                      {u.problemsSolved?.toLocaleString()}
                    </td>

                    <td className="text-right font-mono text-xs text-slate-300">
                      {u.contestsParticipated} rounds
                    </td>
                  </tr>
                ))}
            </tbody>
          </table>
        </div>

        {/* Pagination Bar */}
        <div className="px-4 py-3 border-t border-slate-800 flex flex-col sm:flex-row items-center justify-between gap-3 text-xs text-slate-400">
          <div className="font-mono">
            Showing <span className="text-slate-200">{startIndex}</span>–
            <span className="text-slate-200">{endIndex}</span> of{" "}
            <span className="text-slate-200">{pagination.total}</span> ranked users
          </div>

          <div className="flex items-center gap-2">
            <button
              type="button"
              disabled={loading || page <= 1}
              onClick={() => setPage((p) => Math.max(1, p - 1))}
              className="inline-flex items-center gap-1 px-2.5 py-1 rounded bg-slate-900 border border-slate-700 text-slate-200 hover:bg-slate-800 disabled:opacity-40 disabled:cursor-not-allowed transition"
            >
              <ChevronLeft size={14} />
              <span>Prev</span>
            </button>
            <span className="font-mono px-2">
              Page <span className="text-slate-200">{pagination.page}</span> /{" "}
              <span className="text-slate-200">{totalPages}</span>
            </span>
            <button
              type="button"
              disabled={loading || page >= totalPages || pagination.total === 0}
              onClick={() => setPage((p) => Math.min(totalPages, p + 1))}
              className="inline-flex items-center gap-1 px-2.5 py-1 rounded bg-slate-900 border border-slate-700 text-slate-200 hover:bg-slate-800 disabled:opacity-40 disabled:cursor-not-allowed transition"
            >
              <span>Next</span>
              <ChevronRight size={14} />
            </button>
          </div>
        </div>
      </div>

      {/* Rating History Modal */}
      {historyModal.open && (
        <div
          className="fixed inset-0 z-50 bg-black/70 flex items-center justify-center p-4"
          role="dialog"
          aria-modal="true"
        >
          <div className="cp-card max-w-2xl w-full p-5 space-y-4 border border-slate-700 bg-slate-950">
            <div className="flex items-center justify-between border-b border-slate-800 pb-3">
              <div>
                <h2 className="text-base font-bold text-white">
                  {historyModal.data?.username || "Rating History"}
                </h2>
                {historyModal.data && (
                  <p className="text-xs text-slate-400">
                    Rank #{historyModal.data.globalRank} • {historyModal.data.rankTitle} (
                    {historyModal.data.rating}, Max {historyModal.data.maxRating})
                  </p>
                )}
              </div>
              <button
                type="button"
                aria-label="Close rating history"
                onClick={() => setHistoryModal({ open: false, loading: false, error: null, data: null })}
                className="p-1.5 rounded-md text-slate-400 hover:text-white hover:bg-slate-800 transition"
              >
                <X size={16} />
              </button>
            </div>

            {historyModal.loading && (
              <div className="py-8 text-center text-xs text-slate-400 font-mono">
                Loading rating history...
              </div>
            )}

            {historyModal.error && (
              <div className="py-4 text-center text-xs text-red-400">{historyModal.error}</div>
            )}

            {!historyModal.loading && !historyModal.error && historyModal.data && (
              <div className="max-h-72 overflow-y-auto">
                {historyModal.data.ratingHistory.length === 0 ? (
                  <p className="py-6 text-center text-xs text-slate-400">
                    No rated contest history recorded yet.
                  </p>
                ) : (
                  <table className="cp-table">
                    <thead>
                      <tr>
                        <th>Contest</th>
                        <th className="text-center">Date</th>
                        <th className="text-center">Rank</th>
                        <th className="text-center">Rating</th>
                        <th className="text-right">Change</th>
                      </tr>
                    </thead>
                    <tbody>
                      {historyModal.data.ratingHistory.map((item) => (
                        <tr key={item.contestId}>
                          <td>
                            <div className="font-semibold text-slate-200 text-xs">
                              {item.contestName}
                            </div>
                            <div className="text-[10px] font-mono text-slate-500">
                              {item.contestCode}
                            </div>
                          </td>
                          <td className="text-center font-mono text-xs text-slate-400">
                            {item.date}
                          </td>
                          <td className="text-center font-mono text-xs text-slate-300">
                            #{item.rank}
                          </td>
                          <td className="text-center font-mono text-xs text-slate-200">
                            {item.oldRating} → {item.newRating}
                          </td>
                          <td className="text-right">{renderRatingDelta(item.change)}</td>
                        </tr>
                      ))}
                    </tbody>
                  </table>
                )}
              </div>
            )}
          </div>
        </div>
      )}
    </div>
  );
}
