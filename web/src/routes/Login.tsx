import { useEffect, useRef, useState, type FormEvent } from "react";
import { Link, Navigate, useLocation } from "react-router";
import { ApiError, getMe, login, register, UnauthorizedError } from "../api/client";
import { getSetupDestination } from "../api/setup";
import BuildlyMark from "../components/BuildlyMark";
import "./Public.css";

const maxReturnToLength = 4096;
const workerPreview = import.meta.env.VITE_WORKER_PREVIEW === "true";

function loginDestination(search: string): string {
  const candidate = new URLSearchParams(search).get("next") ?? "";
  if (
    candidate.length === 0 ||
    candidate.length > maxReturnToLength ||
    !candidate.startsWith("/") ||
    candidate.startsWith("//") ||
    candidate.includes("#") || candidate.includes("\\")
  ) {
    return "";
  }
  try {
    const target = new URL(candidate, window.location.origin);
    if (
      target.origin !== window.location.origin ||
      target.username !== "" ||
      target.password !== "" ||
      target.pathname !== candidate.split("?")[0] ||
      !["/oauth/authorize", "/setup", "/dashboard", "/enroll", "/download", "/devices", "/studios", "/connectors", "/license", "/diagnostics", "/admin", "/admin/metrics", "/admin/transfer", "/admin/recovery", "/admin/extension"].includes(target.pathname)
    ) {
      return "";
    }
  } catch {
    return "";
  }
  return candidate;
}

