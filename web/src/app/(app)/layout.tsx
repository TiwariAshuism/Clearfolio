"use client";

import AppShell from "@/components/AppShell";
import { wiseRing } from "@/lib/design/wise";
import { useAuthStore } from "@/store/auth";
import { useRouter } from "next/navigation";
import React, { useEffect } from "react";

export default function CustomerAppLayout({
  children,
}: {
  children: React.ReactNode;
}) {
  const router = useRouter();
  const token = useAuthStore((s) => s.token);
  const hasHydrated = useAuthStore((s) => s.hasHydrated);

  useEffect(() => {
    if (!hasHydrated) return;
    if (!token) {
      router.replace("/signin");
    }
  }, [hasHydrated, token, router]);

  useEffect(() => {
    const t = setTimeout(() => {
      if (!useAuthStore.getState().hasHydrated) {
        useAuthStore.setState({ hasHydrated: true });
      }
    }, 1000);
    return () => clearTimeout(t);
  }, []);

  if (!hasHydrated) {
    return (
      <div className="flex min-h-dvh flex-col items-center justify-center gap-3 bg-[#e8ebe6] px-4 text-[#868685]">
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

  if (!token) {
    return (
      <div className="flex min-h-dvh flex-col items-center justify-center gap-2 bg-[#e8ebe6] text-[#868685]">
        <p className="text-sm font-semibold [font-feature-settings:'calt'_on]">
          Redirecting…
        </p>
      </div>
    );
  }

  return <AppShell>{children}</AppShell>;
}
