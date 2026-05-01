export function apiBaseURL(): string {
  const raw =
    typeof process !== "undefined"
      ? process.env.NEXT_PUBLIC_API_BASE_URL?.trim()
      : "";
  if (!raw) return "http://localhost:8080";
  return raw.replace(/\/+$/, "");
}

/**
 * Gateway fetch URL. With NEXT_PUBLIC_DEV_GATEWAY_PROXY=1, requests use the
 * Next.js route `/api/dev-gateway/...` so the browser stays same-origin (no CORS).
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
