"use client";

import React from "react";

export default function OpsNotificationsPage() {
  return (
    <div className="space-y-4">
      <h1 className="text-lg font-semibold text-gray-900 dark:text-white">
        Notifications
      </h1>
      <div className="rounded-xl border border-gray-200 bg-white p-6 dark:border-white/[0.05] dark:bg-white/[0.03]">
        <p className="text-sm text-gray-600 dark:text-gray-400">
          Notification inbox and management features are currently in the backlog.
          Check the <code>INSIGHTS</code> tab for automated portfolio alerts.
        </p>
      </div>
    </div>
  );
}
