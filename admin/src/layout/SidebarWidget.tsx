import React from "react";

export default function SidebarWidget() {
  return (
    <div
      className={`
        mx-auto mb-10 w-full max-w-60 rounded-2xl bg-gray-50 px-4 py-5 text-center dark:bg-white/[0.03]`}
    >
      <h3 className="mb-2 font-semibold text-gray-900 dark:text-white">
        Crypto Ops Console
      </h3>
      <p className="mb-4 text-gray-500 text-theme-sm dark:text-gray-400">
        Admin tools for crypto-app via the API gateway.
      </p>
      <div className="rounded-lg border border-gray-200 bg-white p-3 text-left text-xs text-gray-600 dark:border-white/[0.05] dark:bg-white/[0.03] dark:text-gray-300">
        <div className="font-medium text-gray-900 dark:text-white">
          Quick tips
        </div>
        <ul className="mt-2 list-disc space-y-1 pl-4">
          <li>
            Set <code>NEXT_PUBLIC_API_BASE_URL</code> to your gateway URL.
          </li>
          <li>
            Admins can use <code>X-Act-As-User</code> in the ops header.
          </li>
        </ul>
      </div>
    </div>
  );
}
