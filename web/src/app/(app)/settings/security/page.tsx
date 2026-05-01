"use client";

import { resolveGatewayRequestUrl } from "@/lib/api/env";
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
        <h1 className="text-xl font-semibold text-zinc-900">Security</h1>
        <p className="mt-1 text-sm text-zinc-500">
          <Link href="/settings" className="text-blue-600">
            ← Account
          </Link>
        </p>
      </div>

      <div className="rounded-xl border border-zinc-200 bg-white p-5 text-sm text-zinc-600">
        Use the <strong>reset token</strong> from your email if you requested a
        password reset. For other account issues, contact support through your
        deployment&apos;s help channel.
      </div>

      <form onSubmit={onSubmit} className="space-y-4 rounded-xl border border-zinc-200 bg-white p-5">
        <div>
          <label className="mb-1 block text-sm font-medium text-zinc-700">
            Reset token
          </label>
          <input
            value={token}
            onChange={(e) => setToken(e.target.value)}
            className="w-full rounded-lg border border-zinc-200 px-3 py-2 text-sm font-mono"
            autoComplete="off"
          />
        </div>
        <div>
          <label className="mb-1 block text-sm font-medium text-zinc-700">
            New password
          </label>
          <input
            type="password"
            value={password}
            onChange={(e) => setPassword(e.target.value)}
            minLength={4}
            className="w-full rounded-lg border border-zinc-200 px-3 py-2 text-sm"
          />
        </div>
        {msg ? (
          <p className="text-sm text-zinc-700" role="status">
            {msg}
          </p>
        ) : null}
        <button
          type="submit"
          disabled={loading || !token.trim() || password.trim().length < 4}
          className="w-full rounded-lg bg-blue-600 py-2 text-sm font-medium text-white hover:bg-blue-700 disabled:opacity-50"
        >
          {loading ? "Updating…" : "Update password"}
        </button>
      </form>
    </div>
  );
}
