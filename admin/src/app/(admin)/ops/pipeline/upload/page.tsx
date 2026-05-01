"use client";

import { apiFetch } from "@/lib/api/client";
import { useAuthStore } from "@/store/auth";
import React, { useState } from "react";

export default function PipelineUploadPage() {
  const actAsUser = useAuthStore((s) => s.actAsUser);
  const [file, setFile] = useState<File | null>(null);
  const [userId, setUserId] = useState("");
  const [loading, setLoading] = useState(false);
  const [result, setResult] = useState<string | null>(null);

  const handleUpload = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!file) return;

    try {
      setLoading(true);
      setResult(null);
      const formData = new FormData();
      formData.append("file", file);

      const effectiveUserId = (userId || actAsUser).trim();
      if (!effectiveUserId) {
        throw new Error(
          "Missing user_id. Set X-Act-As-User in the banner or enter a user id."
        );
      }

      const res = await apiFetch(
        `/internal/pipeline/csv/upload?user_id=${encodeURIComponent(
          effectiveUserId
        )}`,
        {
        method: "POST",
        body: formData,
        }
      );

      const data = await res.json();
      if (!res.ok) throw new Error(data.error || "Upload failed");
      setResult(`Success: ${data.message || "File uploaded and queued"}`);
    } catch (e) {
      setResult(e instanceof Error ? e.message : "Request failed");
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className="space-y-4">
      <h1 className="text-lg font-semibold text-gray-900 dark:text-white">
        CSV Multi-part Upload
      </h1>
      <form onSubmit={handleUpload} className="rounded-xl border border-gray-200 bg-white p-6 dark:border-white/[0.05] dark:bg-white/[0.03]">
        <div className="mb-4">
          <label className="mb-2 block text-sm font-medium">
            user_id (required)
          </label>
          <input
            value={userId}
            onChange={(e) => setUserId(e.target.value)}
            placeholder={actAsUser ? `Using act-as: ${actAsUser}` : "numeric user id"}
            className="w-full rounded-lg border border-gray-200 p-2 dark:border-gray-700 dark:bg-gray-800"
          />
          <p className="mt-1 text-xs text-gray-500 dark:text-gray-400">
            Must match the effective user (your own user id, or X-Act-As-User for admins).
          </p>
        </div>
        <div className="mb-4">
          <label className="mb-2 block text-sm font-medium">Select CSV File</label>
          <input
            type="file"
            accept=".csv"
            onChange={(e) => setFile(e.target.files?.[0] || null)}
            className="w-full rounded-lg border border-gray-200 p-2 dark:border-gray-700 dark:bg-gray-800"
          />
        </div>
        <button
          type="submit"
          disabled={!file || loading}
          className="rounded-lg bg-brand-500 px-4 py-2 text-white hover:bg-brand-600 disabled:opacity-50"
        >
          {loading ? "Uploading..." : "Upload CSV"}
        </button>
        {result && (
          <div className={`mt-4 rounded-lg p-3 text-sm ${result.startsWith("Success") ? "bg-green-100 text-green-800 dark:bg-green-900/20 dark:text-green-400" : "bg-red-100 text-red-800 dark:bg-red-900/20 dark:text-red-400"}`}>
            {result}
          </div>
        )}
      </form>
    </div>
  );
}
