import React from "react";
import { useApp } from "../context/AppContext";
import { Trophy, GraduationCap, Sun, Moon, Zap, Droplets } from "lucide-react";
import { useNavigate } from "@/app/router-compat";

export default function PlatformSwitchBar() {
  const { platformMode, setPlatformMode, currentUser, theme, toggleTheme } = useApp();
  const navigate = useNavigate();

  const handleModeSwitch = (mode) => {
    setPlatformMode(mode);
    if (mode === "competitive") {
      navigate("/dashboard");
    } else {
      navigate("/courses");
    }
  };

  const isCP = platformMode === "competitive";
  const isBlack = theme === "black";

  return (
    <div
      className="w-full text-xs select-none relative z-50"
      style={{
        backgroundColor: "var(--lum-surface-low)",
        borderBottom: "1px solid var(--lum-ghost-border)",
        color: "var(--lum-ink-muted)",
      }}
    >
      <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-2 flex items-center justify-between gap-3">
        {/* Left: Live Flow Indicator */}
        <div className="hidden md:flex items-center gap-2.5">
          <span
            className={`lum-chip ${isCP ? "lum-chip-energy" : "lum-chip-water"} font-mono text-[10px] uppercase tracking-wider`}
          >
            <span
              className="w-1.5 h-1.5 rounded-full lum-live-dot"
              style={{
                backgroundColor: isCP ? "var(--lum-primary-glow)" : "var(--lum-secondary-glow)",
              }}
            />
            {isCP ? (
              <>
                <Zap size={11} />
                <span>Energy · Competitive Arena</span>
              </>
            ) : (
              <>
                <Droplets size={11} />
                <span>Water · Academic LMS</span>
              </>
            )}
          </span>
        </div>

        {/* Center: Mode Switcher Pill */}
        <div
          className="flex items-center p-1 rounded-full gap-1"
          style={{ backgroundColor: "var(--lum-surface-container)" }}
        >
          <button
            type="button"
            onClick={() => handleModeSwitch("competitive")}
            className={`cursor-pointer flex items-center gap-1.5 px-3.5 py-1.5 rounded-full font-semibold text-xs transition-all ${
              isCP ? "lum-btn-energy !rounded-full shadow-sm" : "hover:opacity-90"
            }`}
            style={!isCP ? { color: "var(--lum-ink-muted)" } : undefined}
          >
            <Trophy size={13} />
            <span>
              <span className="hidden sm:inline">Competitive </span>Arena
            </span>
          </button>

          <button
            type="button"
            onClick={() => handleModeSwitch("education")}
            className={`cursor-pointer flex items-center gap-1.5 px-3.5 py-1.5 rounded-full font-semibold text-xs transition-all ${
              !isCP ? "lum-btn-water !rounded-full shadow-sm" : "hover:opacity-90"
            }`}
            style={isCP ? { color: "var(--lum-ink-muted)" } : undefined}
          >
            <GraduationCap size={14} />
            <span>
              <span className="hidden sm:inline">Education </span>LMS
            </span>
          </button>
        </div>

        {/* Right: Black/Light Theme Toggle + Handle */}
        <div className="flex items-center gap-2.5">
          <span
            className="font-mono text-[11px] hidden lg:inline"
            style={{ color: "var(--lum-ink-muted)" }}
          >
            @{currentUser?.username}
          </span>
          <button
            type="button"
            onClick={toggleTheme}
            title={isBlack ? "Switch to Light Mode" : "Switch to Black Mode"}
            aria-label={isBlack ? "Switch to Light Mode" : "Switch to Black Mode"}
            className="cursor-pointer inline-flex items-center gap-1.5 px-3 py-1.5 rounded-full text-[11px] font-semibold transition-all"
            style={{
              backgroundColor: "var(--lum-surface-container)",
              color: "var(--lum-ink)",
              border: "1px solid var(--lum-ghost-border)",
            }}
          >
            {isBlack ? (
              <>
                <Sun size={13} style={{ color: "#fbbf24" }} />
                <span className="hidden sm:inline">Light</span>
              </>
            ) : (
              <>
                <Moon size={13} style={{ color: "var(--lum-secondary)" }} />
                <span className="hidden sm:inline">Black</span>
              </>
            )}
          </button>
        </div>
      </div>
    </div>
  );
}
