"use client";

import { DataTable } from "@/components/shared/DataTable";
import { apiJson } from "@/lib/api/client";
import React, { useEffect, useState } from "react";

interface YearlySummary {
  year: number;
  total_gain: string;
  total_tax: string;
}

export default function TaxYearlySummaryPage() {
  const [data, setData] = useState<YearlySummary[] | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    let cancelled = false;
    (async () => {
      try {
        setLoading(true);
        const currentYear = new Date().getFullYear();
        const res = await apiJson<{
          total_profit: number;
          total_tax: number;
        }>(`/api/v1/tax/summary/yearly?year=${currentYear}&basis=fy`);
        if (!cancelled) {
          setData([
            {
              year: currentYear,
              total_gain: (res.total_profit / 100).toFixed(2),
              total_tax: (res.total_tax / 100).toFixed(2),
            },
          ]);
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
    { header: "Year", render: (s: YearlySummary) => s.year },
    { header: "Total Gain (INR)", render: (s: YearlySummary) => s.total_gain },
    { header: "Total Tax (INR)", render: (s: YearlySummary) => s.total_tax },
  ];

  return (
    <div className="space-y-4">
      <h1 className="text-lg font-semibold text-gray-900 dark:text-white">
        Tax Summary (Yearly)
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
