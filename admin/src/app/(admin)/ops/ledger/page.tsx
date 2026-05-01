"use client";

import { DataTable } from "@/components/shared/DataTable";
import { apiJson } from "@/lib/api/client";
import React, { useEffect, useState } from "react";

interface TimelineEntry {
  id: string;
  timestamp: string;
  description: string;
  amount: string;
  asset: string;
  type: string;
}

export default function OpsLedgerPage() {
  const [data, setData] = useState<TimelineEntry[] | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    let cancelled = false;
    (async () => {
      try {
        setLoading(true);
        const res = await apiJson<{ entries: any[] }>("/api/v1/ledger/timeline");
        if (!cancelled) {
          setData(
            res.entries.map((e) => ({
              id: e.id,
              timestamp: e.occurred_at,
              description: e.reference_id,
              amount: e.amount.toString(),
              asset: e.asset,
              type: e.entry_type,
            }))
          );
        }
      } catch (e) {
        if (!cancelled)
          setError(e instanceof Error ? e.message : "Request failed");
      } finally {
        if (!cancelled) setLoading(false);
      }
    })();
    return () => {
      cancelled = true;
    };
  }, []);

  const columns = [
    { header: "Timestamp", render: (e: TimelineEntry) => new Date(e.timestamp).toLocaleString() },
    { header: "Type", render: (e: TimelineEntry) => e.type },
    { header: "Asset", render: (e: TimelineEntry) => e.asset },
    { header: "Amount", render: (e: TimelineEntry) => e.amount },
    { header: "Description", render: (e: TimelineEntry) => e.description },
  ];

  return (
    <div className="space-y-4">
      <h1 className="text-lg font-semibold text-gray-900 dark:text-white">
        Ledger Timeline
      </h1>
      <DataTable
        data={data}
        columns={columns}
        loading={loading}
        error={error}
        emptyMessage="No ledger entries found"
      />
    </div>
  );
}
