/** Format a rupee amount for display (backend sends INR as float rupees). */
export function fmtINR(n: number): string {
  if (!Number.isFinite(n)) return "—";
  return n.toLocaleString("en-IN", {
    minimumFractionDigits: 2,
    maximumFractionDigits: 2,
  });
}
