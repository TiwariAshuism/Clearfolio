"use client";

import { DataTable } from "@/components/shared/DataTable";
import { apiJson } from "@/lib/api/client";
import { fmtINR } from "@/lib/format/inr";
import React, { useEffect, useState } from "react";

interface PortfolioHistoryRow {
  timestamp: string;
  total_value_inr: string;
  total_invested_inr: string;
  total_pnl_inr: string;
}

interface HistoryPointPayload {
  timestamp: string;
  total_value_inr: number;
  total_invested_inr: number;
  total_pnl_inr: number;
}

export default function PortfolioHistoryPage() {
  const [data, setData] = useState<PortfolioHistoryRow[] | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    let cancelled = false;
    (async () => {
      try {
        setLoading(true);
        const res = await apiJson<HistoryPointPayload[]>(
          "/api/v1/portfolio/history"
        );
        if (!cancelled)
          setData(
            res.map((r) => ({
              timestamp: r.timestamp,
              total_value_inr: fmtINR(r.total_value_inr),
              total_invested_inr: fmtINR(r.total_invested_inr),
              total_pnl_inr: fmtINR(r.total_pnl_inr),
            }))
          );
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
    {
      header: "Timestamp",
      render: (h: PortfolioHistoryRow) =>
        new Date(h.timestamp).toLocaleString(),
    },
    {
      header: "Total value (INR)",
      render: (h: PortfolioHistoryRow) => `₹${h.total_value_inr}`,
    },
    {
      header: "Invested (INR)",
      render: (h: PortfolioHistoryRow) => `₹${h.total_invested_inr}`,
    },
    {
      header: "P/L (INR)",
      render: (h: PortfolioHistoryRow) => `₹${h.total_pnl_inr}`,
    },
  ];

  return (
    <div className="space-y-4">
      <h1 className="text-lg font-semibold text-gray-900 dark:text-white">
        Portfolio History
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
