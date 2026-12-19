import React, { useEffect, useState } from "react";
import { Link, Outlet, useNavigate, useLocation } from "@/app/router-compat";
import { useApp } from "../context/AppContext";
import { getRatingColor } from "../utils/helpers";
import {
  Code2,
  Trophy,
  BarChart2,
  User,
  Search,
  GraduationCap,
  Zap,
  BookOpen,
  ClipboardList,
  Users,
  Menu,
  X,
  LogOut,
  Home,
  Sun,
  Moon,
  PenSquare,
  Sparkles,
  Shield,
} from "lucide-react";

export default function MainLayout() {
  const { platformMode, setPlatformMode, currentUser, userRole, logout, theme, toggleTheme } =
    useApp();
  const [search, setSearch] = useState("");
  const [mobileOpen, setMobileOpen] = useState(false);
  const navigate = useNavigate();
  const location = useLocation();
  const pathname = location.pathname;

  useEffect(() => setMobileOpen(false), [pathname]);

  const isCP = platformMode === "competitive";
  const isBlack = theme === "black";
  const profilePath = `/profile/${currentUser?.username || "tourist"}`;

  const handleLogout = () => {
    logout();
    navigate("/login", { replace: true });
  };

  const handleModeSwitch = (mode) => {
    setPlatformMode(mode);
    navigate(mode === "competitive" ? "/dashboard" : "/courses");
  };

  const handleSearch = (e) => {
    e.preventDefault();
    if (search.trim()) {
      navigate(`/problems?search=${encodeURIComponent(search.trim())}`);
      setMobileOpen(false);
    }
  };

  const navItems = isCP
    ? [
        { to: "/dashboard", label: "Home", icon: Home },
        { to: "/contests", label: "Contests", icon: Trophy },
        { to: "/problems", label: "Archive", icon: Code2 },
        { to: "/rankings", label: "Standings", icon: BarChart2 },
        { to: "/blogs", label: "Blogs", icon: PenSquare },
        { to: "/contribute", label: "Contribute", icon: Sparkles },
        ...(userRole === "admin" ? [{ to: "/admin", label: "Admin", icon: Shield }] : []),
      ]
    : [
        { to: "/courses", label: "Courses", icon: BookOpen },
        { to: "/assignments", label: "Assignments", icon: ClipboardList },
        { to: "/classroom", label: "Classrooms", icon: Users },
        ...(userRole === "teacher" || userRole === "admin"
          ? [{ to: "/teacher/courses", label: "Teacher Hub", icon: GraduationCap }]
          : []),
      ];

  const isActive = (to) => pathname === to || pathname.startsWith(`${to}/`);

  return (
    <div
      className={`min-h-screen flex flex-col lum-adapt pb-24 md:pb-0 ${
        isCP ? "mode-competitive" : "mode-education"
      }`}
    >
      {/* ========================================================
          UNIFIED FLOATING GLASS COMMAND NAVBAR
          Merges brand, Arena/LMS switch, search, Black/Light toggle,
          profile pill, and sign-out into ONE floating bar.
          ======================================================== */}
      <div className="sticky top-0 z-40 px-3 sm:px-5 pt-3">
        <header className="lum-floating-nav max-w-[1640px] mx-auto rounded-2xl px-3 sm:px-4 h-14 sm:h-16 flex items-center justify-between gap-2 sm:gap-3">
          {/* Left: Brand Lockup + Compact Mode Pill */}
          <div className="flex items-center gap-3 shrink-0 min-w-0">
            <Link
              to={isCP ? "/dashboard" : "/courses"}
              className="flex items-center gap-2.5 group shrink-0"
            >
              <div
                className={`w-9 h-9 rounded-xl flex items-center justify-center transition group-hover:scale-105 ${
                  isCP ? "lum-logo-energy" : "lum-logo-water"
                }`}
              >
                {isCP ? <Zap size={17} /> : <GraduationCap size={17} />}
              </div>
              <div className="hidden sm:flex flex-col leading-none">
                <span
                  className={`lum-display font-bold text-lg tracking-tight ${
                    isCP ? "lum-gradient-energy" : "lum-gradient-water"
                  }`}
                >
                  {isCP ? "CodeArena" : "Academy"}
                </span>
                <span
                  className="text-[9px] font-mono uppercase tracking-[0.2em] mt-0.5"
                  style={{ color: "var(--lum-ink-muted)" }}
                >
                  {isCP ? "Luminous Judge" : "Luminous LMS"}
                </span>
              </div>
            </Link>

            {/* Environment Switcher Pill */}
            <div
              className="hidden sm:flex items-center p-0.5 rounded-full gap-0.5"
              style={{ backgroundColor: "var(--lum-surface-container)" }}
            >
              <button
                type="button"
                onClick={() => handleModeSwitch("competitive")}
                className={`cursor-pointer px-2.5 py-1 rounded-full text-[11px] font-semibold flex items-center gap-1 transition ${
                  isCP ? "lum-btn-energy !rounded-full" : "hover:opacity-80"
                }`}
                style={!isCP ? { color: "var(--lum-ink-muted)" } : undefined}
              >
                <Zap size={11} />
                <span>Arena</span>
              </button>
              <button
                type="button"
                onClick={() => handleModeSwitch("education")}
                className={`cursor-pointer px-2.5 py-1 rounded-full text-[11px] font-semibold flex items-center gap-1 transition ${
                  !isCP ? "lum-btn-water !rounded-full" : "hover:opacity-80"
                }`}
                style={isCP ? { color: "var(--lum-ink-muted)" } : undefined}
              >
                <GraduationCap size={12} />
                <span>LMS</span>
              </button>
            </div>
          </div>

          {/* Center: Clean Horizontal Nav Pills (visible < xl when left rail hidden, plus compact on lg) */}
          <nav className="hidden lg:flex xl:hidden items-center gap-1 text-xs">
            {navItems.map((it) => {
              const Icon = it.icon;
              const active = isActive(it.to);
              return (
                <Link
                  key={it.to}
                  to={it.to}
                  data-active={active}
                  className={`lum-nav-link px-3 py-1.5 inline-flex items-center gap-1.5 ${
                    !isCP && active ? "lum-nav-water" : ""
                  }`}
                >
                  <Icon size={14} />
                  <span>{it.label}</span>
                </Link>
              );
            })}
          </nav>

          {/* Center Command Search Bar (wide desktop) */}
          <form onSubmit={handleSearch} className="relative hidden xl:block flex-1 max-w-md mx-4">
            <Search
              size={14}
              className="absolute left-3.5 top-1/2 -translate-y-1/2"
              style={{ color: "var(--lum-ink-subtle)" }}
            />
            <input
              type="text"
              placeholder="Jump to problem or search archive..."
              value={search}
              onChange={(e) => setSearch(e.target.value)}
              className="lum-input rounded-full w-full pl-9 pr-4 py-2 text-xs"
            />
          </form>

          {/* Right: Actions Cluster */}
          <div className="flex items-center gap-1.5 sm:gap-2 shrink-0">
            {/* Compact Search on md-lg */}
            <form onSubmit={handleSearch} className="relative hidden md:block xl:hidden">
              <Search
                size={13}
                className="absolute left-3 top-1/2 -translate-y-1/2"
                style={{ color: "var(--lum-ink-subtle)" }}
              />
              <input
                type="text"
                placeholder="Search..."
                value={search}
                onChange={(e) => setSearch(e.target.value)}
                className="lum-input rounded-full pl-8 pr-3 py-1.5 text-xs w-32 lg:w-36 focus:w-48 transition-all"
              />
            </form>

            {/* Black / Light Toggle */}
            <button
              type="button"
              onClick={toggleTheme}
              title={isBlack ? "Switch to Light Mode" : "Switch to Black Mode"}
              aria-label={isBlack ? "Switch to Light Mode" : "Switch to Black Mode"}
              className="cursor-pointer inline-flex items-center gap-1.5 h-9 px-2.5 sm:px-3 rounded-full text-xs font-semibold transition"
              style={{
                backgroundColor: "var(--lum-surface-container)",
                color: "var(--lum-ink)",
              }}
            >
              {isBlack ? (
                <>
                  <Sun size={14} style={{ color: "#fbbf24" }} />
                  <span className="hidden 2xl:inline">Light</span>
                </>
              ) : (
                <>
                  <Moon size={14} style={{ color: "var(--lum-secondary)" }} />
                  <span className="hidden 2xl:inline">Black</span>
                </>
              )}
            </button>

            {/* User Profile Pill */}
            <Link
              to={profilePath}
              className="flex items-center gap-2 rounded-full pl-1 pr-2.5 py-1 transition"
              style={{ backgroundColor: "var(--lum-surface-container)" }}
            >
              <div
                className="w-7 h-7 rounded-full overflow-hidden flex items-center justify-center font-bold text-[11px] shrink-0"
                style={{
                  backgroundColor: isCP ? "var(--lum-primary-fixed)" : "var(--lum-secondary-fixed)",
                  color: isCP ? "var(--lum-on-primary-fixed)" : "var(--lum-on-secondary-fixed)",
                }}
              >
                {currentUser?.avatar ? (
                  <img
                    src={currentUser.avatar}
                    alt="avatar"
                    className="w-full h-full object-cover"
                  />
                ) : (
                  <span>{(currentUser?.username || "U").slice(0, 1).toUpperCase()}</span>
                )}
              </div>
              <div className="hidden sm:flex flex-col leading-none text-left">
                <span className={`font-semibold text-xs ${getRatingColor(currentUser?.rating)}`}>
                  {currentUser?.username}
                </span>
                {isCP && (
                  <span
                    className="text-[10px] font-mono lum-tabular mt-0.5"
                    style={{ color: "var(--lum-ink-muted)" }}
                  >
                    {currentUser?.rating}
                  </span>
                )}
              </div>
            </Link>

            <button
              type="button"
              onClick={handleLogout}
              title="Sign out"
              aria-label="Sign out"
              className="cursor-pointer w-9 h-9 rounded-full flex items-center justify-center transition hover:opacity-80"
              style={{
                backgroundColor: "var(--lum-surface-container)",
                color: "var(--lum-ink-muted)",
              }}
            >
              <LogOut size={15} />
            </button>

            <button
              type="button"
              aria-label={mobileOpen ? "Close menu" : "Open menu"}
              onClick={() => setMobileOpen((v) => !v)}
              className="lg:hidden cursor-pointer w-9 h-9 rounded-full flex items-center justify-center"
              style={{
                backgroundColor: "var(--lum-surface-container)",
                color: "var(--lum-ink)",
              }}
            >
              {mobileOpen ? <X size={17} /> : <Menu size={17} />}
            </button>
          </div>
        </header>

        {/* Mobile / Tablet Drawer */}
        {mobileOpen && (
          <div className="lum-floating-nav lg:hidden max-w-[1640px] mx-auto mt-2 rounded-2xl p-4 space-y-3">
            <div className="flex sm:hidden gap-2">
              <button
                type="button"
                onClick={() => handleModeSwitch("competitive")}
                className={`flex-1 py-2 rounded-full text-xs font-semibold ${
                  isCP ? "lum-btn-energy !rounded-full" : "lum-chip justify-center"
                }`}
              >
                Arena
              </button>
              <button
                type="button"
                onClick={() => handleModeSwitch("education")}
                className={`flex-1 py-2 rounded-full text-xs font-semibold ${
                  !isCP ? "lum-btn-water !rounded-full" : "lum-chip justify-center"
                }`}
              >
                LMS
              </button>
            </div>

            <form onSubmit={handleSearch} className="relative md:hidden">
              <Search
                size={15}
                className="absolute left-3.5 top-1/2 -translate-y-1/2"
                style={{ color: "var(--lum-ink-subtle)" }}
              />
              <input
                type="text"
                placeholder="Search problems..."
                value={search}
                onChange={(e) => setSearch(e.target.value)}
                className="lum-input rounded-full w-full pl-10 pr-4 py-2.5 text-sm"
              />
            </form>

            <nav className="grid grid-cols-2 gap-2 text-xs">
              {navItems.map((it) => {
                const Icon = it.icon;
                const active = isActive(it.to);
                return (
                  <Link
                    key={it.to}
                    to={it.to}
                    data-active={active}
                    className={`lum-nav-link px-3.5 py-2.5 flex items-center gap-2 rounded-xl ${
                      !isCP && active ? "lum-nav-water" : ""
                    }`}
                    style={{ backgroundColor: active ? undefined : "var(--lum-surface-low)" }}
                  >
                    <Icon size={15} />
                    <span>{it.label}</span>
                  </Link>
                );
              })}
              <Link
                to={profilePath}
                className="lum-nav-link px-3.5 py-2.5 flex items-center gap-2 rounded-xl"
                style={{ backgroundColor: "var(--lum-surface-low)" }}
              >
                <User size={15} />
                <span>Profile</span>
              </Link>
            </nav>
          </div>
        )}
      </div>

      {/* ========================================================
          APP-SHELL WORKSPACE: Collapsible Left Rail + Fluid Canvas
          ======================================================== */}
      <div className="flex-1 w-full max-w-[1640px] mx-auto px-3 sm:px-5 pt-4 flex gap-5 relative z-10">
        {/* Sleek Expand-on-Hover Left Navigation Rail (xl+) */}
        <aside className="hidden xl:flex flex-col shrink-0 w-[64px] hover:w-52 group/rail transition-[width] duration-300 sticky top-24 h-[calc(100vh-7.5rem)] rounded-2xl lum-card p-2.5 justify-between overflow-hidden">
          <div className="space-y-1.5">
            {navItems.map((it) => {
              const Icon = it.icon;
              const active = isActive(it.to);
              return (
                <Link
                  key={it.to}
                  to={it.to}
                  title={it.label}
                  className="flex items-center gap-3 px-3 py-2.5 rounded-xl transition whitespace-nowrap"
                  style={{
                    backgroundColor: active
                      ? isCP
                        ? "var(--lum-primary-fixed)"
                        : "var(--lum-secondary-fixed)"
                      : "transparent",
                    color: active
                      ? isCP
                        ? "var(--lum-on-primary-fixed)"
                        : "var(--lum-on-secondary-fixed)"
                      : "var(--lum-ink-muted)",
                    fontWeight: active ? 600 : 500,
                  }}
                >
                  <Icon size={18} className="shrink-0" />
                  <span className="text-xs opacity-0 group-hover/rail:opacity-100 transition-opacity duration-200">
                    {it.label}
                  </span>
                </Link>
              );
            })}
          </div>

          <div className="space-y-1.5 pt-3 border-t" style={{ borderColor: "var(--lum-ghost-border)" }}>
            <Link
              to={profilePath}
              title="Profile"
              className="flex items-center gap-3 px-3 py-2.5 rounded-xl transition whitespace-nowrap"
              style={{
                backgroundColor: isActive(profilePath)
                  ? "var(--lum-primary-fixed)"
                  : "transparent",
                color: isActive(profilePath)
                  ? "var(--lum-on-primary-fixed)"
                  : "var(--lum-ink-muted)",
              }}
            >
              <User size={18} className="shrink-0" />
              <span className="text-xs opacity-0 group-hover/rail:opacity-100 transition-opacity duration-200">
                Profile
              </span>
            </Link>
            <button
              type="button"
              onClick={toggleTheme}
              title={isBlack ? "Light Mode" : "Black Mode"}
              className="w-full cursor-pointer flex items-center gap-3 px-3 py-2.5 rounded-xl transition whitespace-nowrap"
              style={{ color: "var(--lum-ink-muted)" }}
            >
              {isBlack ? (
                <Sun size={18} className="shrink-0" style={{ color: "#fbbf24" }} />
              ) : (
                <Moon size={18} className="shrink-0" style={{ color: "var(--lum-secondary)" }} />
              )}
              <span className="text-xs opacity-0 group-hover/rail:opacity-100 transition-opacity duration-200">
                {isBlack ? "Light Mode" : "Black Mode"}
              </span>
            </button>
          </div>
        </aside>

        {/* Fluid Main Stage */}
        <main className="flex-1 min-w-0">
          <Outlet />
        </main>
      </div>

      {/* Minimal Tonal Footer */}
      <footer
        className="mt-14 py-6 text-xs relative z-10"
        style={{
          borderTop: "1px solid var(--lum-ghost-border)",
          color: "var(--lum-ink-muted)",
        }}
      >
        <div className="max-w-[1640px] mx-auto px-5 flex flex-col sm:flex-row justify-between items-center gap-2">
          <span>
            <strong className="lum-display font-bold" style={{ color: "var(--lum-ink)" }}>
              {isCP ? "CodeArena · Luminous Engine" : "Algorithms Academy · LMS"}
            </strong>{" "}
            — Fluid competitive judge &amp; learning workspace
          </span>
          <div className="flex items-center gap-4 font-mono text-[11px]">
            <Link to="/problems" className="hover:underline">
              Archive
            </Link>
            <Link to="/contests" className="hover:underline">
              Contests
            </Link>
            <Link to="/courses" className="hover:underline">
              Courses
            </Link>
          </div>
        </div>
      </footer>

      {/* Floating Glass Mobile Bottom Navigation Pill */}
      <MobileFloatingNav isCP={isCP} currentUser={currentUser} />
    </div>
  );
}

