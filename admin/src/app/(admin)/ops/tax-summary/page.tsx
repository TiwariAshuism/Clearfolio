"use client";

import JsonPanel from "@/components/ops/JsonPanel";
import { apiJson } from "@/lib/api/client";
import React, { useEffect, useState } from "react";

export default function OpsTaxSummaryPage() {
  const [data, setData] = useState<unknown>(null);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    let cancelled = false;
    (async () => {
      try {
        const res = await apiJson<unknown>(
          "/api/v1/tax/summary/yearly?year=2025&basis=fy"
        );
        if (!cancelled) setData(res);
      } catch (e) {
        if (!cancelled)
          setError(e instanceof Error ? e.message : "Request failed");
      }
    })();
    return () => {
      cancelled = true;
    };
  }, []);

  return (
    <div className="space-y-4">
      <h1 className="text-lg font-semibold text-gray-900 dark:text-white">
        Tax yearly summary
      </h1>
      <p className="text-xs text-gray-500 dark:text-gray-400">
        Demo query: year=2025, basis=fy. Adjust in code if needed.
      </p>
      {error ? (
        <p className="text-sm text-red-600 dark:text-red-400">{error}</p>
      ) : null}
      <JsonPanel
        title="GET /api/v1/tax/summary/yearly"
        value={data ?? "(loading)"}
      />
    </div>
  );
}
