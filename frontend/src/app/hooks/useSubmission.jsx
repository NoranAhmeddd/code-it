import { useState, useCallback, useEffect, useRef } from "react";
import { useApp } from "../context/AppContext";
import api from "../services/api";

const PENDING_VERDICTS = new Set(["QUEUE", "PENDING", "JUDGING"]);
const POLL_INTERVAL_MS = 800;
const MAX_POLL_ATTEMPTS = 45;

export function isPendingVerdict(verdict) {
  return PENDING_VERDICTS.has(String(verdict || "").toUpperCase());
}

export function useSubmission() {
  const { addSubmission, currentUser } = useApp() || {};
  const [isSubmitting, setIsSubmitting] = useState(false);
  const [isRunning, setIsRunning] = useState(false);
  const [submitError, setSubmitError] = useState(null);
  const [lastSubmission, setLastSubmission] = useState(null);
  const [runResult, setRunResult] = useState(null);
  const [submissionHistory, setSubmissionHistory] = useState([]);

  const pollTimerRef = useRef(null);
  const pollRunIdRef = useRef(0);

  const stopPolling = useCallback(() => {
    pollRunIdRef.current += 1;
    if (pollTimerRef.current) {
      clearTimeout(pollTimerRef.current);
      pollTimerRef.current = null;
    }
  }, []);

  useEffect(() => stopPolling, [stopPolling]);

  const loadSubmissions = useCallback(async (username, problemCodeOrId, contestCode = "") => {
    if (!problemCodeOrId) return [];
    try {
      const list = await api.getSubmissions({
        username: username || "",
        problem: problemCodeOrId,
        contest: contestCode || undefined,
      });
      setSubmissionHistory(list);
      return list;
    } catch {
      return [];
    }
  }, []);

  const pollForJudgeResult = useCallback(
    (
      submissionId,
      username,
      problemCode,
      problemTitle,
      attempt = 0,
      runId = pollRunIdRef.current,
      contestCode = "",
    ) => {
      if (runId !== pollRunIdRef.current || attempt >= MAX_POLL_ATTEMPTS) {
        return;
      }

      pollTimerRef.current = setTimeout(async () => {
        if (runId !== pollRunIdRef.current) return;
        try {
          const list = await api.getSubmissions({
            username,
            problem: problemCode,
            contest: contestCode || undefined,
          });
          if (runId !== pollRunIdRef.current) return;

          const match = list.find((item) => String(item.id) === String(submissionId));
          if (match) {
            const enriched = {
              ...match,
              problemTitle: match.problemTitle || problemTitle,
            };
            setLastSubmission(enriched);
            setSubmissionHistory((prev) => {
              const exists = prev.some((s) => String(s.id) === String(submissionId));
              if (!exists) return [enriched, ...prev];
              return prev.map((s) => (String(s.id) === String(submissionId) ? enriched : s));
            });

            if (!isPendingVerdict(enriched.verdict)) {
              if (addSubmission) {
                addSubmission(enriched);
              }
              return;
            }
          }
        } catch {
          // Keep polling on transient network errors until max attempts.
        }
        pollForJudgeResult(
          submissionId,
          username,
          problemCode,
          problemTitle,
          attempt + 1,
          runId,
          contestCode,
        );
      }, POLL_INTERVAL_MS);
    },
    [addSubmission],
  );

  const submitCode = useCallback(
    async (
      problemCode,
      code,
      language,
      problemTitle = "",
      usernameOverride = "",
      contestCode = "",
    ) => {
      stopPolling();
      setIsSubmitting(true);
      setSubmitError(null);

      const submitter = (usernameOverride || currentUser?.username || "").trim();
      try {
        const created = await api.submitCode({
          username: submitter,
          problemCode,
          language,
          sourceCode: code,
          contestCode: contestCode || undefined,
        });
        const enriched = {
          ...created,
          problemTitle: created.problemTitle || problemTitle,
        };
        setLastSubmission(enriched);
        setSubmissionHistory((prev) => [
          enriched,
          ...prev.filter((s) => String(s.id) !== String(enriched.id)),
        ]);

        if (isPendingVerdict(enriched.verdict)) {
          const runId = pollRunIdRef.current;
          pollForJudgeResult(
            enriched.id,
            submitter,
            problemCode,
            problemTitle,
            0,
            runId,
            contestCode,
          );
        } else if (addSubmission) {
          addSubmission(enriched);
        }
        return enriched;
      } catch (err) {
        setSubmitError(err);
        return null;
      } finally {
        setIsSubmitting(false);
      }
    },
    [addSubmission, currentUser, pollForJudgeResult, stopPolling],
  );

  const runCode = useCallback(async (_problemId, _code, _language, customInput = "") => {
    setIsRunning(true);
    await new Promise((r) => setTimeout(r, 250));
    const result = {
      stdout: customInput
        ? `Local sample preview (click Submit Solution to execute on Docker judge).\nStdin:\n${customInput}`
        : "Local sample preview: click Submit Solution to execute your code on the Docker judge.",
      stderr: "",
      exitCode: 0,
      time: 0,
      memory: 0,
    };
    setRunResult(result);
    setIsRunning(false);
    return result;
  }, []);

  return {
    submitCode,
    runCode,
    loadSubmissions,
    isSubmitting,
    isRunning,
    submitError,
    lastSubmission,
    runResult,
    submissionHistory,
  };
}