function MobileFloatingNav({ isCP, currentUser }) {
  const location = useLocation();
  const pathname = location.pathname;
  const profile = `/profile/${currentUser?.username || "tourist"}`;

  const links = isCP
    ? [
        { to: "/dashboard", label: "Home", icon: Home },
        { to: "/problems", label: "Archive", icon: Code2 },
        { to: "/contests", label: "Contests", icon: Trophy },
        { to: "/rankings", label: "Ranks", icon: BarChart2 },
        { to: profile, label: "Profile", icon: User },
      ]
    : [
        { to: "/courses", label: "Courses", icon: BookOpen },
        { to: "/assignments", label: "Tasks", icon: ClipboardList },
        { to: "/classroom", label: "Cohorts", icon: Users },
        { to: profile, label: "Profile", icon: User },
      ];

  return (
    <nav className="md:hidden fixed bottom-4 left-1/2 -translate-x-1/2 z-50 w-[92%] max-w-sm">
      <div className="lum-floating-nav rounded-full px-3 py-2 flex items-center justify-around">
        {links.map((it) => {
          const Icon = it.icon;
          const active = pathname === it.to || pathname.startsWith(`${it.to}/`);
          return (
            <Link
              key={it.to}
              to={it.to}
              className="flex flex-col items-center gap-0.5 px-2.5 py-1 rounded-full transition"
              style={{
                color: active
                  ? isCP
                    ? "var(--lum-primary)"
                    : "var(--lum-secondary)"
                  : "var(--lum-ink-muted)",
              }}
            >
              <Icon size={18} strokeWidth={active ? 2.4 : 1.75} />
              <span className="text-[9px] font-semibold">{it.label}</span>
            </Link>
          );
        })}
      </div>
    </nav>
  );
}
