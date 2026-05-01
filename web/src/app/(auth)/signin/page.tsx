"use client";

import { apiFailureMessage } from "@/lib/api/formatApiError";
import { resolveGatewayRequestUrl } from "@/lib/api/env";
import {
  authCardClass,
  authSubtitleClass,
  authTitleClass,
  inputClass,
  labelClass,
  linkMutedClass,
  primaryBtnClass,
} from "@/lib/ui/formStyles";
import { useAuthStore } from "@/store/auth";
import Link from "next/link";
import { useRouter } from "next/navigation";
import React, { useState } from "react";

export default function SignInPage() {
  const router = useRouter();
  const setSession = useAuthStore((s) => s.setSession);
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [error, setError] = useState<string | null>(null);
  const [loading, setLoading] = useState(false);

  async function onSubmit(e: React.FormEvent) {
    e.preventDefault();
    setError(null);
    setLoading(true);
    try {
      const res = await fetch(resolveGatewayRequestUrl("/api/v1/auth/login"), {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({
          email: email.trim(),
          password: password.trim(),
        }),
      });
      const text = await res.text();
      let body: Record<string, unknown> = {};
      if (text) {
        try {
          body = JSON.parse(text) as Record<string, unknown>;
        } catch {
          body = {};
        }
      }
      if (!res.ok) {
        throw new Error(apiFailureMessage(body, res.status, "Login failed"));
      }
      const accessToken =
        (body.access_token as string | undefined) ??
        ((body.data as Record<string, unknown> | undefined)?.access_token as
          | string
          | undefined);
      const role =
        (body.role as string | undefined) ??
        ((body.data as Record<string, unknown> | undefined)?.role as
          | string
          | undefined);
      if (!accessToken) throw new Error("Missing access_token");
      setSession(accessToken, role ?? null);
      router.replace("/dashboard");
    } catch (err) {
      setError(err instanceof Error ? err.message : "Login failed");
    } finally {
      setLoading(false);
    }
  }

  return (
    <div className={authCardClass}>
      <div className="mb-6 flex items-center gap-3">
        <span
          className="flex h-11 w-11 shrink-0 items-center justify-center rounded-2xl bg-gradient-to-br from-blue-600 to-indigo-600 text-base font-bold text-white shadow-lg shadow-blue-600/30"
          aria-hidden
        >
          C
        </span>
        <div>
          <h1 className={authTitleClass}>Sign in</h1>
          <p className={`mt-1 ${authSubtitleClass}`}>
            Welcome back — portfolio, tax, and alerts in one place.
          </p>
        </div>
      </div>
      <form onSubmit={onSubmit} className="space-y-5">
        <div>
          <label htmlFor="signin-email" className={labelClass}>
            Email
          </label>
          <input
            id="signin-email"
            type="email"
            autoComplete="username"
            required
            value={email}
            onChange={(e) => setEmail(e.target.value)}
            className={inputClass}
            placeholder="you@example.com"
          />
        </div>
        <div>
          <label htmlFor="signin-password" className={labelClass}>
            Password
          </label>
          <input
            id="signin-password"
            type="password"
            autoComplete="current-password"
            required
            value={password}
            onChange={(e) => setPassword(e.target.value)}
            className={inputClass}
            placeholder="••••••••"
          />
        </div>
        {error ? (
          <div
            className="rounded-xl border border-red-200 bg-red-50 px-3 py-2.5 text-sm text-red-800"
            role="alert"
          >
            {error}
          </div>
        ) : null}
        <button type="submit" disabled={loading} className={primaryBtnClass}>
          {loading ? "Signing in…" : "Sign in"}
        </button>
      </form>
      <p className="mt-6 text-center text-sm text-zinc-600">
        No account?{" "}
        <Link href="/signup" className={linkMutedClass}>
          Create one
        </Link>
      </p>
    </div>
  );
}
