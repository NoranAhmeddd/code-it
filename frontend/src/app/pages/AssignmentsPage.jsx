import React, { useState } from "react";
import { Link } from "@/app/router-compat";
import mockData from "../data/mockData";
import LuminousRing from "../components/LuminousRing";
import { formatDate, timeUntil } from "../utils/helpers";
import { ClipboardList, Calendar, CheckCircle, Clock, ChevronRight } from "lucide-react";

export default function AssignmentsPage() {
  const [filter, setFilter] = useState("all");

  const assignments = mockData.assignments || [];

  const filtered = assignments.filter((a) => {
    if (filter === "active" && a.status !== "active") return false;
    if (filter === "completed" && a.status !== "completed") return false;
    return true;
  });

  const activeCount = assignments.filter((a) => a.status === "active").length;
  const completedCount = assignments.filter((a) => a.status === "completed").length;
  const totalSolved = assignments.reduce((sum, a) => sum + (a.submittedProblems?.length || 0), 0);
  const totalProblems = assignments.reduce((sum, a) => sum + (a.problems?.length || 0), 0);

  const filterItems = [
    { key: "all", label: "All Sets", count: assignments.length },
    { key: "active", label: "Active Sets", count: activeCount },
    { key: "completed", label: "Completed Sets", count: completedCount },
  ];

  return (
    <div className="max-w-[1640px] mx-auto px-4 sm:px-6 lg:px-8 py-6 lg:py-8 space-y-6 lum-stagger">
      {/* Compact Water Flow Header */}
      <div>
        <span className="lum-chip lum-chip-water font-mono text-[10px] uppercase tracking-widest mb-2">
          Water · Coursework
        </span>
        <h1
          className="lum-display text-3xl sm:text-4xl font-bold"
          style={{ color: "var(--lum-ink)" }}
        >
          Assignments &amp; Problem Sets
        </h1>
        <p className="text-xs sm:text-sm mt-1" style={{ color: "var(--lum-ink-muted)" }}>
          Complete mandatory exercises assigned by instructors. Solutions are verified through the
          CodeArena automated judge.
        </p>
      </div>

      {/* Workspace Split: Left Sticky Status Filter Rail + Right Timeline Assignment Stream */}
      <div className="flex flex-col lg:flex-row gap-6 items-start">
        <aside className="w-full lg:w-64 shrink-0 lg:sticky lg:top-24 space-y-4">
          {/* Status Filter Rail */}
          <div className="lum-card p-4 space-y-3">
            <div
              className="font-mono text-[10px] uppercase tracking-widest px-1"
              style={{ color: "var(--lum-ink-muted)" }}
            >
              Status Filter
            </div>
            <nav className="flex flex-row lg:flex-col flex-wrap gap-1.5" aria-label="Assignment status filter">
              {filterItems.map((item) => {
                const active = filter === item.key;
                return (
                  <button
                    type="button"
                    key={item.key}
                    onClick={() => setFilter(item.key)}
                    className={`cursor-pointer px-3.5 py-2.5 rounded-xl text-xs font-semibold capitalize transition flex items-center justify-between gap-3 ${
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
                    <span>{item.label}</span>
                    <span className="font-mono lum-tabular text-[10px] opacity-80">
                      {item.count}
                    </span>
                  </button>
                );
              })}
            </nav>
          </div>

          {/* Coursework Completion Vitality Card */}
          <div className="lum-card p-5 flex items-center gap-4">
            <LuminousRing
              value={totalSolved}
              max={totalProblems || 1}
              size={72}
              stroke={7}
              flow="water"
              label={`${totalProblems > 0 ? Math.round((totalSolved / totalProblems) * 100) : 0}%`}
              sublabel="done"
            />
            <div className="min-w-0">
              <div
                className="font-mono text-[10px] uppercase tracking-widest"
                style={{ color: "var(--lum-ink-muted)" }}
              >
                Progress
              </div>
              <div
                className="lum-display lum-tabular text-lg font-bold mt-0.5"
                style={{ color: "var(--lum-ink)" }}
              >
                {totalSolved} / {totalProblems}
              </div>
              <div className="text-[11px]" style={{ color: "var(--lum-ink-muted)" }}>
                Problems verified
              </div>
            </div>
          </div>
        </aside>

        {/* Right Timeline Assignment Stream */}
        <div className="flex-1 min-w-0 w-full">
          {filtered.length > 0 ? (
            <div className="relative space-y-4">
              {/* Vertical Timeline Rail */}
              <div
                className="hidden sm:block absolute left-5 top-6 bottom-6 w-px"
                style={{ background: "var(--lum-ghost-border)" }}
                aria-hidden="true"
              />

              {filtered.map((asg) => {
                const solvedCount = asg.submittedProblems?.length || 0;
                const totalCount = asg.problems?.length || 1;
                const pct = Math.min(100, Math.round((solvedCount / totalCount) * 100));
                const isCompleted = asg.status === "completed";

                return (
                  <div key={asg.id} className="relative sm:pl-14">
                    {/* Timeline Node */}
                    <div
                      className="hidden sm:flex absolute left-1.5 top-6 w-7 h-7 rounded-full items-center justify-center z-10"
                      style={{
                        background: isCompleted
                          ? "var(--lum-primary-container)"
                          : "var(--lum-secondary-container)",
                        color: isCompleted ? "var(--lum-primary)" : "var(--lum-secondary)",
                        boxShadow: "0 0 0 4px var(--lum-surface)",
                      }}
                      aria-hidden="true"
                    >
                      {isCompleted ? <CheckCircle size={14} /> : <Clock size={14} />}
                    </div>

                    <div className="lum-card-elevated p-6 flex flex-col xl:flex-row xl:items-center justify-between gap-5 hover:-translate-y-0.5">
                      <div className="space-y-2.5 flex-1 min-w-0">
                        <div className="flex flex-wrap items-center gap-2">
                          <span className="lum-chip lum-chip-water font-mono text-[10px] uppercase">
                            {asg.courseTitle}
                          </span>
                          <span
                            className={`lum-chip font-mono text-[10px] uppercase ${
                              isCompleted ? "lum-chip-energy" : ""
                            }`}
                          >
                            {isCompleted ? "Completed" : "Active"}
                          </span>
                          <span className="text-xs" style={{ color: "var(--lum-ink-muted)" }}>
                            · Instructor: {asg.teacherName}
                          </span>
                        </div>

                        <h2
                          className="lum-display text-lg font-bold"
                          style={{ color: "var(--lum-ink)" }}
                        >
                          {asg.title}
                        </h2>

                        <p className="text-xs leading-relaxed" style={{ color: "var(--lum-ink-muted)" }}>
                          {asg.description}
                        </p>

                        <div
                          className="flex flex-wrap items-center gap-x-4 gap-y-1 text-xs pt-1 font-mono lum-tabular"
                          style={{ color: "var(--lum-ink-muted)" }}
                        >
                          <span className="inline-flex items-center gap-1.5">
                            <Calendar size={12} />
                            <span>
                              Due: {formatDate(asg.deadline)} ({timeUntil(asg.deadline)})
                            </span>
                          </span>
                          <span>
                            Problems: {solvedCount} of {totalCount} Solved
                          </span>
                          {asg.score !== undefined && (
                            <span className="font-bold" style={{ color: "var(--lum-primary)" }}>
                              Score: {asg.score}/{asg.maxScore}
                            </span>
                          )}
                        </div>

                        {/* Inline Progress Track */}
                        <div className="pt-1 max-w-md">
                          <div
                            className="h-1.5 w-full rounded-full overflow-hidden"
                            style={{ background: "var(--lum-surface-highest)" }}
                          >
                            <div
                              className="h-full rounded-full transition-all duration-500"
                              style={{
                                width: `${pct}%`,
                                background: isCompleted
                                  ? "var(--lum-primary)"
                                  : "var(--lum-secondary)",
                              }}
                            />
                          </div>
                        </div>
                      </div>

                      <div className="flex items-center shrink-0 self-end xl:self-center">
                        <Link
                          to={`/assignments/${asg.id}`}
                          className="lum-btn-water px-4 py-2.5 text-xs"
                        >
                          <span>Open Assignment</span>
                          <ChevronRight size={13} />
                        </Link>
                      </div>
                    </div>
                  </div>
                );
              })}
            </div>
          ) : (
            <div className="lum-card p-10 text-center space-y-3">
              <ClipboardList
                size={28}
                className="mx-auto"
                style={{ color: "var(--lum-ink-subtle)" }}
              />
              <p className="lum-display text-base font-semibold" style={{ color: "var(--lum-ink)" }}>
                No {filter === "all" ? "" : `${filter} `}assignments found
              </p>
              {filter !== "all" && (
                <button
                  type="button"
                  onClick={() => setFilter("all")}
                  className="lum-btn-ghost px-4 py-2 text-xs"
                >
                  Show all sets
                </button>
              )}
            </div>
          )}
        </div>
      </div>
    </div>
  );
}
