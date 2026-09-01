import { describe, expect, it } from "vitest";
import { isKeyboardActivation } from "./accessibility";

describe("keyboard activation", () => {
  it.each(["Enter", " "])("accepts %j", (key) => {
    expect(isKeyboardActivation(key)).toBe(true);
  });

  it.each(["Escape", "Tab", "Spacebar"])("rejects %j", (key) => {
    expect(isKeyboardActivation(key)).toBe(false);
  });
});
