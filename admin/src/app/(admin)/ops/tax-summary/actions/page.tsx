"use client";

import { apiJson } from "@/lib/api/client";
import React, { useState } from "react";

interface ActionResponse {
  message: string;
  error?: string;
}

export default function TaxActionsPage() {
  const [loading, setLoading] = useState(false);
  const [result, setResult] = useState<string | null>(null);

  const handleRecompute = async () => {
    try {
      setLoading(true);
      setResult(null);
      const res = await apiJson<ActionResponse>("/internal/tax/recompute", {
        method: "POST",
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
        Tax Actions
      </h1>
      <div className="rounded-xl border border-gray-200 bg-white p-6 dark:border-white/[0.05] dark:bg-white/[0.03]">
        <h2 className="mb-4 text-md font-medium">Internal Tools</h2>
        <div className="flex flex-wrap gap-4">
          <button
            onClick={handleRecompute}
            disabled={loading}
            className="rounded-lg bg-brand-500 px-4 py-2 text-white hover:bg-brand-600 disabled:opacity-50"
          >
            {loading ? "Recomputing..." : "Recompute Tax"}
          </button>
        </div>
        {result && (
          <div className="mt-4 rounded-lg bg-gray-100 p-3 text-sm dark:bg-gray-800">
            {result}
          </div>
        )}
      </div>
    </div>
  );
}
