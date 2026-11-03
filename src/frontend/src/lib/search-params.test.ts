import { defaultParseSearch } from "@tanstack/react-router";
import { describe, expect, it } from "vitest";
import { stringifySearch } from "./search-params";

describe("stringifySearch", () => {
  it("writes numeric strings without quotes", () => {
    expect(stringifySearch({ contract: "24770457", page: 2 })).toBe(
      "?contract=24770457&page=2",
    );
  });

  it.each([["9007199254740993"], ["007"], ["true"], ["строй"], ["1e5"]])(
    "reads %s back unchanged",
    (value) => {
      const parsed: Record<string, unknown> = defaultParseSearch(
        stringifySearch({ value }),
      );
      expect(String(parsed["value"])).toBe(value);
    },
  );
});
