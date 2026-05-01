/**
 * Auth forms — aligned with web/DESIGN.md via wise tokens.
 */

import {
  wiseBorder,
  wiseBtnPrimary,
  wiseCaption,
  wiseInput,
  wiseLabel,
  wiseLink,
  wiseRadius,
  wiseRing,
  wiseTitle,
} from "@/lib/design/wise";

export const authCardClass = `${wiseBorder} bg-white/95 ${wiseRing} ${wiseRadius.cardLg} p-8 backdrop-blur-sm`;

export const authTitleClass = `${wiseTitle.page} md:text-4xl md:font-black md:leading-[0.95]`;

export const authSubtitleClass = `${wiseCaption} font-normal normal-case text-[#454745]`;

export { wiseLabel as labelClass };
export { wiseInput as inputClass };
export { wiseBtnPrimary as primaryBtnClass };
export { wiseLink as linkMutedClass };
