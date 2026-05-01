"use client";

export function parseJsonOrThrow(input: string): unknown {
  const trimmed = input.trim();
  if (!trimmed) {
    throw new Error("Please paste JSON before submitting.");
  }
  try {
    return JSON.parse(trimmed) as unknown;
  } catch (err) {
    const msg = err instanceof Error ? err.message : "Invalid JSON";
    throw new Error(`Invalid JSON: ${msg}`);
  }
}

