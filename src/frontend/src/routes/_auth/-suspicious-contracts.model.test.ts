import { describe, expect, it } from "vitest";
import type { SuspiciousContract } from "@/lib/api/suspicious-contracts";
import {
  ContractVerdict,
  IndicatorVerdict,
} from "@/lib/api/suspicious-contracts";
import {
  applySuspiciousContractsSearchPatch,
  buildVerdictPayload,
  getQueueModeConfig,
} from "./-suspicious-contracts.model";

describe("suspicious contracts model", () => {
  it("applies search patches and resets only the page by default", () => {
    expect(
      applySuspiciousContractsSearchPatch(
        { page: 4, pageSize: 50, sortBy: "score" },
        { riskLevel: "high" },
      ),
    ).toEqual({
      page: undefined,
      pageSize: 50,
      sortBy: "score",
      riskLevel: "high",
    });

    expect(
      applySuspiciousContractsSearchPatch(
        { page: 4, pageSize: 50 },
        { page: 3 },
        false,
      ),
    ).toEqual({ page: 3, pageSize: 50 });
  });

  it("keeps the queue presets aligned with URL search semantics", () => {
    expect(getQueueModeConfig("review")).toEqual({
      sortBy: "score",
      sortOrder: "desc",
      minScore: "60",
    });
    expect(getQueueModeConfig("fresh")).toEqual({
      sortBy: "lastUpdateDate",
      sortOrder: "desc",
      minScore: undefined,
    });
  });

  it("builds a trimmed verdict payload for active factors", () => {
    const contract = {
      contractId: 42n,
      factorBreakdowns: [
        {
          factor: "single_bidder",
          value: 1,
          contribution: 10,
          precision: 0.75,
        },
        {
          factor: "inactive",
          value: 0,
          contribution: 0,
          precision: 0.5,
        },
        {
          factor: "direct_award",
          value: 0,
          contribution: 4,
          precision: 0.9,
        },
      ],
    } as SuspiciousContract;

    expect(
      buildVerdictPayload(contract, ContractVerdict.DONE, "  reviewed  ", {
        single_bidder: true,
        direct_award: false,
      }),
    ).toEqual({
      contractId: 42n,
      verdict: ContractVerdict.DONE,
      comment: "reviewed",
      indicatorVerdicts: [
        {
          indicatorId: "single_bidder",
          verdict: IndicatorVerdict.CONFIRMED,
          precision: 0.75,
        },
        {
          indicatorId: "direct_award",
          verdict: IndicatorVerdict.IRRELEVANT,
          precision: 0.9,
        },
      ],
    });
  });
});
