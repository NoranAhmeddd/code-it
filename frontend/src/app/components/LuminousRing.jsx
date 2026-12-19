import React, { useEffect, useState, useId } from "react";

export default function LuminousRing({
  value = 0,
  max = 100,
  size = 84,
  stroke = 8,
  flow = "energy", // "energy" | "water" | "warning"
  label,
  sublabel,
  children,
}) {
  const gradId = useId();
  const radius = (size - stroke) / 2;
  const circumference = 2 * Math.PI * radius;
  const pct = max > 0 ? Math.min(1, Math.max(0, value / max)) : 0;
  const [mountedPct, setMountedPct] = useState(0);

  useEffect(() => {
    const t = requestAnimationFrame(() => setMountedPct(pct));
    return () => cancelAnimationFrame(t);
  }, [pct]);

  const offset = circumference * (1 - mountedPct);

  const stops =
    flow === "water"
      ? ["#005fa3", "#0ea5e9"]
      : flow === "warning"
        ? ["#d97706", "#fbbf24"]
        : ["#006d32", "#00d166"];

  return (
    <div
      className="relative inline-flex items-center justify-center shrink-0"
      style={{ width: size, height: size }}
    >
      <svg width={size} height={size} className="-rotate-90">
        <defs>
          <linearGradient id={gradId} x1="0%" y1="0%" x2="100%" y2="100%">
            <stop offset="0%" stopColor={stops[0]} />
            <stop offset="100%" stopColor={stops[1]} />
          </linearGradient>
        </defs>
        <circle
          cx={size / 2}
          cy={size / 2}
          r={radius}
          fill="none"
          stroke="var(--lum-surface-highest)"
          strokeWidth={stroke}
        />
        <circle
          cx={size / 2}
          cy={size / 2}
          r={radius}
          fill="none"
          stroke={`url(#${gradId})`}
          strokeWidth={stroke}
          strokeLinecap="round"
          strokeDasharray={circumference}
          strokeDashoffset={offset}
          style={{
            transition: "stroke-dashoffset 0.9s cubic-bezier(0.16, 1, 0.3, 1)",
          }}
        />
      </svg>
      <div className="absolute inset-0 flex flex-col items-center justify-center text-center pointer-events-none">
        {children || (
          <>
            <span
              className="lum-display lum-tabular font-bold text-sm leading-none"
              style={{ color: "var(--lum-ink)" }}
            >
              {label}
            </span>
            {sublabel && (
              <span
                className="text-[9px] uppercase tracking-wider mt-0.5"
                style={{ color: "var(--lum-ink-muted)" }}
              >
                {sublabel}
              </span>
            )}
          </>
        )}
      </div>
    </div>
  );
}
