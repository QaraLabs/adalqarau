import { describe, expect, it } from "vitest";
import { SortIndicator, SortOrder } from "@/lib/api/proto";
import { safeRedirectPath } from "@/lib/auth-redirect";
import {
  applySuspiciousContractsSearchPatch,
  buildSuspiciousContractsDateStatusFilters,
  buildSuspiciousContractsExportRequest,
  suspiciousContractsSearchSchema,
} from "./-suspicious-contracts.model";

describe("suspicious contracts search", () => {
  it("restores filters, sort, page, and the open contract from the URL", () => {
    expect(
      suspiciousContractsSearchSchema.parse({
        page: 3,
        riskLevel: "medium",
        minScore: 65,
        fromDate: "2026-01-01",
        contractStatus: "active",
        sortBy: "contractSum",
        sortOrder: "asc",
        queueMode: "amount",
        contract: "9007199254740993",
      }),
    ).toEqual({
      page: 3,
      riskLevel: "medium",
      minScore: "65",
      fromDate: "2026-01-01",
      contractStatus: "active",
      sortBy: "contractSum",
      sortOrder: "asc",
      queueMode: "amount",
      contract: "9007199254740993",
    });
  });

  it("drops invalid values", () => {
    expect(
      suspiciousContractsSearchSchema.parse({
        riskLevel: "critical",
        queueMode: "unknown",
        contract: "0",
        fromDate: "01.01.2026",
      }),
    ).toEqual({});
    expect(
      suspiciousContractsSearchSchema.parse({ contract: "12abc" }),
    ).toEqual({});
  });

  it("closes the open contract and resets the page on filter changes", () => {
    const current = { page: 4, contract: "42", riskLevel: "high" as const };

    expect(
      applySuspiciousContractsSearchPatch(current, { riskLevel: "low" }),
    ).toEqual({ page: undefined, contract: undefined, riskLevel: "low" });
    expect(applySuspiciousContractsSearchPatch(current, { page: 5 })).toEqual({
      page: 5,
      contract: undefined,
      riskLevel: "high",
    });
    expect(
      applySuspiciousContractsSearchPatch(current, { contract: "7" }, false),
    ).toEqual({ page: 4, contract: "7", riskLevel: "high" });
  });

  it("keeps the view in the sign-in redirect target", () => {
    const href =
      "/suspicious-contracts?page=2&riskLevel=high&contract=%2242%22";
    expect(safeRedirectPath(href)).toBe(href);
  });

  it("maps selected dates and status groups to API request fields", () => {
    expect(
      buildSuspiciousContractsDateStatusFilters(
        "2026-09-01",
        "2026-09-29",
        "active",
      ),
    ).toEqual({
      updatedFrom: "2026-09-01",
      updatedThrough: "2026-09-29",
      contractStatusIds: [190n, 290n, 310n],
    });
  });

  it("omits empty dates and an unselected status", () => {
    expect(buildSuspiciousContractsDateStatusFilters("", "", "")).toEqual({
      updatedFrom: undefined,
      updatedThrough: undefined,
      contractStatusIds: undefined,
    });
  });
});

describe("suspicious contracts export", () => {
  const list = {
    pagination: { page: 3, limit: 50 },
    commonFilters: { regions: [1], tradeMethods: [], search: {} },
    sort: {
      sortField: "contractSum",
      indicator: SortIndicator.ALL,
      sortOrder: SortOrder.ASC,
    },
  };

  it("carries the queue's filters and its sort for the exported table", () => {
    expect(
      buildSuspiciousContractsExportRequest({
        ...list,
        updatedFrom: "2026-09-01",
        updatedThrough: "2026-09-29",
        contractStatusIds: [455n],
        minRiskScore: 10,
      }),
    ).toEqual({
      isFetchAll: true,
      commonFilters: list.commonFilters,
      minRiskScore: 10,
      maxRiskScore: undefined,
      suspiciousPriorityLevel: undefined,
      suspiciousUpdatedFrom: "2026-09-01",
      suspiciousUpdatedThrough: "2026-09-29",
      suspiciousContractStatusIds: [455n],
      sort: {
        sortField: "contractSum",
        indicator: SortIndicator.SUSPICIOUS_CONTRACTS,
        sortOrder: SortOrder.ASC,
      },
    });
  });

  // A score range would let in the unscored contracts, whose number is 0.
  it.each(["high", "medium", "low"])(
    "exports only %s contracts",
    (priorityLevel) => {
      const request = buildSuspiciousContractsExportRequest({
        ...list,
        priorityLevel,
        maxRiskScore: 95,
      });
      expect(request.suspiciousPriorityLevel).toBe(priorityLevel);
      expect(request.minRiskScore).toBeUndefined();
      expect(request.maxRiskScore).toBe(95);
    },
  );
});
