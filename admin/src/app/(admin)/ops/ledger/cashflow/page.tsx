"use client";

import { DataTable } from "@/components/shared/DataTable";
import { apiJson } from "@/lib/api/client";
import React, { useEffect, useState } from "react";

interface Cashflow {
  asset: string;
  inflow: string;
  outflow: string;
  net: string;
}

export default function CashflowPage() {
  const [data, setData] = useState<Cashflow[] | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    let cancelled = false;
    (async () => {
      try {
        setLoading(true);
        const res = await apiJson<Cashflow[]>("/api/v1/ledger/cashflow");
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
    { header: "Asset", render: (c: Cashflow) => c.asset },
    { header: "Inflow", render: (c: Cashflow) => c.inflow },
    { header: "Outflow", render: (c: Cashflow) => c.outflow },
    { header: "Net", render: (c: Cashflow) => c.net },
  ];

  return (
    <div className="space-y-4">
      <h1 className="text-lg font-semibold text-gray-900 dark:text-white">
        Cashflow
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
