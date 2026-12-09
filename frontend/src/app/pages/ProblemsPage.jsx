import React, { useEffect, useState } from "react";
import { Link } from "@/app/router-compat";
import api from "../services/api";
import { useApp } from "../context/AppContext";
import { getRatingColor } from "../utils/helpers";
import {
  Search,
  CheckCircle,
  Clock,
  ArrowUpDown,
  ChevronLeft,
  ChevronRight,
  AlertCircle,
} from "lucide-react";

const PAGE_LIMIT = 20;

export default function ProblemsPage() {
  const { currentUser } = useApp();
  const viewerUsername = currentUser?.username || "";

  const [searchInput, setSearchInput] = useState("");
  const [search, setSearch] = useState("");
  const [selectedTag, setSelectedTag] = useState("All");
  const [selectedDifficulty, setSelectedDifficulty] = useState("All");
  const [selectedStatus, setSelectedStatus] = useState("All");
  const [sortBy, setSortBy] = useState("code");
  const [sortOrder, setSortOrder] = useState("asc");
  const [page, setPage] = useState(1);

  const [tags, setTags] = useState([]);
  const [problems, setProblems] = useState([]);
  const [pagination, setPagination] = useState({
    page: 1,
    limit: PAGE_LIMIT,
    total: 0,
    total_pages: 0,
  });
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);
  const [reloadTick, setReloadTick] = useState(0);

  // Debounce search input slightly so fast typing does not flood the API.
  useEffect(() => {
    const timer = setTimeout(() => {
      setSearch(searchInput);
      setPage(1);
    }, 200);
    return () => clearTimeout(timer);
  }, [searchInput]);

  useEffect(() => {
    const controller = new AbortController();
    api
      .getTags({ signal: controller.signal })
      .then((items) => {
        setTags(items);
      })
      .catch((err) => {
        if (err.name !== "AbortError") {
          setTags([]);
        }
      });
    return () => controller.abort();
  }, []);

  useEffect(() => {
    const controller = new AbortController();
    setLoading(true);
    setError(null);

    api
      .getProblems(
        {
          page,
          limit: PAGE_LIMIT,
          search,
          difficulty: selectedDifficulty,
          tag: selectedTag,
          user: viewerUsername,
          userStatus: selectedStatus,
          sort: sortBy,
          order: sortOrder,
        },
        { signal: controller.signal },
      )
      .then((res) => {
        setProblems(res.items);
        setPagination(res.pagination);
        setLoading(false);
      })
      .catch((err) => {
        if (err.name === "AbortError") return;
        setError(err.message || "Failed to load problems from server.");
        setLoading(false);
      });

    return () => controller.abort();
  }, [
    page,
    search,
    selectedTag,
    selectedDifficulty,
    selectedStatus,
    sortBy,
    sortOrder,
    viewerUsername,
    reloadTick,
  ]);

  const handleTagSelect = (tag) => {
    setSelectedTag(tag);
    setPage(1);
  };

  const handleDifficultyChange = (value) => {
    setSelectedDifficulty(value);
    setPage(1);
  };

  const handleStatusChange = (value) => {
    setSelectedStatus(value);
    setPage(1);
  };

  const handleSortChange = (nextSort) => {
    setSortBy(nextSort);
    setSortOrder(
      nextSort === "accepted" ||
        nextSort === "submissions" ||
        nextSort === "acceptance" ||
        nextSort === "newest"
        ? "desc"
        : "asc",
    );
    setPage(1);
  };

  const toggleSortOrder = () => {
    setSortOrder((prev) => (prev === "asc" ? "desc" : "asc"));
    setPage(1);
  };

  const totalPages = Math.max(1, pagination.total_pages || 1);
  const startIndex = pagination.total === 0 ? 0 : (pagination.page - 1) * pagination.limit + 1;
  const endIndex = Math.min(pagination.total, pagination.page * pagination.limit);

  return (
    <div className="max-w-7xl mx-auto px-4 py-8 space-y-6">
      {/* Page Title & Search Bar */}
      <div className="flex flex-col lg:flex-row lg:items-center justify-between gap-4 border-b border-slate-800 pb-5">
        <div>
          <h1 className="text-2xl font-bold text-white tracking-tight">Problem Archive</h1>
          <p className="text-xs text-slate-400 mt-1">
            Curated archive of competitive programming challenges categorized by algorithmic tags
            and rating tiers.
          </p>
        </div>

        {/* Filter controls */}
        <div className="flex flex-wrap items-center gap-2">
          <div className="relative">
            <Search size={14} className="absolute left-3 top-2.5 text-slate-500" />
            <input
              type="text"
              placeholder="Search problem or ID..."
              value={searchInput}
              onChange={(e) => setSearchInput(e.target.value)}
              className="bg-slate-900 border border-slate-700 rounded-lg pl-8 pr-3 py-1.5 text-xs text-slate-200 placeholder-slate-500 focus:outline-none focus:border-blue-500"
            />
          </div>

          <select
            aria-label="Difficulty filter"
            value={selectedDifficulty}
            onChange={(e) => handleDifficultyChange(e.target.value)}
            className="bg-slate-900 border border-slate-700 rounded-lg px-3 py-1.5 text-xs text-slate-200 focus:outline-none focus:border-blue-500"
          >
            <option value="All">All Tiers</option>
            <option value="easy">Easy (800-1400)</option>
            <option value="medium">Medium (1400-2000)</option>
            <option value="hard">Hard (2000+)</option>
          </select>

          <select
            aria-label="Problem status filter"
            value={selectedStatus}
            onChange={(e) => handleStatusChange(e.target.value)}
            className="bg-slate-900 border border-slate-700 rounded-lg px-3 py-1.5 text-xs text-slate-200 focus:outline-none focus:border-blue-500"
          >
            <option value="All">All Status</option>
            <option value="solved">Solved</option>
            <option value="attempted">Attempted</option>
            <option value="unsolved">Unsolved</option>
          </select>

          <select
            aria-label="Sort problems"
            value={sortBy}
            onChange={(e) => handleSortChange(e.target.value)}
            className="bg-slate-900 border border-slate-700 rounded-lg px-3 py-1.5 text-xs text-slate-200 focus:outline-none focus:border-blue-500"
          >
            <option value="code">Sort: ID</option>
            <option value="rating">Sort: Rating</option>
            <option value="accepted">Sort: Accepted</option>
            <option value="submissions">Sort: Submissions</option>
            <option value="acceptance">Sort: Acceptance %</option>
            <option value="newest">Sort: Newest</option>
          </select>

          <button
            type="button"
            onClick={toggleSortOrder}
            title={`Order: ${sortOrder.toUpperCase()}`}
            className="inline-flex items-center gap-1 bg-slate-900 hover:bg-slate-800 border border-slate-700 rounded-lg px-2.5 py-1.5 text-xs text-slate-200 transition"
          >
            <ArrowUpDown size={13} />
            <span className="uppercase font-mono">{sortOrder}</span>
          </button>
        </div>
      </div>

      {/* Filter Tag Pills */}
      <div className="flex flex-wrap items-center gap-1.5 text-xs">
        <span className="text-xs text-slate-400 font-mono mr-1">Filter Tags:</span>
        <button
          type="button"
          onClick={() => handleTagSelect("All")}
          className={`px-2.5 py-1 rounded-md text-xs font-medium transition ${
            selectedTag === "All"
              ? "bg-blue-600 text-white shadow-sm"
              : "bg-slate-900 hover:bg-slate-800 text-slate-300 border border-slate-700/80"
          }`}
        >
          All
        </button>
        {tags.map((tag) => {
          const name = typeof tag === "string" ? tag : tag.tag_name;
          const count = typeof tag === "object" ? tag.problem_count : null;
          return (
            <button
              type="button"
              key={name}
              onClick={() => handleTagSelect(name)}
              className={`px-2.5 py-1 rounded-md text-xs font-medium transition ${
                selectedTag === name
                  ? "bg-blue-600 text-white shadow-sm"
                  : "bg-slate-900 hover:bg-slate-800 text-slate-300 border border-slate-700/80"
              }`}
            >
              {name}
              {count !== null && <span className="ml-1 text-[10px] opacity-70">({count})</span>}
            </button>
          );
        })}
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

      {/* Sleek Modern Problem Table */}
      <div className="cp-card overflow-hidden">
        <div className="overflow-x-auto">
          <table className="cp-table">
            <thead>
              <tr>
                <th className="w-24 text-center">ID</th>
                <th>Problem Title</th>
                <th className="w-28 text-center">Rating Tier</th>
                <th>Tags</th>
                <th className="w-36 text-center">Submissions</th>
                <th className="w-24 text-right">Action</th>
              </tr>
            </thead>
            <tbody>
              {loading && (
                <tr>
                  <td colSpan={6} className="text-center py-10 text-xs text-slate-400 font-mono">
                    Loading problems...
                  </td>
                </tr>
              )}

              {!loading && !error && problems.length === 0 && (
                <tr>
                  <td colSpan={6} className="text-center py-10 text-xs text-slate-400">
                    No problems match the current search or filters.
                  </td>
                </tr>
              )}

              {!loading &&
                problems.map((prob) => (
                  <tr
                    key={prob.id}
                    className={prob.userStatus === "solved" ? "bg-emerald-950/10" : ""}
                  >
                    <td className="text-center font-mono font-bold text-blue-400">
                      <span className="inline-flex items-center gap-1.5">
                        {prob.userStatus === "solved" && (
                          <CheckCircle
                            size={13}
                            className="text-emerald-400 shrink-0"
                            title="Solved"
                          />
                        )}
                        {prob.userStatus === "attempted" && (
                          <Clock size={13} className="text-amber-400 shrink-0" title="Attempted" />
                        )}
                        <span>{prob.id}</span>
                      </span>
                    </td>

                    <td>
                      <Link
                        to={`/problems/${prob.id}`}
                        className="font-semibold text-white hover:text-blue-400 block transition"
                      >
                        {prob.title}
                      </Link>
                      <span className="text-[11px] text-slate-400 line-clamp-1 mt-0.5">
                        {prob.statement}
                      </span>
                    </td>

                    <td className="text-center font-mono font-bold text-sm">
                      <span className={getRatingColor(prob.rating)}>
                        {prob.rating || "Unrated"}
                      </span>
                    </td>

                    <td>
                      <div className="flex flex-wrap gap-1 text-[11px]">
                        {prob.tags.map((t) => (
                          <span
                            key={t}
                            onClick={() => handleTagSelect(t)}
                            className="cursor-pointer text-slate-300 bg-slate-800/80 hover:bg-slate-700 px-2 py-0.5 rounded border border-slate-700 text-[10px] font-mono transition"
                          >
                            {t}
                          </span>
                        ))}
                      </div>
                    </td>

                    <td className="text-center text-xs font-mono text-slate-300">
                      <span>{prob.accepted?.toLocaleString()}</span>
                      <span className="text-slate-500 text-[10px] block">
                        / {prob.submissions?.toLocaleString()}
                      </span>
                    </td>

                    <td className="text-right">
                      <Link
                        to={`/problems/${prob.id}`}
                        className="px-3 py-1.5 bg-blue-600 hover:bg-blue-500 text-white rounded-md text-xs font-semibold shadow-sm transition inline-block"
                      >
                        Solve
                      </Link>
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
            <span className="text-slate-200">{pagination.total}</span> problems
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
    </div>
  );
}
