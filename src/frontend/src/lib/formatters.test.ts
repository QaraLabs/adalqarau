import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { overwriteGetLocale } from "@/paraglide/runtime.js";
import {
  almatyCalendar,
  almatyDaysBetween,
  formatCurrency,
  formatDate,
  formatDateTime,
  formatMonthName,
  formatPercent,
  formatSignedPercent,
  formatTimestamp,
} from "./formatters";

afterEach(() => overwriteGetLocale(() => "ru"));

describe("formatMonthName", () => {
  it("formats months in the active locale", () => {
    expect(formatMonthName(1)).toBe("Январь");
    expect(formatMonthName(12)).toBe("Декабрь");
  });

  it("keeps out-of-range values visible instead of guessing", () => {
    expect(formatMonthName(0)).toBe("0");
    expect(formatMonthName(13)).toBe("13");
  });
});

// The same record must show the same date to every analyst, and it must be
// the date the filters and the exports use.
describe.each(["UTC", "America/New_York", "Asia/Tokyo"])(
  "dates in a browser set to %s",
  (browserZone) => {
    beforeEach(() => void vi.stubEnv("TZ", browserZone));
    afterEach(() => void vi.unstubAllEnvs());

    it("shows an instant as the calendar date of Kazakhstan", () => {
      const instant = "2026-09-29T20:30:00Z";
      expect(new Date(instant).getHours()).not.toBe(1);
      expect(formatDate(instant)).toBe("30.09.2026");
      expect(formatDateTime(instant)).toBe("30.09.2026 01:30");
      expect(
        formatTimestamp({ seconds: BigInt(Date.parse(instant) / 1000) }),
      ).toBe("30.09.2026 01:30");
    });

    it("uses the offset in force on the date, UTC+6 before March 2024", () => {
      expect(formatDateTime("2024-02-28T18:30:00Z")).toBe("29.02.2024 00:30");
      expect(formatDateTime("2024-03-01T18:00:00Z")).toBe("01.03.2024 23:00");
    });

    it("keeps a value without a time zone as it is written", () => {
      expect(formatDate("2026-01-01")).toBe("01.01.2026");
      expect(formatDateTime("2026-01-01 23:45:00")).toBe("01.01.2026 23:45");
    });

    it("takes the current year from the calendar of Kazakhstan", () => {
      expect(almatyCalendar(new Date("2026-12-31T19:30:00Z"))).toEqual({
        year: 2027,
        month: 1,
      });
    });
  },
);

/** Of the strings that start with a year, parses only those ECMAScript defines. */
const StrictDate = new Proxy(Date, {
  construct(target, args: unknown[], newTarget) {
    const [value] = args;
    const isRejected =
      typeof value === "string" &&
      /^\d{4}-/.test(value) &&
      !/^\d{4}-\d{2}-\d{2}(T\d{2}:\d{2}:\d{2}(\.\d{3})?(Z|[+-]\d{2}:\d{2})?)?$/.test(
        value,
      );
    return Reflect.construct(
      target,
      isRejected ? [Number.NaN] : args,
      newTarget,
    );
  },
});

describe("date strings of the API in a browser with a strict parser", () => {
  beforeEach(() => void vi.stubGlobal("Date", StrictDate));
  afterEach(() => void vi.unstubAllGlobals());

  it.each([
    ["a contract date", "2025-01-29 20:22:26+00", "30.01.2025 01:22"],
    [
      "a fraction of a second",
      "2025-01-29 20:22:26.123456+00",
      "30.01.2025 01:22",
    ],
    ["an execution date", "2025-01-29T20:22:26+00:00", "30.01.2025 01:22"],
    ["RFC 3339 in UTC", "2025-01-29T20:22:26Z", "30.01.2025 01:22"],
    [
      "RFC 3339 with nanoseconds",
      "2025-01-29T20:22:26.123456789Z",
      "30.01.2025 01:22",
    ],
    ["another offset", "2025-01-29T20:22:26+05:00", "29.01.2025 20:22"],
    ["a time without a zone", "2025-01-29 20:22:26", "29.01.2025 20:22"],
    ["a date", "2025-01-29", "29.01.2025 00:00"],
  ])("reads %s", (_name, value, expected) => {
    expect(formatDateTime(value)).toBe(expected);
  });

  it("counts the days between a contract and its payment", () => {
    // 18:30 UTC is still the 29th in Kazakhstan, 19:30 is the 30th.
    expect(
      almatyDaysBetween("2025-01-29 18:30:00+00", "2025-01-29 19:30:00.5+00"),
    ).toBe(1);
  });
});

describe("numbers in the active locale", () => {
  it.each([
    ["ru", "12,3%", "+12,3%", "−4,0%"],
    ["kk", "12,3%", "+12,3%", "−4,0%"],
    ["en", "12.3%", "+12.3%", "−4.0%"],
  ] as const)("formats percentages in %s", (locale, plain, up, down) => {
    overwriteGetLocale(() => locale);
    expect(formatPercent(12.34)).toBe(plain);
    expect(formatSignedPercent(12.34)).toBe(up);
    expect(formatSignedPercent(-4)).toBe(down);
    expect(formatSignedPercent(0)).toBe(locale === "en" ? "0.0%" : "0,0%");
  });

  it.each([
    ["ru", "1 250 000 ₸"],
    ["kk", "1 250 000 ₸"],
    ["en", "KZT 1,250,000"],
  ] as const)("names the tenge as the %s texts do", (locale, expected) => {
    overwriteGetLocale(() => locale);
    expect(formatCurrency(1_250_000).replace(/\s/g, " ")).toBe(expected);
  });

  it("does not show a missing value as zero", () => {
    expect(formatPercent(undefined)).toBe("—");
    expect(formatSignedPercent(null)).toBe("—");
    expect(formatCurrency(null)).toBe("—");
  });

  it("keeps the tiyn of a unit price that rounding would erase", () => {
    const plain = (value: string) => value.replace(/\s/g, " ");
    expect(plain(formatCurrency(0.45))).toBe("0,45 ₸");
    expect(plain(formatCurrency(12.5))).toBe("12,50 ₸");
    expect(plain(formatCurrency(12))).toBe("12 ₸");
    expect(plain(formatCurrency(1_250_000.45))).toBe("1 250 000 ₸");
  });
});
