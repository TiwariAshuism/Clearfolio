"use client";

import { DataTable } from "@/components/shared/DataTable";
import { apiJson } from "@/lib/api/client";
import React, { useEffect, useState } from "react";

interface BooksSummary {
  asset: string;
  total_balance: string;
  total_value_inr: string;
}

export default function BooksSummaryPage() {
  const [data, setData] = useState<BooksSummary[] | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    let cancelled = false;
    (async () => {
      try {
        setLoading(true);
        const res = await apiJson<BooksSummary[]>("/api/v1/books/summary");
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
  }, []);

  const columns = [
    { header: "Asset", render: (s: BooksSummary) => s.asset },
    { header: "Total Balance", render: (s: BooksSummary) => s.total_balance },
    { header: "Total Value (INR)", render: (s: BooksSummary) => s.total_value_inr },
  ];

  return (
    <div className="space-y-4">
      <h1 className="text-lg font-semibold text-gray-900 dark:text-white">
        Books Summary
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
