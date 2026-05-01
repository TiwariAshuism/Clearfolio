"use client";

import { DataTable } from "@/components/shared/DataTable";
import { apiJson } from "@/lib/api/client";
import React, { useEffect, useState } from "react";

interface UnmatchedLot {
  asset: string;
  quantity: string;
  timestamp: string;
  price: string;
  type: string;
}

export default function TaxUnmatchedPage() {
  const [data, setData] = useState<UnmatchedLot[] | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    let cancelled = false;
    (async () => {
      try {
        setLoading(true);
        const res = await apiJson<{ items: any[] }>("/api/v1/tax/unmatched");
        if (!cancelled) {
          setData(
            res.items.map((i) => ({
              asset: i.Asset,
              quantity: i.QtyText,
              timestamp: i.OccurredAt,
              price: (i.ProceedsPaise / 100).toFixed(2),
              type: "SELL",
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
    { header: "Asset", render: (l: UnmatchedLot) => l.asset },
    { header: "Type", render: (l: UnmatchedLot) => l.type },
    { header: "Quantity", render: (l: UnmatchedLot) => l.quantity },
    { header: "Price", render: (l: UnmatchedLot) => l.price },
    { header: "Timestamp", render: (l: UnmatchedLot) => new Date(l.timestamp).toLocaleString() },
  ];

  return (
    <div className="space-y-4">
      <h1 className="text-lg font-semibold text-gray-900 dark:text-white">
        Unmatched Lots (Tax)
      </h1>
      <DataTable
        data={data}
        columns={columns}
        loading={loading}
        error={error}
        emptyMessage="No unmatched lots"
      />
    </div>
  );
}
