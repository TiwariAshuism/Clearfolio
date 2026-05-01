"use client";

import JsonPanel from "@/components/ops/JsonPanel";
import { apiJson } from "@/lib/api/client";
import React, { useEffect, useState } from "react";

export default function OpsLedgerPage() {
  const [data, setData] = useState<unknown>(null);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    let cancelled = false;
    (async () => {
      try {
        const res = await apiJson<unknown>("/api/v1/ledger/timeline");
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
        Ledger timeline
      </h1>
      {error ? (
        <p className="text-sm text-red-600 dark:text-red-400">{error}</p>
      ) : null}
      <JsonPanel title="GET /api/v1/ledger/timeline" value={data ?? "(loading)"} />
    </div>
  );
}
