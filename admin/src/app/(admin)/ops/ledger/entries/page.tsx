"use client";

import { DataTable } from "@/components/shared/DataTable";
import { apiJson } from "@/lib/api/client";
import React, { useEffect, useState } from "react";

interface BooksEntry {
  id: string;
  account: string;
  asset: string;
  amount: string;
  direction: string;
  timestamp: string;
}

export default function BooksEntriesPage() {
  const [data, setData] = useState<BooksEntry[] | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    let cancelled = false;
    (async () => {
      try {
        setLoading(true);
        const res = await apiJson<BooksEntry[]>("/api/v1/books/entries");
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
    { header: "ID", render: (e: BooksEntry) => e.id },
    { header: "Account", render: (e: BooksEntry) => e.account },
    { header: "Asset", render: (e: BooksEntry) => e.asset },
    { header: "Amount", render: (e: BooksEntry) => e.amount },
    { header: "Direction", render: (e: BooksEntry) => e.direction },
    { header: "Timestamp", render: (e: BooksEntry) => new Date(e.timestamp).toLocaleString() },
  ];

  return (
    <div className="space-y-4">
      <h1 className="text-lg font-semibold text-gray-900 dark:text-white">
        Books Entries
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
