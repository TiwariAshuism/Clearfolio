"use client";

import React from "react";

export default function OpsAuditLogsPage() {
  return (
    <div className="space-y-4">
      <h1 className="text-lg font-semibold text-gray-900 dark:text-white">
        Central Admin Audit Logs
      </h1>
      <div className="rounded-xl border border-gray-200 bg-white p-6 dark:border-white/[0.05] dark:bg-white/[0.03]">
        <p className="text-sm text-gray-600 dark:text-gray-400">
          The central audit log system is currently in the backlog.
          All administrative actions are currently being logged in individual service logs.
        </p>
      </div>
    </div>
  );
}
