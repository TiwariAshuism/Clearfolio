"use client";

import MarketingHome from "@/components/MarketingHome";
import { wiseRing } from "@/lib/design/wise";
import { useAuthStore } from "@/store/auth";
import { useRouter } from "next/navigation";
import React, { useEffect } from "react";

export default function HomePage() {
  const router = useRouter();
  const token = useAuthStore((s) => s.token);
  const hydrated = useAuthStore((s) => s.hasHydrated);

  useEffect(() => {
    if (!hydrated) return;
    if (token) router.replace("/dashboard");
  }, [hydrated, token, router]);

  if (!hydrated) {
    return (
      <div className="flex min-h-dvh flex-col items-center justify-center gap-3 bg-[#f7fbed] px-4 text-[#868685]">
        <span
          className={`h-9 w-9 animate-pulse rounded-2xl bg-[#9fe870]/40 ${wiseRing}`}
          aria-hidden
        />
        <p className="text-sm font-semibold [font-feature-settings:'calt'_on]">
          Loading…
        </p>
      </div>
    );
  }

  if (token) {
    return (
      <div className="flex min-h-dvh flex-col items-center justify-center gap-2 bg-[#f7fbed] text-[#868685]">
        <p className="text-sm font-semibold [font-feature-settings:'calt'_on]">
          Opening your dashboard…
        </p>
      </div>
    );
  }

  return <MarketingHome />;
}
