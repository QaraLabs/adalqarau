import { dayjs, type TDate } from "./dayjs";
import { SERVER_URL, AVAILABLE_SEVERS, IS_PROD } from "@/shared/config";

export { camelize, getCurrentInstance, toHandlerKey } from "vue";

export { isObject, objectEntries } from "@vueuse/core";

export function isDefined<T>(value: T): value is NonNullable<T> {
  return value !== undefined && value !== null;
}

export function insertIf<T>(condition = true, ...elements: T[]) {
  return condition ? elements : [];
}

export function isEmptyString(value: string) {
  return value.trim() === "";
}

export function getStorageKey(key: string, storageVersion?: number) {
  return `daca-${key}` + (storageVersion ? `-${storageVersion}` : "");
}

export function getDevToolsKey() {
  return getStorageKey("dev-tools");
}

export function getDevSettings(): { api: string } {
  const savedSettings =
    JSON.parse(localStorage.getItem(getDevToolsKey()) ?? "{}") ?? null;

  const defaultSettings = {
    api: SERVER_URL || AVAILABLE_SEVERS.production,
  };

  return Object.assign({}, defaultSettings, savedSettings);
}

export function getServerURL() {
  if (IS_PROD) {
    return AVAILABLE_SEVERS.production;
  }

  const settings = getDevSettings();

  return settings.api;
}

export function partition<T, U extends string>(
  arr: ReadonlyArray<T>,
  sorter: (el: T) => U,
): { [K in U]: T[] | undefined } {
  const res = {} as { [K in U]: T[] | undefined };
  for (const el of arr) {
    const key = sorter(el);
    const target: T[] = res[key] ?? (res[key] = []);
    target.push(el);
  }
  return res;
}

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

export function formatPercent(value: number) {
  return value === 1 ? "100%" : value.toFixed(2) + "%";
}

export function formatCurrency(amount: number) {
  return new Intl.NumberFormat("kk-KZ", {
    minimumFractionDigits: 0,
    maximumFractionDigits: 2,
  }).format(amount);
}

export function getRelativeTime(date: TDate): string {
  return dayjs(date).fromNow();
}

export const vFocus = {
  mounted: (el: HTMLInputElement) => el.focus(),
};
