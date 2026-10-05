import { describe, expect, it } from "vitest";
import { formatMonthName } from "./formatters";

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
