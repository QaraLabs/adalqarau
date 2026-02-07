import { dayjs, type TDate } from "./dayjs";

const DATE_FORMAT_OPTIONS = {
  short: "L, LT",
  dateTimeSeconds: "L, LTS",
  medium: "lll",
  long: "LLL Z",
  full: "LLLL",
  extraShortDate: "MMM 'YY",
  superShortDate: "MMM D",
  shortDate: "L",
  mediumDate: "MMM D, YYYY",
  longDate: "MMMM D, YYYY",
  fullDate: "dddd, MMMM D, YYYY",
  shortTime: "LT",
  mediumTime: "LTS",
  longTime: "LTS Z",
  fullTime: "LTS ZZ",
} as const;

export function formatDate(
  value: TDate,
  format: keyof typeof DATE_FORMAT_OPTIONS,
  options?: Partial<{ utc: boolean; unix: boolean }>,
): string {
  const { utc = false } = options || {};

  const date = utc ? dayjs.utc(value) : dayjs(value);

  return date.format(DATE_FORMAT_OPTIONS[format]);
}

function formatPercentFraction(value: number) {
  return Intl.NumberFormat("kk-KZ", {
    style: "percent",
    minimumFractionDigits: 0,
    maximumFractionDigits: 2,
  }).format(value);
}

export function formatPercent(value: number | undefined | null) {
  if (value == null) {
    return "-";
  }
  return formatPercentFraction(value / 100);
}

export function formatCurrency(amount: number | undefined | null) {
  if (amount == null) {
    return "-";
  }
  return new Intl.NumberFormat("kk-KZ", {
    minimumFractionDigits: 0,
    maximumFractionDigits: 2,
  }).format(amount);
}

export { getRelativeTime as formatRelativeTime } from "./dates";
