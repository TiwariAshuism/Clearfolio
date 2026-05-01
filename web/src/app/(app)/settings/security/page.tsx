"use client";

import { resolveGatewayRequestUrl } from "@/lib/api/env";
import {
  wiseBtnPrimary,
  wiseCardSm,
  wiseInput,
  wiseLabel,
  wiseLink,
  wiseSmall,
  wiseText,
  wiseTitle,
} from "@/lib/design/wise";
import Link from "next/link";
import React, { useState } from "react";

export default function SecurityPage() {
  const [token, setToken] = useState("");
  const [password, setPassword] = useState("");
  const [loading, setLoading] = useState(false);
  const [msg, setMsg] = useState<string | null>(null);

  async function onSubmit(e: React.FormEvent) {
    e.preventDefault();
    setLoading(true);
    setMsg(null);
    try {
      const res = await fetch(
        resolveGatewayRequestUrl("/api/v1/auth/reset-password"),
        {
          method: "POST",
          headers: { "Content-Type": "application/json" },
          body: JSON.stringify({
            reset_token: token.trim(),
            password,
          }),
        }
      );
      const text = await res.text();
      if (!res.ok) {
        throw new Error(text || `HTTP ${res.status}`);
      }
      setMsg("Password updated. You can sign in with the new password.");
      setToken("");
      setPassword("");
    } catch (err) {
      setMsg(err instanceof Error ? err.message : "Failed");
    } finally {
      setLoading(false);
    }
  }

  return (
    <div className="mx-auto max-w-md space-y-6">
      <div>
        <h1 className={`${wiseTitle.page} text-xl sm:text-[1.625rem]`}>Security</h1>
        <p className={`mt-1 text-sm ${wiseText.secondary}`}>
          <Link href="/settings" className={wiseLink}>
            ← Account
          </Link>
        </p>
      </div>

      <div className={`${wiseCardSm} p-5 text-sm leading-relaxed ${wiseText.secondary}`}>
        Use the <strong className={wiseText.ink}>reset token</strong> from your
        email if you requested a password reset. For other account issues,
        contact support through your deployment&apos;s help channel.
      </div>

      <form onSubmit={onSubmit} className={`space-y-4 ${wiseCardSm} p-5`}>
        <div>
          <label htmlFor="reset-token" className={wiseLabel}>
            Reset token
          </label>
          <input
            id="reset-token"
            value={token}
            onChange={(e) => setToken(e.target.value)}
            className={`${wiseInput} font-mono text-sm`}
            autoComplete="off"
          />
        </div>
        <div>
          <label htmlFor="new-password" className={wiseLabel}>
            New password
          </label>
          <input
            id="new-password"
            type="password"
            value={password}
            onChange={(e) => setPassword(e.target.value)}
            minLength={4}
            className={wiseInput}
          />
        </div>
        {msg ? (
          <p className={`text-sm ${wiseText.secondary}`} role="status">
            {msg}
          </p>
        ) : null}
        <button
          type="submit"
          disabled={loading || !token.trim() || password.trim().length < 4}
          className={`w-full ${wiseBtnPrimary}`}
        >
          {loading ? "Updating…" : "Update password"}
        </button>
      </form>

      <p className={wiseSmall}>
        Minimum length follows your auth API rules (currently 4+ characters in dev).
      </p>
    </div>
  );
}
