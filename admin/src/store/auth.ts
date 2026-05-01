"use client";

import { create } from "zustand";
import { createJSONStorage, persist } from "zustand/middleware";

type AuthState = {
  token: string | null;
  role: string | null;
  actAsUser: string;
};

type AuthActions = {
  setSession: (token: string, role?: string | null) => void;
  setActAsUser: (userId: string) => void;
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

      setSession: (token, role) => set({ token, role: role ?? null }),
      setActAsUser: (userId) => set({ actAsUser: userId.trim() }),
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
    }
  )
);

