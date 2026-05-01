"use client";

import { DataTable } from "@/components/shared/DataTable";
import { Pagination } from "@/components/shared/Pagination";
import Badge from "@/components/ui/badge/Badge";
import { apiJson } from "@/lib/api/client";
import Link from "next/link";
import React, { useEffect, useState } from "react";

interface User {
  id: number;
  email: string;
  role: string;
  created_at: string;
  is_suspended?: boolean;
}

interface UsersResponse {
  items: User[];
  total: number;
}

export default function OpsUsersPage() {
  const [data, setData] = useState<User[] | null>(null);
  const [total, setTotal] = useState<number | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [limit] = useState(10);
  const [offset, setOffset] = useState(0);

  const fetchUsers = async (currentOffset: number) => {
    try {
      setLoading(true);
      setError(null);
      const res = await apiJson<UsersResponse>(
        `/api/v1/admin/users?limit=${limit}&offset=${currentOffset}`
      );
      setData(res.items);
      setTotal(res.total);
    } catch (e) {
      setError(e instanceof Error ? e.message : "Request failed");
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    fetchUsers(offset);
  }, [offset]);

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
      header: "Suspension",
      render: (u: User) =>
        u.is_suspended ? (
          <Badge color="warning">Suspended</Badge>
        ) : (
          <Badge color="success">Active</Badge>
        ),
    },
    {
      header: "Created At",
      render: (u: User) => new Date(u.created_at).toLocaleString(),
    },
    {
      header: "Actions",
      render: (u: User) => (
        <Link
          href={`/ops/users/${u.id}`}
          className="text-xs text-brand-600 hover:underline dark:text-brand-400"
        >
          Manage
        </Link>
      ),
    },
  ];

  return (
    <div className="space-y-4">
      <h1 className="text-lg font-semibold text-gray-900 dark:text-white">
        Users (admin API)
      </h1>
      <div className="space-y-0">
        <DataTable
          data={data}
          columns={columns}
          loading={loading}
          error={error}
          emptyMessage="No users found"
        />
        <Pagination
          limit={limit}
          offset={offset}
          onPageChange={setOffset}
          hasMore={
            total === null
              ? (data?.length || 0) === limit
              : offset + limit < total
          }
        />
      </div>
    </div>
  );
}
