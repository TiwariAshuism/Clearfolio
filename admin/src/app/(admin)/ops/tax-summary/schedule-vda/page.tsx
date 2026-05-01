"use client";

import { DataTable } from "@/components/shared/DataTable";
import { apiJson } from "@/lib/api/client";
import React, { useEffect, useState } from "react";

interface ScheduleVDA {
  asset: string;
  acquisition_date: string;
  transfer_date: string;
  cost_of_acquisition: string;
  consideration_received: string;
  income_taxable: string;
}

export default function TaxScheduleVDAPage() {
  const [data, setData] = useState<ScheduleVDA[] | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    let cancelled = false;
    (async () => {
      try {
        setLoading(true);
        const res = await apiJson<ScheduleVDA[]>("/api/v1/tax/reports/schedule-vda");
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
    { header: "Asset", render: (s: ScheduleVDA) => s.asset },
    { header: "Acquisition Date", render: (s: ScheduleVDA) => s.acquisition_date },
    { header: "Transfer Date", render: (s: ScheduleVDA) => s.transfer_date },
    { header: "Cost (INR)", render: (s: ScheduleVDA) => s.cost_of_acquisition },
    { header: "Proceeds (INR)", render: (s: ScheduleVDA) => s.consideration_received },
    { header: "Taxable Income", render: (s: ScheduleVDA) => s.income_taxable },
  ];

  return (
    <div className="space-y-4">
      <h1 className="text-lg font-semibold text-gray-900 dark:text-white">
        Schedule VDA Report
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
