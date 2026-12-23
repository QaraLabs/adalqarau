import { expect, it } from "vitest";
import messages from "../../messages/en.json";

const sources = import.meta.glob<string>(
  ["/src/**/*.{ts,tsx}", "!/src/paraglide/**"],
  { eager: true, import: "default", query: "?raw" },
);

// Messages are read as m.key only, never by a key built at run time.
it("has no message that nothing uses", () => {
  const names = new Set(Object.values(sources).join("\n").match(/\w+/g));
  const keys = Object.keys(messages).filter((key) => !key.startsWith("$"));
  expect(keys.length).toBeGreaterThan(1000);
  expect(keys.filter((key) => !names.has(key))).toEqual([]);
});
