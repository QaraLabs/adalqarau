import { UserRole } from "@proto/shared/v1/shared_pb";
import { describe, expect, it, vi } from "vitest";
import {
  binSchema,
  commonFiltersSchema,
  emptyInputSchema,
  paginationSchema,
  positiveBigIntSchema,
  regionSchema,
  userRolesSchema,
} from "./validation";

describe("server input validation", () => {
  it("checks year bounds at request time after Worker initialization", async () => {
    vi.useFakeTimers();
    vi.setSystemTime(new Date(0));
    vi.resetModules();
    try {
      const { yearSchema } = await import("./validation");
      vi.setSystemTime(new Date("2026-09-07T12:00:00Z"));
      for (const year of [1991, 2026, 2027]) {
        expect(yearSchema.safeParse(year).success).toBe(true);
      }
      for (const year of [1990, 2028, 2026.5, "2026"]) {
        expect(yearSchema.safeParse(year).success).toBe(false);
      }
      vi.setSystemTime(new Date("2027-01-01T12:00:00Z"));
      expect(yearSchema.safeParse(2028).success).toBe(true);
    } finally {
      vi.useRealTimers();
      vi.resetModules();
    }
  });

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

describe("user role input validation", () => {
  it.each([
    { name: "participant only", roles: [UserRole.PARTICIPANT] },
    { name: "mixed roles", roles: [UserRole.USER, UserRole.PARTICIPANT] },
    {
      name: "all four roles",
      roles: [
        UserRole.USER,
        UserRole.ADMIN,
        UserRole.VIEWER,
        UserRole.PARTICIPANT,
      ],
    },
    { name: "empty roles", roles: [] },
  ])("accepts $name", ({ roles }) => {
    expect(userRolesSchema.parse(roles)).toEqual(roles);
  });

  it.each([
    [UserRole.UNSPECIFIED],
    [999],
    [UserRole.PARTICIPANT, 999],
    ["PARTICIPANT"],
    [
      UserRole.USER,
      UserRole.ADMIN,
      UserRole.VIEWER,
      UserRole.PARTICIPANT,
      UserRole.USER,
    ],
  ])("rejects invalid role input %j", (...roles) => {
    expect(userRolesSchema.safeParse(roles).success).toBe(false);
  });
});
