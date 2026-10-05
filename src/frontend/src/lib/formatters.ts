import dayjs from "dayjs";
import relativeTime from "dayjs/plugin/relativeTime";
import "dayjs/locale/en";
import "dayjs/locale/kk";
import "dayjs/locale/ru";
import { getLocale } from "@/paraglide/runtime.js";

dayjs.extend(relativeTime);
const intlLocales = {
  ru: "ru-RU",
  en: "en-US",
  kk: "kk-KZ",
} as const;

function activeIntlLocale() {
  return intlLocales[getLocale()];
}

function activeDayjs(value: string | Date | number) {
  return dayjs(value).locale(getLocale());
}

export function formatDate(
  value: string | Date | number | undefined | null,
  format = "DD.MM.YYYY",
): string {
  if (!value) return "—";
  return activeDayjs(value).format(format);
}

export function formatDateTime(
  value: string | Date | number | undefined | null,
): string {
  if (!value) return "—";
  return activeDayjs(value).format("DD.MM.YYYY HH:mm");
}

export function formatRelativeTime(
  value: string | Date | number | undefined | null,
): string {
  if (!value) return "—";
  return activeDayjs(value).fromNow();
}

export function formatCurrency(
  amount: number | bigint | undefined | null,
): string {
  if (amount == null) return "—";
  return new Intl.NumberFormat(activeIntlLocale(), {
    style: "currency",
    currency: "KZT",
    maximumFractionDigits: 0,
  }).format(Number(amount));
}

export function formatNumber(value: number | undefined | null): string {
  if (value == null) return "—";
  return new Intl.NumberFormat(activeIntlLocale()).format(value);
}

export function formatPercent(
  value: number | undefined | null,
  decimals = 1,
): string {
  if (value == null) return "—";
  return `${value >= 0 ? "+" : ""}${value.toFixed(decimals)}%`;
}

export function formatTimestamp(
  ts: { seconds?: bigint; nanos?: number } | null | undefined,
): string {
  if (!ts?.seconds) return "—";
  return activeDayjs(Number(ts.seconds) * 1000).format("DD.MM.YYYY HH:mm");
}

export function timestampToDate(
  ts: { seconds?: bigint; nanos?: number } | null | undefined,
): Date | null {
  if (!ts?.seconds) return null;
  return new Date(Number(ts.seconds) * 1000);
}

/** Formats a 1-based month number as a capitalized, localized month name. */
export function formatMonthName(month: number): string {
  if (!Number.isInteger(month) || month < 1 || month > 12) {
    return String(month);
  }
  const locale = activeIntlLocale();
  const name = new Intl.DateTimeFormat(locale, {
    month: "long",
    timeZone: "UTC",
  }).format(new Date(Date.UTC(2000, month - 1, 1)));
  return name.charAt(0).toLocaleUpperCase(locale) + name.slice(1);
}
