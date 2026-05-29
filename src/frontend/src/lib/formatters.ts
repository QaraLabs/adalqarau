import dayjs from "dayjs";
import relativeTime from "dayjs/plugin/relativeTime";
import "dayjs/locale/en";
import "dayjs/locale/kk";
import "dayjs/locale/ru";
import { getCurrentLocale } from "./i18n";

dayjs.extend(relativeTime);
const intlLocales = {
  ru: "ru-RU",
  en: "en-US",
  kk: "kk-KZ",
} as const;

function activeIntlLocale() {
  return intlLocales[getCurrentLocale()];
}

function activeDayjs(value: string | Date | number) {
  return dayjs(value).locale(getCurrentLocale());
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
