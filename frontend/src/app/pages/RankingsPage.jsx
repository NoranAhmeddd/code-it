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
    <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-8 space-y-6">
      {/* Title & Filter Bar */}
      <div className="flex flex-col lg:flex-row lg:items-end justify-between gap-4 pb-2">
        <div>
          <span className="lum-chip lum-chip-water font-mono text-[10px] uppercase tracking-widest mb-2">
            Telemetry · Global Leaderboard
          </span>
          <h1
            className="lum-display text-3xl sm:text-4xl font-bold"
            style={{ color: "var(--lum-ink)" }}
          >
            Global Rating Standings
          </h1>
          <p className="text-xs sm:text-sm mt-1" style={{ color: "var(--lum-ink-muted)" }}>
            Official Elo competitive programming leaderboard updated after each rated round.
          </p>
        </div>

        <div className="flex flex-wrap items-center gap-2">
          <div className="relative">
            <Search
              size={14}
              className="absolute left-3.5 top-1/2 -translate-y-1/2 text-[#757870]"
            />
            <input
              type="text"
              placeholder="Search handle..."
              value={searchInput}
              onChange={(e) => setSearchInput(e.target.value)}
              className="arena-input rounded-full pl-9 pr-3.5 py-2 text-xs w-44 sm:w-52"
            />
          </div>

          <select
            aria-label="Country filter"
            value={countryFilter}
            onChange={(e) => {
              setCountryFilter(e.target.value);
              setPage(1);
            }}
            className="arena-select rounded-full px-3.5 py-2 text-xs"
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
            className="arena-select rounded-full px-3.5 py-2 text-xs"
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
            className="arena-select rounded-full px-3.5 py-2 text-xs"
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
            className="arena-btn-secondary px-3.5 py-2 text-xs"
          >
            <ArrowUpDown size={13} />
            <span className="uppercase font-mono">{sortOrder}</span>
          </button>
        </div>
      </div>

      {/* Error State */}
      {error && (
        <div className="cp-card p-4 border-[#e3beba] bg-[#ffdad6] flex items-center justify-between gap-4 text-xs text-[#5b403d]">
          <div className="flex items-center gap-2">
            <AlertCircle size={16} className="text-[#ba1a1a] shrink-0" />
            <span>{error}</span>
          </div>
          <button
            type="button"
            onClick={() => setReloadTick((t) => t + 1)}
            className="cursor-pointer px-3.5 py-1.5 bg-[#755754] hover:bg-[#5b403d] text-white rounded-full font-semibold transition shrink-0"
          >
            Retry
          </button>
        </div>
      )}

      {/* Top-3 Podium Bento Showcase */}
      {!loading &&
        !error &&
        page === 1 &&
        sortBy === "rating" &&
        !search &&
        countryFilter === "All" &&
        tierFilter === "All" &&
        users.length >= 3 && (
          <div className="grid grid-cols-1 md:grid-cols-3 gap-4 lum-stagger">
            {[users[1], users[0], users[2]].map((u, idx) => {
              const isFirst = idx === 1;
              return (
                <div
                  key={u.id}
                  className={`lum-card-elevated p-6 flex flex-col justify-between gap-4 ${
                    isFirst ? "md:-translate-y-2" : ""
                  }`}
                  style={
                    isFirst
                      ? {
                          background:
                            "linear-gradient(150deg, var(--lum-primary-fixed) 0%, var(--lum-surface-card) 68%)",
                        }
                      : undefined
                  }
                >
                  <div className="flex items-center justify-between">
                    <span
                      className={`lum-chip font-mono text-[11px] font-bold ${
                        isFirst ? "lum-chip-energy" : "lum-chip-water"
                      }`}
                    >
                      #{u.globalRank}
                    </span>
                    <span
                      className="text-[11px] font-mono"
                      style={{ color: "var(--lum-ink-muted)" }}
                    >
                      {getCountryFlag(u.country)} {u.country ? getCountryName(u.country) : "Intl"}
                    </span>
                  </div>
                  <div>
                    <Link
                      to={`/profile/${u.username}`}
                      className={`lum-display text-2xl font-bold hover:underline block ${getRatingColor(u.rating)}`}
                    >
                      {u.username}
                    </Link>
                    <div className="text-xs mt-0.5" style={{ color: "var(--lum-ink-muted)" }}>
                      {u.rankTitle || u.displayName}
                    </div>
                  </div>
                  <div className="flex items-end justify-between">
                    <div className={`lum-display lum-tabular text-3xl font-bold ${getRatingColor(u.rating)}`}>
                      {u.rating}
                    </div>
                    <span
                      className="text-xs font-mono lum-tabular"
                      style={{ color: "var(--lum-ink-muted)" }}
                    >
                      {u.problemsSolved?.toLocaleString()} solved
                    </span>
                  </div>
                </div>
              );
            })}
          </div>
        )}

      {/* Table */}
      <div className="lum-card overflow-hidden">
        <div className="overflow-x-auto">
          <table className="cp-table">
            <thead>
              <tr>
                <th className="w-16 text-center">Rank</th>
                <th className="text-left">Coder Handle</th>
                <th className="text-left">Country &amp; Affiliation</th>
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
                  <td colSpan={8} className="text-center py-12 text-xs text-[#656960] font-mono">
                    Loading rankings...
                  </td>
                </tr>
              )}

              {!loading && !error && users.length === 0 && (
                <tr>
                  <td colSpan={8} className="text-center py-12 text-xs text-[#656960]">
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
                        ? "bg-[#d9e7cd]/45"
                        : ""
                    }
                  >
                    <td className="text-center font-mono arena-tabular font-bold text-[#444841]">
                      {u.globalRank === 1 ? (
                        <span className="text-amber-800">#1</span>
                      ) : u.globalRank === 2 ? (
                        <span className="text-[#444841]">#2</span>
                      ) : u.globalRank === 3 ? (
                        <span className="text-[#755754]">#3</span>
                      ) : (
                        u.globalRank
                      )}
                    </td>

                    <td>
                      <Link
                        to={`/profile/${u.username}`}
                        className={`font-semibold hover:underline ${getRatingColor(u.rating)}`}
                      >
                        {u.username}
                      </Link>
                      {u.displayName && (
                        <span className="text-xs text-[#656960] ml-2">({u.displayName})</span>
                      )}
                      {u.rankTitle && (
                        <span className="ml-2 text-[10px] font-mono px-2 py-0.5 rounded-full bg-white text-[#444841] border border-[#c5c8be]/70">
                          {u.rankTitle}
                        </span>
                      )}
                    </td>

                    <td className="text-xs text-[#444841]">
                      <span className="inline-flex items-center gap-1.5">
                        <span>{getCountryFlag(u.country)}</span>
                        <span>{u.country ? getCountryName(u.country) : "International"}</span>
                      </span>
                      {u.university && <span className="text-[#656960]"> • {u.university}</span>}
                    </td>

                    <td className="text-center font-mono arena-tabular font-bold text-sm">
                      <span className={getRatingColor(u.rating)}>{u.rating}</span>
                    </td>

                    <td className="text-center">
                      <button
                        type="button"
                        onClick={() => handleOpenHistory(u.username)}
                        title="View contest rating history"
                        className="cursor-pointer inline-flex items-center gap-1 px-2.5 py-1 rounded-full hover:bg-[#e7e9e2] transition"
                      >
                        {renderRatingDelta(u.lastRatingChange)}
                        <History size={11} className="text-[#656960]" />
                      </button>
                    </td>

                    <td className="text-center font-mono arena-tabular text-xs text-[#656960]">
                      {u.maxRating}
                    </td>

                    <td className="text-center font-mono arena-tabular text-xs text-[#191c18]">
                      {u.problemsSolved?.toLocaleString()}
                    </td>

                    <td className="text-right font-mono arena-tabular text-xs text-[#444841]">
                      {u.contestsParticipated} rounds
                    </td>
                  </tr>
                ))}
            </tbody>
          </table>
        </div>

        {/* Pagination Bar */}
        <div className="px-5 py-3.5 bg-[#ecefe8] border-t border-[#c5c8be]/55 flex flex-col sm:flex-row items-center justify-between gap-3 text-xs text-[#444841]">
          <div className="font-mono arena-tabular">
            Showing <span className="font-semibold text-[#191c18]">{startIndex}</span>–
            <span className="font-semibold text-[#191c18]">{endIndex}</span> of{" "}
            <span className="font-semibold text-[#191c18]">{pagination.total}</span> ranked users
          </div>

          <div className="flex items-center gap-2">
            <button
              type="button"
              disabled={loading || page <= 1}
              onClick={() => setPage((p) => Math.max(1, p - 1))}
              className="arena-btn-secondary px-3.5 py-1.5 text-xs disabled:opacity-40 disabled:cursor-not-allowed"
            >
              <ChevronLeft size={14} />
              <span>Prev</span>
            </button>
            <span className="font-mono arena-tabular px-2">
              Page <span className="font-semibold text-[#191c18]">{pagination.page}</span> /{" "}
              <span className="font-semibold text-[#191c18]">{totalPages}</span>
            </span>
            <button
              type="button"
              disabled={loading || page >= totalPages || pagination.total === 0}
              onClick={() => setPage((p) => Math.min(totalPages, p + 1))}
              className="arena-btn-secondary px-3.5 py-1.5 text-xs disabled:opacity-40 disabled:cursor-not-allowed"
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
          className="fixed inset-0 z-50 bg-[#191c18]/45 backdrop-blur-sm flex items-center justify-center p-4"
          role="dialog"
          aria-modal="true"
        >
          <div className="cp-card-elevated max-w-2xl w-full p-6 space-y-4">
            <div className="flex items-center justify-between border-b border-[#c5c8be]/50 pb-3">
              <div>
                <h2 className="arena-display text-xl font-bold text-[#191c18]">
                  {historyModal.data?.username || "Rating History"}
                </h2>
                {historyModal.data && (
                  <p className="text-xs text-[#656960] font-mono arena-tabular mt-0.5">
                    Rank #{historyModal.data.globalRank} • {historyModal.data.rankTitle} (
                    {historyModal.data.rating}, Max {historyModal.data.maxRating})
                  </p>
                )}
              </div>
              <button
                type="button"
                aria-label="Close rating history"
                onClick={() =>
                  setHistoryModal({ open: false, loading: false, error: null, data: null })
                }
                className="cursor-pointer p-2 rounded-full text-[#656960] hover:text-[#191c18] hover:bg-[#e7e9e2] transition"
              >
                <X size={16} />
              </button>
            </div>

            {historyModal.loading && (
              <div className="py-8 text-center text-xs text-[#656960] font-mono">
                Loading rating history...
              </div>
            )}

            {historyModal.error && (
              <div className="py-4 text-center text-xs text-[#ba1a1a]">{historyModal.error}</div>
            )}

            {!historyModal.loading && !historyModal.error && historyModal.data && (
              <div className="max-h-72 overflow-y-auto rounded-xl border border-[#c5c8be]/55">
                {historyModal.data.ratingHistory.length === 0 ? (
                  <p className="py-8 text-center text-xs text-[#656960]">
                    No rated contest history recorded yet.
                  </p>
                ) : (
                  <table className="cp-table">
                    <thead>
                      <tr>
                        <th className="text-left">Contest</th>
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
                            <div className="font-semibold text-[#191c18] text-xs">
                              {item.contestName}
                            </div>
                            <div className="text-[10px] font-mono text-[#656960]">
                              {item.contestCode}
                            </div>
                          </td>
                          <td className="text-center font-mono arena-tabular text-xs text-[#656960]">
                            {item.date}
                          </td>
                          <td className="text-center font-mono arena-tabular text-xs text-[#191c18]">
                            #{item.rank}
                          </td>
                          <td className="text-center font-mono arena-tabular text-xs text-[#191c18]">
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
