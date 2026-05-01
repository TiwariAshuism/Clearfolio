/**
 * Normalize API/gateway `error` or `message` fields for display.
 * Avoids JavaScript's String(object) → "[object Object]".
 */
export function stringifyApiErrorPayload(raw: unknown): string {
  if (raw == null || raw === "") {
    return "";
  }
  if (typeof raw === "string") {
    return raw;
  }
  if (typeof raw === "number" || typeof raw === "boolean") {
    return String(raw);
  }
  if (raw instanceof Error) {
    return raw.message;
  }
  if (typeof raw === "object") {
    const o = raw as Record<string, unknown>;
    const m = o.message;
    if (typeof m === "string" && m.trim()) {
      return m;
    }
    const e = o.error;
    if (typeof e === "string" && e.trim()) {
      return e;
    }
    if (e && typeof e === "object") {
      const nested = e as Record<string, unknown>;
      if (typeof nested.message === "string" && nested.message.trim()) {
        return nested.message;
      }
    }
    const detail = o.detail;
    if (typeof detail === "string" && detail.trim()) {
      return detail;
    }
    const title = o.title;
    if (typeof title === "string" && title.trim()) {
      return title;
    }
    try {
      return JSON.stringify(raw);
    } catch {
      return "";
    }
  }
  return "";
}

/** Best-effort message from a parsed JSON error body. */
export function apiFailureMessage(
  body: Record<string, unknown>,
  status: number,
  fallbackVerb: string
): string {
  const fromErr = stringifyApiErrorPayload(body.error);
  if (fromErr) {
    return fromErr;
  }
  const fromMsg = stringifyApiErrorPayload(body.message);
  if (fromMsg) {
    return fromMsg;
  }
  return `${fallbackVerb} (${status})`;
}
