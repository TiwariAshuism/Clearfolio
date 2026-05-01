/**
 * API gateway base URL for all admin requests (never point at Postgres).
 */
export function apiBaseURL(): string {
  const raw =
    typeof process !== "undefined"
      ? process.env.NEXT_PUBLIC_API_BASE_URL?.trim()
      : "";
  if (!raw) {
    return "http://localhost:8080";
  }
  return raw.replace(/\/+$/, "");
}

/**
 * Resolved fetch URL for gateway APIs.
 *
 * When `NEXT_PUBLIC_DEV_GATEWAY_PROXY` is `"1"`, requests go through
 * `/api/dev-gateway/...` so the Next.js dev server can log traffic.
 */
export function resolveGatewayRequestUrl(path: string): string {
  if (path.startsWith("http")) return path;
  const p = path.startsWith("/") ? path : `/${path}`;
  if (
    typeof process !== "undefined" &&
    process.env.NEXT_PUBLIC_DEV_GATEWAY_PROXY === "1"
  ) {
    return `/api/dev-gateway${p}`;
  }
  return `${apiBaseURL()}${p}`;
}
