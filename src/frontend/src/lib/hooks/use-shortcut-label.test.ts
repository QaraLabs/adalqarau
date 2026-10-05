import { describe, expect, it } from "vitest";
import { formatModifierShortcut, isApplePlatform } from "./use-shortcut-label";

describe("modifier shortcut label", () => {
  it.each([
    ["MacIntel", true],
    ["iPhone", true],
    ["iPad", true],
    ["Win32", false],
    ["Linux x86_64", false],
    ["", false],
  ])("detects Apple platform for %j", (platform, expected) => {
    expect(isApplePlatform(platform)).toBe(expected);
  });

  it("uses the platform modifier", () => {
    expect(formatModifierShortcut("K", true)).toBe("⌘K");
    expect(formatModifierShortcut("K", false)).toBe("Ctrl+K");
  });
});
