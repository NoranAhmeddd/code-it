import React, { useEffect, useState } from "react";
import { useParams, Link } from "@/app/router-compat";
import api from "../services/api";
import { useSubmission, isPendingVerdict } from "../hooks/useSubmission";
import { useApp } from "../context/AppContext";
import { getRatingColor, getVerdictColor } from "../utils/helpers";
import CodeViewerModal from "../components/CodeViewerModal";
import {
  Play,
  Send,
  ChevronLeft,
  Clock,
  HardDrive,
  Check,
  Copy,
  AlertCircle,
  Trophy,
  CheckCircle,
  FileText,
  BookOpen,
  History,
} from "lucide-react";

function formatRemaining(targetIso) {
  if (!targetIso) return "00:00:00";
  const diffMs = Math.max(0, new Date(targetIso).getTime() - Date.now());
  const totalSecs = Math.floor(diffMs / 1000);
  const h = Math.floor(totalSecs / 3600);
  const m = Math.floor((totalSecs % 3600) / 60);
  const s = totalSecs % 60;
  return `${String(h).padStart(2, "0")}:${String(m).padStart(2, "0")}:${String(s).padStart(2, "0")}`;
}

const STARTER_CODE = {
  "C++": `#include <bits/stdc++.h>
using namespace std;

int main() {
    ios_base::sync_with_stdio(false);
    cin.tie(NULL);

    int n;
    if (!(cin >> n)) return 0;

    // Write your solution here
    cout << "Ready\\n";
    return 0;
}`,
};

