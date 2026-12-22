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

const currencyFormatters = new Map<string, Intl.NumberFormat>();
const numberFormatters = new Map<string, Intl.NumberFormat>();
const monthFormatters = new Map<string, Intl.DateTimeFormat>();

function getCurrencyFormatter(locale: string): Intl.NumberFormat {
  let formatter = currencyFormatters.get(locale);
  if (!formatter) {
    formatter = new Intl.NumberFormat(locale, {
      style: "currency",
      currency: "KZT",
      maximumFractionDigits: 0,
    });
    currencyFormatters.set(locale, formatter);
  }
  return formatter;
}

function getNumberFormatter(locale: string): Intl.NumberFormat {
  let formatter = numberFormatters.get(locale);
  if (!formatter) {
    formatter = new Intl.NumberFormat(locale);
    numberFormatters.set(locale, formatter);
  }
  return formatter;
}

function getMonthFormatter(locale: string): Intl.DateTimeFormat {
  let formatter = monthFormatters.get(locale);
  if (!formatter) {
    formatter = new Intl.DateTimeFormat(locale, {
      month: "long",
      timeZone: "UTC",
    });
    monthFormatters.set(locale, formatter);
  }
  return formatter;
}

export function formatCurrency(
  amount: number | bigint | undefined | null,
): string {
  if (amount == null) return "—";
  return getCurrencyFormatter(activeIntlLocale()).format(Number(amount));
}

export function formatNumber(value: number | undefined | null): string {
  if (value == null) return "—";
  return getNumberFormatter(activeIntlLocale()).format(value);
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
  const name = getMonthFormatter(locale).format(
    new Date(Date.UTC(2000, month - 1, 1)),
  );
  return name.charAt(0).toLocaleUpperCase(locale) + name.slice(1);
}

const priceFormatters = new Map<string, Intl.NumberFormat>();

/**
 * A price as it is stored, with its tiyn. A price at a boundary and one just
 * below it must not look the same.
 */
export function formatPrice(value: number | undefined | null): string {
  if (value == null) return "—";
  const locale = activeIntlLocale();
  const withTiyn = !Number.isInteger(value);
  const key = `${locale}:${withTiyn}`;
  let formatter = priceFormatters.get(key);
  if (!formatter) {
    formatter = new Intl.NumberFormat(locale, {
      style: "currency",
      currency: "KZT",
      // The Russian data has no sign for the tenge, only "KZT".
      currencyDisplay: locale === intlLocales.en ? "symbol" : "narrowSymbol",
      minimumFractionDigits: withTiyn ? 2 : 0,
      maximumFractionDigits: withTiyn ? 2 : 0,
    });
    priceFormatters.set(key, formatter);
  }
  return formatter.format(value);
}
