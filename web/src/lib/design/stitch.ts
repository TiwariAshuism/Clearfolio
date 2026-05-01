/**
 * UI tokens aligned with web/stitch_crypto_portfolio_tax exports and web/DESIGN.md.
 */

export const stitchCanvas = "bg-[#f7fbed]";

export const stitchHeader =
  "sticky top-0 z-50 border-b border-[#0e0f0c]/10 bg-[#fcfcfc]/95 backdrop-blur-md ring-1 ring-[#0e0f0c]/5";

export const stitchRing = "shadow-[rgba(14,15,12,0.12)_0px_0px_0px_1px]";

/** Large rounded cards (Tailwind rounded-lg in Stitch config ≈ 2rem) */
export const stitchCard =
  `rounded-[2rem] bg-white p-6 sm:p-8 ${stitchRing}`;

export const stitchHero =
  "relative w-full overflow-hidden rounded-[2rem] bg-gradient-to-br from-[#e2f6d5] to-[#f7fbed] p-8 sm:p-10 ring-1 ring-[rgba(14,15,12,0.12)] min-h-[280px] sm:min-h-[320px] flex flex-col justify-end";

export const stitchSectionTitle =
  "font-black uppercase tracking-tighter text-[clamp(2rem,6vw,4rem)] leading-[0.85] text-[#163300] [font-feature-settings:'calt'_on]";

export const stitchSubHeading =
  "font-black text-[clamp(1.75rem,4vw,2.5rem)] leading-[0.85] tracking-tight text-[#0e0f0c] [font-feature-settings:'calt'_on]";

export const stitchCaption =
  "text-[14px] font-semibold uppercase tracking-widest text-[#5e5f5a] [font-feature-settings:'calt'_on]";

export const stitchBody =
  "text-[18px] leading-[1.44] text-[#454745] [font-feature-settings:'calt'_on]";

export const stitchCardTitle =
  "text-[1.375rem] font-semibold leading-tight tracking-tight text-[#163300] [font-feature-settings:'calt'_on] sm:text-[1.625rem]";

export const stitchMobileDock =
  "fixed bottom-0 left-0 right-0 z-50 flex justify-around rounded-t-[30px] border-t border-[#0e0f0c]/10 bg-[#fcfcfc] px-4 pb-[max(1.25rem,env(safe-area-inset-bottom))] pt-3 shadow-[0_-4px_20px_rgba(0,0,0,0.05)] md:hidden";

export const stitchPrimaryPill =
  "rounded-full bg-[#9fe870] px-6 py-2 text-center text-sm font-semibold text-[#163300] transition-transform duration-150 hover:scale-105 active:scale-95";

export const stitchNavInactive =
  "font-bold uppercase tracking-tight text-[#0e0f0c]/60 transition-colors hover:text-[#0e0f0c]";

export const stitchNavActive =
  "font-black uppercase tracking-tight text-[#0e0f0c] border-b-4 border-[#9fe870] pb-2";
