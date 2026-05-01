"use client";

import { apiJson } from "@/lib/api/client";
import Link from "next/link";
import React, { useState } from "react";

export default function ProfileSettingsPage() {
  const [displayName, setDisplayName] = useState("");
  const [loading, setLoading] = useState(false);
  const [msg, setMsg] = useState<string | null>(null);

  async function onSubmit(e: React.FormEvent) {
    e.preventDefault();
    setLoading(true);
    setMsg(null);
    try {
      await apiJson("/api/v1/user/profile", {
        method: "PATCH",
        body: JSON.stringify({ display_name: displayName }),
      });
      setMsg("Profile updated.");
    } catch (err) {
      setMsg(err instanceof Error ? err.message : "Update failed");
    } finally {
      setLoading(false);
    }
  }

  return (
    <div className="mx-auto max-w-md space-y-6">
      <div>
        <h1 className="text-xl font-semibold text-zinc-900">Profile</h1>
        <p className="mt-1 text-sm text-zinc-500">
          <Link href="/settings" className="text-blue-600">
            ← Account
          </Link>
        </p>
      </div>

      <form
        onSubmit={onSubmit}
        className="space-y-4 rounded-xl border border-zinc-200 bg-white p-5"
      >
        <div>
          <label className="mb-1 block text-sm font-medium text-zinc-700">
            Display name
          </label>
          <input
            value={displayName}
            onChange={(e) => setDisplayName(e.target.value)}
            placeholder="Your name"
            className="w-full rounded-lg border border-zinc-200 px-3 py-2 text-sm"
          />
        </div>
        {msg ? (
          <p className="text-sm text-zinc-600" role="status">
            {msg}
          </p>
        ) : null}
        <button
          type="submit"
          disabled={loading || !displayName.trim()}
          className="w-full rounded-lg bg-blue-600 py-2 text-sm font-medium text-white hover:bg-blue-700 disabled:opacity-50"
        >
          {loading ? "Saving…" : "Save"}
        </button>
      </form>
    </div>
  );
}
