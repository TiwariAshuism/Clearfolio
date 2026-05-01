"use client";

import { readJwtUserId } from "@/lib/jwtPayload";
import { create } from "zustand";
import { createJSONStorage, persist } from "zustand/middleware";

type AuthState = {
  token: string | null;
  role: string | null;
  userId: string | null;
  hasHydrated: boolean;
};

type AuthActions = {
  setSession: (token: string, role?: string | null) => void;
  setHasHydrated: (v: boolean) => void;
  logout: () => void;
};

type AuthStore = AuthState & AuthActions;

const storage =
  typeof window === "undefined"
    ? undefined
    : createJSONStorage(() => sessionStorage);

export const useAuthStore = create<AuthStore>()(
  persist(
    (set) => ({
      token: null,
      role: null,
      userId: null,
      hasHydrated: false,

      setSession: (token, role) =>
        set({
          token,
          role: role ?? null,
          userId: readJwtUserId(token),
        }),
      setHasHydrated: (v) => set({ hasHydrated: v }),
      logout: () => set({ token: null, role: null, userId: null }),
    }),
    {
      name: "crypto_web_auth_v1",
      storage,
      partialize: (s) => ({
        token: s.token,
        role: s.role,
        userId: s.userId,
      }),
      onRehydrateStorage: () => (state) => {
        if (!state) return;
        if (state.token) {
          const uid = readJwtUserId(state.token);
          if (uid) state.userId = uid;
        }
        state.setHasHydrated(true);
      },
    }
  )
);
