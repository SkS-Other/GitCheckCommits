import type { PeriodPreset } from "../api/types";
import { intlLocale } from "./locale";

export function formatCount(n: number): string {
  return new Intl.NumberFormat(intlLocale()).format(Math.trunc(n));
}

export function formatShortDate(unixSec: number): string {
  if (!unixSec) return "";
  return new Intl.DateTimeFormat(intlLocale(), {
    month: "short",
    day: "numeric",
    year: "numeric",
    timeZone: "UTC",
  }).format(new Date(unixSec * 1000));
}

export function formatAxisMonth(unixSec: number): string {
  return new Intl.DateTimeFormat(intlLocale(), {
    month: "short",
    year: "numeric",
    timeZone: "UTC",
  }).format(new Date(unixSec * 1000));
}

export function formatRelativeSync(unixSec: number | null, neverSynced = "Never synced"): string {
  if (!unixSec) return neverSynced;
  const diff = Math.max(0, Math.floor(Date.now() / 1000) - unixSec);
  const rtf = new Intl.RelativeTimeFormat(intlLocale(), { numeric: "auto" });
  if (diff < 60) return rtf.format(0, "second");
  if (diff < 3600) return rtf.format(-Math.floor(diff / 60), "minute");
  if (diff < 86400) return rtf.format(-Math.floor(diff / 3600), "hour");
  return rtf.format(-Math.floor(diff / 86400), "day");
}

export function getInitials(name: string): string {
  const parts = name.trim().split(/\s+/).filter(Boolean);
  if (parts.length >= 2) {
    return (parts[0][0] + parts[1][0]).toUpperCase();
  }
  return name.trim().slice(0, 2).toUpperCase() || "?";
}

export function computePeriodBounds(
  preset: PeriodPreset,
  maxTs: number
): { fromUnix: number | null; toUnix: number | null } {
  if (preset === "all" || !maxTs) {
    return { fromUnix: null, toUnix: null };
  }
  const days = preset === "30d" ? 30 : preset === "3m" ? 90 : 365;
  return {
    fromUnix: Math.max(0, maxTs - days * 86400),
    toUnix: maxTs,
  };
}