export default function ProblemDetailPage() {
  const { id, contestId } = useParams();
  const { currentUser, problems: customProblems } = useApp();
  const viewerUsername = currentUser?.username || "";

  const [problem, setProblem] = useState(null);
  const [contest, setContest] = useState(null);
  const [, setTick] = useState(0);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);
  const [reloadTick, setReloadTick] = useState(0);
  const [leftTab, setLeftTab] = useState("statement");
  const [showEditorial, setShowEditorial] = useState(false);
  const [editorial, setEditorial] = useState(null);
  const [editorialLoading, setEditorialLoading] = useState(false);
  const [editorialLoaded, setEditorialLoaded] = useState(false);

  useEffect(() => {
    const controller = new AbortController();
    setLoading(true);
    setError(null);

    const problemPromise = api.getProblem(id, {
      user: viewerUsername,
      signal: controller.signal,
    });
    const contestPromise = contestId
      ? api.getContest(contestId, { user: viewerUsername, signal: controller.signal })
      : Promise.resolve(null);

    Promise.all([problemPromise, contestPromise])
      .then(([fetched, fetchedContest]) => {
        if (controller.signal.aborted) return;
        if (fetched) {
          setProblem(fetched);
        } else {
          const localMatch = customProblems?.find((p) => p.id === id && p.isCustom);
          setProblem(localMatch || null);
        }
        setContest(fetchedContest || null);
        setLoading(false);
      })
      .catch((err) => {
        if (err.name === "AbortError" || controller.signal.aborted) return;
        setError(err.message || "Failed to load problem details.");
        setLoading(false);
      });

    return () => controller.abort();
  }, [id, contestId, viewerUsername, customProblems, reloadTick]);

  useEffect(() => {
    if (!contest || contest.status === "past" || contest.status === "cancelled") return;
    const timer = setInterval(() => setTick((n) => n + 1), 1000);
    return () => clearInterval(timer);
  }, [contest]);

  const [language, setLanguage] = useState("C++");
  const [code, setCode] = useState(STARTER_CODE["C++"]);
  const [hasEditedCode, setHasEditedCode] = useState(false);
  const [submitterHandle, setSubmitterHandle] = useState(viewerUsername || "ahmed_cp");
  const [customInput, setCustomInput] = useState("");
  const [copiedIndex, setCopiedIndex] = useState(null);
  const [selectedSubmissionCode, setSelectedSubmissionCode] = useState(null);

  const {
    submitCode,
    runCode,
    loadSubmissions,
    isSubmitting,
    isRunning,
    submitError,
    lastSubmission,
    runResult,
    submissionHistory,
  } = useSubmission();

  useEffect(() => {
    if (viewerUsername) {
      setSubmitterHandle(viewerUsername);
    }
  }, [viewerUsername]);

  const activeContestCode = contest?.contestCode || contestId || "";
  const isContestLive = Boolean(
    contestId &&
      contest &&
      contest.status !== "cancelled" &&
      Date.now() >= new Date(contest.startTime).getTime() &&
      Date.now() < new Date(contest.endTime).getTime(),
  );

  useEffect(() => {
    if (problem?.id) {
      loadSubmissions(submitterHandle, problem.problemCode || problem.id, activeContestCode);
    }
  }, [problem?.id, problem?.problemCode, submitterHandle, activeContestCode, loadSubmissions]);

  const handleLanguageChange = (nextLang) => {
    setLanguage(nextLang);
    if (!hasEditedCode && STARTER_CODE[nextLang]) {
      setCode(STARTER_CODE[nextLang]);
    }
  };

  useEffect(() => {
    setShowEditorial(false);
    setEditorial(null);
    setEditorialLoaded(false);
    setLeftTab("statement");
  }, [id]);

  useEffect(() => {
    if (!isContestLive) return;
    setShowEditorial(false);
    setEditorial(null);
    setEditorialLoaded(false);
    setLeftTab("statement");
  }, [isContestLive]);

  const handleToggleEditorial = async () => {
    if (isContestLive) return;
    const next = !showEditorial;
    setShowEditorial(next);
    if (next && !editorialLoaded && problem) {
      setEditorialLoading(true);
      try {
        const res = await api.getProblemEditorial(problem.problemCode || problem.id);
        setEditorial(res);
      } catch {
        setEditorial(null);
      } finally {
        setEditorialLoading(false);
        setEditorialLoaded(true);
      }
    }
  };

  const handleSubmit = () => {
    if (!problem) return;
    submitCode(
      problem.problemCode || problem.id,
      code,
      language,
      problem.title,
      submitterHandle,
      activeContestCode,
    );
  };

  const handleRun = () => {
    runCode(problem.id, code, language, customInput);
  };

  const copySample = (text, idx) => {
    navigator.clipboard?.writeText(text);
    setCopiedIndex(idx);
    setTimeout(() => setCopiedIndex(null), 1500);
  };

  if (loading) {
    return (
      <div className="max-w-7xl mx-auto px-4 py-16 text-center text-xs font-mono text-slate-400">
        Loading problem {id}...
      </div>
    );
  }

  if (error) {
    return (
      <div className="max-w-3xl mx-auto px-4 py-12">
        <div className="cp-card p-6 border-red-500/40 bg-red-950/20 flex items-center justify-between gap-4 text-xs text-red-200">
          <div className="flex items-center gap-2">
            <AlertCircle size={16} className="text-red-400 shrink-0" />
            <span>{error}</span>
          </div>
          <div className="flex items-center gap-2">
            <button
              type="button"
              onClick={() => setReloadTick((t) => t + 1)}
              className="px-3 py-1.5 bg-red-600 hover:bg-red-500 text-white rounded font-semibold transition"
            >
              Retry
            </button>
            <Link
              to="/problems"
              className="px-3 py-1.5 bg-slate-800 hover:bg-slate-700 text-slate-200 rounded font-semibold transition"
            >
              Back to Problemset
            </Link>
          </div>
        </div>
      </div>
    );
  }

  if (!problem) {
    return (
      <div className="max-w-3xl mx-auto px-4 py-16 text-center space-y-4">
        <h1 className="text-xl font-bold text-white">Problem Not Found</h1>
        <p className="text-xs text-slate-400">
          No problem matching <span className="font-mono text-slate-200">{id}</span> was found.
        </p>
        <Link
          to="/problems"
          className="inline-flex items-center gap-1 px-4 py-2 bg-blue-600 hover:bg-blue-500 text-white rounded-md text-xs font-semibold transition"
        >
          <ChevronLeft size={14} />
          <span>Back to Problemset</span>
        </Link>
      </div>
    );
  }

  const contestProblems = contest?.problems || [];
  const currentContestProblem = contestProblems.find(
    (cp) => cp.id === id || cp.problemCode === problem.problemCode || String(cp.problemId) === String(problem.problemId),
  );
  const nowMs = Date.now();
  const contestStartMs = contest ? new Date(contest.startTime).getTime() : 0;
  const contestEndMs = contest ? new Date(contest.endTime).getTime() : 0;
  const contestEffectiveStatus = contest
    ? contest.status === "cancelled"
      ? "cancelled"
      : Number.isFinite(contestEndMs) && nowMs >= contestEndMs
        ? "past"
        : Number.isFinite(contestStartMs) && nowMs >= contestStartMs
          ? "active"
          : contest.status || "upcoming"
    : null;

  const isContestProblemSolved = (cp) => {
    const viewerLower = String(viewerUsername || "").toLowerCase();
    return (contest?.submissions || []).some(
      (s) =>
        (s.problem_code === cp.problemCode || s.problem_id === cp.problemId) &&
        s.verdict === "AC" &&
        (!viewerLower || String(s.username || "").toLowerCase() === viewerLower),
    );
  };

  return (
    <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-6 lg:py-8 space-y-6">
      {/* Contest Context Bar when opened from a contest */}
      {contestId && contest && (
        <div className="cp-card p-4 border-blue-500/30 flex flex-wrap items-center justify-between gap-4">
          <div className="flex flex-wrap items-center gap-3">
            <Link
              to={`/contests/${contest.id}`}
              className="arena-btn-secondary px-3 py-1.5 text-xs"
            >
              <ChevronLeft size={14} />
              <span>Contest Console</span>
            </Link>
            <div className="flex items-center gap-2 text-xs">
              <Trophy size={15} className="text-amber-400 shrink-0" />
              <span className="font-semibold text-slate-50">{contest.name}</span>
              <span className="text-[11px] font-mono text-slate-400">({contest.contestCode})</span>
            </div>
          </div>

          <div className="flex flex-wrap items-center gap-3">
            {contestProblems.length > 0 && (
              <div className="flex items-center gap-1">
                {contestProblems.map((cp) => {
                  const isCurrent =
                    cp.id === id || cp.problemCode === problem.problemCode;
                  const solved = isContestProblemSolved(cp);
                  return (
                    <Link
                      key={cp.label || cp.id}
                      to={`/contests/${contest.id}/problems/${cp.id}`}
                      className={`inline-flex items-center gap-1 px-2.5 py-1 rounded-md text-xs font-mono font-semibold transition ${
                        isCurrent
                          ? "bg-blue-600 text-white shadow-sm"
                          : solved
                            ? "bg-emerald-500/15 text-emerald-300 border border-emerald-500/35 hover:bg-emerald-500/25"
                            : "bg-[#192338] text-slate-300 border border-slate-700/60 hover:bg-slate-700/70"
                      }`}
                    >
                      <span>{cp.label || cp.id}</span>
                      {solved && <CheckCircle size={11} />}
                    </Link>
                  );
                })}
              </div>
            )}

            <div className="px-3 py-1.5 rounded-lg bg-[#0b1120] border border-slate-800 text-xs font-mono arena-tabular">
              {contestEffectiveStatus === "active" ? (
                <span className="text-rose-400 font-semibold">
                  Remaining: {formatRemaining(contest.endTime)}
                </span>
              ) : contestEffectiveStatus === "upcoming" ? (
                <span className="text-blue-400 font-semibold">
                  Starts In: {formatRemaining(contest.startTime)}
                </span>
              ) : contestEffectiveStatus === "cancelled" ? (
                <span className="text-slate-400">Cancelled</span>
              ) : (
                <span className="text-slate-400">Contest Ended</span>
              )}
            </div>
          </div>
        </div>
      )}

      {/* Top Breadcrumb & Resource Limits */}
      <div className="border-b border-slate-800/80 pb-4 flex flex-wrap items-center justify-between gap-4 text-xs">
        <div className="flex items-center space-x-2">
          <Link
            to={contestId ? `/contests/${contestId}` : "/problems"}
            className="text-blue-400 hover:text-blue-300 hover:underline font-semibold flex items-center space-x-1"
          >
            <ChevronLeft size={15} />
            <span>{contestId ? contest?.name || "Contest" : "Problemset"}</span>
          </Link>
          <span className="text-slate-600">/</span>
          <span className="font-semibold text-slate-100">
            {currentContestProblem?.label ? `${currentContestProblem.label}. ` : `${problem.id}. `}
            {problem.title}
          </span>
        </div>

        <div className="flex items-center space-x-5 text-slate-400 font-mono arena-tabular">
          <span className="flex items-center space-x-1.5">
            <Clock size={13} className="text-blue-400" />
            <span>
              Time: <strong className="text-slate-100">{problem.timeLimit}</strong>
            </span>
          </span>
          <span className="flex items-center space-x-1.5">
            <HardDrive size={13} className="text-cyan-400" />
            <span>
              Memory: <strong className="text-slate-100">{problem.memoryLimit}</strong>
            </span>
          </span>
        </div>
      </div>

      {/* Full-Bleed Sticky IDE Split Workspace */}
      <div className="flex flex-col lg:flex-row gap-5 items-stretch">
        {/* Left Pane: Sticky Tabbed Statement / Editorial / Submissions */}
        <div className="lg:w-[46%] lum-card-elevated flex flex-col overflow-hidden lg:sticky lg:top-24 lg:max-h-[calc(100vh-7rem)]">
          {/* Header & Tab Rail */}
          <div
            className="px-6 pt-5 pb-3 space-y-4 shrink-0"
            style={{ backgroundColor: "var(--lum-surface-low)" }}
          >
            <div>
              <h1
                className="lum-display text-xl sm:text-2xl font-bold"
                style={{ color: "var(--lum-ink)" }}
              >
                {problem.id}. {problem.title}
              </h1>
              <div className="flex flex-wrap items-center gap-2 mt-2 text-xs">
                <span className="lum-chip font-mono lum-tabular">
                  Rating: <strong className={getRatingColor(problem.rating)}>{problem.rating}</strong>
                </span>
                {!isContestLive &&
                  (problem.tags || []).map((t) => (
                    <span key={t} className="lum-chip font-mono text-[10px]">
                      {t}
                    </span>
                  ))}
              </div>
            </div>

            <div className="flex items-center gap-1.5 text-xs">
              <button
                type="button"
                onClick={() => setLeftTab("statement")}
                className={`cursor-pointer inline-flex items-center gap-1.5 px-3.5 py-1.5 rounded-full font-semibold transition ${
                  leftTab === "statement" ? "lum-btn-energy !rounded-full" : "lum-chip"
                }`}
              >
                <FileText size={12} />
                <span>Statement</span>
              </button>
              {!isContestLive && (
                <button
                  type="button"
                  onClick={() => {
                    setLeftTab("editorial");
                    if (!showEditorial) handleToggleEditorial();
                  }}
                  className={`cursor-pointer inline-flex items-center gap-1.5 px-3.5 py-1.5 rounded-full font-semibold transition ${
                    leftTab === "editorial" ? "lum-btn-water !rounded-full" : "lum-chip"
                  }`}
                >
                  <BookOpen size={12} />
                  <span>Editorial</span>
                </button>
              )}
              <button
                type="button"
                onClick={() => setLeftTab("submissions")}
                className={`cursor-pointer inline-flex items-center gap-1.5 px-3.5 py-1.5 rounded-full font-semibold transition ${
                  leftTab === "submissions" ? "lum-btn-water !rounded-full" : "lum-chip"
                }`}
              >
                <History size={12} />
                <span>History ({submissionHistory.length})</span>
              </button>
            </div>
          </div>

          {/* Scrollable Body */}
          <div className="p-6 overflow-y-auto space-y-6 text-sm leading-relaxed flex-1">
            {leftTab === "statement" && (
              <>
                <div className="text-[13.5px] space-y-3" style={{ color: "var(--lum-ink)" }}>
                  <p>{problem.statement}</p>
                </div>

                <div className="space-y-1 text-xs">
                  <h3
                    className="font-bold uppercase tracking-widest font-mono text-[11px]"
                    style={{ color: "var(--lum-ink-muted)" }}
                  >
                    Input Format
                  </h3>
                  <p className="leading-relaxed" style={{ color: "var(--lum-ink-muted)" }}>
                    {problem.inputSpec}
                  </p>
                </div>

                <div className="space-y-1 text-xs">
                  <h3
                    className="font-bold uppercase tracking-widest font-mono text-[11px]"
                    style={{ color: "var(--lum-ink-muted)" }}
                  >
                    Output Format
                  </h3>
                  <p className="leading-relaxed" style={{ color: "var(--lum-ink-muted)" }}>
                    {problem.outputSpec}
                  </p>
                </div>

                {problem.constraints && (
                  <div className="space-y-1 text-xs">
                    <h3
                      className="font-bold uppercase tracking-widest font-mono text-[11px]"
                      style={{ color: "var(--lum-ink-muted)" }}
                    >
                      Constraints
                    </h3>
                    <p
                      className="font-mono p-3 rounded-xl"
                      style={{
                        backgroundColor: "var(--lum-surface-low)",
                        color: "var(--lum-ink)",
                      }}
                    >
                      {problem.constraints}
                    </p>
                  </div>
                )}

                {problem.examples && (
                  <div className="space-y-4">
                    <h3
                      className="font-bold uppercase tracking-widest font-mono text-[11px]"
                      style={{ color: "var(--lum-ink-muted)" }}
                    >
                      Sample Tests
                    </h3>
                    {problem.examples.map((ex, i) => (
                      <div
                        key={i}
                        className="rounded-2xl overflow-hidden text-xs font-mono"
                        style={{ backgroundColor: "var(--lum-surface-low)" }}
                      >
                        <div
                          className="px-4 py-2 font-semibold flex justify-between items-center"
                          style={{
                            backgroundColor: "var(--lum-surface-container)",
                            color: "var(--lum-ink-muted)",
                          }}
                        >
                          <span>Input</span>
                          <button
                            type="button"
                            onClick={() => copySample(ex.input, i)}
                            className="cursor-pointer hover:underline font-medium text-[11px] flex items-center gap-1"
                            style={{ color: "var(--lum-primary)" }}
                          >
                            {copiedIndex === i ? <Check size={12} /> : <Copy size={12} />}
                            <span>{copiedIndex === i ? "Copied" : "Copy"}</span>
                          </button>
                        </div>
                        <pre
                          className="p-3.5 overflow-x-auto whitespace-pre"
                          style={{ color: "var(--lum-ink)" }}
                        >
                          {ex.input}
                        </pre>

                        <div
                          className="px-4 py-2 font-semibold"
                          style={{
                            backgroundColor: "var(--lum-surface-container)",
                            color: "var(--lum-ink-muted)",
                          }}
                        >
                          Output
                        </div>
                        <pre
                          className="p-3.5 overflow-x-auto whitespace-pre"
                          style={{ color: "var(--lum-ink)" }}
                        >
                          {ex.output}
                        </pre>

                        {ex.explanation && (
                          <div
                            className="p-3.5 font-sans text-xs leading-relaxed"
                            style={{ color: "var(--lum-ink-muted)" }}
                          >
                            <strong style={{ color: "var(--lum-ink)" }}>Explanation:</strong>{" "}
                            {ex.explanation}
                          </div>
                        )}
                      </div>
                    ))}
                  </div>
                )}

                {!isContestLive && (
                  <div className="pt-2">
                    <button
                      type="button"
                      onClick={() => {
                        handleToggleEditorial();
                        if (!showEditorial) setLeftTab("editorial");
                      }}
                      className="lum-btn-secondary px-4 py-2 text-xs"
                    >
                      {showEditorial ? "Hide Editorial" : "View Editorial"}
                    </button>
                  </div>
                )}
              </>
            )}

            {leftTab === "editorial" && !isContestLive && (
              <div className="space-y-4 text-xs">
                <div className="flex items-center justify-between">
                  <h3
                    className="lum-display text-base font-bold"
                    style={{ color: "var(--lum-ink)" }}
                  >
                    Problem Editorial
                  </h3>
                  <button
                    type="button"
                    onClick={handleToggleEditorial}
                    className="lum-btn-ghost px-3 py-1 text-xs"
                  >
                    {showEditorial ? "Hide Editorial" : "View Editorial"}
                  </button>
                </div>

                {!showEditorial ? (
                  <p style={{ color: "var(--lum-ink-muted)" }}>
                    Click &ldquo;View Editorial&rdquo; to reveal the solution approach.
                  </p>
                ) : editorialLoading ? (
                  <p style={{ color: "var(--lum-ink-muted)" }}>Loading editorial...</p>
                ) : !editorial ? (
                  <p style={{ color: "var(--lum-ink-muted)" }}>
                    No editorial published for this problem yet.
                  </p>
                ) : (
                  <div
                    className="rounded-2xl p-5 space-y-3"
                    style={{ backgroundColor: "var(--lum-surface-low)" }}
                  >
                    <div className="flex flex-wrap items-center justify-between gap-2">
                      <h4
                        className="lum-display font-bold text-base"
                        style={{ color: "var(--lum-ink)" }}
                      >
                        {editorial.title}
                      </h4>
                      <span
                        className="font-mono text-[11px]"
                        style={{ color: "var(--lum-ink-muted)" }}
                      >
                        By {editorial.author}
                      </span>
                    </div>
                    {(editorial.timeComplexity || editorial.spaceComplexity) && (
                      <div className="flex flex-wrap gap-2 font-mono text-[11px]">
                        {editorial.timeComplexity && (
                          <span className="lum-chip lum-chip-energy">
                            Time: {editorial.timeComplexity}
                          </span>
                        )}
                        {editorial.spaceComplexity && (
                          <span className="lum-chip lum-chip-water">
                            Space: {editorial.spaceComplexity}
                          </span>
                        )}
                      </div>
                    )}
                    <div
                      className="whitespace-pre-line leading-relaxed pt-1"
                      style={{ color: "var(--lum-ink)" }}
                    >
                      {editorial.content}
                    </div>
                  </div>
                )}
              </div>
            )}

            {leftTab === "submissions" && (
              <div className="space-y-3">
                {submissionHistory.length === 0 ? (
                  <p className="text-xs py-6 text-center" style={{ color: "var(--lum-ink-muted)" }}>
                    No submissions for this problem yet. Submit your solution in the Code Studio.
                  </p>
                ) : (
                  <div className="rounded-2xl overflow-hidden" style={{ backgroundColor: "var(--lum-surface-low)" }}>
                    <table className="lum-table">
                      <thead>
                        <tr>
                          <th>#</th>
                          <th>Verdict</th>
                          <th>Time</th>
                          <th>Memory</th>
                          <th className="text-right">Action</th>
                        </tr>
                      </thead>
                      <tbody>
                        {submissionHistory.map((s) => (
                          <tr key={s.id}>
                            <td className="font-mono" style={{ color: "var(--lum-ink-muted)" }}>
                              {s.id}
                            </td>
                            <td>
                              <span className={`font-mono font-bold ${getVerdictColor(s.verdict)}`}>
                                {s.verdict}
                              </span>
                            </td>
                            <td className="font-mono">
                              {s.time !== undefined ? `${s.time} ms` : "—"}
                            </td>
                            <td className="font-mono">
                              {s.memory !== undefined ? `${s.memory} MB` : "—"}
                            </td>
                            <td className="text-right">
                              <button
                                type="button"
                                onClick={() => setSelectedSubmissionCode(s)}
                                className="lum-btn-secondary px-3 py-1 text-xs"
                              >
                                View Code
                              </button>
                            </td>
                          </tr>
                        ))}
                      </tbody>
                    </table>
                  </div>
                )}
              </div>
            )}
          </div>
        </div>

        {/* Right Pane: Full-Height Obsidian Code Studio + Docked Console */}
        <div className="lg:w-[54%] flex flex-col gap-4">
          <div className="lum-card-elevated overflow-hidden flex flex-col">
            {/* Editor Command Bar */}
            <div
              className="px-4 py-3 flex flex-wrap items-center justify-between gap-3 text-xs"
              style={{ backgroundColor: "var(--lum-surface-container)" }}
            >
              <div className="flex flex-wrap items-center gap-3">
                <div className="flex items-center gap-2">
                  <label
                    htmlFor="problem-compiler"
                    className="font-semibold"
                    style={{ color: "var(--lum-ink-muted)" }}
                  >
                    Compiler:
                  </label>
                  <select
                    id="problem-compiler"
                    value={language}
                    onChange={(e) => handleLanguageChange(e.target.value)}
                    className="lum-select px-3 py-1.5 text-xs font-semibold"
                  >
                    <option value="C++">C++17 (GNU G++)</option>
                    <option value="Python">Python 3.11</option>
                  </select>
                </div>

                <div className="flex items-center gap-1.5">
                  <span className="font-medium" style={{ color: "var(--lum-ink-muted)" }}>
                    Handle:
                  </span>
                  <input
                    type="text"
                    value={submitterHandle}
                    onChange={(e) => setSubmitterHandle(e.target.value)}
                    aria-label="Submitter handle"
                    className="lum-input w-28 px-2.5 py-1.5 font-mono text-xs"
                  />
                </div>
              </div>

              <div className="flex items-center gap-2">
                <button
                  type="button"
                  onClick={handleRun}
                  disabled={isRunning}
                  className="lum-btn-water px-4 py-2 text-xs"
                >
                  <Play size={12} />
                  <span>{isRunning ? "Running..." : "Run Test"}</span>
                </button>
                <button
                  type="button"
                  onClick={handleSubmit}
                  disabled={isSubmitting || !code.trim()}
                  className="lum-btn-energy px-5 py-2 text-xs"
                >
                  <Send size={12} />
                  <span>{isSubmitting ? "Submitting..." : "Submit Solution"}</span>
                </button>
              </div>
            </div>

            {/* Tall Obsidian Code Editor */}
            <textarea
              aria-label="Code editor"
              value={code}
              onChange={(e) => {
                setCode(e.target.value);
                setHasEditedCode(true);
              }}
              rows={20}
              className="w-full p-5 font-mono text-[13px] arena-code-dark focus:outline-none resize-y leading-relaxed border-none"
              spellCheck="false"
            />

            {/* Docked Bottom Stdin Panel */}
            <div
              className="p-4 text-xs space-y-2"
              style={{
                backgroundColor: "var(--lum-surface-low)",
                borderTop: "1px solid var(--lum-ghost-border)",
              }}
            >
              <label
                htmlFor="problem-custom-stdin"
                className="font-bold block font-mono text-[11px] uppercase tracking-widest"
                style={{ color: "var(--lum-ink-muted)" }}
              >
                Custom Stdin:
              </label>
              <textarea
                id="problem-custom-stdin"
                value={customInput}
                onChange={(e) => setCustomInput(e.target.value)}
                rows={2}
                placeholder="Custom testcase input..."
                className="lum-input w-full p-3 font-mono text-xs"
              />
            </div>
          </div>

          {/* Submission Error */}
          {submitError && (
            <div
              className="lum-card p-4 text-xs flex flex-wrap items-center justify-between gap-2"
              style={{
                backgroundColor: "var(--lum-danger-bg)",
                color: "var(--lum-danger)",
              }}
            >
              <div className="flex items-center gap-2">
                <AlertCircle size={15} className="shrink-0" />
                <span>{submitError.message || "Failed to submit solution."}</span>
              </div>
              {submitError.status === 404 && submitterHandle !== "ahmed_cp" && (
                <button
                  type="button"
                  onClick={() => setSubmitterHandle("ahmed_cp")}
                  className="lum-btn-secondary px-3 py-1 text-xs"
                >
                  Use seeded handle &quot;ahmed_cp&quot;
                </button>
              )}
            </div>
          )}

          {/* Test Runner Output */}
          {runResult && (
            <div className="lum-card-elevated p-5 space-y-2.5 text-xs">
              <div className="font-bold uppercase tracking-widest font-mono text-[11px] flex justify-between">
                <span style={{ color: "var(--lum-secondary)" }}>Execution Result:</span>
                <span className="lum-tabular" style={{ color: "var(--lum-ink-muted)" }}>
                  {runResult.time} ms · {runResult.memory} MB
                </span>
              </div>
              <pre className="p-3.5 rounded-xl font-mono overflow-x-auto arena-code-dark">
                {runResult.stdout}
              </pre>
            </div>
          )}

          {/* Judge Verdict Box */}
          {(isSubmitting || lastSubmission) && (
            <div className="lum-card-elevated p-5 space-y-2.5 text-xs">
              <div
                className="font-bold uppercase tracking-widest font-mono text-[11px]"
                style={{ color: "var(--lum-ink-muted)" }}
              >
                Judge Verdict
              </div>

              {isSubmitting || (lastSubmission && isPendingVerdict(lastSubmission.verdict)) ? (
                <div
                  className="p-4 rounded-xl font-mono font-bold flex items-center gap-2.5"
                  style={{
                    backgroundColor: "var(--lum-secondary-fixed)",
                    color: "var(--lum-on-secondary-fixed)",
                  }}
                >
                  <span
                    className="w-2.5 h-2.5 rounded-full animate-ping shrink-0"
                    style={{ backgroundColor: "var(--lum-secondary-glow)" }}
                  />
                  <span>
                    {lastSubmission
                      ? `Submission #${lastSubmission.id}: ${lastSubmission.verdict} — judging in Docker sandbox...`
                      : "Submitting solution to judge queue..."}
                  </span>
                </div>
              ) : (
                <div
                  className="p-4 rounded-xl font-mono font-bold text-sm flex items-center justify-between"
                  style={
                    lastSubmission.verdict === "AC"
                      ? {
                          backgroundColor: "var(--lum-primary-fixed)",
                          color: "var(--lum-on-primary-fixed)",
                        }
                      : {
                          backgroundColor: "var(--lum-danger-bg)",
                          color: "var(--lum-danger)",
                        }
                  }
                >
                  <span>
                    {lastSubmission.verdict === "AC"
                      ? `✓ Accepted (AC)${lastSubmission.passedTests ? ` • ${lastSubmission.passedTests}` : ""}`
                      : `✗ ${lastSubmission.verdict}${lastSubmission.passedTests ? ` (${lastSubmission.passedTests} passed)` : ""}`}
                  </span>
                  <span className="text-xs font-normal opacity-85 lum-tabular">
                    {lastSubmission.time !== undefined ? `${lastSubmission.time} ms` : "—"} ·{" "}
                    {lastSubmission.memory !== undefined ? `${lastSubmission.memory} MB` : "—"}
                  </span>
                </div>
              )}
            </div>
          )}

          {/* Compact Recent Submissions Strip (also accessible via left History tab) */}
          {submissionHistory.length > 0 && leftTab !== "submissions" && (
            <div className="lum-card overflow-hidden">
              <div
                className="px-4 py-3 text-xs font-bold uppercase tracking-widest lum-display"
                style={{
                  backgroundColor: "var(--lum-surface-container)",
                  color: "var(--lum-ink)",
                }}
              >
                My Problem Submissions
              </div>
              <table className="lum-table">
                <thead>
                  <tr>
                    <th>#</th>
                    <th>Verdict</th>
                    <th>Time</th>
                    <th>Memory</th>
                    <th className="text-right">Action</th>
                  </tr>
                </thead>
                <tbody>
                  {submissionHistory.map((s) => (
                    <tr key={s.id}>
                      <td className="font-mono" style={{ color: "var(--lum-ink-muted)" }}>
                        {s.id}
                      </td>
                      <td>
                        <span className={`font-mono font-bold ${getVerdictColor(s.verdict)}`}>
                          {s.verdict}
                        </span>
                      </td>
                      <td className="font-mono">{s.time !== undefined ? `${s.time} ms` : "—"}</td>
                      <td className="font-mono">
                        {s.memory !== undefined ? `${s.memory} MB` : "—"}
                      </td>
                      <td className="text-right">
                        <button
                          type="button"
                          onClick={() => setSelectedSubmissionCode(s)}
                          className="lum-btn-secondary px-3 py-1 text-xs"
                        >
                          View Code
                        </button>
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          )}
        </div>
      </div>

      {/* Code Viewer Modal */}
      {selectedSubmissionCode && (
        <CodeViewerModal
          submission={selectedSubmissionCode}
          onClose={() => setSelectedSubmissionCode(null)}
        />
      )}
    </div>
  );
}
