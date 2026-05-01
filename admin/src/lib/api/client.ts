import { apiBaseURL } from "./env";

const TOKEN_KEY = "crypto_admin_access_token";
const ROLE_KEY = "crypto_admin_role";
const ACT_AS_KEY = "crypto_admin_act_as_user";
const ZUSTAND_AUTH_KEY = "crypto_admin_auth_v1";

type ZustandPersisted<T> = {
  state?: T;
  version?: number;
};

type ZustandAuthState = {
  token: string | null;
  role: string | null;
  actAsUser: string;
};

function readZustandAuthState(): ZustandAuthState | null {
  if (typeof sessionStorage === "undefined") return null;
  const raw = sessionStorage.getItem(ZUSTAND_AUTH_KEY);
  if (!raw) return null;
  try {
    const parsed = JSON.parse(raw) as ZustandPersisted<ZustandAuthState>;
    if (!parsed || typeof parsed !== "object") return null;
    if (!parsed.state || typeof parsed.state !== "object") return null;
    const { token, role, actAsUser } = parsed.state;
    return {
      token: typeof token === "string" || token === null ? token : null,
      role: typeof role === "string" || role === null ? role : null,
      actAsUser: typeof actAsUser === "string" ? actAsUser : "",
    };
  } catch {
    return null;
  }
}

export function readStoredToken(): string | null {
  if (typeof sessionStorage === "undefined") return null;
  const legacy = sessionStorage.getItem(TOKEN_KEY);
  if (legacy) return legacy;
  return readZustandAuthState()?.token ?? null;
}

export function readStoredRole(): string | null {
  if (typeof sessionStorage === "undefined") return null;
  const legacy = sessionStorage.getItem(ROLE_KEY);
  if (legacy) return legacy;
  return readZustandAuthState()?.role ?? null;
}

export function readStoredActAs(): string {
  if (typeof sessionStorage === "undefined") return "";
  const legacy = sessionStorage.getItem(ACT_AS_KEY);
  if (legacy !== null) return legacy;
  return readZustandAuthState()?.actAsUser ?? "";
}

export function persistAuth(token: string, role?: string | null) {
  sessionStorage.setItem(TOKEN_KEY, token);
  if (role) sessionStorage.setItem(ROLE_KEY, role);
}

export function persistActAs(userId: string) {
  sessionStorage.setItem(ACT_AS_KEY, userId.trim());
}

export function clearAuth() {
  sessionStorage.removeItem(TOKEN_KEY);
  sessionStorage.removeItem(ROLE_KEY);
  sessionStorage.removeItem(ACT_AS_KEY);
  sessionStorage.removeItem(ZUSTAND_AUTH_KEY);
}

export async function apiFetch(
  path: string,
  init: RequestInit & { accessToken?: string | null; actAsUser?: string } = {}
): Promise<Response> {
  const base = apiBaseURL();
  const url = path.startsWith("http") ? path : `${base}${path}`;
  const headers = new Headers(init.headers);
  const token = init.accessToken ?? readStoredToken();
  const actAs = (init.actAsUser ?? readStoredActAs()).trim();
  if (token) headers.set("Authorization", `Bearer ${token}`);
  if (actAs) headers.set("X-Act-As-User", actAs);
  if (
    init.body &&
    !(init.body instanceof FormData) &&
    !headers.has("Content-Type")
  ) {
    headers.set("Content-Type", "application/json");
  }
  const { accessToken: _a, actAsUser: _b, ...rest } = init;
  return fetch(url, { ...rest, headers });
}

export async function apiJson<T>(
  path: string,
  init: RequestInit & { accessToken?: string | null; actAsUser?: string } = {}
): Promise<T> {
  const res = await apiFetch(path, init);
  const text = await res.text();
  let data: unknown = null;
  if (text) {
    try {
      data = JSON.parse(text) as unknown;
    } catch {
      data = { raw: text };
    }
  }
  if (!res.ok) {
    if (res.status === 429) {
      const retryAfter = res.headers.get("Retry-After");
      const hint = retryAfter ? ` (retry-after: ${retryAfter}s)` : "";
      throw new Error(`Rate limited (429)${hint}`);
    }
    if (res.status === 401) {
      throw new Error("Unauthorized (401) — please sign in again");
    }
    if (res.status === 403) {
      throw new Error("Forbidden (403) — admin role may be required");
    }
    const msg =
      typeof data === "object" && data !== null && "error" in data
        ? typeof (data as { error?: unknown }).error === "object"
          ? JSON.stringify((data as { error?: unknown }).error)
          : String((data as { error?: unknown }).error)
        : `HTTP ${res.status}`;
    throw new Error(msg);
  }
  return data as T;
}
