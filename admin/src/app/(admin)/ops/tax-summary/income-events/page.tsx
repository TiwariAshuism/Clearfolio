"use client";

import { DataTable } from "@/components/shared/DataTable";
import { apiJson } from "@/lib/api/client";
import React, { useEffect, useState } from "react";

interface IncomeEvent {
  id: string;
  asset: string;
  amount: string;
  event_type: string;
  timestamp: string;
  value_in_inr: string;
}

export default function TaxIncomeEventsPage() {
  const [data, setData] = useState<IncomeEvent[] | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    let cancelled = false;
    (async () => {
      try {
        setLoading(true);
        const currentYear = new Date().getFullYear();
        const res = await apiJson<{ items: any[] }>(
          `/api/v1/tax/income-events?fy=${currentYear}`
        );
        if (!cancelled) {
          setData(
            res.items.map((i) => ({
              id: i.reference_id,
              asset: i.asset,
              amount: i.qty,
              event_type: i.type,
              timestamp: i.occurred_at,
              value_in_inr: (i.fmv_inr_paise / 100).toFixed(2),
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
    { header: "Asset", render: (e: IncomeEvent) => e.asset },
    { header: "Type", render: (e: IncomeEvent) => e.event_type },
    { header: "Amount", render: (e: IncomeEvent) => e.amount },
    { header: "Value (INR)", render: (e: IncomeEvent) => e.value_in_inr },
    { header: "Timestamp", render: (e: IncomeEvent) => new Date(e.timestamp).toLocaleString() },
  ];

  return (
    <div className="space-y-4">
      <h1 className="text-lg font-semibold text-gray-900 dark:text-white">
        Income Events
      </h1>
      <DataTable
        data={data}
        columns={columns}
        loading={loading}
        error={error}
      />
    </div>
  );
}
