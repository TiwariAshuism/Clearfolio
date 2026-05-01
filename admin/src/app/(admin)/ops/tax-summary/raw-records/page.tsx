"use client";

import { DataTable } from "@/components/shared/DataTable";
import { apiJson } from "@/lib/api/client";
import React, { useEffect, useState } from "react";

interface RawRecord {
  id: string;
  asset: string;
  quantity: string;
  price: string;
  side: string;
  timestamp: string;
}

export default function TaxRawRecordsPage() {
  const [data, setData] = useState<RawRecord[] | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    let cancelled = false;
    (async () => {
      try {
        setLoading(true);
        const res = await apiJson<{ items: any[] }>("/api/v1/tax/raw-records");
        if (!cancelled) {
          setData(
            res.items.map((i) => ({
              id: i.reference_id,
              asset: i.payload?.asset ?? "-",
              quantity: i.payload?.amount ?? i.payload?.qty ?? "-",
              price: i.payload?.price ?? "-",
              side: i.payload?.side ?? i.payload?.type ?? "-",
              timestamp: i.received_at,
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
    { header: "ID", render: (r: RawRecord) => r.id },
    { header: "Asset", render: (r: RawRecord) => r.asset },
    { header: "Side", render: (r: RawRecord) => r.side },
    { header: "Quantity", render: (r: RawRecord) => r.quantity },
    { header: "Price", render: (r: RawRecord) => r.price },
    { header: "Timestamp", render: (r: RawRecord) => new Date(r.timestamp).toLocaleString() },
  ];

  return (
    <div className="space-y-4">
      <h1 className="text-lg font-semibold text-gray-900 dark:text-white">
        Tax Raw Records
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