export default function Login() {
  const location = useLocation();
  const returnTo = loginDestination(location.search);
  const consent = returnTo.startsWith("/oauth/authorize");
  const [registering, setRegistering] = useState(false);
  const resumeLink = useRef<HTMLAnchorElement>(null);
  const [status, setStatus] = useState<"checking" | "ready" | "submitting" | "authenticated" | "failed">("checking");
  const [destination, setDestination] = useState("");
  const [signInError, setSignInError] = useState("");

  useEffect(() => {
    if (workerPreview) {
      setStatus("ready");
      return;
    }
    let cancelled = false;
    getMe()
      .then(() => {
        if (!cancelled) setStatus("authenticated");
      })
      .catch((err) => {
        if (!cancelled) setStatus(err instanceof UnauthorizedError ? "ready" : "failed");
      });
    return () => {
      cancelled = true;
    };
  }, []);

  useEffect(() => {
    if (status !== "authenticated") return;
    if (consent) {
      resumeLink.current?.click();
      return;
    }
    if (returnTo) return;
    let cancelled = false;
    getSetupDestination()
      .then((target) => {
        if (!cancelled) setDestination(target);
      })
      .catch(() => {
        if (!cancelled) setStatus("failed");
      });
    return () => {
      cancelled = true;
    };
  }, [status, consent, returnTo]);

  async function signIn(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (workerPreview || status !== "ready") return;
    const fields = event.currentTarget.elements;
    const email = fields.namedItem("email") as HTMLInputElement;
    const password = fields.namedItem("password") as HTMLInputElement;
    setSignInError("");
    setStatus("submitting");
    try {
      await (registering ? register : login)(email.value.trim(), password.value);
      setStatus("authenticated");
    } catch (err) {
      password.value = "";
      password.focus();
      setStatus("ready");
      if (err instanceof ApiError && err.status === 409) {
        setSignInError("An account with this email already exists.");
      } else if (err instanceof ApiError && err.status === 400) {
        setSignInError("Enter a valid email and a password of at least 12 characters.");
      } else if (err instanceof UnauthorizedError) {
        setSignInError("Incorrect email or password. Please try again.");
      } else if (err instanceof ApiError && err.status === 429) {
        setSignInError("Too many sign-in attempts. Please wait and try again.");
      } else {
        setSignInError("Could not sign in. Please try again.");
      }
    }
  }

  if (status === "authenticated" && consent) {
    return <a ref={resumeLink} href={returnTo} hidden aria-hidden="true" />;
  }
  if (status === "authenticated" && (returnTo || destination)) {
    return <Navigate to={returnTo || destination} replace />;
  }
  if (status === "failed") return <main className="public-auth-page min-h-screen p-8 grid place-content-center gap-4"><p role="alert">Could not check your account. Try again.</p><button type="button" className="min-h-11 rounded-lg bg-buildly-amber font-bold" onClick={() => window.location.reload()}>Retry</button></main>;
  if (status === "checking" || status === "authenticated") {
    return (
      <main className="public-auth-page flex items-center justify-center min-h-screen p-4">
        <p role="status" className="text-buildly-muted text-sm">Checking your account…</p>
      </main>
    );
  }

  return (
    <main className="public-auth-page flex items-center justify-center min-h-screen p-4">
      <div className="public-auth-card bg-white rounded-2xl shadow-xl border border-border p-8 sm:p-10 max-w-[420px] w-full text-center">
        <BuildlyMark className="public-auth-mark mx-auto mb-4" />
        <h1 className="text-2xl font-bold text-navy tracking-tight mb-1">{registering ? "Create a Buildly account" : "Sign in to Buildly"}</h1>
        <span className="inline-block text-[11px] font-bold text-text-muted uppercase tracking-wider mb-4 bg-surface-alt px-2 py-0.5 rounded border border-border">
          BY RBX ROYALE
        </span>
        <p className="text-sm text-text-secondary mb-6 leading-relaxed">
          {consent
            ? "Sign in to review the access your AI assistant requested."
            : "Use your email and password to access your account."}
        </p>
        <form method="post" onSubmit={signIn} className="text-left">
          <label htmlFor="email" className="block text-sm font-semibold text-navy mb-1">
            Email
          </label>
          <input
            id="email"
            name="email"
            type="email"
            autoComplete="username"
            required
            disabled={workerPreview}
            readOnly={status === "submitting"}
            className="w-full min-h-[44px] px-3 py-2 rounded-md border border-border text-navy focus:outline-2 focus:outline-offset-2 focus:outline-navy"
          />
          <label htmlFor="password" className="block text-sm font-semibold text-navy mt-4 mb-1">
            Password
          </label>
          <input
            id="password"
            name="password"
            type="password"
            autoComplete={registering ? "new-password" : "current-password"}
            minLength={registering ? 12 : undefined}
            required
            disabled={workerPreview}
            readOnly={status === "submitting"}
            aria-describedby={signInError ? "sign-in-error" : undefined}
            className="w-full min-h-[44px] px-3 py-2 rounded-md border border-border text-navy focus:outline-2 focus:outline-offset-2 focus:outline-navy"
          />
          {signInError && (
            <p id="sign-in-error" role="alert" className="mt-2 text-sm text-red-hover">{signInError}</p>
          )}
          <button
            type="submit"
            disabled={workerPreview || status === "submitting"}
            className="w-full mt-4 px-6 py-3 text-base font-semibold bg-red text-white rounded-md hover:bg-red-hover transition-colors min-h-[44px] disabled:opacity-60"
          >
            {status === "submitting" ? "Please wait…" : registering ? "Create account" : "Sign in"}
          </button>
        </form>
        <button type="button" disabled={status === "submitting"} onClick={() => { setRegistering(!registering); setSignInError(""); }} className="mt-4 text-sm underline">{registering ? "Already have an account? Sign in" : "New here? Create an account"}</button>
        <nav aria-label="Legal" className="flex justify-center gap-5 mt-6 text-xs text-text-secondary">
          <Link to="/privacy" className="hover:text-buildly-ink underline underline-offset-4">Privacy Policy</Link>
          <Link to="/terms" className="hover:text-buildly-ink underline underline-offset-4">Terms of Service</Link>
        </nav>
      </div>
    </main>
  );
}
