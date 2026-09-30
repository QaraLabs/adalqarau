import { describe, expect, it } from "vitest";
import type { SuspiciousContractsParams } from "./suspicious-contracts";
import { suspiciousContractsQueryKey } from "./suspicious-contracts";

describe("suspicious contracts query key", () => {
  it("serializes status IDs while preserving bigint RPC params", () => {
    const params: SuspiciousContractsParams = {
      pagination: { page: 1, limit: 20 },
      contractStatusIds: [455n],
    };

    const key = suspiciousContractsQueryKey(params);

    expect(key).toEqual([
      "private",
      "suspicious-contracts",
      {
        pagination: { page: 1, limit: 20 },
        contractStatusIds: ["455"],
      },
    ]);
    expect(() => JSON.stringify(key)).not.toThrow();
    expect(params.contractStatusIds).toEqual([455n]);
  });
});
