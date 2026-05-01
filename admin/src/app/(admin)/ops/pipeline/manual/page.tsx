"use client";

import { apiJson } from "@/lib/api/client";
import { parseJsonOrThrow } from "@/lib/safeJson";
import React, { useState } from "react";

export default function PipelineManualPage() {
  const [loading, setLoading] = useState(false);
  const [result, setResult] = useState<string | null>(null);

  const handleSubmit = async (e: React.FormEvent<HTMLFormElement>) => {
    e.preventDefault();
    const formData = new FormData(e.currentTarget);

    try {
      setLoading(true);
      setResult(null);
      const payload = parseJsonOrThrow(String(formData.get("json") ?? ""));
      const res = await apiJson<{ message: string }>("/internal/pipeline/ingest", {
        method: "POST",
        body: JSON.stringify(payload),
      });
      setResult(res.message);
    } catch (e) {
      setResult(e instanceof Error ? e.message : "Request failed");
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className="space-y-4">
      <h1 className="text-lg font-semibold text-gray-900 dark:text-white">
        Normalized Manual Ingest
      </h1>
      <form onSubmit={handleSubmit} className="rounded-xl border border-gray-200 bg-white p-6 dark:border-white/[0.05] dark:bg-white/[0.03]">
        <div className="mb-4">
          <label className="mb-2 block text-sm font-medium">Normalized Trade JSON</label>
          <textarea
            name="json"
            rows={10}
            required
            placeholder='{ "user_id": 1, "asset": "BTC", "amount": "0.1", ... }'
            className="w-full rounded-lg border border-gray-200 p-2 font-mono text-sm dark:border-gray-700 dark:bg-gray-800"
          />
        </div>
        <button
          type="submit"
          disabled={loading}
          className="rounded-lg bg-brand-500 px-4 py-2 text-white hover:bg-brand-600 disabled:opacity-50"
        >
          {loading ? "Ingesting..." : "Ingest Normalized"}
        </button>
        {result && (
          <div className="mt-4 rounded-lg bg-gray-100 p-3 text-sm dark:bg-gray-800">
            {result}
          </div>
        )}
      </form>
    </div>
  );
}
