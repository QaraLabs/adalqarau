import { describe, expect, it } from "vitest";
import {
  binSchema,
  commonFiltersSchema,
  emptyInputSchema,
  paginationSchema,
  positiveBigIntSchema,
  regionSchema,
} from "./validation";

describe("server input validation", () => {
  it("accepts bounded protobuf-compatible filter input", () => {
    expect(
      commonFiltersSchema.parse({
        years: [2025],
        months: [1, 12],
        regions: [1],
        tradeMethods: ["Open competition"],
        search: { customerBin: "123456789012" },
      }),
    ).toEqual({
      years: [2025],
      months: [1, 12],
      regions: [1],
      tradeMethods: ["Open competition"],
      search: { customerBin: "123456789012" },
    });
  });

  it("rejects malformed and unbounded pagination", () => {
    expect(() => paginationSchema.parse({ page: 0, limit: 20 })).toThrow();
    expect(() => paginationSchema.parse({ page: 1, limit: 10_000 })).toThrow();
  });

  it("rejects invalid identifiers and unexpected empty-input fields", () => {
    expect(() => binSchema.parse("123")).toThrow();
    expect(() => positiveBigIntSchema.parse(0n)).toThrow();
    expect(() => emptyInputSchema.parse({ unexpected: true })).toThrow();
    expect(() => regionSchema.parse(999)).toThrow();
  });
});
