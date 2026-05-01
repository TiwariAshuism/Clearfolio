"use client";

import { use } from "react";
import { DataTable } from "@/components/shared/DataTable";
import { apiJson } from "@/lib/api/client";
import React, { useEffect, useState } from "react";

interface HistoricalPrice {
  asset: string;
  price: string;
  timestamp: string;
}

export default function HistoricalPricePage({ params }: { params: Promise<{ asset: string }> }) {
  const { asset } = use(params);
  const [data, setData] = useState<HistoricalPrice[] | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    let cancelled = false;
    (async () => {
      try {
        setLoading(true);
        const res = await apiJson<HistoricalPrice[]>(`/api/v1/price/historical/${asset}`);
        if (!cancelled) setData(res);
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
  }, [asset]);

  const columns = [
    { header: "Timestamp", render: (p: HistoricalPrice) => new Date(p.timestamp).toLocaleString() },
    { header: "Price (INR)", render: (p: HistoricalPrice) => p.price },
  ];

  return (
    <div className="space-y-4">
      <h1 className="text-lg font-semibold text-gray-900 dark:text-white">
        Historical Prices: {asset}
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
