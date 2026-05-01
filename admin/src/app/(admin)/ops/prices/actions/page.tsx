"use client";

import { apiJson } from "@/lib/api/client";
import type { PriceReloadPayload } from "@/lib/api/priceTypes";
import React, { useState } from "react";

export default function PriceActionsPage() {
  const [loading, setLoading] = useState(false);
  const [result, setResult] = useState<string | null>(null);

  const handleReload = async () => {
    try {
      setLoading(true);
      setResult(null);
      const res = await apiJson<PriceReloadPayload>(
        "/internal/price/reload-scheduler",
        {
          method: "POST",
        }
      );
      setResult(
        [
          `status: ${res.status}`,
          res.top_assets ? `top_assets: ${res.top_assets}` : null,
          res.top_refresh_interval
            ? `top_refresh: ${res.top_refresh_interval}`
            : null,
          res.other_assets ? `other_assets: ${res.other_assets}` : null,
          res.other_refresh_interval
            ? `other_refresh: ${res.other_refresh_interval}`
            : null,
        ]
          .filter(Boolean)
          .join("\n")
      );
    } catch (e) {
      setResult(e instanceof Error ? e.message : "Request failed");
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className="space-y-4">
      <h1 className="text-lg font-semibold text-gray-900 dark:text-white">
        Price Actions
      </h1>
      <div className="rounded-xl border border-gray-200 bg-white p-6 dark:border-white/[0.05] dark:bg-white/[0.03]">
        <h2 className="mb-4 text-md font-medium">Internal Tools</h2>
        <div className="flex flex-wrap gap-4">
          <button
            onClick={handleReload}
            disabled={loading}
            className="rounded-lg bg-brand-500 px-4 py-2 text-white hover:bg-brand-600 disabled:opacity-50"
          >
            {loading ? "Reloading..." : "Reload Price Scheduler"}
          </button>
        </div>
        {result && (
          <div className="mt-4 whitespace-pre-wrap rounded-lg bg-gray-100 p-3 text-sm dark:bg-gray-800">
            {result}
          </div>
        )}
      </div>
    </div>
  );
}
