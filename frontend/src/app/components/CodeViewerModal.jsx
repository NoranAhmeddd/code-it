import React, { useState, useEffect } from "react";
import { createPortal } from "react-dom";
import {
  X,
  Copy,
  Check,
  Code2,
  Clock,
  HardDrive,
  CheckCircle,
  AlertCircle,
  FileCode,
  Maximize2,
  Minimize2,
} from "lucide-react";
import { getVerdictColor, getVerdictLabel } from "../utils/helpers";

// VSCode-like Syntax Highlighter Tokenizer
function highlightLine(line) {
  // Check for comments
  const commentIdx = line.indexOf("//");
  if (commentIdx !== -1) {
    const codePart = line.slice(0, commentIdx);
    const commentPart = line.slice(commentIdx);
    return (
      <>
        {tokenizeCode(codePart)}
        <span className="text-emerald-500/80 italic">{commentPart}</span>
      </>
    );
  }
  return tokenizeCode(line);
}

function tokenizeCode(codeStr) {
  if (!codeStr) return null;

  // Regex splitting by:
  // 1. Preprocessors (#include, #define, etc.)
  // 2. String literals ("...")
  // 3. Header paths (<bits/stdc++.h>, etc.)
  // 4. Identifiers and keywords
  // 5. Numbers
  // 6. Operators and delimiters
  const tokenRegex =
    /(#[a-zA-Z_]+)|("<[^>]*>"|<[a-zA-Z0-9_\.\/]+>)|("(?:\\.|[^"\\])*")|('(?:\\.|[^'\\])*')|(\b(?:return|if|else|while|for|break|continue|switch|case|default|using|namespace|typedef|template|typename|class|struct|public|private|protected|static|constexpr|nullptr|true|false|new|delete|operator)\b)|(\b(?:int|long|double|float|char|bool|void|auto|unsigned|size_t|short|int64_t|ll)\b)|(\b(?:vector|string|pair|map|set|queue|deque|stack|unordered_map|unordered_set|priority_queue|multiset|bitset|cin|cout|endl|min|max|swap|sort|reverse|push_back|emplace_back|pop_back|push|pop|front|back|top|size|empty|begin|end|rbegin|rend|main|ios|ios_base|tie|sync_with_stdio|nullptr)\b)|(\b\d+(?:\.\d+)?\b)|(\s+)|([{}()\[\];,.:+\-*\/%&|^!~=<>?]+)|([a-zA-Z_][a-zA-Z0-9_]*)/g;

  const elements = [];
  let match;
  let lastIndex = 0;
  let keyIdx = 0;

  while ((match = tokenRegex.exec(codeStr)) !== null) {
    const [
      full,
      preproc,
      headerPath,
      strLit,
      charLit,
      keyword,
      typeKw,
      stlFunc,
      number,
      whitespace,
      symbol,
      identifier,
    ] = match;

    if (preproc) {
      elements.push(
        <span key={keyIdx++} className="text-purple-400 font-bold">
          {preproc}
        </span>,
      );
    } else if (headerPath) {
      elements.push(
        <span key={keyIdx++} className="text-amber-300">
          {headerPath}
        </span>,
      );
    } else if (strLit || charLit) {
      elements.push(
        <span key={keyIdx++} className="text-emerald-300">
          {strLit || charLit}
        </span>,
      );
    } else if (keyword) {
      elements.push(
        <span key={keyIdx++} className="text-pink-400 font-semibold">
          {keyword}
        </span>,
      );
    } else if (typeKw) {
      elements.push(
        <span key={keyIdx++} className="text-sky-400 font-semibold">
          {typeKw}
        </span>,
      );
    } else if (stlFunc) {
      elements.push(
        <span key={keyIdx++} className="text-yellow-300">
          {stlFunc}
        </span>,
      );
    } else if (number) {
      elements.push(
        <span key={keyIdx++} className="text-orange-400">
          {number}
        </span>,
      );
    } else if (whitespace) {
      elements.push(whitespace);
    } else if (symbol) {
      elements.push(
        <span key={keyIdx++} className="text-slate-400">
          {symbol}
        </span>,
      );
    } else if (identifier) {
      elements.push(
        <span key={keyIdx++} className="text-slate-200">
          {identifier}
        </span>,
      );
    } else {
      elements.push(full);
    }
  }

  return elements;
}

export default function CodeViewerModal({ submission, onClose }) {
  const [copied, setCopied] = useState(false);
  const [isExpanded, setIsExpanded] = useState(false);
  const [mounted, setMounted] = useState(false);

  useEffect(() => {
    setMounted(true);
  }, []);

  // Handle ESC key press to close modal
  useEffect(() => {
    const handleKeyDown = (e) => {
      if (e.key === "Escape") {
        onClose();
      }
    };
    window.addEventListener("keydown", handleKeyDown);
    return () => window.removeEventListener("keydown", handleKeyDown);
  }, [onClose]);

  // Lock body scroll while modal is visible
  useEffect(() => {
    const originalOverflow = document.body.style.overflow;
    document.body.style.overflow = "hidden";
    return () => {
      document.body.style.overflow = originalOverflow;
    };
  }, []);

  if (!submission) return null;

  const code = submission.code || submission.sourceCode || submission.source_code || "";
  const lines = code.split("\n");

  const handleCopy = () => {
    navigator.clipboard?.writeText(code);
    setCopied(true);
    setTimeout(() => setCopied(false), 2000);
  };

  const isAC = submission.verdict === "AC";
  const isQueue = submission.verdict === "QUEUE" || submission.verdict === "PENDING";
  const isWrong = ["WA", "TLE", "MLE", "RE", "CE"].includes(submission.verdict);

  const modalContent = (
    <div
      className={`fixed inset-0 z-[9999] bg-black/85 backdrop-blur-sm flex items-center justify-center animate-fade-in ${
        isExpanded ? "p-0" : "p-3 sm:p-6"
      }`}
      onClick={(e) => {
        if (e.target === e.currentTarget) {
          onClose();
        }
      }}
    >
      <div
        className={`bg-[#121a2b] border border-slate-700/70 shadow-2xl flex flex-col transition-all duration-200 overflow-hidden ${
          isExpanded
            ? "w-full h-full max-w-none rounded-none border-0"
            : "w-full max-w-5xl h-[85vh] rounded-2xl"
        }`}
      >
        {/* VSCode Titlebar */}
        <div className="bg-[#0b1120] border-b border-slate-800/90 px-5 py-3 flex items-center justify-between shrink-0 select-none">
          <div className="flex items-center space-x-3">
            <div className="flex items-center space-x-1.5">
              <button
                type="button"
                onClick={onClose}
                className="w-3 h-3 rounded-full bg-rose-500/80 hover:bg-rose-500 focus-visible:outline-2 focus-visible:outline-rose-400 inline-block transition cursor-pointer"
                title="Close (Esc)"
                aria-label="Close"
              />
              <span className="w-3 h-3 rounded-full bg-amber-500/80 inline-block"></span>
              <button
                type="button"
                onClick={() => setIsExpanded(!isExpanded)}
                className="w-3 h-3 rounded-full bg-emerald-500/80 hover:bg-emerald-500 focus-visible:outline-2 focus-visible:outline-emerald-400 inline-block transition cursor-pointer"
                title={isExpanded ? "Restore size" : "Expand full screen"}
                aria-label="Toggle full screen"
              />
            </div>

            <div className="h-4 w-[1px] bg-slate-800 mx-1"></div>

            <div className="flex items-center space-x-2 text-xs font-mono">
              <FileCode size={15} className="text-blue-400" />
              <span className="font-semibold text-slate-50">
                {submission.problemTitle || `Problem ${submission.problemId}`}
              </span>
              <span className="text-slate-600">•</span>
              <span className="text-slate-400 font-mono arena-tabular">ID: {submission.id}</span>
            </div>
          </div>

          <div className="flex items-center space-x-1.5">
            <button
              type="button"
              onClick={() => setIsExpanded(!isExpanded)}
              className="cursor-pointer p-1.5 text-slate-400 hover:text-slate-100 rounded-lg hover:bg-slate-800/80 focus-visible:outline-2 focus-visible:outline-blue-500 transition"
              title={isExpanded ? "Restore size" : "Expand full screen"}
            >
              {isExpanded ? <Minimize2 size={16} /> : <Maximize2 size={16} />}
            </button>
            <button
              type="button"
              onClick={onClose}
              className="cursor-pointer p-1.5 text-slate-400 hover:bg-rose-500/15 hover:text-rose-400 rounded-lg focus-visible:outline-2 focus-visible:outline-blue-500 transition"
              title="Close modal (Esc)"
              aria-label="Close modal"
            >
              <X size={18} />
            </button>
          </div>
        </div>

        {/* Metadata Status Ribbon */}
        <div className="bg-[#192338] border-b border-slate-800/80 px-5 py-2.5 flex flex-wrap items-center justify-between gap-3 text-xs shrink-0">
          <div className="flex flex-wrap items-center gap-4">
            {/* Verdict */}
            <div className="flex items-center space-x-1.5">
              <span className="text-slate-400 font-mono text-[11px] uppercase">Verdict:</span>
              {isAC && (
                <span className="inline-flex items-center space-x-1 px-2.5 py-0.5 rounded-md text-xs font-mono font-semibold bg-emerald-500/15 text-emerald-300 border border-emerald-500/35">
                  <CheckCircle size={13} />
                  <span>Accepted (AC)</span>
                </span>
              )}
              {isQueue && (
                <span className="inline-flex items-center space-x-1 px-2.5 py-0.5 rounded-md text-xs font-mono font-semibold bg-amber-500/15 text-amber-300 border border-amber-500/35">
                  <Clock size={13} className="animate-spin" />
                  <span>In Queue</span>
                </span>
              )}
              {isWrong && (
                <span className="inline-flex items-center space-x-1 px-2.5 py-0.5 rounded-md text-xs font-mono font-semibold bg-rose-500/15 text-rose-300 border border-rose-500/35">
                  <AlertCircle size={13} />
                  <span>{getVerdictLabel(submission.verdict)}</span>
                </span>
              )}
            </div>

            {/* Language */}
            <div className="flex items-center space-x-1.5 text-slate-300 font-mono">
              <span className="text-slate-400 text-[11px] uppercase">Lang:</span>
              <span className="px-2 py-0.5 bg-[#0b1120] rounded-md border border-slate-700/70 font-semibold text-cyan-300">
                {submission.language || "C++"}
              </span>
            </div>

            {/* Runtime */}
            <div className="flex items-center space-x-1 text-slate-300 font-mono arena-tabular">
              <Clock size={13} className="text-slate-400" />
              <span>{submission.time !== undefined ? `${submission.time} ms` : "—"}</span>
            </div>

            {/* Memory */}
            <div className="flex items-center space-x-1 text-slate-300 font-mono arena-tabular">
              <HardDrive size={13} className="text-slate-400" />
              <span>{submission.memory !== undefined ? `${submission.memory} KB` : "—"}</span>
            </div>

            {/* Tests passed */}
            {submission.passedTests && (
              <div className="text-slate-400 font-mono arena-tabular text-[11px]">
                Passed: <strong className="text-slate-100">{submission.passedTests}</strong>
              </div>
            )}
          </div>

          {/* Copy Button */}
          <button
            type="button"
            onClick={handleCopy}
            className="cursor-pointer px-3 py-1.5 bg-[#0b1120] hover:bg-slate-800 text-slate-200 text-xs font-semibold rounded-lg flex items-center space-x-1.5 transition border border-slate-700/80 focus-visible:outline-2 focus-visible:outline-blue-500"
          >
            {copied ? (
              <>
                <Check size={13} className="text-emerald-400" />
                <span className="text-emerald-300">Copied to Clipboard</span>
              </>
            ) : (
              <>
                <Copy size={13} />
                <span>Copy Source Code</span>
              </>
            )}
          </button>
        </div>

        {/* Code Body with VSCode Editor Feel & Line Numbers */}
        <div
          className="flex-1 overflow-auto bg-[#0b1120] p-4 text-xs leading-relaxed select-text"
          style={{ fontFamily: '"JetBrains Mono", ui-monospace, monospace' }}
        >
          <div className="table w-full">
            {lines.map((lineText, idx) => (
              <div key={idx} className="table-row hover:bg-blue-500/[0.06] transition-colors">
                {/* Line number gutter */}
                <div className="table-cell pr-4 text-right text-slate-500 select-none w-10 shrink-0 font-mono arena-tabular border-r border-slate-800/80">
                  {idx + 1}
                </div>
                {/* Line content */}
                <div className="table-cell pl-4 whitespace-pre font-mono">
                  {highlightLine(lineText)}
                </div>
              </div>
            ))}
          </div>
        </div>

        {/* Footer */}
        <div className="bg-[#0b1120] border-t border-slate-800/90 px-5 py-2.5 flex items-center justify-between text-[11px] font-mono arena-tabular text-slate-400 shrink-0">
          <span>
            UTF-8 • {lines.length} lines • {code.length} characters
          </span>
          <button
            type="button"
            onClick={onClose}
            className="cursor-pointer px-4 py-1.5 bg-[#192338] hover:bg-slate-700/80 border border-slate-700/70 text-slate-100 rounded-lg font-semibold transition focus-visible:outline-2 focus-visible:outline-blue-500"
          >
            Close Viewer
          </button>
        </div>
      </div>
    </div>
  );

  if (!mounted || typeof document === "undefined") {
    return modalContent;
  }

  return createPortal(modalContent, document.body);
}
