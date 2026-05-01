"use client";

import React from "react";

type MaterialIconProps = {
  name: string;
  className?: string;
  filled?: boolean;
  /** Pixel size for icon (approximate font-size) */
  size?: number;
};

/**
 * Material Symbols Outlined — load fonts in root layout (see layout.tsx).
 */
export default function MaterialIcon({
  name,
  className = "",
  filled = false,
  size = 24,
}: MaterialIconProps) {
  return (
    <span
      className={`material-symbols-outlined select-none leading-none ${className}`}
      style={{
        fontSize: size,
        fontVariationSettings: filled
          ? "'FILL' 1, 'wght' 400, 'GRAD' 0, 'opsz' 24"
          : "'FILL' 0, 'wght' 400, 'GRAD' 0, 'opsz' 24",
      }}
      aria-hidden
    >
      {name}
    </span>
  );
}
