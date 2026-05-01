/** Decode JWT payload (no signature verification — UI hints only). */
export function readJwtUserId(token: string): string | null {
  try {
    const parts = token.split(".");
    if (parts.length !== 3) return null;
    const b64 = parts[1].replace(/-/g, "+").replace(/_/g, "/");
    const padded = b64 + "===".slice((b64.length + 3) % 4);
    const json = atob(padded);
    const payload = JSON.parse(json) as { user_id?: unknown };
    if (payload.user_id == null) return null;
    return String(payload.user_id);
  } catch {
    return null;
  }
}
