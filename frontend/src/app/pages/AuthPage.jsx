import React, { useEffect, useState } from "react";
import { Navigate, useLocation, useNavigate } from "@/app/router-compat";
import api from "../services/api";
import { useApp } from "../context/AppContext";
import {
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
  Sun,
  Moon,
} from "lucide-react";

export default function AuthPage({ initialMode = "login" }) {
  const { isAuthenticated, authChecked, loginSuccess, theme, toggleTheme } = useApp();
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
    <div className="mode-competitive lum-adapt min-h-screen flex items-center justify-center px-4 sm:px-6 lg:px-8 py-12 relative overflow-hidden">
      {/* Animated Ambient Luminous Orbs */}
      <div
        className="lum-orb w-[34rem] h-[34rem] -top-32 -left-24"
        style={{ background: "var(--lum-orb-1)" }}
      />
      <div
        className="lum-orb w-[28rem] h-[28rem] -bottom-28 -right-20"
        style={{ background: "var(--lum-orb-2)", animationDelay: "-6s" }}
      />

      {/* Floating 1-Click Black / Light Mode Toggle */}
      <button
        type="button"
        onClick={toggleTheme}
        aria-label={theme === "black" ? "Switch to Light Mode" : "Switch to Black Mode"}
        className="cursor-pointer fixed top-5 right-5 z-50 lum-floating-nav inline-flex items-center gap-2 px-4 py-2 rounded-full text-xs font-semibold transition"
        style={{ color: "var(--lum-ink)" }}
      >
        {theme === "black" ? (
          <>
            <Sun size={14} style={{ color: "#fbbf24" }} />
            <span>Light Mode</span>
          </>
        ) : (
          <>
            <Moon size={14} style={{ color: "var(--lum-secondary)" }} />
            <span>Black Mode</span>
          </>
        )}
      </button>

      {/* Asymmetric 7/5 Luminous Grid */}
      <div className="w-full max-w-6xl grid grid-cols-1 lg:grid-cols-12 gap-10 lg:gap-14 items-center relative z-10">
        {/* Left Editorial Hero (7 cols) */}
        <div className="lg:col-span-7 space-y-8 text-left lum-stagger">
          <div className="inline-flex items-center gap-3.5">
            <div className="lum-logo-energy w-12 h-12 rounded-2xl flex items-center justify-center">
              <Zap size={22} />
            </div>
            <div>
              <span className="lum-display lum-gradient-energy font-bold text-2xl tracking-tight block leading-none">
                CodeArena
              </span>
              <span
                className="text-[11px] font-mono tracking-[0.22em] uppercase mt-1 block"
                style={{ color: "var(--lum-ink-muted)" }}
              >
                The Luminous Engine
              </span>
            </div>
          </div>

          <div className="space-y-4">
            <div className="lum-chip lum-chip-energy font-mono text-[10px] uppercase tracking-widest">
              <span
                className="w-1.5 h-1.5 rounded-full lum-live-dot"
                style={{ backgroundColor: "var(--lum-primary-glow)" }}
              />
              <span>Live Judging · Real-Time Elo</span>
            </div>
            <h1
              className="lum-display text-4xl sm:text-6xl font-bold tracking-tight leading-[1.04]"
              style={{ color: "var(--lum-ink)" }}
            >
              Compete at peak velocity. Climb the{" "}
              <span className="lum-gradient-energy">luminous grid</span>.
            </h1>
            <p
              className="text-sm sm:text-base leading-relaxed max-w-lg"
              style={{ color: "var(--lum-ink-muted)" }}
            >
              Sign in to join rated algorithmic contests, submit solutions to the automated judge,
              and track real-time standings across both Arena and Academy flows.
            </p>
          </div>

          {/* Tonal Bento Highlights (No-Line Rule) */}
          <div className="grid grid-cols-1 sm:grid-cols-3 gap-4 pt-2">
            <div className="lum-card p-5 space-y-3">
              <div
                className="w-10 h-10 rounded-xl flex items-center justify-center"
                style={{
                  backgroundColor: "var(--lum-primary-fixed)",
                  color: "var(--lum-primary)",
                }}
              >
                <Code2 size={18} />
              </div>
              <div className="lum-display text-sm font-bold" style={{ color: "var(--lum-ink)" }}>
                Curated Archive
              </div>
              <div className="text-xs leading-snug" style={{ color: "var(--lum-ink-muted)" }}>
                Multi-language judge &amp; difficulty tags
              </div>
            </div>
            <div className="lum-card p-5 space-y-3">
              <div
                className="w-10 h-10 rounded-xl flex items-center justify-center"
                style={{
                  backgroundColor: "var(--lum-secondary-fixed)",
                  color: "var(--lum-secondary)",
                }}
              >
                <Trophy size={18} />
              </div>
              <div className="lum-display text-sm font-bold" style={{ color: "var(--lum-ink)" }}>
                Rated Contests
              </div>
              <div className="text-xs leading-snug" style={{ color: "var(--lum-ink-muted)" }}>
                ICPC &amp; Codeforces-style scoring
              </div>
            </div>
            <div className="lum-card p-5 space-y-3">
              <div
                className="w-10 h-10 rounded-xl flex items-center justify-center"
                style={{
                  backgroundColor: "var(--lum-primary-fixed)",
                  color: "var(--lum-primary)",
                }}
              >
                <Zap size={18} />
              </div>
              <div className="lum-display text-sm font-bold" style={{ color: "var(--lum-ink)" }}>
                Live Standings
              </div>
              <div className="text-xs leading-snug" style={{ color: "var(--lum-ink-muted)" }}>
                Instant WebSocket scoreboards
              </div>
            </div>
          </div>
        </div>

        {/* Right Floating Auth Card (5 cols) */}
        <div className="lg:col-span-5">
          <div className="lum-card-elevated p-6 sm:p-8 space-y-6">
            {/* Mode Switcher Tabs */}
            <div
              role="tablist"
              aria-label="Authentication mode"
              className="grid grid-cols-2 p-1 rounded-xl gap-1"
              style={{ backgroundColor: "var(--lum-surface-low)" }}
            >
              <button
                type="button"
                role="tab"
                aria-selected={mode === "login"}
                onClick={() => switchMode("login")}
                className={`cursor-pointer py-2.5 rounded-lg text-xs font-bold tracking-wide transition ${
                  mode === "login" ? "lum-btn-energy shadow-sm" : "hover:opacity-80"
                }`}
                style={mode !== "login" ? { color: "var(--lum-ink-muted)" } : undefined}
              >
                Log In
              </button>
              <button
                type="button"
                role="tab"
                aria-selected={mode === "register"}
                onClick={() => switchMode("register")}
                className={`cursor-pointer py-2.5 rounded-lg text-xs font-bold tracking-wide transition ${
                  mode === "register" ? "lum-btn-energy shadow-sm" : "hover:opacity-80"
                }`}
                style={mode !== "register" ? { color: "var(--lum-ink-muted)" } : undefined}
              >
                Sign Up
              </button>
            </div>

            {/* Error Banner */}
            {error && (
              <div
                className="rounded-xl p-3.5 text-xs space-y-2.5"
                style={{
                  backgroundColor: "var(--lum-danger-bg)",
                  color: "var(--lum-danger)",
                }}
              >
                <div className="flex items-start gap-2.5">
                  <AlertCircle size={16} className="shrink-0 mt-0.5" />
                  <span>{error}</span>
                </div>

                {needsVerificationEmail && (
                  <div className="pt-2 border-t border-current/15 flex flex-wrap items-center justify-between gap-2">
                    <span className="text-[11px] opacity-90">
                      Didn&apos;t receive the verification link?
                    </span>
                    <button
                      type="button"
                      disabled={resendBusy}
                      onClick={() => handleResendVerification(needsVerificationEmail)}
                      className="cursor-pointer inline-flex items-center gap-1.5 px-3 py-1.5 rounded-lg font-semibold transition disabled:opacity-50"
                      style={{
                        backgroundColor: "var(--lum-surface-card)",
                        color: "var(--lum-danger)",
                      }}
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
              <div
                className="rounded-xl p-3 text-xs flex items-start gap-2"
                style={{
                  backgroundColor: "var(--lum-primary-fixed)",
                  color: "var(--lum-on-primary-fixed)",
                }}
              >
                <CheckCircle2 size={15} className="shrink-0 mt-0.5" />
                <span>{resendFeedback}</span>
              </div>
            )}

            {/* LOGIN FORM */}
            {mode === "login" && (
              <form onSubmit={handleLoginSubmit} className="space-y-4" noValidate>
                <div className="space-y-1">
                  <h2 className="lum-display text-2xl font-bold" style={{ color: "var(--lum-ink)" }}>
                    Welcome back
                  </h2>
                  <p className="text-xs" style={{ color: "var(--lum-ink-muted)" }}>
                    Sign in with your verified email and password.
                  </p>
                </div>

                <div className="space-y-1.5">
                  <label
                    htmlFor="login-email"
                    className="block text-xs font-semibold"
                    style={{ color: "var(--lum-ink-muted)" }}
                  >
                    Email address
                  </label>
                  <div className="relative">
                    <Mail
                      size={15}
                      className="absolute left-3.5 top-1/2 -translate-y-1/2"
                      style={{ color: "var(--lum-ink-subtle)" }}
                    />
                    <input
                      id="login-email"
                      type="email"
                      autoComplete="email"
                      placeholder="you@example.com"
                      value={loginEmail}
                      onChange={(e) => setLoginEmail(e.target.value)}
                      className="lum-input w-full pl-10 pr-3.5 py-2.5 text-sm"
                    />
                  </div>
                </div>

                <div className="space-y-1.5">
                  <label
                    htmlFor="login-password"
                    className="block text-xs font-semibold"
                    style={{ color: "var(--lum-ink-muted)" }}
                  >
                    Password
                  </label>
                  <div className="relative">
                    <Lock
                      size={15}
                      className="absolute left-3.5 top-1/2 -translate-y-1/2"
                      style={{ color: "var(--lum-ink-subtle)" }}
                    />
                    <input
                      id="login-password"
                      type={showPassword ? "text" : "password"}
                      autoComplete="current-password"
                      placeholder="Enter your password"
                      value={loginPassword}
                      onChange={(e) => setLoginPassword(e.target.value)}
                      className="lum-input w-full pl-10 pr-10 py-2.5 text-sm"
                    />
                    <button
                      type="button"
                      onClick={() => setShowPassword((v) => !v)}
                      aria-label={showPassword ? "Hide password" : "Show password"}
                      className="cursor-pointer absolute right-3 top-1/2 -translate-y-1/2 p-1 rounded-full opacity-70 hover:opacity-100"
                      style={{ color: "var(--lum-ink)" }}
                    >
                      {showPassword ? <EyeOff size={15} /> : <Eye size={15} />}
                    </button>
                  </div>
                </div>

                <button
                  type="submit"
                  disabled={loading}
                  className="lum-btn-energy w-full py-3 px-4 text-sm mt-2"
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

                <p className="text-center text-xs pt-1" style={{ color: "var(--lum-ink-muted)" }}>
                  New to CodeArena?{" "}
                  <button
                    type="button"
                    onClick={() => switchMode("register")}
                    className="cursor-pointer font-semibold hover:underline"
                    style={{ color: "var(--lum-primary)" }}
                  >
                    Create an account
                  </button>
                </p>
              </form>
            )}

            {/* SIGN UP FORM OR VERIFICATION SENT STATE */}
            {mode === "register" && registeredEmail ? (
              <div className="space-y-5 py-2 text-center">
                <div
                  className="w-12 h-12 rounded-2xl flex items-center justify-center mx-auto"
                  style={{
                    backgroundColor: "var(--lum-primary-fixed)",
                    color: "var(--lum-primary)",
                  }}
                >
                  <CheckCircle2 size={24} />
                </div>
                <div className="space-y-1.5">
                  <h2 className="lum-display text-2xl font-bold" style={{ color: "var(--lum-ink)" }}>
                    Verify your email
                  </h2>
                  <p className="text-xs leading-relaxed" style={{ color: "var(--lum-ink-muted)" }}>
                    Your account has been created. We sent a verification link to{" "}
                    <span className="font-mono font-semibold" style={{ color: "var(--lum-primary)" }}>
                      {registeredEmail}
                    </span>
                    . Please click the link in your inbox before logging in.
                  </p>
                </div>

                <div className="flex flex-col sm:flex-row gap-2.5 pt-1">
                  <button
                    type="button"
                    onClick={() => switchMode("login")}
                    className="lum-btn-energy flex-1 py-2.5 px-4 text-xs"
                  >
                    Go to Log In
                  </button>
                  <button
                    type="button"
                    disabled={resendBusy}
                    onClick={() => handleResendVerification(registeredEmail)}
                    className="lum-btn-secondary flex-1 py-2.5 px-4 text-xs disabled:opacity-50"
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
                    <h2
                      className="lum-display text-2xl font-bold"
                      style={{ color: "var(--lum-ink)" }}
                    >
                      Create your account
                    </h2>
                    <p className="text-xs" style={{ color: "var(--lum-ink-muted)" }}>
                      Join CodeArena and start solving algorithmic challenges.
                    </p>
                  </div>

                  <div className="grid grid-cols-1 sm:grid-cols-2 gap-3.5">
                    <div className="space-y-1.5">
                      <label
                        htmlFor="reg-username"
                        className="block text-xs font-semibold"
                        style={{ color: "var(--lum-ink-muted)" }}
                      >
                        Username
                      </label>
                      <div className="relative">
                        <User
                          size={15}
                          className="absolute left-3.5 top-1/2 -translate-y-1/2"
                          style={{ color: "var(--lum-ink-subtle)" }}
                        />
                        <input
                          id="reg-username"
                          type="text"
                          autoComplete="username"
                          placeholder="coder_handle"
                          value={regUsername}
                          onChange={(e) => setRegUsername(e.target.value)}
                          className="lum-input w-full pl-10 pr-3 py-2.5 text-sm"
                        />
                      </div>
                    </div>

                    <div className="space-y-1.5">
                      <label
                        htmlFor="reg-display-name"
                        className="block text-xs font-semibold"
                        style={{ color: "var(--lum-ink-muted)" }}
                      >
                        Display Name <span className="opacity-70 font-normal">(optional)</span>
                      </label>
                      <input
                        id="reg-display-name"
                        type="text"
                        autoComplete="name"
                        placeholder="Alex Rivera"
                        value={regDisplayName}
                        onChange={(e) => setRegDisplayName(e.target.value)}
                        className="lum-input w-full px-3.5 py-2.5 text-sm"
                      />
                    </div>
                  </div>

                  <div className="space-y-1.5">
                    <label
                      htmlFor="reg-email"
                      className="block text-xs font-semibold"
                      style={{ color: "var(--lum-ink-muted)" }}
                    >
                      Email address
                    </label>
                    <div className="relative">
                      <Mail
                        size={15}
                        className="absolute left-3.5 top-1/2 -translate-y-1/2"
                        style={{ color: "var(--lum-ink-subtle)" }}
                      />
                      <input
                        id="reg-email"
                        type="email"
                        autoComplete="email"
                        placeholder="you@example.com"
                        value={regEmail}
                        onChange={(e) => setRegEmail(e.target.value)}
                        className="lum-input w-full pl-10 pr-3.5 py-2.5 text-sm"
                      />
                    </div>
                  </div>

                  <div className="grid grid-cols-1 sm:grid-cols-2 gap-3.5">
                    <div className="space-y-1.5">
                      <label
                        htmlFor="reg-password"
                        className="block text-xs font-semibold"
                        style={{ color: "var(--lum-ink-muted)" }}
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
                        className="lum-input w-full px-3.5 py-2.5 text-sm"
                      />
                    </div>

                    <div className="space-y-1.5">
                      <label
                        htmlFor="reg-confirm-password"
                        className="block text-xs font-semibold"
                        style={{ color: "var(--lum-ink-muted)" }}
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
                        className="lum-input w-full px-3.5 py-2.5 text-sm"
                      />
                    </div>
                  </div>

                  <button
                    type="submit"
                    disabled={loading}
                    className="lum-btn-energy w-full py-3 px-4 text-sm mt-2"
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

                  <p className="text-center text-xs pt-1" style={{ color: "var(--lum-ink-muted)" }}>
                    Already have an account?{" "}
                    <button
                      type="button"
                      onClick={() => switchMode("login")}
                      className="cursor-pointer font-semibold hover:underline"
                      style={{ color: "var(--lum-primary)" }}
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
