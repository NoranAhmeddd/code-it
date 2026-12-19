import React from "react";
import { Link } from "@/app/router-compat";
import {
  Zap,
  ArrowRight,
  Trophy,
  GraduationCap,
  Code2,
  Calendar,
  Sun,
  Moon,
  Droplets,
} from "lucide-react";
import mockData from "../data/mockData";
import { getCountryFlag } from "../data/countries";
import { getRatingColor } from "../utils/helpers";
import { useApp } from "../context/AppContext";

export default function LandingPage() {
  const { setPlatformMode, theme, toggleTheme } = useApp();
  const isBlack = theme === "black";

  return (
    <div className="mode-competitive lum-adapt min-h-screen flex flex-col relative overflow-hidden">
      {/* Ambient Floating Luminous Orbs */}
      <div
        className="lum-orb w-[38rem] h-[38rem] -top-40 -left-32"
        style={{ background: "var(--lum-orb-1)" }}
      />
      <div
        className="lum-orb w-[32rem] h-[32rem] top-20 -right-28"
        style={{ background: "var(--lum-orb-2)", animationDelay: "-5s" }}
      />

      {/* Frosted Glass Command Header */}
      <header className="lum-glass sticky top-0 z-40">
        <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 h-16 flex items-center justify-between gap-4">
          <div className="flex items-center gap-3">
            <div className="lum-logo-energy w-9 h-9 rounded-xl flex items-center justify-center shrink-0">
              <Zap size={17} />
            </div>
            <div>
              <span className="lum-display lum-gradient-energy font-bold text-xl tracking-tight block leading-none">
                CodeArena
              </span>
              <span
                className="text-[10px] font-mono tracking-[0.18em] uppercase mt-0.5 block"
                style={{ color: "var(--lum-ink-muted)" }}
              >
                Luminous Engine
              </span>
            </div>
          </div>

          <nav className="hidden lg:flex items-center gap-1 text-xs">
            <Link to="/dashboard" className="lum-nav-link px-3.5 py-2">
              Home
            </Link>
            <Link to="/contests" className="lum-nav-link px-3.5 py-2">
              Contests
            </Link>
            <Link to="/problems" className="lum-nav-link px-3.5 py-2">
              Problemset
            </Link>
            <Link to="/courses" className="lum-nav-link px-3.5 py-2">
              Courses (LMS)
            </Link>
            <Link to="/rankings" className="lum-nav-link px-3.5 py-2">
              Leaderboard
            </Link>
          </nav>

          <div className="flex items-center gap-2">
            <button
              type="button"
              onClick={toggleTheme}
              aria-label={isBlack ? "Switch to Light Mode" : "Switch to Black Mode"}
              className="cursor-pointer w-9 h-9 rounded-full flex items-center justify-center transition"
              style={{
                backgroundColor: "var(--lum-surface-container)",
                color: "var(--lum-ink)",
              }}
            >
              {isBlack ? <Sun size={15} style={{ color: "#fbbf24" }} /> : <Moon size={15} />}
            </button>
            <Link
              to="/dashboard"
              onClick={() => setPlatformMode("competitive")}
              className="lum-btn-energy px-4 py-2 text-xs hidden sm:inline-flex"
            >
              <span>Enter Arena</span>
              <ArrowRight size={13} />
            </Link>
          </div>
        </div>
      </header>

      <main className="flex-1 max-w-7xl w-full mx-auto px-4 sm:px-6 lg:px-8 py-12 space-y-12 relative z-10">
        {/* Asymmetric 60/40 Luminous Hero */}
        <section className="grid grid-cols-1 lg:grid-cols-12 gap-8 items-stretch lum-stagger">
          <div className="lg:col-span-7 lum-card-elevated p-8 sm:p-10 flex flex-col justify-between space-y-8">
            <div className="space-y-5">
              <div className="flex flex-wrap items-center gap-2">
                <span className="lum-chip lum-chip-energy font-mono text-[10px] uppercase tracking-wider">
                  <Zap size={11} />
                  <span>Energy · Competitive Judge</span>
                </span>
                <span className="lum-chip lum-chip-water font-mono text-[10px] uppercase tracking-wider">
                  <Droplets size={11} />
                  <span>Water · Academic LMS</span>
                </span>
              </div>

              <h1
                className="lum-display text-4xl sm:text-5xl lg:text-6xl font-bold leading-[1.02]"
                style={{ color: "var(--lum-ink)" }}
              >
                Fluid coding intelligence, built for{" "}
                <span className="lum-gradient-energy">speed</span> &amp;{" "}
                <span className="lum-gradient-water">mastery</span>.
              </h1>

              <p
                className="text-sm sm:text-base leading-relaxed max-w-xl"
                style={{ color: "var(--lum-ink-muted)" }}
              >
                Switch effortlessly between a high-contrast{" "}
                <strong style={{ color: "var(--lum-ink)" }}>Competitive Judge</strong> (live
                standings, rated rounds, rapid problem solving) and a structured{" "}
                <strong style={{ color: "var(--lum-ink)" }}>Academic LMS</strong> (curated
                syllabi, lessons, and cohort tracking).
              </p>
            </div>

            <div className="flex flex-wrap gap-3">
              <Link
                to="/dashboard"
                onClick={() => setPlatformMode("competitive")}
                className="lum-btn-energy px-6 py-3 text-xs sm:text-sm"
              >
                <Trophy size={15} />
                <span>1. Open Competitive Judge</span>
              </Link>
              <Link
                to="/courses"
                onClick={() => setPlatformMode("education")}
                className="lum-btn-water px-6 py-3 text-xs sm:text-sm"
              >
                <GraduationCap size={15} />
                <span>2. Open Standard LMS</span>
              </Link>
            </div>
          </div>

          {/* Right Live Telemetry Snapshot (40%) */}
          <div className="lg:col-span-5 grid grid-cols-2 gap-4">
            <div className="lum-card p-6 flex flex-col justify-between">
              <span
                className="text-[11px] font-mono uppercase tracking-widest"
                style={{ color: "var(--lum-ink-muted)" }}
              >
                Problems
              </span>
              <div className="lum-display lum-tabular lum-gradient-energy text-4xl font-bold mt-4">
                1,247
              </div>
              <span className="text-xs mt-1" style={{ color: "var(--lum-ink-muted)" }}>
                Active archive
              </span>
            </div>

            <div className="lum-card p-6 flex flex-col justify-between">
              <span
                className="text-[11px] font-mono uppercase tracking-widest"
                style={{ color: "var(--lum-ink-muted)" }}
              >
                Coders
              </span>
              <div className="lum-display lum-tabular lum-gradient-water text-4xl font-bold mt-4">
                5.8K+
              </div>
              <span className="text-xs mt-1" style={{ color: "var(--lum-ink-muted)" }}>
                Ranked globally
              </span>
            </div>

            <div className="col-span-2 lum-card p-6 flex flex-col justify-between space-y-4">
              <div className="flex items-center justify-between">
                <span
                  className="text-[11px] font-mono uppercase tracking-widest flex items-center gap-2"
                  style={{ color: "var(--lum-ink-muted)" }}
                >
                  <Calendar size={13} style={{ color: "var(--lum-primary)" }} />
                  <span>Upcoming Round</span>
                </span>
                <span className="lum-chip lum-chip-energy font-mono text-[10px]">
                  <span
                    className="w-1.5 h-1.5 rounded-full lum-live-dot"
                    style={{ backgroundColor: "var(--lum-primary-glow)" }}
                  />
                  Open
                </span>
              </div>
              <div>
                <Link
                  to="/contests"
                  className="lum-display text-xl font-bold hover:underline block"
                  style={{ color: "var(--lum-ink)" }}
                >
                  {mockData.contests[0]?.name}
                </Link>
                <div
                  className="text-xs font-mono mt-1"
                  style={{ color: "var(--lum-ink-muted)" }}
                >
                  {mockData.contests[0]?.type} · 2h Rated Session
                </div>
              </div>
              <Link
                to={`/contests/${mockData.contests[0]?.id}`}
                className="lum-btn-energy w-full py-2.5 text-xs"
              >
                Register Now
              </Link>
            </div>
          </div>
        </section>

        {/* Asymmetric 60/40 Showcase Content */}
        <section className="grid grid-cols-1 lg:grid-cols-12 gap-8">
          <div className="lg:col-span-8 space-y-8">
            {/* Recent Problems Tonal Table */}
            <div className="lum-card overflow-hidden">
              <div
                className="px-6 py-4 flex justify-between items-center text-xs"
                style={{ backgroundColor: "var(--lum-surface-container)" }}
              >
                <span
                  className="lum-display font-bold uppercase tracking-wider flex items-center gap-2"
                  style={{ color: "var(--lum-ink)" }}
                >
                  <Code2 size={15} style={{ color: "var(--lum-primary)" }} />
                  Recent Problems Archive
                </span>
                <Link
                  to="/problems"
                  className="font-semibold hover:underline"
                  style={{ color: "var(--lum-primary)" }}
                >
                  View all 1,247 &rarr;
                </Link>
              </div>
              <div className="overflow-x-auto">
                <table className="lum-table">
                  <thead>
                    <tr>
                      <th className="w-16 text-center">#</th>
                      <th className="text-left">Problem</th>
                      <th className="w-24 text-center">Rating</th>
                      <th className="text-left">Tags</th>
                      <th className="w-24 text-center">Action</th>
                    </tr>
                  </thead>
                  <tbody>
                    {mockData.problems.slice(0, 7).map((p) => (
                      <tr key={p.id}>
                        <td
                          className="text-center font-mono lum-tabular font-semibold"
                          style={{ color: "var(--lum-primary)" }}
                        >
                          {p.id}
                        </td>
                        <td>
                          <Link
                            to={`/problems/${p.id}`}
                            className="font-semibold hover:underline"
                            style={{ color: "var(--lum-ink)" }}
                          >
                            {p.title}
                          </Link>
                        </td>
                        <td className="text-center font-mono lum-tabular font-bold">
                          <span className={getRatingColor(p.rating)}>{p.rating}</span>
                        </td>
                        <td className="text-xs" style={{ color: "var(--lum-ink-muted)" }}>
                          {p.tags.join(", ")}
                        </td>
                        <td className="text-center">
                          <Link
                            to={`/problems/${p.id}`}
                            className="lum-btn-ghost px-3 py-1 text-xs"
                          >
                            Submit
                          </Link>
                        </td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            </div>

            {/* Water-Flow Courseware Bento */}
            <div className="lum-card p-6 space-y-5">
              <div className="flex justify-between items-center">
                <span
                  className="lum-display text-sm font-bold uppercase tracking-wider flex items-center gap-2"
                  style={{ color: "var(--lum-ink)" }}
                >
                  <GraduationCap size={16} style={{ color: "var(--lum-secondary)" }} />
                  Academic Courseware (LMS)
                </span>
                <Link
                  to="/courses"
                  className="text-xs font-semibold hover:underline"
                  style={{ color: "var(--lum-secondary)" }}
                >
                  Explore syllabus &rarr;
                </Link>
              </div>
              <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
                {mockData.courses.slice(0, 4).map((c) => (
                  <div
                    key={c.id}
                    className="p-5 rounded-2xl space-y-2.5 transition hover:-translate-y-0.5"
                    style={{
                      backgroundColor: "var(--lum-surface-card)",
                      border: "1px solid var(--lum-ghost-border)",
                    }}
                  >
                    <span className="lum-chip lum-chip-water font-mono text-[10px] uppercase">
                      {c.category}
                    </span>
                    <h3 className="lum-display font-bold text-sm" style={{ color: "var(--lum-ink)" }}>
                      {c.title}
                    </h3>
                    <p
                      className="text-xs line-clamp-2 leading-relaxed"
                      style={{ color: "var(--lum-ink-muted)" }}
                    >
                      {c.description}
                    </p>
                    <div
                      className="pt-2 flex justify-between items-center text-[11px]"
                      style={{ color: "var(--lum-ink-muted)" }}
                    >
                      <span className="font-mono lum-tabular">{c.totalLessons} lessons</span>
                      <Link
                        to={`/courses/${c.id}`}
                        className="font-semibold hover:underline"
                        style={{ color: "var(--lum-secondary)" }}
                      >
                        Syllabus &rarr;
                      </Link>
                    </div>
                  </div>
                ))}
              </div>
            </div>
          </div>

          {/* Right Leaderboard Column (4 cols) */}
          <div className="lg:col-span-4 space-y-6">
            <div className="lum-card overflow-hidden">
              <div
                className="px-5 py-4 text-xs font-bold uppercase tracking-wider flex items-center gap-2 lum-display"
                style={{
                  backgroundColor: "var(--lum-surface-container)",
                  color: "var(--lum-ink)",
                }}
              >
                <Trophy size={15} style={{ color: "var(--lum-primary)" }} />
                Top Rated Competitors
              </div>
              <table className="lum-table">
                <thead>
                  <tr>
                    <th className="w-10 text-center">#</th>
                    <th className="text-left">User</th>
                    <th className="text-right">Rating</th>
                  </tr>
                </thead>
                <tbody>
                  {mockData.users.slice(0, 8).map((u, i) => (
                    <tr key={u.id}>
                      <td
                        className="text-center font-mono lum-tabular"
                        style={{ color: "var(--lum-ink-muted)" }}
                      >
                        {i + 1}
                      </td>
                      <td>
                        <Link
                          to={`/profile/${u.username}`}
                          className={`font-semibold hover:underline ${getRatingColor(u.rating)}`}
                        >
                          {u.username}
                        </Link>
                        <span
                          className="text-[11px] ml-2 inline-flex items-center gap-1"
                          style={{ color: "var(--lum-ink-muted)" }}
                        >
                          <span>{getCountryFlag(u.country)}</span>
                          <span>{u.country}</span>
                        </span>
                      </td>
                      <td
                        className="text-right font-mono lum-tabular font-bold lum-display"
                        style={{ color: "var(--lum-ink)" }}
                      >
                        {u.rating}
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          </div>
        </section>
      </main>
    </div>
  );
}
