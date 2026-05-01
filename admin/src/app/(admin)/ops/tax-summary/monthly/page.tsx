"use client";

import { DataTable } from "@/components/shared/DataTable";
import { apiJson } from "@/lib/api/client";
import React, { useEffect, useState } from "react";

interface MonthlySummary {
  month: string;
  total_gain: string;
  total_tax: string;
}

export default function TaxMonthlySummaryPage() {
  const [data, setData] = useState<MonthlySummary[] | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    let cancelled = false;
    (async () => {
      try {
        setLoading(true);
        const res = await apiJson<MonthlySummary[]>("/api/v1/tax/summary/monthly");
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
    { header: "Month", render: (s: MonthlySummary) => s.month },
    { header: "Total Gain (INR)", render: (s: MonthlySummary) => s.total_gain },
    { header: "Total Tax (INR)", render: (s: MonthlySummary) => s.total_tax },
  ];

  return (
    <div className="space-y-4">
      <h1 className="text-lg font-semibold text-gray-900 dark:text-white">
        Tax Summary (Monthly)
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
