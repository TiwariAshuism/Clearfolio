/**
 * Normalizes X-Act-As-User values pasted from Windows CMD curl snippets,
 * where `@` is often escaped as `^@` (e.g. user1^@example.com).
 */
export function sanitizeActAsUserValue(raw: string): string {
  return raw.trim().replace(/\^+@/g, "@");
}
