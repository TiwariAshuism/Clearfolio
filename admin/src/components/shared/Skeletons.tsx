import React from "react";

export function TableSkeleton() {
  return (
    <div className="animate-pulse space-y-4">
      <div className="h-10 w-full rounded bg-gray-200 dark:bg-gray-800"></div>
      <div className="space-y-2">
        {[...Array(5)].map((_, i) => (
          <div key={i} className="h-12 w-full rounded bg-gray-100 dark:bg-gray-900"></div>
        ))}
      </div>
    </div>
  );
}
