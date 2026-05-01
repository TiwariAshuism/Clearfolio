/**
 * Tailwind class bundles aligned with web/DESIGN.md (Wise-inspired).
 * Display uses Inter black (900) as Wise Sans is proprietary.
 */

export const wiseText = {
  ink: "text-[#0e0f0c]",
  secondary: "text-[#454745]",
  muted: "text-[#868685]",
  onGreen: "text-[#163300]",
  danger: "text-[#d03238]",
} as const;

export const wiseBg = {
  canvas: "bg-white",
  surface: "bg-[#e8ebe6]",
  mint: "bg-[#e2f6d5]",
  mintHover: "hover:bg-[rgba(211,242,192,0.4)]",
  infoTint: "bg-[rgba(56,200,255,0.10)]",
  warning: "bg-[#ffd11a]/15",
} as const;

/** Ring shadow only — no heavy elevation */
export const wiseRing = "shadow-[rgba(14,15,12,0.12)_0px_0px_0px_1px]";

export const wiseBorder = "border border-[rgba(14,15,12,0.12)]";

export const wiseRadius = {
  cardSm: "rounded-2xl",
  cardMd: "rounded-[20px]",
  cardLg: "rounded-[30px]",
  section: "rounded-[40px]",
  input: "rounded-[10px]",
  pill: "rounded-full",
} as const;

/** Display / hero — Inter 900, tight lh per guideline spirit */
export const wiseDisplay = {
  mega: "font-black tracking-tight text-[#0e0f0c] leading-[0.85] [font-feature-settings:'calt'_on] text-[clamp(2.5rem,8vw,6rem)]",
  hero: "font-black tracking-tight text-[#0e0f0c] leading-[0.85] [font-feature-settings:'calt'_on] text-[clamp(2rem,6vw,4.5rem)]",
  section: "font-black tracking-tight text-[#0e0f0c] leading-[0.9] [font-feature-settings:'calt'_on] text-3xl sm:text-4xl md:text-5xl",
} as const;

export const wiseTitle = {
  page: "text-[1.625rem] font-semibold tracking-tight text-[#0e0f0c] [font-feature-settings:'calt'_on] sm:text-[1.75rem]",
  card: "text-[1.375rem] font-semibold tracking-tight text-[#0e0f0c] [font-feature-settings:'calt'_on]",
} as const;

/** Body: confident weight per DESIGN (600 default for UI emphasis) */
export const wiseBody =
  "text-[1.125rem] font-semibold leading-[1.44] text-[#454745] [font-feature-settings:'calt'_on]";

export const wiseBodyMuted =
  "text-[1rem] font-normal leading-relaxed text-[#454745] [font-feature-settings:'calt'_on]";

export const wiseCaption =
  "text-sm font-semibold leading-snug text-[#868685] [font-feature-settings:'calt'_on]";

export const wiseSmall = "text-xs font-medium text-[#868685]";

/** Primary lime pill — scale hover/active */
export const wiseBtnPrimary =
  "inline-flex items-center justify-center rounded-full bg-[#9fe870] px-5 py-2.5 text-base font-semibold text-[#163300] transition-transform duration-150 hover:scale-105 active:scale-95 focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-[#163300] disabled:pointer-events-none disabled:opacity-40";

export const wiseBtnSecondary =
  "inline-flex items-center justify-center rounded-full bg-[rgba(22,51,0,0.08)] px-5 py-2.5 text-base font-semibold text-[#0e0f0c] transition-transform duration-150 hover:scale-105 active:scale-95 hover:bg-[rgba(22,51,0,0.12)] focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-[#0e0f0c]/25 disabled:pointer-events-none disabled:opacity-40";

export const wiseBtnGhost =
  "inline-flex items-center justify-center rounded-full px-4 py-2 text-sm font-semibold text-[#163300] transition-transform duration-150 hover:scale-105 active:scale-95 hover:bg-[rgba(211,242,192,0.4)]";

