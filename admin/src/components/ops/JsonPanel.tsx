"use client";

export default function JsonPanel({
  title,
  value,
}: {
  title: string;
  value: unknown;
}) {
  return (
    <div className="rounded-xl border border-gray-200 bg-white p-4 shadow-theme-xs dark:border-gray-800 dark:bg-gray-900">
      <h2 className="mb-2 text-sm font-semibold text-gray-800 dark:text-white">
        {title}
      </h2>
      <pre className="max-h-[480px] overflow-auto whitespace-pre-wrap break-all text-xs text-gray-700 dark:text-gray-300">
        {JSON.stringify(value, null, 2)}
      </pre>
    </div>
  );
}
