import { create } from "@bufbuild/protobuf";
import {
  CommonFiltersSchema,
  Region,
  SearchFilterSchema,
  SortCriteriaSchema,
  SortIndicator,
  SortOrder,
} from "@proto/shared/v1/shared_pb";
import {
  Indicator,
  RequestSchema,
  UnloadInfoSchema,
} from "@proto/unload_excel/v1/unload_excel_pb";
import { describe, expect, it } from "vitest";
import { buildRepeatUnloadParams } from "./unloads";

describe("buildRepeatUnloadParams", () => {
  it("preserves saved filters and omits proto defaults rejected by positive schemas", () => {
    const request = create(RequestSchema, {
      isFetchAll: true,
      commonFilters: create(CommonFiltersSchema, {
        years: [2018],
        months: [3],
        regions: [Region.ASTANA],
        tradeMethods: ["auction"],
        search: create(SearchFilterSchema, {
          customer: "Buyer",
          customerBin: "123456789012",
        }),
      }),
      sort: create(SortCriteriaSchema, {
        sortField: "updated_at",
        sortOrder: SortOrder.DESC,
        indicator: SortIndicator.SUSPICIOUS_CONTRACTS,
      }),
      pagination: { page: 2, limit: 50 },
      exactId: 42n,
      participantBins: ["123456789012"],
      suspiciousUpdatedFrom: "2018-03-01",
      suspiciousUpdatedThrough: "2018-03-27",
      suspiciousContractStatusIds: [455n],
    });
    expect(request.participantCount).toBe(0);
    expect(request.minimumJointTenderCount).toBe(0);

    const unload = create(UnloadInfoSchema, {
      indicator: Indicator.SUSPICIOUS_CONTRACTS,
      request,
    });
    const params = buildRepeatUnloadParams(unload, "analyst");

    expect(params.indicator).toBe(Indicator.SUSPICIOUS_CONTRACTS);
    expect(params.author).toBe("analyst");
    expect(params.request).toMatchObject({
      isFetchAll: true,
      commonFilters: {
        years: [2018],
        months: [3],
        regions: [Region.ASTANA],
        tradeMethods: ["auction"],
        search: { customer: "Buyer", customerBin: "123456789012" },
      },
      sort: {
        sortField: "updated_at",
        sortOrder: SortOrder.DESC,
        indicator: SortIndicator.SUSPICIOUS_CONTRACTS,
      },
      pagination: { page: 2, limit: 50 },
      exactId: 42n,
      participantBins: ["123456789012"],
      suspiciousUpdatedFrom: "2018-03-01",
      suspiciousUpdatedThrough: "2018-03-27",
      suspiciousContractStatusIds: [455n],
    });
    expect(params.request.participantCount).toBeUndefined();
    expect(params.request.minimumJointTenderCount).toBeUndefined();
  });

  it("omits zero exact IDs and invalid default pagination", () => {
    const unload = create(UnloadInfoSchema, {
      indicator: Indicator.SUSPICIOUS_CONTRACTS,
      request: create(RequestSchema, {
        exactId: 0n,
        pagination: {},
      }),
    });

    const params = buildRepeatUnloadParams(unload, "analyst");

    expect(params.request.exactId).toBeUndefined();
    expect(params.request.participantCount).toBeUndefined();
    expect(params.request.minimumJointTenderCount).toBeUndefined();
    expect(params.request.pagination).toBeUndefined();
  });
});
