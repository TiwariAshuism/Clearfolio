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
import Link from "next/link";
import { useRouter } from "next/navigation";
import React, { useState } from "react";

export default function SignUpPage() {
  const router = useRouter();
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [error, setError] = useState<string | null>(null);
  const [loading, setLoading] = useState(false);

  async function onSubmit(e: React.FormEvent) {
    e.preventDefault();
    setError(null);
    setLoading(true);
    try {
      const res = await fetch(resolveGatewayRequestUrl("/api/v1/auth/register"), {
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
        throw new Error(apiFailureMessage(body, res.status, "Register failed"));
      }
      router.replace("/signin");
    } catch (err) {
      setError(err instanceof Error ? err.message : "Register failed");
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
          <h1 className={authTitleClass}>Create account</h1>
          <p className={`mt-1 ${authSubtitleClass}`}>
            After registering, you&apos;ll sign in on the next screen.
          </p>
        </div>
      </div>
      <form onSubmit={onSubmit} className="space-y-5">
        <div>
          <label htmlFor="signup-email" className={labelClass}>
            Email
          </label>
          <input
            id="signup-email"
            type="email"
            autoComplete="email"
            required
            value={email}
            onChange={(e) => setEmail(e.target.value)}
            className={inputClass}
            placeholder="you@example.com"
          />
        </div>
        <div>
          <label htmlFor="signup-password" className={labelClass}>
            Password
          </label>
          <input
            id="signup-password"
            type="password"
            autoComplete="new-password"
            required
            minLength={4}
            value={password}
            onChange={(e) => setPassword(e.target.value)}
            className={inputClass}
            placeholder="At least 4 characters"
          />
          <p className="mt-1.5 text-xs text-zinc-500">
            Use at least 4 characters. Choose something unique in production.
          </p>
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
          {loading ? "Creating…" : "Register"}
        </button>
      </form>
      <p className="mt-6 text-center text-sm text-zinc-600">
        Have an account?{" "}
        <Link href="/signin" className={linkMutedClass}>
          Sign in
        </Link>
      </p>
    </div>
  );
}
