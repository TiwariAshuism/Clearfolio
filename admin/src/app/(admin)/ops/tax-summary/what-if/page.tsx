"use client";

import { DataTable } from "@/components/shared/DataTable";
import { apiJson } from "@/lib/api/client";
import React, { useEffect, useState } from "react";

interface WhatIfResult {
  asset: string;
  quantity: string;
  estimated_gain: string;
  estimated_tax: string;
}

export default function TaxWhatIfPage() {
  const [data, setData] = useState<WhatIfResult[] | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    let cancelled = false;
    (async () => {
      try {
        setLoading(true);
        // Example query params for What-if
        const res = await apiJson<WhatIfResult[]>("/api/v1/tax/what-if?asset=BTC&quantity=1&price=5000000");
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
    { header: "Asset", render: (r: WhatIfResult) => r.asset },
    { header: "Quantity", render: (r: WhatIfResult) => r.quantity },
    { header: "Est. Gain (INR)", render: (r: WhatIfResult) => r.estimated_gain },
    { header: "Est. Tax (INR)", render: (r: WhatIfResult) => r.estimated_tax },
  ];

  return (
    <div className="space-y-4">
      <h1 className="text-lg font-semibold text-gray-900 dark:text-white">
        What-If Tax Analysis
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
