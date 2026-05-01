"use client";

import { apiFetch } from "@/lib/api/client";
import {
  wiseAlertInfo,
  wiseBtnPrimary,
  wiseCardSm,
  wiseLabel,
  wiseSmall,
  wiseText,
  wiseTitle,
} from "@/lib/design/wise";
import { useAuthStore } from "@/store/auth";
import React, { useState } from "react";

export default function ConnectionsPage() {
  const userId = useAuthStore((s) => s.userId);
  const [file, setFile] = useState<File | null>(null);
  const [loading, setLoading] = useState(false);
  const [msg, setMsg] = useState<string | null>(null);

  async function onSubmit(e: React.FormEvent) {
    e.preventDefault();
    if (!file || !userId) {
      setMsg(
        !userId ? "Missing user id in token — sign out and back in." : "Pick a CSV file."
      );
      return;
    }
    setLoading(true);
    setMsg(null);
    try {
      const formData = new FormData();
      formData.append("file", file);
      const res = await apiFetch(
        `/internal/pipeline/csv/upload?user_id=${encodeURIComponent(userId)}`,
        { method: "POST", body: formData }
      );
      const data = (await res.json()) as { message?: string; error?: string };
      if (!res.ok) throw new Error(data.error || "Upload failed");
      setMsg(data.message || "Upload queued.");
      setFile(null);
    } catch (err) {
      setMsg(err instanceof Error ? err.message : "Upload failed");
    } finally {
      setLoading(false);
    }
  }

  return (
    <div className="space-y-6">
      <div>
        <h1 className={wiseTitle.page}>Connect your data</h1>
        <p className={`mt-2 text-sm leading-relaxed ${wiseText.secondary}`}>
          Upload a trades CSV for ingestion through the gateway{" "}
          <code className="rounded-[10px] bg-[#e8ebe6] px-1.5 py-0.5 text-xs font-mono font-semibold text-[#163300]">
            /internal/pipeline/csv/upload
          </code>
          . Your JWT must be allowed for internal routes (same as admin uploads).
        </p>
      </div>

      <div className={wiseAlertInfo}>
        <strong className={wiseText.ink}>Tip:</strong> Use the CSV format expected
        by your pipeline service. After upload, ledger and tax may need a recompute
        in ops tools.
      </div>

      <form
        onSubmit={onSubmit}
        className={`max-w-lg space-y-4 ${wiseCardSm} p-6`}
      >
        <div>
          <label className={wiseLabel} htmlFor="csv-upload">
            CSV file
          </label>
          <input
            id="csv-upload"
            type="file"
            accept=".csv"
            onChange={(e) => setFile(e.target.files?.[0] ?? null)}
            className="w-full text-sm font-semibold text-[#0e0f0c] file:mr-3 file:rounded-full file:border-0 file:bg-[#9fe870] file:px-4 file:py-2 file:text-sm file:font-semibold file:text-[#163300]"
          />
        </div>
        <p className={wiseSmall}>
          Target user id (from your session):{" "}
          <span className="font-mono text-[#163300]">{userId ?? "—"}</span>
        </p>
        {msg ? (
          <p className={`text-sm font-semibold ${wiseText.secondary}`} role="status">
            {msg}
          </p>
        ) : null}
        <button
          type="submit"
          disabled={loading || !file || !userId}
          className={`${wiseBtnPrimary} text-sm`}
        >
          {loading ? "Uploading…" : "Upload CSV"}
        </button>
      </form>
    </div>
  );
}
