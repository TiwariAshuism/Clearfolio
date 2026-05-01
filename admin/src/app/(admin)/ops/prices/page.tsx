"use client";

import JsonPanel from "@/components/ops/JsonPanel";
import { apiJson } from "@/lib/api/client";
import React, { useEffect, useState } from "react";

export default function OpsPricesPage() {
  const [data, setData] = useState<unknown>(null);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    let cancelled = false;
    (async () => {
      try {
        const res = await apiJson<unknown>("/api/v1/prices");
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
        Prices
      </h1>
      <p className="text-xs text-gray-500 dark:text-gray-400">
        Public rate limits apply; no JWT required on gateway for reads.
      </p>
      {error ? (
        <p className="text-sm text-red-600 dark:text-red-400">{error}</p>
      ) : null}
      <JsonPanel title="GET /api/v1/prices" value={data ?? "(loading)"} />
    </div>
  );
}
