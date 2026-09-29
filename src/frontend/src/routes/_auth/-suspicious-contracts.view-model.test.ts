import { create } from "@bufbuild/protobuf";
import {
  SuspiciousContractSchema,
  SuspiciousContractScoreHistoryItemSchema,
} from "@proto/suspicious_contracts/v1/suspicious_contracts_pb";
import { describe, expect, it } from "vitest";
import { overwriteGetLocale } from "@/paraglide/runtime.js";
import { getSuspiciousContractsCopy } from "./-suspicious-contracts.copy";
import {
  getActiveFactors,
  getRiskInfo,
  groupScoreHistory,
  getUnavailableFactors,
} from "./-suspicious-contracts.view-model";

describe("getActiveFactors", () => {
  it("keeps unavailable factors separate so the detail view can label them unknown", () => {
    const contract = create(SuspiciousContractSchema, {
      factorBreakdowns: [
        { factor: "low_competition", available: false, value: 0 },
        { factor: "price_deviation", available: false, value: 0 },
      ],
    });

    expect(getActiveFactors(contract)).toHaveLength(0);
    expect(getUnavailableFactors(contract)).toHaveLength(1);
  });

  it("labels an unknown risk level neutrally", () => {
    overwriteGetLocale(() => "en");

    expect(getRiskInfo("unknown", getSuspiciousContractsCopy())).toEqual({
      label: "Insufficient data for risk assessment",
      tone: "default",
    });
  });

  it("does not merge equal scores from different scoring versions", () => {
    const history = [1, 2].map((algorithmVersion) =>
      create(SuspiciousContractScoreHistoryItemSchema, {
        score: 0,
        riskLevel: "unknown",
        algorithmVersion,
      }),
    );

    expect(groupScoreHistory(history)).toHaveLength(2);
    expect(groupScoreHistory(history).map((group) => group.score)).toEqual([
      0, 0,
    ]);
  });
});
