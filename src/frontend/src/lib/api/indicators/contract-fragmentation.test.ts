import { hashKey } from "@tanstack/react-query";
import { expect, it } from "vitest";
import { contractFragmentationQueryKey } from "./contract-fragmentation";

it("hashes exact int64 record links without crashing or losing precision", () => {
  const request = {
    pagination: { page: 1, limit: 20 },
    exactId: 9223372036854775807n,
  };
  const key = contractFragmentationQueryKey(request);
  expect(() => hashKey(key)).not.toThrow();
  expect(hashKey(key)).toContain("9223372036854775807");
  expect(hashKey(key)).not.toBe(
    hashKey(
      contractFragmentationQueryKey({
        ...request,
        exactId: 9223372036854775806n,
      }),
    ),
  );
});
