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
