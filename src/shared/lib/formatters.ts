import { dayjs, type TDate } from "./dayjs";

const DATE_FORMAT_OPTIONS = {
  short: "L, LT",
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

export function formatPercent(value: number) {
  return formatPercentFraction(value / 100);
}

export function formatCurrency(amount: number) {
  const formatted = new Intl.NumberFormat("kk-KZ", {
    minimumFractionDigits: 0,
    maximumFractionDigits: 2,
  }).format(amount);
  return `${formatted} ₸`;
}

/**
 * Format currency with aligned decimal places based on comparing two values.
 * Both values will have the same number of decimal places (max 2).
 */
export function formatCurrencyAligned(value: number, compareWith: number) {
  // Determine max decimal places needed between the two values
  const getDecimalPlaces = (n: number) => {
    const str = n.toString();
    const decimalIndex = str.indexOf(".");
    if (decimalIndex === -1) return 0;
    return Math.min(str.length - decimalIndex - 1, 2);
  };

  const decimals = Math.max(getDecimalPlaces(value), getDecimalPlaces(compareWith));

  const formatted = new Intl.NumberFormat("kk-KZ", {
    minimumFractionDigits: decimals,
    maximumFractionDigits: decimals,
  }).format(value);
  return `${formatted} ₸`;
}

export { getRelativeTime as formatRelativeTime } from "./dates";
