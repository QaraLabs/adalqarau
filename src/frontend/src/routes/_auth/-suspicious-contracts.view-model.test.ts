import { create } from "@bufbuild/protobuf";
import { SuspiciousContractScoreHistoryItemSchema } from "@proto/suspicious_contracts/v1/suspicious_contracts_pb";
import { describe, expect, it } from "vitest";
import { overwriteGetLocale } from "@/paraglide/runtime.js";
import { getSuspiciousContractsCopy } from "./-suspicious-contracts.copy";
import {
  getRiskInfo,
  groupScoreHistory,
} from "./-suspicious-contracts.view-model";

describe("suspicious contract view model", () => {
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
