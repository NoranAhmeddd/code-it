import React from "react";
import { CheckCircle, XCircle, Clock, Cpu, AlertTriangle, Code } from "lucide-react";

const VERDICT_CONFIG = {
  AC: {
    label: "Accepted",
    style: { backgroundColor: "var(--lum-primary-fixed)", color: "var(--lum-on-primary-fixed)" },
    icon: CheckCircle,
  },
  WA: {
    label: "Wrong Answer",
    style: { backgroundColor: "var(--lum-danger-bg)", color: "var(--lum-danger)" },
    icon: XCircle,
  },
  TLE: {
    label: "Time Limit Exceeded",
    style: { backgroundColor: "var(--lum-warning-bg)", color: "var(--lum-warning)" },
    icon: Clock,
  },
  MLE: {
    label: "Memory Limit Exceeded",
    style: { backgroundColor: "var(--lum-warning-bg)", color: "var(--lum-warning)" },
    icon: Cpu,
  },
  RE: {
    label: "Runtime Error",
    style: { backgroundColor: "rgba(168, 85, 247, 0.16)", color: "#a855f7" },
    icon: AlertTriangle,
  },
  CE: {
    label: "Compilation Error",
    style: { backgroundColor: "rgba(236, 72, 153, 0.16)", color: "#ec4899" },
    icon: Code,
  },
};

const SIZE_CLASSES = {
  sm: { badge: "px-2.5 py-0.5 text-[11px]", icon: 12 },
  md: { badge: "px-3 py-1 text-xs", icon: 14 },
  lg: { badge: "px-4 py-1.5 text-sm", icon: 16 },
};

export default function VerdictBadge({ verdict, size = "md", showLabel = true }) {
  const cfg = VERDICT_CONFIG[verdict] || {
    label: verdict || "Unknown",
    style: { backgroundColor: "var(--lum-secondary-fixed)", color: "var(--lum-on-secondary-fixed)" },
    icon: CheckCircle,
  };
  const sz = SIZE_CLASSES[size] || SIZE_CLASSES.md;
  const Icon = cfg.icon;

  return (
    <span
      className={`inline-flex items-center gap-1.5 rounded-full font-mono font-semibold lum-tabular ${sz.badge}`}
      style={cfg.style}
    >
      <Icon size={sz.icon} strokeWidth={2} />
      {showLabel && <span>{cfg.label}</span>}
    </span>
  );
}
