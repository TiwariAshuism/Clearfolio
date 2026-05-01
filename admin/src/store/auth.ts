"use client";

import { sanitizeActAsUserValue } from "@/lib/api/actAs";
import { create } from "zustand";
import { createJSONStorage, persist } from "zustand/middleware";

type AuthState = {
  token: string | null;
  role: string | null;
  actAsUser: string;
  hasHydrated: boolean;
};

type AuthActions = {
  setSession: (token: string, role?: string | null) => void;
  setActAsUser: (userId: string) => void;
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
      actAsUser: "",
      hasHydrated: false,

      setSession: (token, role) => set({ token, role: role ?? null }),
      setActAsUser: (userId) =>
        set({ actAsUser: sanitizeActAsUserValue(userId) }),
      setHasHydrated: (v) => set({ hasHydrated: v }),
      logout: () => set({ token: null, role: null, actAsUser: "" }),
    }),
    {
      name: "crypto_admin_auth_v1",
      storage,
      partialize: (s) => ({
        token: s.token,
        role: s.role,
        actAsUser: s.actAsUser,
      }),
      onRehydrateStorage: () => (state) => {
        if (state) {
          const fixed = sanitizeActAsUserValue(state.actAsUser);
          if (fixed !== state.actAsUser) {
            state.setActAsUser(fixed);
          }
          state.setHasHydrated(true);
        }
      },
    }
  )
);

