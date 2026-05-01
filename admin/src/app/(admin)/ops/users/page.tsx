"use client";

import { DataTable } from "@/components/shared/DataTable";
import Badge from "@/components/ui/badge/Badge";
import { apiJson } from "@/lib/api/client";
import React, { useEffect, useState } from "react";

interface User {
  id: number;
  email: string;
  role: string;
  created_at: string;
}

export default function OpsUsersPage() {
  const [data, setData] = useState<User[] | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    let cancelled = false;
    (async () => {
      try {
        setLoading(true);
        const res = await apiJson<User[]>("/api/v1/admin/users?limit=50&offset=0");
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
    { header: "ID", render: (u: User) => u.id },
    { header: "Email", render: (u: User) => u.email },
    {
      header: "Role",
      render: (u: User) => (
        <Badge color={u.role === "admin" ? "success" : "light"}>{u.role}</Badge>
      ),
    },
    {
      header: "Created At",
      render: (u: User) => new Date(u.created_at).toLocaleString(),
    },
  ];

  return (
    <div className="space-y-4">
      <h1 className="text-lg font-semibold text-gray-900 dark:text-white">
        Users (admin API)
      </h1>
      <DataTable
        data={data}
        columns={columns}
        loading={loading}
        error={error}
        emptyMessage="No users found"
      />
    </div>
  );
}
