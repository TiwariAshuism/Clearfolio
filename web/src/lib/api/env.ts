export function apiBaseURL(): string {
  const raw =
    typeof process !== "undefined"
      ? process.env.NEXT_PUBLIC_API_BASE_URL?.trim()
      : "";
  if (!raw) return "http://localhost:8080";
  return raw.replace(/\/+$/, "");
}

export function resolveGatewayRequestUrl(path: string): string {
  if (path.startsWith("http")) return path;
  const p = path.startsWith("/") ? path : `/${path}`;
  return `${apiBaseURL()}${p}`;
}
