"use client";

import { apiJson } from "@/lib/api/client";
import React, { useState } from "react";

interface ActionResponse {
  message: string;
  error?: string;
}

export default function TaxActionsPage() {
  const [loading, setLoading] = useState(false);
  const [result, setResult] = useState<string | null>(null);
  const [targetUserId, setTargetUserId] = useState("");

  const handleRecompute = async () => {
    try {
      setLoading(true);
      setResult(null);
      const trimmed = targetUserId.trim();
      const res = await apiJson<ActionResponse>("/internal/tax/recompute", {
        method: "POST",
        body: trimmed ? JSON.stringify({ user_id: trimmed }) : undefined,
      });
      setResult(res.message);
    } catch (e) {
      setResult(e instanceof Error ? e.message : "Request failed");
    } finally {
      setLoading(false);
    }
  };

  const handleImportTDS = async (e: React.FormEvent<HTMLFormElement>) => {
    e.preventDefault();
    const formData = new FormData(e.currentTarget);
    const payload = {
      deductor_name: formData.get("deductor_name"),
      section: formData.get("section"),
      amount: formData.get("amount"),
      tds_amount: formData.get("tds_amount"),
      date: formData.get("date"),
    };

    try {
      setLoading(true);
      setResult(null);
      const res = await apiJson<ActionResponse>("/internal/tax/tds/import", {
        method: "POST",
        body: JSON.stringify(payload),
      });
      setResult(res.message);
    } catch (e) {
      setResult(e instanceof Error ? e.message : "Request failed");
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className="space-y-4">
      <h1 className="text-lg font-semibold text-gray-900 dark:text-white">
        Tax Actions
      </h1>

      <div className="rounded-xl border border-gray-200 bg-white p-6 dark:border-white/[0.05] dark:bg-white/[0.03]">
        <h2 className="mb-4 text-md font-medium">Recompute Tax</h2>
        <div className="mb-3">
          <label className="mb-1 block text-sm text-gray-700 dark:text-gray-300">
            Optional target user_id (admin-only)
          </label>
          <input
            value={targetUserId}
            onChange={(e) => setTargetUserId(e.target.value)}
            placeholder="numeric user id (blank = current effective user)"
            className="w-full rounded-lg border border-gray-200 p-2 dark:border-gray-700 dark:bg-gray-800"
          />
        </div>
        <button
          onClick={handleRecompute}
          disabled={loading}
          className="rounded-lg bg-brand-500 px-4 py-2 text-white hover:bg-brand-600 disabled:opacity-50"
        >
          {loading ? "Recomputing..." : "Trigger Recompute"}
        </button>
      </div>

      <div className="rounded-xl border border-gray-200 bg-white p-6 dark:border-white/[0.05] dark:bg-white/[0.03]">
        <h2 className="mb-4 text-md font-medium">Import TDS Entry</h2>
        <form onSubmit={handleImportTDS} className="grid grid-cols-1 gap-4 sm:grid-cols-2">
          <input
            name="deductor_name"
            placeholder="Deductor Name"
            required
            className="rounded-lg border border-gray-200 p-2 dark:border-gray-700 dark:bg-gray-800"
          />
          <input
            name="section"
            placeholder="Section (e.g. 194S)"
            required
            className="rounded-lg border border-gray-200 p-2 dark:border-gray-700 dark:bg-gray-800"
          />
          <input
            name="amount"
            type="number"
            step="0.01"
            placeholder="Gross Amount"
            required
            className="rounded-lg border border-gray-200 p-2 dark:border-gray-700 dark:bg-gray-800"
          />
          <input
            name="tds_amount"
            type="number"
            step="0.01"
            placeholder="TDS Amount"
            required
            className="rounded-lg border border-gray-200 p-2 dark:border-gray-700 dark:bg-gray-800"
          />
          <input
            name="date"
            type="date"
            required
            className="rounded-lg border border-gray-200 p-2 dark:border-gray-700 dark:bg-gray-800"
          />
          <div className="sm:col-span-2">
            <button
              type="submit"
              disabled={loading}
              className="w-full rounded-lg bg-brand-500 px-4 py-2 text-white hover:bg-brand-600 disabled:opacity-50"
            >
              {loading ? "Importing..." : "Import TDS"}
            </button>
          </div>
        </form>
      </div>
      {result && (
        <div className="mt-4 rounded-lg bg-gray-100 p-3 text-sm dark:bg-gray-800">
          {result}
        </div>
      )}
    </div>
  );
}