export const wiseBtnDanger =
  "inline-flex items-center justify-center rounded-full border border-[rgba(208,50,56,0.35)] bg-white px-4 py-2 text-sm font-semibold text-[#d03238] transition-transform duration-150 hover:scale-[1.02] active:scale-95 hover:bg-[#d03238]/5";

export const wiseInput =
  "w-full rounded-[10px] border border-[rgba(14,15,12,0.12)] bg-white px-3.5 py-2.5 text-[1rem] font-semibold text-[#0e0f0c] placeholder:text-[#868685] [font-feature-settings:'calt'_on] shadow-[rgb(134,134,133)_0px_0px_0px_1px_inset] transition-colors focus:border-[#9fe870] focus:outline-none focus:ring-2 focus:ring-[#9fe870]/35";

export const wiseLabel =
  "mb-1.5 block text-xs font-semibold uppercase tracking-wide text-[#454745]";

/** Card shell — large radius + ring */
export const wiseCard =
  `${wiseBorder} bg-white ${wiseRing} ${wiseRadius.cardLg} p-5 sm:p-6`;

export const wiseCardSm = `${wiseBorder} bg-white ${wiseRing} ${wiseRadius.cardSm} p-4`;

export const wiseLink =
  "font-semibold text-[#163300] underline decoration-[#9fe870]/60 underline-offset-4 hover:decoration-[#9fe870]";

/** Page section spacing */
export const wisePage = "space-y-8 md:space-y-10";

export const wisePageIntro = `rounded-[30px] border border-[rgba(14,15,12,0.12)] bg-gradient-to-br from-white via-white to-[#e2f6d5]/50 p-6 md:p-8 ${wiseRing}`;

export const wiseLogoChip = `flex h-10 w-10 shrink-0 items-center justify-center rounded-2xl bg-[#9fe870] text-base font-black text-[#163300] ${wiseRing}`;

export const wiseLogoChipSm = `flex h-9 w-9 shrink-0 items-center justify-center rounded-xl bg-[#9fe870] text-sm font-black text-[#163300] ${wiseRing}`;

export const wiseLogoChipLg = `flex h-11 w-11 shrink-0 items-center justify-center rounded-2xl bg-[#9fe870] text-lg font-black text-[#163300] ${wiseRing}`;

export const wiseAlertError =
  "rounded-[20px] border border-[rgba(208,50,56,0.35)] bg-[#fff8f8] px-4 py-3 text-sm font-semibold text-[#d03238] [font-feature-settings:'calt'_on]";

export const wiseAlertWarn =
  "rounded-[20px] border border-[rgba(250,176,5,0.5)] bg-[#ffd11a]/14 px-4 py-3 text-sm font-semibold text-[#454745] [font-feature-settings:'calt'_on]";

export const wiseAlertInfo =
  "rounded-[20px] border border-[rgba(56,200,255,0.35)] bg-[rgba(56,200,255,0.10)] px-4 py-3 text-sm font-semibold text-[#163300] [font-feature-settings:'calt'_on]";

/** Table surface — matches DESIGN card rhythm */
export const wiseTableWrap = `${wiseBorder} bg-white ${wiseRing} overflow-hidden ${wiseRadius.cardSm}`;

export const wiseTableHead =
  "border-b border-[rgba(14,15,12,0.12)] bg-[#e8ebe6]/80 text-xs font-semibold uppercase tracking-wide text-[#868685]";

export const wiseNavDesktopInactive =
  "rounded-full px-4 py-2 text-sm font-semibold text-[#454745] transition-colors hover:bg-[rgba(211,242,192,0.4)] hover:text-[#0e0f0c]";

export const wiseNavDesktopActive =
  "rounded-full bg-[#0e0f0c] px-4 py-2 text-sm font-semibold text-white";

/** In-card section heading */
export const wiseSectionHeading =
  "font-black tracking-tight text-[#0e0f0c] leading-[0.95] [font-feature-settings:'calt'_on] text-2xl sm:text-3xl";
