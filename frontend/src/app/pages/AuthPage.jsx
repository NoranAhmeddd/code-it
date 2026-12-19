import React, { useEffect, useState } from "react";
import { Navigate, useLocation, useNavigate } from "@/app/router-compat";
import api from "../services/api";
import { useApp } from "../context/AppContext";
import {
  Sparkles,
  Mail,
  Lock,
  User,
  Eye,
  EyeOff,
  ArrowRight,
  AlertCircle,
  CheckCircle2,
  Loader2,
  Trophy,
  Code2,
  Zap,
  RefreshCw,
} from "lucide-react";

export default function AuthPage({ initialMode = "login" }) {
  const { isAuthenticated, authChecked, loginSuccess } = useApp();
  const navigate = useNavigate();
  const location = useLocation();

  const [mode, setMode] = useState(initialMode);
  useEffect(() => {
    setMode(initialMode);
  }, [initialMode]);

  // Shared UI state
  const [showPassword, setShowPassword] = useState(false);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState("");
  const [needsVerificationEmail, setNeedsVerificationEmail] = useState("");
  const [resendBusy, setResendBusy] = useState(false);
  const [resendFeedback, setResendFeedback] = useState("");

  // Login form state
  const [loginEmail, setLoginEmail] = useState("");
  const [loginPassword, setLoginPassword] = useState("");

  // Sign Up form state
  const [regUsername, setRegUsername] = useState("");
  const [regDisplayName, setRegDisplayName] = useState("");
  const [regEmail, setRegEmail] = useState("");
  const [regPassword, setRegPassword] = useState("");
  const [regConfirmPassword, setRegConfirmPassword] = useState("");
  const [registeredEmail, setRegisteredEmail] = useState("");

  const redirectTarget = location.state?.from?.pathname || "/dashboard";

  if (authChecked && isAuthenticated) {
    return <Navigate to={redirectTarget} replace />;
  }

  const switchMode = (nextMode) => {
    setMode(nextMode);
    setError("");
    setResendFeedback("");
    setNeedsVerificationEmail("");
    setRegisteredEmail("");
    navigate(nextMode === "login" ? "/login" : "/register", {
      replace: true,
      state: location.state,
    });
  };

  const handleResendVerification = async (targetEmail) => {
    const cleanEmail = (targetEmail || "").trim();
    if (!cleanEmail) return;
    setResendBusy(true);
    setResendFeedback("");
    try {
      const res = await api.resendVerification(cleanEmail);
      setResendFeedback(
        res?.message || "A fresh verification link has been sent to your email address.",
      );
    } catch (err) {
      setResendFeedback(err?.message || "Failed to resend verification email.");
    } finally {
      setResendBusy(false);
    }
  };

  const handleLoginSubmit = async (e) => {
    e.preventDefault();
    setError("");
    setResendFeedback("");
    setNeedsVerificationEmail("");

    const email = loginEmail.trim();
    if (!email || !email.includes("@")) {
      setError("Please enter a valid email address.");
      return;
    }
    if (!loginPassword) {
      setError("Please enter your password.");
      return;
    }

    setLoading(true);
    try {
      const result = await api.login({ email, password: loginPassword });
      if (!result?.token || !result?.user) {
        throw new Error("Invalid authentication response from server.");
      }
      loginSuccess(result);
      navigate(redirectTarget, { replace: true });
    } catch (err) {
      if (err?.code === "email_not_verified") {
        setNeedsVerificationEmail(email);
      }
      setError(err?.message || "Unable to sign in. Please check your credentials.");
    } finally {
      setLoading(false);
    }
  };

  const handleRegisterSubmit = async (e) => {
    e.preventDefault();
    setError("");
    setResendFeedback("");

    const username = regUsername.trim();
    const email = regEmail.trim();
    const displayName = regDisplayName.trim();

    if (username.length < 3 || username.length > 50) {
      setError("Username must be between 3 and 50 characters.");
      return;
    }
    if (!email || !email.includes("@")) {
      setError("Please enter a valid email address.");
      return;
    }
    if (displayName.length > 100) {
      setError("Display name must not exceed 100 characters.");
      return;
    }
    if (regPassword.length < 8 || regPassword.length > 72) {
      setError("Password must be between 8 and 72 characters.");
      return;
    }
    if (regPassword !== regConfirmPassword) {
      setError("Passwords do not match.");
      return;
    }

    setLoading(true);
    try {
      const res = await api.register({
        username,
        email,
        password: regPassword,
        displayName,
      });
      setRegisteredEmail(res?.user?.email || email);
      setLoginEmail(res?.user?.email || email);
      setRegPassword("");
      setRegConfirmPassword("");
    } catch (err) {
      setError(err?.message || "Registration failed. Please try again.");
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className="mode-competitive min-h-screen flex items-center justify-center px-4 py-10">
      <div className="w-full max-w-5xl grid grid-cols-1 lg:grid-cols-12 gap-8 items-center">
        {/* Left Brand & Arena Highlights */}
        <div className="lg:col-span-6 space-y-6 text-left">
          <div className="inline-flex items-center gap-3">
            <div className="arena-logo w-11 h-11 rounded-2xl flex items-center justify-center">
              <Sparkles size={20} />
            </div>
            <div>
              <span className="arena-gradient-text font-black text-2xl tracking-tight block leading-none">
                CodeArena
              </span>
              <span className="text-[11px] text-slate-400 font-mono tracking-[0.22em] uppercase">
                Code-it Competitive Judge
              </span>
            </div>
          </div>

          <div className="space-y-3">
            <h1 className="text-3xl sm:text-4xl font-black text-white tracking-tight leading-tight">
              Compete, solve, and climb the{" "}
              <span className="arena-gradient-text">live leaderboard</span>.
            </h1>
            <p className="text-sm text-slate-400 leading-relaxed max-w-md">
              Sign in to join rated algorithmic contests, submit solutions to the automated judge,
              and track real-time standings.
            </p>
          </div>

          <div className="grid grid-cols-1 sm:grid-cols-3 gap-3 pt-2">
            <div className="arena-card rounded-xl p-3.5 space-y-1.5">
              <Code2 size={16} className="text-blue-400" />
              <div className="text-xs font-bold text-slate-100">Curated Problemset</div>
              <div className="text-[11px] text-slate-400">
                Multi-language judge &amp; difficulty tags
              </div>
            </div>
            <div className="arena-card rounded-xl p-3.5 space-y-1.5">
              <Trophy size={16} className="text-amber-400" />
              <div className="text-xs font-bold text-slate-100">Rated Contests</div>
              <div className="text-[11px] text-slate-400">
                ICPC &amp; Codeforces-style scoring
              </div>
            </div>
            <div className="arena-card rounded-xl p-3.5 space-y-1.5">
              <Zap size={16} className="text-emerald-400" />
              <div className="text-xs font-bold text-slate-100">Live Standings</div>
              <div className="text-[11px] text-slate-400">
                Instant WebSocket scoreboards
              </div>
            </div>
          </div>
        </div>

        {/* Right Auth Card */}
        <div className="lg:col-span-6">
          <div className="arena-card rounded-2xl p-6 sm:p-8 shadow-2xl space-y-6">
            {/* Mode Switcher Tabs */}
            <div
              role="tablist"
              aria-label="Authentication mode"
              className="grid grid-cols-2 p-1 rounded-xl bg-slate-950/80 border border-white/10"
            >
              <button
                type="button"
                role="tab"
                aria-selected={mode === "login"}
                onClick={() => switchMode("login")}
                className={`py-2.5 rounded-lg text-xs font-bold tracking-wide transition ${
                  mode === "login"
                    ? "bg-blue-600 text-white shadow-md"
                    : "text-slate-400 hover:text-slate-200"
                }`}
              >
                Log In
              </button>
              <button
                type="button"
                role="tab"
                aria-selected={mode === "register"}
                onClick={() => switchMode("register")}
                className={`py-2.5 rounded-lg text-xs font-bold tracking-wide transition ${
                  mode === "register"
                    ? "bg-blue-600 text-white shadow-md"
                    : "text-slate-400 hover:text-slate-200"
                }`}
              >
                Sign Up
              </button>
            </div>

            {/* Error Banner */}
            {error && (
              <div className="rounded-xl border border-rose-500/30 bg-rose-950/40 p-3.5 text-xs text-rose-200 space-y-2.5">
                <div className="flex items-start gap-2.5">
                  <AlertCircle size={16} className="text-rose-400 shrink-0 mt-0.5" />
                  <span>{error}</span>
                </div>

                {needsVerificationEmail && (
                  <div className="pt-1 border-t border-rose-500/20 flex flex-wrap items-center justify-between gap-2">
                    <span className="text-[11px] text-rose-300/90">
                      Didn&apos;t receive the verification link?
                    </span>
                    <button
                      type="button"
                      disabled={resendBusy}
                      onClick={() => handleResendVerification(needsVerificationEmail)}
                      className="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-lg bg-rose-500/20 hover:bg-rose-500/30 border border-rose-400/30 text-rose-100 font-semibold transition disabled:opacity-50"
                    >
                      <RefreshCw size={12} className={resendBusy ? "animate-spin" : ""} />
                      <span>{resendBusy ? "Sending..." : "Resend verification email"}</span>
                    </button>
                  </div>
                )}
              </div>
            )}

            {/* Resend feedback */}
            {resendFeedback && (
              <div className="rounded-xl border border-blue-500/30 bg-blue-950/40 p-3 text-xs text-blue-200 flex items-start gap-2">
                <CheckCircle2 size={15} className="text-blue-400 shrink-0 mt-0.5" />
                <span>{resendFeedback}</span>
              </div>
            )}

            {/* LOGIN FORM */}
            {mode === "login" && (
              <form onSubmit={handleLoginSubmit} className="space-y-4" noValidate>
                <div className="space-y-1">
                  <h2 className="text-lg font-bold text-white">Welcome back</h2>
                  <p className="text-xs text-slate-400">
                    Sign in with your verified email and password.
                  </p>
                </div>

                <div className="space-y-1.5">
                  <label htmlFor="login-email" className="block text-xs font-semibold text-slate-300">
                    Email address
                  </label>
                  <div className="relative">
                    <Mail
                      size={15}
                      className="absolute left-3.5 top-1/2 -translate-y-1/2 text-slate-400"
                    />
                    <input
                      id="login-email"
                      type="email"
                      autoComplete="email"
                      placeholder="you@example.com"
                      value={loginEmail}
                      onChange={(e) => setLoginEmail(e.target.value)}
                      className="arena-input w-full rounded-xl pl-10 pr-3.5 py-2.5 text-sm"
                    />
                  </div>
                </div>

                <div className="space-y-1.5">
                  <label
                    htmlFor="login-password"
                    className="block text-xs font-semibold text-slate-300"
                  >
                    Password
                  </label>
                  <div className="relative">
                    <Lock
                      size={15}
                      className="absolute left-3.5 top-1/2 -translate-y-1/2 text-slate-400"
                    />
                    <input
                      id="login-password"
                      type={showPassword ? "text" : "password"}
                      autoComplete="current-password"
                      placeholder="Enter your password"
                      value={loginPassword}
                      onChange={(e) => setLoginPassword(e.target.value)}
                      className="arena-input w-full rounded-xl pl-10 pr-10 py-2.5 text-sm"
                    />
                    <button
                      type="button"
                      onClick={() => setShowPassword((v) => !v)}
                      aria-label={showPassword ? "Hide password" : "Show password"}
                      className="absolute right-3 top-1/2 -translate-y-1/2 text-slate-400 hover:text-slate-200"
                    >
                      {showPassword ? <EyeOff size={15} /> : <Eye size={15} />}
                    </button>
                  </div>
                </div>

                <button
                  type="submit"
                  disabled={loading}
                  className="w-full py-2.5 px-4 rounded-xl bg-blue-600 hover:bg-blue-500 disabled:opacity-60 text-white text-sm font-bold transition shadow-lg shadow-blue-600/25 flex items-center justify-center gap-2"
                >
                  {loading ? (
                    <>
                      <Loader2 size={16} className="animate-spin" />
                      <span>Signing in...</span>
                    </>
                  ) : (
                    <>
                      <span>Log In</span>
                      <ArrowRight size={16} />
                    </>
                  )}
                </button>

                <p className="text-center text-xs text-slate-400 pt-1">
                  New to CodeArena?{" "}
                  <button
                    type="button"
                    onClick={() => switchMode("register")}
                    className="text-blue-400 hover:underline font-semibold"
                  >
                    Create an account
                  </button>
                </p>
              </form>
            )}

            {/* SIGN UP FORM OR VERIFICATION SENT STATE */}
            {mode === "register" && registeredEmail ? (
              <div className="space-y-5 py-2 text-center">
                <div className="w-12 h-12 rounded-2xl bg-emerald-500/15 border border-emerald-500/30 text-emerald-400 flex items-center justify-center mx-auto">
                  <CheckCircle2 size={24} />
                </div>
                <div className="space-y-1.5">
                  <h2 className="text-lg font-bold text-white">Verify your email</h2>
                  <p className="text-xs text-slate-300 leading-relaxed">
                    Your account has been created. We sent a verification link to{" "}
                    <span className="font-mono font-semibold text-blue-300">{registeredEmail}</span>
                    . Please click the link in your inbox before logging in.
                  </p>
                </div>

                <div className="flex flex-col sm:flex-row gap-2.5 pt-1">
                  <button
                    type="button"
                    onClick={() => switchMode("login")}
                    className="flex-1 py-2.5 px-4 rounded-xl bg-blue-600 hover:bg-blue-500 text-white text-xs font-bold transition"
                  >
                    Go to Log In
                  </button>
                  <button
                    type="button"
                    disabled={resendBusy}
                    onClick={() => handleResendVerification(registeredEmail)}
                    className="flex-1 py-2.5 px-4 rounded-xl bg-slate-800 hover:bg-slate-700 disabled:opacity-50 text-slate-200 text-xs font-semibold transition inline-flex items-center justify-center gap-1.5"
                  >
                    <RefreshCw size={13} className={resendBusy ? "animate-spin" : ""} />
                    <span>{resendBusy ? "Sending..." : "Resend Email"}</span>
                  </button>
                </div>
              </div>
            ) : (
              mode === "register" && (
                <form onSubmit={handleRegisterSubmit} className="space-y-4" noValidate>
                  <div className="space-y-1">
                    <h2 className="text-lg font-bold text-white">Create your account</h2>
                    <p className="text-xs text-slate-400">
                      Join CodeArena and start solving algorithmic challenges.
                    </p>
                  </div>

                  <div className="grid grid-cols-1 sm:grid-cols-2 gap-3.5">
                    <div className="space-y-1.5">
                      <label
                        htmlFor="reg-username"
                        className="block text-xs font-semibold text-slate-300"
                      >
                        Username
                      </label>
                      <div className="relative">
                        <User
                          size={15}
                          className="absolute left-3.5 top-1/2 -translate-y-1/2 text-slate-400"
                        />
                        <input
                          id="reg-username"
                          type="text"
                          autoComplete="username"
                          placeholder="coder_handle"
                          value={regUsername}
                          onChange={(e) => setRegUsername(e.target.value)}
                          className="arena-input w-full rounded-xl pl-10 pr-3 py-2.5 text-sm"
                        />
                      </div>
                    </div>

                    <div className="space-y-1.5">
                      <label
                        htmlFor="reg-display-name"
                        className="block text-xs font-semibold text-slate-300"
                      >
                        Display Name <span className="text-slate-500">(optional)</span>
                      </label>
                      <input
                        id="reg-display-name"
                        type="text"
                        autoComplete="name"
                        placeholder="Alex Rivera"
                        value={regDisplayName}
                        onChange={(e) => setRegDisplayName(e.target.value)}
                        className="arena-input w-full rounded-xl px-3.5 py-2.5 text-sm"
                      />
                    </div>
                  </div>

                  <div className="space-y-1.5">
                    <label
                      htmlFor="reg-email"
                      className="block text-xs font-semibold text-slate-300"
                    >
                      Email address
                    </label>
                    <div className="relative">
                      <Mail
                        size={15}
                        className="absolute left-3.5 top-1/2 -translate-y-1/2 text-slate-400"
                      />
                      <input
                        id="reg-email"
                        type="email"
                        autoComplete="email"
                        placeholder="you@example.com"
                        value={regEmail}
                        onChange={(e) => setRegEmail(e.target.value)}
                        className="arena-input w-full rounded-xl pl-10 pr-3.5 py-2.5 text-sm"
                      />
                    </div>
                  </div>

                  <div className="grid grid-cols-1 sm:grid-cols-2 gap-3.5">
                    <div className="space-y-1.5">
                      <label
                        htmlFor="reg-password"
                        className="block text-xs font-semibold text-slate-300"
                      >
                        Password
                      </label>
                      <input
                        id="reg-password"
                        type={showPassword ? "text" : "password"}
                        autoComplete="new-password"
                        placeholder="Min 8 characters"
                        value={regPassword}
                        onChange={(e) => setRegPassword(e.target.value)}
                        className="arena-input w-full rounded-xl px-3.5 py-2.5 text-sm"
                      />
                    </div>

                    <div className="space-y-1.5">
                      <label
                        htmlFor="reg-confirm-password"
                        className="block text-xs font-semibold text-slate-300"
                      >
                        Confirm Password
                      </label>
                      <input
                        id="reg-confirm-password"
                        type={showPassword ? "text" : "password"}
                        autoComplete="new-password"
                        placeholder="Repeat password"
                        value={regConfirmPassword}
                        onChange={(e) => setRegConfirmPassword(e.target.value)}
                        className="arena-input w-full rounded-xl px-3.5 py-2.5 text-sm"
                      />
                    </div>
                  </div>

                  <button
                    type="submit"
                    disabled={loading}
                    className="w-full py-2.5 px-4 rounded-xl bg-blue-600 hover:bg-blue-500 disabled:opacity-60 text-white text-sm font-bold transition shadow-lg shadow-blue-600/25 flex items-center justify-center gap-2"
                  >
                    {loading ? (
                      <>
                        <Loader2 size={16} className="animate-spin" />
                        <span>Creating account...</span>
                      </>
                    ) : (
                      <>
                        <span>Sign Up</span>
                        <ArrowRight size={16} />
                      </>
                    )}
                  </button>

                  <p className="text-center text-xs text-slate-400 pt-1">
                    Already have an account?{" "}
                    <button
                      type="button"
                      onClick={() => switchMode("login")}
                      className="text-blue-400 hover:underline font-semibold"
                    >
                      Log In
                    </button>
                  </p>
                </form>
              )
            )}
          </div>
        </div>
      </div>
    </div>
  );
}
