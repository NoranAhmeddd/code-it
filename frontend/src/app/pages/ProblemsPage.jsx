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
    <div className="w-full py-2 sm:py-4 flex flex-col lg:flex-row gap-6 items-start">
      {/* Left Sticky Filter Rail */}
      <aside className="w-full lg:w-72 shrink-0 lum-card-elevated p-5 space-y-5 lg:sticky lg:top-24">
        <div>
          <span className="lum-chip lum-chip-energy font-mono text-[10px] uppercase tracking-widest mb-2">
            Energy · Archive
          </span>
          <h1
            className="lum-display text-2xl font-bold"
            style={{ color: "var(--lum-ink)" }}
          >
            Problem Archive
          </h1>
          <p className="text-xs mt-1" style={{ color: "var(--lum-ink-muted)" }}>
            Filter by difficulty, status, or algorithmic tag.
          </p>
        </div>

        <div className="space-y-3">
          <div className="relative">
            <Search
              size={14}
              className="absolute left-3.5 top-1/2 -translate-y-1/2"
              style={{ color: "var(--lum-ink-subtle)" }}
            />
            <input
              type="text"
              placeholder="Search problem or ID..."
              value={searchInput}
              onChange={(e) => setSearchInput(e.target.value)}
              className="lum-input w-full pl-9 pr-3 py-2 text-xs"
            />
          </div>

          <select
            aria-label="Difficulty filter"
            value={selectedDifficulty}
            onChange={(e) => handleDifficultyChange(e.target.value)}
            className="lum-select w-full px-3 py-2 text-xs"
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
            className="lum-select w-full px-3 py-2 text-xs"
          >
            <option value="All">All Status</option>
            <option value="solved">Solved</option>
            <option value="attempted">Attempted</option>
            <option value="unsolved">Unsolved</option>
          </select>

          <div className="flex gap-2">
            <select
              aria-label="Sort problems"
              value={sortBy}
              onChange={(e) => handleSortChange(e.target.value)}
              className="lum-select flex-1 px-3 py-2 text-xs"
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
              className="lum-btn-secondary px-3 py-2 text-xs shrink-0"
            >
              <ArrowUpDown size={13} />
              <span className="uppercase font-mono">{sortOrder}</span>
            </button>
          </div>
        </div>

        {/* Tag Filter Stack */}
        <div className="space-y-2 pt-2 border-t" style={{ borderColor: "var(--lum-ghost-border)" }}>
          <div
            className="text-[11px] font-bold uppercase tracking-widest"
            style={{ color: "var(--lum-ink-muted)" }}
          >
            Algorithmic Tags
          </div>
          <div className="flex flex-wrap gap-1.5 max-h-56 overflow-y-auto pr-1">
            <button
              type="button"
              onClick={() => handleTagSelect("All")}
              className={`cursor-pointer px-3 py-1 rounded-full text-xs font-semibold transition ${
                selectedTag === "All" ? "lum-btn-energy !rounded-full" : "lum-chip"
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
                  className={`cursor-pointer px-3 py-1 rounded-full text-xs font-semibold transition ${
                    selectedTag === name ? "lum-btn-energy !rounded-full" : "lum-chip"
                  }`}
                >
                  {name}
                  {count !== null && (
                    <span className="ml-1 font-mono lum-tabular text-[10px] opacity-75">
                      ({count})
                    </span>
                  )}
                </button>
              );
            })}
          </div>
        </div>
      </aside>

      {/* Right Workspace Problem Stream */}
      <div className="flex-1 min-w-0 space-y-4 w-full">
        {error && (
          <div
            className="lum-card p-4 flex items-center justify-between gap-4 text-xs"
            style={{ backgroundColor: "var(--lum-danger-bg)", color: "var(--lum-danger)" }}
          >
            <div className="flex items-center gap-2">
              <AlertCircle size={16} className="shrink-0" />
              <span>{error}</span>
            </div>
            <button
              type="button"
              onClick={() => setReloadTick((t) => t + 1)}
              className="lum-btn-energy px-3.5 py-1.5 text-xs shrink-0"
            >
              Retry
            </button>
          </div>
        )}

        <div className="lum-card overflow-hidden">
          <div className="overflow-x-auto">
            <table className="lum-table">
              <thead>
                <tr>
                  <th className="w-24 text-center">ID</th>
                  <th className="text-left">Problem Title</th>
                  <th className="w-28 text-center">Rating Tier</th>
                  <th className="text-left">Tags</th>
                  <th className="w-36 text-center">Submissions</th>
                  <th className="w-24 text-right">Action</th>
                </tr>
              </thead>
              <tbody>
                {loading && (
                  <tr>
                    <td
                      colSpan={6}
                      className="text-center py-12 text-xs font-mono"
                      style={{ color: "var(--lum-ink-muted)" }}
                    >
                      Loading problems...
                    </td>
                  </tr>
                )}

                {!loading && !error && problems.length === 0 && (
                  <tr>
                    <td
                      colSpan={6}
                      className="text-center py-12 text-xs"
                      style={{ color: "var(--lum-ink-muted)" }}
                    >
                      No problems match the current search or filters.
                    </td>
                  </tr>
                )}

                {!loading &&
                  problems.map((prob) => (
                    <tr
                      key={prob.id}
                      style={
                        prob.userStatus === "solved"
                          ? { backgroundColor: "var(--lum-primary-fixed)" }
                          : undefined
                      }
                    >
                      <td
                        className="text-center font-mono lum-tabular font-semibold"
                        style={{ color: "var(--lum-primary)" }}
                      >
                        <span className="inline-flex items-center gap-1.5">
                          {prob.userStatus === "solved" && (
                            <CheckCircle size={13} className="shrink-0" title="Solved" />
                          )}
                          {prob.userStatus === "attempted" && (
                            <Clock
                              size={13}
                              className="shrink-0"
                              style={{ color: "var(--lum-warning)" }}
                              title="Attempted"
                            />
                          )}
                          <span>{prob.id}</span>
                        </span>
                      </td>

                      <td>
                        <Link
                          to={`/problems/${prob.id}`}
                          className="font-semibold hover:underline block transition"
                          style={{ color: "var(--lum-ink)" }}
                        >
                          {prob.title}
                        </Link>
                        <span
                          className="text-xs line-clamp-1 mt-0.5"
                          style={{ color: "var(--lum-ink-muted)" }}
                        >
                          {prob.statement}
                        </span>
                      </td>

                      <td className="text-center font-mono lum-tabular lum-display font-bold text-sm">
                        <span className={getRatingColor(prob.rating)}>
                          {prob.rating || "Unrated"}
                        </span>
                      </td>

                      <td>
                        <div className="flex flex-wrap gap-1.5 text-[11px]">
                          {prob.tags.map((t) => (
                            <span
                              key={t}
                              onClick={() => handleTagSelect(t)}
                              className="cursor-pointer lum-chip font-mono text-[10px]"
                            >
                              {t}
                            </span>
                          ))}
                        </div>
                      </td>

                      <td className="text-center text-xs font-mono lum-tabular">
                        <span>{prob.accepted?.toLocaleString()}</span>
                        <span
                          className="text-[10px] block"
                          style={{ color: "var(--lum-ink-muted)" }}
                        >
                          / {prob.submissions?.toLocaleString()}
                        </span>
                      </td>

                      <td className="text-right">
                        <Link
                          to={`/problems/${prob.id}`}
                          className="lum-btn-energy px-3.5 py-1.5 text-xs"
                        >
                          Solve
                        </Link>
                      </td>
                    </tr>
                  ))}
              </tbody>
            </table>
          </div>

          <div
            className="px-5 py-3.5 flex flex-col sm:flex-row items-center justify-between gap-3 text-xs"
            style={{
              backgroundColor: "var(--lum-surface-container)",
              color: "var(--lum-ink-muted)",
            }}
          >
            <div className="font-mono lum-tabular">
              Showing <span style={{ color: "var(--lum-ink)" }}>{startIndex}</span>–
              <span style={{ color: "var(--lum-ink)" }}>{endIndex}</span> of{" "}
              <span style={{ color: "var(--lum-ink)" }}>{pagination.total}</span> problems
            </div>

            <div className="flex items-center gap-2">
              <button
                type="button"
                disabled={loading || page <= 1}
                onClick={() => setPage((p) => Math.max(1, p - 1))}
                className="lum-btn-secondary px-3.5 py-1.5 text-xs"
              >
                <ChevronLeft size={14} />
                <span>Prev</span>
              </button>
              <span className="font-mono lum-tabular px-2">
                Page <span style={{ color: "var(--lum-ink)" }}>{pagination.page}</span> /{" "}
                <span style={{ color: "var(--lum-ink)" }}>{totalPages}</span>
              </span>
              <button
                type="button"
                disabled={loading || page >= totalPages || pagination.total === 0}
                onClick={() => setPage((p) => Math.min(totalPages, p + 1))}
                className="lum-btn-secondary px-3.5 py-1.5 text-xs"
              >
                <span>Next</span>
                <ChevronRight size={14} />
              </button>
            </div>
          </div>
        </div>
      </div>
    </div>
  );
}
