"use client";

import { apiJson } from "@/lib/api/client";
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
        <h1 className={`${wiseTitle.page} text-xl sm:text-[1.625rem]`}>Profile</h1>
        <p className={`mt-1 text-sm ${wiseText.secondary}`}>
          <Link href="/settings" className={wiseLink}>
            ← Account
          </Link>
        </p>
      </div>

      <form onSubmit={onSubmit} className={`space-y-4 ${wiseCardSm} p-5`}>
        <div>
          <label htmlFor="display-name" className={wiseLabel}>
            Display name
          </label>
          <input
            id="display-name"
            value={displayName}
            onChange={(e) => setDisplayName(e.target.value)}
            placeholder="Your name"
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
          disabled={loading || !displayName.trim()}
          className={`w-full ${wiseBtnPrimary}`}
        >
          {loading ? "Saving…" : "Save"}
        </button>
      </form>

      <p className={wiseSmall}>
        Updates apply to how your account is labeled in-app.
      </p>
    </div>
  );
}
