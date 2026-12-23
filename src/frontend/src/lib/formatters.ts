import dayjs from "dayjs";
import relativeTime from "dayjs/plugin/relativeTime";
import timezone from "dayjs/plugin/timezone";
import utc from "dayjs/plugin/utc";
import "dayjs/locale/en";
import "dayjs/locale/kk";
import "dayjs/locale/ru";
import { getLocale } from "@/paraglide/runtime.js";

dayjs.extend(relativeTime);
dayjs.extend(utc);
dayjs.extend(timezone);

/**
 * Days, months and years are those of Kazakhstan, whatever the browser's
 * zone. The zone is named because its offset changed on 1 March 2024.
 */
const CALENDAR_ZONE = "Asia/Almaty";
const intlLocales = {
  ru: "ru-RU",
  en: "en-US",
  kk: "kk-KZ",
} as const;

function activeIntlLocale() {
  return intlLocales[getLocale()];
}

/** A date or a clock time written without a zone is already local. */
const ZONELESS = /^\d{4}-\d{2}-\d{2}([T ][\d:.]+)?$/;

/**
 * An instant as the API writes it: a space or a T before the time, a fraction
 * of any length, and an offset that may have no minutes, as in
 * "2025-01-29 10:22:26+00".
 */
const API_INSTANT =
  /^(\d{4}-\d{2}-\d{2})[T ](\d{2}:\d{2}:\d{2})(?:\.(\d+))?(Z|[+-]\d{2})(?::?(\d{2}))?$/;

/** Rewrites an instant to the one format every browser has to parse. */
function parseDate(value: string | Date | number) {
  const parts = typeof value === "string" ? API_INSTANT.exec(value) : null;
  if (!parts) return dayjs(value);
  const [, date, time, fraction = "", offset, offsetMinutes = "00"] = parts;
  const zone = offset === "Z" ? offset : `${offset}:${offsetMinutes}`;
  return dayjs(`${date}T${time}.${fraction.slice(0, 3).padEnd(3, "0")}${zone}`);
}

function activeDayjs(value: string | Date | number) {
  const parsed = parseDate(value);
  const isInstant = !(typeof value === "string" && ZONELESS.test(value));
  return (isInstant ? parsed.tz(CALENDAR_ZONE) : parsed).locale(getLocale());
}

/** The year and the 1-based month of an instant in Kazakhstan. */
export function almatyCalendar(instant: Date) {
  const local = dayjs(instant).tz(CALENDAR_ZONE);
  return { year: local.year(), month: local.month() + 1 };
}

/** Calendar days in Kazakhstan from one instant to another. */
export function almatyDaysBetween(from: string, to: string) {
  const start = parseDate(from).tz(CALENDAR_ZONE).startOf("day");
  // The day an offset changes is not 24 hours long.
  return Math.round(
    parseDate(to).tz(CALENDAR_ZONE).startOf("day").diff(start, "day", true),
  );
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

/** Below this amount the tiyn matter: a unit price can be under one tenge. */
const TIYN_LIMIT = 1000;

function getCurrencyFormatter(
  locale: string,
  withTiyn: boolean,
): Intl.NumberFormat {
  const key = `${locale}:${withTiyn}`;
  let formatter = currencyFormatters.get(key);
  if (!formatter) {
    formatter = new Intl.NumberFormat(locale, {
      style: "currency",
      currency: "KZT",
      // The Russian data has no sign for the tenge, only "KZT".
      currencyDisplay: locale === intlLocales.en ? "symbol" : "narrowSymbol",
      minimumFractionDigits: withTiyn ? 2 : 0,
      maximumFractionDigits: withTiyn ? 2 : 0,
    });
    currencyFormatters.set(key, formatter);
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
  const value = Number(amount);
  return getCurrencyFormatter(
    activeIntlLocale(),
    Math.abs(value) < TIYN_LIMIT && !Number.isInteger(value),
  ).format(value);
}

export function formatNumber(value: number | undefined | null): string {
  if (value == null) return "—";
  return getNumberFormatter(activeIntlLocale()).format(value);
}

/** A number with a fixed number of decimals and the locale's separators. */
export function formatDecimal(
  value: number | undefined | null,
  decimals: number,
): string {
  if (value == null) return "—";
  return value.toLocaleString(activeIntlLocale(), {
    minimumFractionDigits: decimals,
    maximumFractionDigits: decimals,
  });
}

/** An axis label: "1.2M" in English, "1,2 млн" in Russian and Kazakh. */
export function formatCompactNumber(value: number): string {
  return value.toLocaleString(activeIntlLocale(), {
    notation: "compact",
    maximumFractionDigits: 1,
  });
}

/** A share or a discount on the 0–100 scale. */
export function formatPercent(
  value: number | undefined | null,
  decimals = 1,
): string {
  return value == null ? "—" : `${formatDecimal(value, decimals)}%`;
}

/** A change or a deviation, with its direction. */
export function formatSignedPercent(value: number | undefined | null): string {
  if (value == null) return "—";
  const sign = value > 0 ? "+" : value < 0 ? "−" : "";
  return `${sign}${formatPercent(Math.abs(value))}`;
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
