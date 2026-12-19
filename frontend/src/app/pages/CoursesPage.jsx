import React, { useState } from "react";
import { Link } from "@/app/router-compat";
import mockData from "../data/mockData";
import LuminousRing from "../components/LuminousRing";
import {
  Search,
  BookOpen,
  Clock,
  Star,
  ChevronRight,
  Layers,
  GraduationCap,
} from "lucide-react";

export default function CoursesPage() {
  const [selectedCategory, setSelectedCategory] = useState("All");
  const [search, setSearch] = useState("");

  const categories = [
    "All",
    "Fundamentals",
    "Data Structures",
    "Graph Theory",
    "Dynamic Programming",
  ];

  const allCourses = mockData.courses || [];

  const filtered = allCourses.filter((c) => {
    if (selectedCategory !== "All" && c.category !== selectedCategory) return false;
    if (search && !c.title.toLowerCase().includes(search.toLowerCase())) return false;
    return true;
  });

  const isUnfiltered = selectedCategory === "All" && !search.trim();
  const featuredCourse = isUnfiltered && allCourses.length > 0 ? allCourses[0] : null;
  const catalogCourses = featuredCourse ? filtered.slice(1) : filtered;
  const totalLessons = allCourses.reduce((sum, c) => sum + (Number(c.totalLessons) || 0), 0);

  return (
    <div className="max-w-[1640px] mx-auto px-4 sm:px-6 lg:px-8 py-6 lg:py-8 space-y-6 lum-stagger">
      {/* Compact Water Flow Header */}
      <div className="flex flex-col sm:flex-row sm:items-end justify-between gap-4">
        <div>
          <span className="lum-chip lum-chip-water font-mono text-[10px] uppercase tracking-widest mb-2">
            Water · Academic LMS
          </span>
          <h1
            className="lum-display text-3xl sm:text-4xl font-bold"
            style={{ color: "var(--lum-ink)" }}
          >
            Course Catalog
          </h1>
          <p className="text-xs sm:text-sm mt-1" style={{ color: "var(--lum-ink-muted)" }}>
            Structured academic tracks spanning competitive programming, data structures, and
            algorithmic proofs.
          </p>
        </div>

        <div className="flex items-center gap-3 shrink-0">
          <div className="lum-card px-4 py-2.5 flex items-center gap-3">
            <BookOpen size={16} style={{ color: "var(--lum-secondary)" }} />
            <div>
              <div
                className="lum-display lum-tabular text-base font-bold leading-none"
                style={{ color: "var(--lum-ink)" }}
              >
                {allCourses.length}
              </div>
              <div className="text-[10px] uppercase tracking-wider" style={{ color: "var(--lum-ink-muted)" }}>
                Tracks
              </div>
            </div>
          </div>
          <div className="lum-card px-4 py-2.5 flex items-center gap-3">
            <Layers size={16} style={{ color: "var(--lum-primary)" }} />
            <div>
              <div
                className="lum-display lum-tabular text-base font-bold leading-none"
                style={{ color: "var(--lum-ink)" }}
              >
                {totalLessons}
              </div>
              <div className="text-[10px] uppercase tracking-wider" style={{ color: "var(--lum-ink-muted)" }}>
                Lessons
              </div>
            </div>
          </div>
        </div>
      </div>

      {/* Featured Course Hero Banner */}
      {featuredCourse && (
        <section className="lum-card-elevated relative overflow-hidden p-6 sm:p-8">
          <div
            className="pointer-events-none absolute -top-24 -right-24 w-72 h-72 rounded-full blur-3xl opacity-20"
            style={{ background: "var(--lum-secondary)" }}
          />
          <div className="relative grid grid-cols-1 lg:grid-cols-12 gap-6 items-center">
            <div className="lg:col-span-8 space-y-4">
              <div className="flex flex-wrap items-center gap-2">
                <span className="lum-chip lum-chip-water font-mono text-[10px] uppercase tracking-widest">
                  Featured Track
                </span>
                <span className="lum-chip font-mono text-[10px] uppercase">
                  {featuredCourse.category}
                </span>
                <span
                  className="capitalize font-mono text-[11px]"
                  style={{ color: "var(--lum-ink-muted)" }}
                >
                  {featuredCourse.difficulty}
                </span>
              </div>

              <h2
                className="lum-display text-2xl sm:text-3xl font-bold leading-tight"
                style={{ color: "var(--lum-ink)" }}
              >
                {featuredCourse.title}
              </h2>

              <p
                className="text-sm max-w-2xl leading-relaxed"
                style={{ color: "var(--lum-ink-muted)" }}
              >
                {featuredCourse.description}
              </p>

              <div className="flex flex-wrap items-center gap-4 pt-1">
                <Link
                  to={`/courses/${featuredCourse.id}`}
                  className="lum-btn-water px-5 py-2.5 text-xs font-semibold"
                >
                  <span>Explore Featured Syllabus</span>
                  <ChevronRight size={14} />
                </Link>
                <div
                  className="flex items-center gap-2 text-xs"
                  style={{ color: "var(--lum-ink-muted)" }}
                >
                  <GraduationCap size={15} style={{ color: "var(--lum-secondary)" }} />
                  <span>
                    Instructor:{" "}
                    <strong style={{ color: "var(--lum-ink)" }}>
                      {featuredCourse.instructor}
                    </strong>
                  </span>
                </div>
              </div>
            </div>

            <div className="lg:col-span-4 grid grid-cols-2 gap-3">
              <div
                className="col-span-2 rounded-2xl p-4 flex items-center justify-between gap-4"
                style={{ background: "var(--lum-surface-container)" }}
              >
                <div>
                  <div
                    className="text-[10px] font-mono uppercase tracking-widest"
                    style={{ color: "var(--lum-ink-muted)" }}
                  >
                    Student Rating
                  </div>
                  <div
                    className="lum-display lum-tabular text-2xl font-bold mt-1 flex items-center gap-1.5"
                    style={{ color: "var(--lum-ink)" }}
                  >
                    <Star size={18} fill="currentColor" style={{ color: "var(--lum-warning)" }} />
                    <span>{featuredCourse.rating}</span>
                    <span className="text-xs font-normal" style={{ color: "var(--lum-ink-muted)" }}>
                      / 5.0
                    </span>
                  </div>
                </div>
                <LuminousRing
                  value={Number(featuredCourse.rating) || 0}
                  max={5}
                  size={70}
                  stroke={7}
                  flow="water"
                  label={`${Math.round(((Number(featuredCourse.rating) || 0) / 5) * 100)}%`}
                  sublabel="score"
                />
              </div>

              <div
                className="rounded-2xl p-4"
                style={{ background: "var(--lum-surface-container)" }}
              >
                <div
                  className="text-[10px] font-mono uppercase tracking-widest"
                  style={{ color: "var(--lum-ink-muted)" }}
                >
                  Lessons
                </div>
                <div
                  className="lum-display lum-tabular text-xl font-bold mt-1"
                  style={{ color: "var(--lum-ink)" }}
                >
                  {featuredCourse.totalLessons}
                </div>
              </div>

              <div
                className="rounded-2xl p-4"
                style={{ background: "var(--lum-surface-container)" }}
              >
                <div
                  className="text-[10px] font-mono uppercase tracking-widest"
                  style={{ color: "var(--lum-ink-muted)" }}
                >
                  Duration
                </div>
                <div
                  className="lum-display lum-tabular text-xl font-bold mt-1"
                  style={{ color: "var(--lum-ink)" }}
                >
                  {featuredCourse.duration}
                </div>
              </div>
            </div>
          </div>
        </section>
      )}

      {/* Workspace Split: Left Sticky Category Rail + Right 2-Column Catalog Grid */}
      <div className="flex flex-col lg:flex-row gap-6 items-start">
        <aside className="w-full lg:w-64 shrink-0 lg:sticky lg:top-24 space-y-4">
          <div className="lum-card p-4 space-y-4">
            {/* Search Input */}
            <div className="space-y-1.5">
              <label
                htmlFor="course-search-input"
                className="block font-mono text-[10px] uppercase tracking-widest"
                style={{ color: "var(--lum-ink-muted)" }}
              >
                Search Catalog
              </label>
              <div className="relative">
                <Search
                  size={14}
                  className="absolute left-3.5 top-1/2 -translate-y-1/2"
                  style={{ color: "var(--lum-ink-subtle)" }}
                />
                <input
                  id="course-search-input"
                  type="text"
                  placeholder="Search course title..."
                  value={search}
                  onChange={(e) => setSearch(e.target.value)}
                  className="lum-input rounded-full w-full pl-9 pr-3.5 py-2 text-xs"
                />
              </div>
            </div>

            {/* Vertical Category Rail */}
            <div className="space-y-1.5">
              <div
                className="font-mono text-[10px] uppercase tracking-widest px-1"
                style={{ color: "var(--lum-ink-muted)" }}
              >
                Categories
              </div>
              <nav className="flex flex-row lg:flex-col flex-wrap gap-1.5" aria-label="Course categories">
                {categories.map((cat) => {
                  const count =
                    cat === "All"
                      ? allCourses.length
                      : allCourses.filter((c) => c.category === cat).length;
                  const active = selectedCategory === cat;
                  return (
                    <button
                      type="button"
                      key={cat}
                      onClick={() => setSelectedCategory(cat)}
                      className={`cursor-pointer px-3.5 py-2 rounded-xl text-xs font-semibold transition flex items-center justify-between gap-3 text-left ${
                        active ? "lum-btn-water !rounded-xl" : ""
                      }`}
                      style={
                        active
                          ? undefined
                          : {
                              background: "var(--lum-surface-container)",
                              color: "var(--lum-ink-muted)",
                            }
                      }
                    >
                      <span className="truncate">{cat}</span>
                      <span className="font-mono lum-tabular text-[10px] opacity-80">{count}</span>
                    </button>
                  );
                })}
              </nav>
            </div>
          </div>
        </aside>

        {/* Right 2-Column Catalog Grid */}
        <div className="flex-1 min-w-0 w-full">
          {catalogCourses.length > 0 ? (
            <div className="grid grid-cols-1 md:grid-cols-2 gap-5">
              {catalogCourses.map((course) => (
                <div
                  key={course.id}
                  className="lum-card-elevated flex flex-col justify-between p-6 space-y-5 hover:-translate-y-1"
                >
                  <div className="space-y-3">
                    <div className="flex items-center justify-between text-xs gap-2">
                      <span className="lum-chip lum-chip-water font-mono text-[10px] uppercase">
                        {course.category}
                      </span>
                      <span
                        className="capitalize font-mono text-[11px]"
                        style={{ color: "var(--lum-ink-muted)" }}
                      >
                        {course.difficulty}
                      </span>
                    </div>

                    <h2
                      className="lum-display text-lg font-bold leading-snug"
                      style={{ color: "var(--lum-ink)" }}
                    >
                      {course.title}
                    </h2>

                    <p
                      className="text-xs line-clamp-3 leading-relaxed"
                      style={{ color: "var(--lum-ink-muted)" }}
                    >
                      {course.description}
                    </p>

                    <div
                      className="text-xs pt-2 flex items-center justify-between gap-2"
                      style={{ color: "var(--lum-ink-muted)" }}
                    >
                      <span>
                        Instructor:{" "}
                        <strong style={{ color: "var(--lum-ink)" }}>{course.instructor}</strong>
                      </span>
                      <span
                        className="flex items-center gap-1 font-mono lum-tabular font-semibold"
                        style={{ color: "var(--lum-warning)" }}
                      >
                        <Star size={13} fill="currentColor" />
                        <span>{course.rating}</span>
                      </span>
                    </div>
                  </div>

                  <div className="pt-3 flex items-center justify-between gap-3 text-xs">
                    <span
                      className="font-mono lum-tabular flex items-center gap-1.5"
                      style={{ color: "var(--lum-ink-muted)" }}
                    >
                      <Clock size={12} />
                      <span>
                        {course.totalLessons} lessons · {course.duration}
                      </span>
                    </span>
                    <Link to={`/courses/${course.id}`} className="lum-btn-water px-3.5 py-2 text-xs">
                      <span>View Syllabus</span>
                      <ChevronRight size={13} />
                    </Link>
                  </div>
                </div>
              ))}
            </div>
          ) : (
            <div className="lum-card p-10 text-center space-y-3">
              <BookOpen
                size={28}
                className="mx-auto"
                style={{ color: "var(--lum-ink-subtle)" }}
              />
              <p className="lum-display text-base font-semibold" style={{ color: "var(--lum-ink)" }}>
                {featuredCourse ? "No additional courses in catalog" : "No courses match your filters"}
              </p>
              {!featuredCourse && (
                <button
                  type="button"
                  onClick={() => {
                    setSelectedCategory("All");
                    setSearch("");
                  }}
                  className="lum-btn-ghost px-4 py-2 text-xs"
                >
                  Reset filters
                </button>
              )}
            </div>
          )}
        </div>
      </div>
    </div>
  );
}
