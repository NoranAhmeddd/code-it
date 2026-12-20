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
  Star,
  AlertCircle,
  Trophy,
  CheckCircle,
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
  const { currentUser, favorites, toggleFavorite, problems: customProblems } = useApp();
  const viewerUsername = currentUser?.username || "";

  const [problem, setProblem] = useState(null);
  const [contest, setContest] = useState(null);
  const [, setTick] = useState(0);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);
  const [reloadTick, setReloadTick] = useState(0);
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

  const isFavorite = problem ? favorites?.includes(problem.id) : false;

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
  }, [id]);

  const handleToggleEditorial = async () => {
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
    <div className="max-w-7xl mx-auto px-4 py-8 space-y-6">
      {/* Contest Context Bar when opened from a contest */}
      {contestId && contest && (
        <div className="cp-card p-4 bg-slate-900/90 border border-blue-500/30 flex flex-wrap items-center justify-between gap-4">
          <div className="flex flex-wrap items-center gap-3">
            <Link
              to={`/contests/${contest.id}`}
              className="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-lg bg-slate-800 hover:bg-slate-700 text-slate-200 text-xs font-semibold transition"
            >
              <ChevronLeft size={14} />
              <span>Contest Console</span>
            </Link>
            <div className="flex items-center gap-2 text-xs">
              <Trophy size={15} className="text-amber-400 shrink-0" />
              <span className="font-bold text-white">{contest.name}</span>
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
                      className={`inline-flex items-center gap-1 px-2.5 py-1 rounded text-xs font-mono font-bold transition ${
                        isCurrent
                          ? "bg-blue-600 text-white shadow-sm"
                          : solved
                            ? "bg-emerald-950/70 text-emerald-400 border border-emerald-500/40 hover:bg-emerald-900/60"
                            : "bg-slate-800 text-slate-300 hover:bg-slate-700"
                      }`}
                    >
                      <span>{cp.label || cp.id}</span>
                      {solved && <CheckCircle size={11} />}
                    </Link>
                  );
                })}
              </div>
            )}

            <div className="px-3 py-1.5 rounded-lg bg-slate-950 border border-slate-800 text-xs font-mono">
              {contestEffectiveStatus === "active" ? (
                <span className="text-rose-400 font-bold">
                  Remaining: {formatRemaining(contest.endTime)}
                </span>
              ) : contestEffectiveStatus === "upcoming" ? (
                <span className="text-blue-400 font-bold">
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
      <div className="border-b border-slate-800 pb-4 flex flex-wrap items-center justify-between gap-4 text-xs">
        <div className="flex items-center space-x-2">
          <Link
            to={contestId ? `/contests/${contestId}` : "/problems"}
            className="text-blue-400 hover:underline font-semibold flex items-center space-x-1"
          >
            <ChevronLeft size={15} />
            <span>{contestId ? contest?.name || "Contest" : "Problemset"}</span>
          </Link>
          <span className="text-slate-600">/</span>
          <span className="font-bold text-slate-200">
            {currentContestProblem?.label ? `${currentContestProblem.label}. ` : `${problem.id}. `}
            {problem.title}
          </span>
        </div>

        <div className="flex items-center space-x-6 text-slate-400 font-mono">
          <span className="flex items-center space-x-1">
            <Clock size={13} className="text-blue-400" />
            <span>
              Time: <strong className="text-slate-200">{problem.timeLimit}</strong>
            </span>
          </span>
          <span className="flex items-center space-x-1">
            <HardDrive size={13} className="text-indigo-400" />
            <span>
              Memory: <strong className="text-slate-200">{problem.memoryLimit}</strong>
            </span>
          </span>
        </div>
      </div>

      {/* Split screen: Left (Statement) + Right (Code Editor & Submissions) */}
      <div className="grid grid-cols-1 lg:grid-cols-2 gap-8">
        {/* Left Side: Statement */}
        <div className="cp-card p-6 space-y-6 text-slate-300 leading-relaxed text-sm">
          <div className="flex items-start justify-between gap-4">
            <div>
              <h1 className="text-xl font-bold text-white tracking-tight">
                {problem.id}. {problem.title}
              </h1>
              <div className="flex items-center space-x-3 mt-1.5 text-xs">
                <span className="text-slate-400">Rating:</span>
                <span className={`font-mono font-bold ${getRatingColor(problem.rating)}`}>
                  {problem.rating}
                </span>
                <span className="text-slate-600">•</span>
                <span className="text-slate-400">Tags: {problem.tags.join(", ")}</span>
              </div>
            </div>

            <button
              onClick={() => toggleFavorite(problem.id)}
              className={`p-2 rounded-lg border transition flex items-center space-x-1.5 text-xs font-semibold ${
                isFavorite
                  ? "bg-amber-500/15 text-amber-400 border-amber-500/30"
                  : "bg-slate-900 text-slate-400 border-slate-800 hover:text-white hover:border-slate-700"
              }`}
              title={isFavorite ? "Remove from favorites" : "Add to favorite problems"}
            >
              <Star size={15} fill={isFavorite ? "currentColor" : "none"} />
              <span>{isFavorite ? "Favorited" : "Favorite"}</span>
            </button>
          </div>

          {/* Statement body */}
          <div className="border-t border-slate-800 pt-4 text-[13.5px] space-y-3 text-slate-200">
            <p>{problem.statement}</p>
          </div>

          {/* Input Specification */}
          <div className="space-y-1 text-xs">
            <h3 className="font-bold uppercase tracking-wider text-slate-400 font-mono text-[11px]">
              Input Format
            </h3>
            <p className="text-slate-300 leading-relaxed">{problem.inputSpec}</p>
          </div>

          {/* Output Specification */}
          <div className="space-y-1 text-xs">
            <h3 className="font-bold uppercase tracking-wider text-slate-400 font-mono text-[11px]">
              Output Format
            </h3>
            <p className="text-slate-300 leading-relaxed">{problem.outputSpec}</p>
          </div>

          {/* Constraints */}
          {problem.constraints && (
            <div className="space-y-1 text-xs">
              <h3 className="font-bold uppercase tracking-wider text-slate-400 font-mono text-[11px]">
                Constraints
              </h3>
              <p className="text-slate-300 font-mono bg-slate-900/60 p-2.5 rounded border border-slate-800">
                {problem.constraints}
              </p>
            </div>
          )}

          {/* Sample Tests */}
          {problem.examples && (
            <div className="space-y-4">
              <h3 className="font-bold uppercase tracking-wider text-slate-400 font-mono text-xs">
                Sample Tests
              </h3>
              {problem.examples.map((ex, i) => (
                <div
                  key={i}
                  className="border border-slate-800 rounded-lg overflow-hidden text-xs font-mono"
                >
                  <div className="bg-slate-900 px-3 py-1.5 font-bold border-b border-slate-800 text-slate-400 flex justify-between items-center">
                    <span>Input</span>
                    <button
                      onClick={() => copySample(ex.input, i)}
                      className="text-blue-400 hover:text-blue-300 font-normal text-[11px] flex items-center space-x-1"
                    >
                      {copiedIndex === i ? (
                        <Check size={12} className="text-emerald-400" />
                      ) : (
                        <Copy size={12} />
                      )}
                      <span>{copiedIndex === i ? "Copied" : "Copy"}</span>
                    </button>
                  </div>
                  <pre className="p-3 bg-slate-950 text-slate-200 overflow-x-auto whitespace-pre">
                    {ex.input}
                  </pre>

                  <div className="bg-slate-900 px-3 py-1.5 font-bold border-t border-b border-slate-800 text-slate-400">
                    Output
                  </div>
                  <pre className="p-3 bg-slate-950 text-slate-200 overflow-x-auto whitespace-pre">
                    {ex.output}
                  </pre>

                  {ex.explanation && (
                    <div className="p-3 bg-slate-900/60 border-t border-slate-800 font-sans text-slate-400 text-xs">
                      <strong className="text-slate-300">Explanation:</strong> {ex.explanation}
                    </div>
                  )}
                </div>
              ))}
            </div>
          )}

          {/* Problem Editorial Toggle & Content */}
          <div className="border-t border-slate-800 pt-4 space-y-3">
            <button
              type="button"
              onClick={handleToggleEditorial}
              className="px-3 py-1.5 rounded-lg bg-slate-900 hover:bg-slate-800 border border-slate-700 text-xs font-semibold text-blue-400 transition"
            >
              {showEditorial ? "Hide Editorial" : "View Editorial"}
            </button>

            {showEditorial && (
              <div className="rounded-xl border border-slate-800 bg-slate-950/70 p-4 space-y-2 text-xs">
                {editorialLoading ? (
                  <p className="text-slate-400">Loading editorial...</p>
                ) : !editorial ? (
                  <p className="text-slate-400">No editorial published for this problem yet.</p>
                ) : (
                  <>
                    <div className="flex flex-wrap items-center justify-between gap-2">
                      <h4 className="font-bold text-white text-sm">{editorial.title}</h4>
                      <span className="text-slate-400 font-mono">By {editorial.author}</span>
                    </div>
                    {(editorial.timeComplexity || editorial.spaceComplexity) && (
                      <div className="flex flex-wrap gap-3 font-mono text-[11px] text-slate-400">
                        {editorial.timeComplexity && <span>Time: {editorial.timeComplexity}</span>}
                        {editorial.spaceComplexity && (
                          <span>Space: {editorial.spaceComplexity}</span>
                        )}
                      </div>
                    )}
                    <div className="text-slate-200 whitespace-pre-line leading-relaxed pt-1">
                      {editorial.content}
                    </div>
                  </>
                )}
              </div>
            )}
          </div>
        </div>

        {/* Right Side: Code Editor & Submission Console */}
        <div className="space-y-5">
          <div className="cp-card overflow-hidden">
            {/* Editor Bar */}
            <div className="bg-slate-900 px-4 py-2.5 border-b border-slate-800 flex flex-wrap items-center justify-between gap-3 text-xs">
              <div className="flex flex-wrap items-center gap-3">
                <div className="flex items-center space-x-2">
                  <label htmlFor="problem-compiler" className="text-slate-400 font-medium">
                    Compiler:
                  </label>
                  <select
                    id="problem-compiler"
                    value={language}
                    onChange={(e) => handleLanguageChange(e.target.value)}
                    className="bg-slate-950 border border-slate-700 rounded px-2.5 py-1 text-slate-200 font-semibold focus:outline-none focus:border-blue-500"
                  >
                    <option value="C++">C++17 (GNU G++)</option>
                    <option value="Python">Python 3.11</option>
                  </select>
                </div>

                <div className="flex items-center space-x-1.5">
                  <span className="text-slate-400 font-medium">Handle:</span>
                  <input
                    type="text"
                    value={submitterHandle}
                    onChange={(e) => setSubmitterHandle(e.target.value)}
                    aria-label="Submitter handle"
                    className="w-28 bg-slate-950 border border-slate-700 rounded px-2 py-1 text-slate-200 font-mono text-xs focus:outline-none focus:border-blue-500"
                  />
                </div>
              </div>

              <div className="flex items-center space-x-2">
                <button
                  onClick={handleRun}
                  disabled={isRunning}
                  className="px-3.5 py-1.5 bg-slate-800 hover:bg-slate-700 text-slate-200 font-semibold rounded-md text-xs transition border border-slate-700 flex items-center space-x-1"
                >
                  <Play size={12} />
                  <span>{isRunning ? "Running..." : "Run Test"}</span>
                </button>
                <button
                  onClick={handleSubmit}
                  disabled={isSubmitting || !code.trim()}
                  className="px-4 py-1.5 bg-blue-600 hover:bg-blue-500 disabled:opacity-50 text-white font-bold rounded-md text-xs transition shadow-md shadow-blue-600/30 flex items-center space-x-1.5"
                >
                  <Send size={12} />
                  <span>{isSubmitting ? "Submitting..." : "Submit Solution"}</span>
                </button>
              </div>
            </div>

            {/* Code Editor */}
            <textarea
              aria-label="Code editor"
              value={code}
              onChange={(e) => {
                setCode(e.target.value);
                setHasEditedCode(true);
              }}
              rows={16}
              className="w-full p-4 font-mono text-xs bg-slate-950 text-slate-200 focus:outline-none resize-y leading-relaxed border-none"
              spellCheck="false"
            />

            {/* Custom Input */}
            <div className="p-3 bg-slate-900/60 border-t border-slate-800 text-xs space-y-1.5">
              <label
                htmlFor="problem-custom-stdin"
                className="font-semibold text-slate-400 block font-mono text-[11px] uppercase"
              >
                Custom Stdin:
              </label>
              <textarea
                id="problem-custom-stdin"
                value={customInput}
                onChange={(e) => setCustomInput(e.target.value)}
                rows={2}
                placeholder="Custom testcase input..."
                className="w-full p-2 font-mono text-xs bg-slate-950 border border-slate-800 rounded text-slate-200 focus:outline-none focus:border-blue-500"
              />
            </div>
          </div>

          {/* Submission Error */}
          {submitError && (
            <div className="cp-card p-4 border border-red-500/40 bg-red-950/20 text-red-300 text-xs flex flex-wrap items-center justify-between gap-2">
              <div className="flex items-center space-x-2">
                <AlertCircle size={15} className="shrink-0" />
                <span>{submitError.message || "Failed to submit solution."}</span>
              </div>
              {submitError.status === 404 && submitterHandle !== "ahmed_cp" && (
                <button
                  type="button"
                  onClick={() => setSubmitterHandle("ahmed_cp")}
                  className="px-2.5 py-1 bg-slate-800 hover:bg-slate-700 text-slate-200 rounded font-semibold transition"
                >
                  Use seeded handle &quot;ahmed_cp&quot;
                </button>
              )}
            </div>
          )}

          {/* Test Runner Output */}
          {runResult && (
            <div className="cp-card p-4 space-y-2 text-xs">
              <div className="font-bold text-slate-300 uppercase tracking-wider font-mono text-[11px] flex justify-between">
                <span>Execution Result:</span>
                <span className="text-slate-500">
                  {runResult.time} ms • {runResult.memory} MB
                </span>
              </div>
              <pre className="p-3 bg-slate-950 border border-slate-800 rounded font-mono text-slate-200 overflow-x-auto">
                {runResult.stdout}
              </pre>
            </div>
          )}

          {/* Judge Verdict Box */}
          {(isSubmitting || lastSubmission) && (
            <div className="cp-card p-5 space-y-2 text-xs">
              <div className="font-bold text-slate-400 uppercase tracking-wider font-mono text-[11px]">
                Judge Verdict
              </div>

              {isSubmitting || (lastSubmission && isPendingVerdict(lastSubmission.verdict)) ? (
                <div className="p-3.5 bg-blue-950/40 border border-blue-500/30 text-blue-300 rounded-lg font-mono font-bold flex items-center justify-between gap-2">
                  <div className="flex items-center space-x-2">
                    <span className="w-2.5 h-2.5 bg-blue-400 rounded-full animate-ping"></span>
                    <span>
                      {lastSubmission
                        ? `Submission #${lastSubmission.id}: ${lastSubmission.verdict} — judging in Docker sandbox...`
                        : "Submitting solution to judge queue..."}
                    </span>
                  </div>
                </div>
              ) : (
                <div
                  className={`p-3.5 rounded-lg border font-mono font-bold text-sm flex items-center justify-between ${
                    lastSubmission.verdict === "AC"
                      ? "bg-emerald-950/30 border-emerald-500/40 text-emerald-400"
                      : "bg-red-950/30 border-red-500/40 text-red-400"
                  }`}
                >
                  <span>
                    {lastSubmission.verdict === "AC"
                      ? `✓ Accepted (AC)${lastSubmission.passedTests ? ` • ${lastSubmission.passedTests}` : ""}`
                      : `✗ ${lastSubmission.verdict}${lastSubmission.passedTests ? ` (${lastSubmission.passedTests} passed)` : ""}`}
                  </span>
                  <span className="text-xs text-slate-400 font-normal">
                    {lastSubmission.time !== undefined ? `${lastSubmission.time} ms` : "—"} •{" "}
                    {lastSubmission.memory !== undefined ? `${lastSubmission.memory} MB` : "—"}
                  </span>
                </div>
              )}
            </div>
          )}

          {/* Submissions History */}
          {submissionHistory.length > 0 && (
            <div className="cp-card overflow-hidden">
              <div className="p-3 border-b border-slate-800 text-xs font-bold text-slate-300 uppercase tracking-wider">
                My Problem Submissions
              </div>
              <table className="cp-table text-xs">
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
                      <td className="font-mono text-slate-500">{s.id}</td>
                      <td>
                        <span className={`font-mono font-bold ${getVerdictColor(s.verdict)}`}>
                          {s.verdict}
                        </span>
                      </td>
                      <td className="font-mono text-slate-300">
                        {s.time !== undefined ? `${s.time} ms` : "—"}
                      </td>
                      <td className="font-mono text-slate-300">
                        {s.memory !== undefined ? `${s.memory} MB` : "—"}
                      </td>
                      <td className="text-right">
                        <button
                          type="button"
                          onClick={() => setSelectedSubmissionCode(s)}
                          className="px-2.5 py-1 bg-blue-600 hover:bg-blue-500 text-white rounded text-xs font-semibold transition shadow-sm"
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
