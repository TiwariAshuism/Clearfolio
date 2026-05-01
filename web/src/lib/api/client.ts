import { stringifyApiErrorPayload } from "./formatApiError";
import { resolveGatewayRequestUrl } from "./env";
import { useAuthStore } from "@/store/auth";

function unwrapGoFrData<T>(parsed: unknown): T {
  if (parsed === null || typeof parsed !== "object") {
    return parsed as T;
  }
  if (Array.isArray(parsed)) {
    return parsed as T;
  }
  if ("data" in parsed) {
    return (parsed as { data: T }).data;
  }
  return parsed as T;
}

function readToken(): string | null {
  if (typeof window !== "undefined") {
    return useAuthStore.getState().token;
  }
  return null;
}

export async function apiFetch(
  path: string,
  init: RequestInit & { accessToken?: string | null } = {}
): Promise<Response> {
  const url = resolveGatewayRequestUrl(path);
  const headers = new Headers(init.headers);
  const token = init.accessToken ?? readToken();
  if (token) headers.set("Authorization", `Bearer ${token}`);
  if (
    init.body &&
    !(init.body instanceof FormData) &&
    !headers.has("Content-Type")
  ) {
    headers.set("Content-Type", "application/json");
  }
  const { accessToken: _a, ...rest } = init;
  return fetch(url, { ...rest, headers });
}

export async function apiJson<T>(
  path: string,
  init: RequestInit & { accessToken?: string | null } = {}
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
    if (res.status === 401) {
      throw new Error("Please sign in again.");
    }
    let msg = "";
    if (typeof data === "object" && data !== null) {
      const d = data as Record<string, unknown>;
      msg =
        stringifyApiErrorPayload(d.error) ||
        stringifyApiErrorPayload(d.message);
    }
    throw new Error(msg || `HTTP ${res.status}`);
  }
  return unwrapGoFrData<T>(data);
}
