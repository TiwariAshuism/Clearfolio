"use client";

import { apiFetch } from "@/lib/api/client";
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
      setMsg(!userId ? "Missing user id in token — sign out and back in." : "Pick a CSV file.");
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
        <h1 className="text-2xl font-semibold text-zinc-900">
          Connect your data
        </h1>
        <p className="mt-2 text-sm text-zinc-600">
          Upload a trades CSV for ingestion through the gateway{" "}
          <code className="rounded bg-zinc-100 px-1 text-xs">
            /internal/pipeline/csv/upload
          </code>
          . Your JWT must be allowed for internal routes (same as admin uploads).
        </p>
      </div>

      <div className="rounded-xl border border-blue-100 bg-blue-50 px-4 py-3 text-sm text-blue-900">
        <strong>Tip:</strong> Use the CSV format expected by your pipeline
        service. After upload, ledger and tax may need a recompute in ops tools.
      </div>

      <form
        onSubmit={onSubmit}
        className="max-w-lg space-y-4 rounded-xl border border-zinc-200 bg-white p-6"
      >
        <div>
          <label className="mb-1 block text-sm font-medium text-zinc-700">
            CSV file
          </label>
          <input
            type="file"
            accept=".csv"
            onChange={(e) => setFile(e.target.files?.[0] ?? null)}
            className="w-full text-sm"
          />
        </div>
        <p className="text-xs text-zinc-500">
          Target user id (from your session):{" "}
          <span className="font-mono">{userId ?? "—"}</span>
        </p>
        {msg ? <p className="text-sm text-zinc-700">{msg}</p> : null}
        <button
          type="submit"
          disabled={loading || !file || !userId}
          className="rounded-lg bg-blue-600 px-4 py-2 text-sm font-medium text-white hover:bg-blue-700 disabled:opacity-50"
        >
          {loading ? "Uploading…" : "Upload CSV"}
        </button>
      </form>
    </div>
  );
}
