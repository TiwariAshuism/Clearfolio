"use client";

import {
  clearAuth,
  persistActAs,
  persistAuth,
  readStoredActAs,
  readStoredRole,
  readStoredToken,
} from "@/lib/api/client";
import React, {
  createContext,
  useCallback,
  useContext,
  useMemo,
  useState,
} from "react";

type AuthState = {
  token: string | null;
  role: string | null;
  actAsUser: string;
};

type AuthContextValue = AuthState & {
  setSession: (token: string, role?: string | null) => void;
  setActAsUser: (userId: string) => void;
  logout: () => void;
};

const AuthContext = createContext<AuthContextValue | undefined>(undefined);

export function AuthProvider({ children }: { children: React.ReactNode }) {
  const [token, setToken] = useState<string | null>(() =>
    typeof window !== "undefined" ? readStoredToken() : null
  );
  const [role, setRole] = useState<string | null>(() =>
    typeof window !== "undefined" ? readStoredRole() : null
  );
  const [actAsUser, setActAsUserState] = useState<string>(() =>
    typeof window !== "undefined" ? readStoredActAs() : ""
  );

  const setSession = useCallback((t: string, r?: string | null) => {
    persistAuth(t, r ?? undefined);
    setToken(t);
    setRole(r ?? null);
  }, []);

  const setActAsUser = useCallback((userId: string) => {
    persistActAs(userId);
    setActAsUserState(userId.trim());
  }, []);

  const logout = useCallback(() => {
    clearAuth();
    setToken(null);
    setRole(null);
    setActAsUserState("");
  }, []);

  const value = useMemo(
    () => ({
      token,
      role,
      actAsUser,
      setSession,
      setActAsUser,
      logout,
    }),
    [token, role, actAsUser, setSession, setActAsUser, logout]
  );

  return (
    <AuthContext.Provider value={value}>{children}</AuthContext.Provider>
  );
}

export function useAuth(): AuthContextValue {
  const ctx = useContext(AuthContext);
  if (!ctx) throw new Error("useAuth must be used within AuthProvider");
  return ctx;
}
