import type {
  DuplicatePlanCost,
  RiskIndicatorPlanEvidence,
  SeasonalContractEvidence,
  SeasonalYearEndSpike,
  UnitQuantityAnomaly,
  UnitQuantityComparisonPosition,
} from "@proto/risk_indicators/v1/risk_indicators_pb";
import { RiskIndicatorsService } from "@proto/risk_indicators/v1/risk_indicators_pb";
import { useQuery } from "@tanstack/react-query";
import { createServerFn, useServerFn } from "@tanstack/react-start";
import { useAuth } from "@/lib/auth-context";
import type {
  CommonFiltersInput,
  PaginationInput,
  SortCriteriaInput,
} from "../proto";
import { SortIndicator } from "../proto";
import { privateKey, privateViewerScope } from "../query-keys";
import { createGoClient } from "../transport";

const QK = "risk-indicators";

export type RiskIndicatorFilters = {
  pagination: PaginationInput;
  commonFilters?: CommonFiltersInput;
  sort?: SortCriteriaInput;
  truCode?: string;
};

export type {
  DuplicatePlanCost,
  RiskIndicatorPlanEvidence,
  SeasonalContractEvidence,
  SeasonalYearEndSpike,
  UnitQuantityAnomaly,
  UnitQuantityComparisonPosition,
};

export const listIndicatorAccessFlagsFn = createServerFn({
  method: "GET",
}).handler(async () => {
  const client = createGoClient(RiskIndicatorsService);
  return client.listIndicatorAccessFlags({});
});

export function useIndicatorAccessFlags() {
  const listIndicatorAccessFlags = useServerFn(listIndicatorAccessFlagsFn);
  const { sessionRevision, user } = useAuth();
  return useQuery({
    queryKey: privateKey(
      QK,
      "access-flags",
      privateViewerScope(user, sessionRevision),
    ),
    queryFn: () => listIndicatorAccessFlags(),
    staleTime: 60_000,
    refetchOnWindowFocus: true,
  });
}

function useProtectedIndicatorAuthorization(indicator: SortIndicator) {
  return {
    accessible: true,
    scope: { indicator },
  };
}

export const listSeasonalYearEndSpikesFn = createServerFn({ method: "POST" })
  .inputValidator((data: RiskIndicatorFilters) => data)
  .handler(async ({ data }) => {
    const client = createGoClient(RiskIndicatorsService);
    return client.listSeasonalYearEndSpikes(data);
  });

export function useSeasonalYearEndSpikes(req: RiskIndicatorFilters | null) {
  const listSeasonalYearEndSpikes = useServerFn(listSeasonalYearEndSpikesFn);
  const authorization = useProtectedIndicatorAuthorization(
    SortIndicator.SEASONAL_YEAR_END_SPIKE,
  );
  return useQuery({
    queryKey: privateKey(
      QK,
      "seasonal-year-end-spike",
      req,
      authorization.scope,
    ),
    queryFn: () => listSeasonalYearEndSpikes({ data: req! }),
    enabled: !!req && authorization.accessible,
    placeholderData: (prev) => prev,
  });
}

export const getRiskIndicatorFilterOptionsFn = createServerFn({
  method: "GET",
})
  .inputValidator((indicator: SortIndicator) => indicator)
  .handler(async ({ data: indicator }) => {
    const client = createGoClient(RiskIndicatorsService);
    return client.getFilterOptions({ indicator });
  });

export function useRiskIndicatorFilterOptions(indicator: SortIndicator) {
  const getFilterOptions = useServerFn(getRiskIndicatorFilterOptionsFn);
  return useQuery({
    queryKey: privateKey(QK, "filter-options", indicator),
    queryFn: () => getFilterOptions({ data: indicator }),
    staleTime: Infinity,
  });
}

export const listDuplicatePlanCostsFn = createServerFn({ method: "POST" })
  .inputValidator((data: RiskIndicatorFilters) => data)
  .handler(async ({ data }) => {
    const client = createGoClient(RiskIndicatorsService);
    return client.listDuplicatePlanCosts(data);
  });

export function useDuplicatePlanCosts(req: RiskIndicatorFilters | null) {
  const listDuplicatePlanCosts = useServerFn(listDuplicatePlanCostsFn);
  const authorization = useProtectedIndicatorAuthorization(
    SortIndicator.DUPLICATE_PLAN_COSTS,
  );
  return useQuery({
    queryKey: privateKey(QK, "duplicate-plan-costs", req, authorization.scope),
    queryFn: () => listDuplicatePlanCosts({ data: req! }),
    enabled: !!req && authorization.accessible,
    placeholderData: (prev) => prev,
  });
}

export const listUnitQuantityAnomaliesFn = createServerFn({ method: "POST" })
  .inputValidator((data: RiskIndicatorFilters) => data)
  .handler(async ({ data }) => {
    const client = createGoClient(RiskIndicatorsService);
    return client.listUnitQuantityAnomalies(data);
  });

export function useUnitQuantityAnomalies(req: RiskIndicatorFilters | null) {
  const listUnitQuantityAnomalies = useServerFn(listUnitQuantityAnomaliesFn);
  const authorization = useProtectedIndicatorAuthorization(
    SortIndicator.UNIT_QUANTITY_ANOMALIES,
  );
  return useQuery({
    queryKey: privateKey(
      QK,
      "unit-quantity-anomalies",
      req,
      authorization.scope,
    ),
    queryFn: () => listUnitQuantityAnomalies({ data: req! }),
    enabled: !!req && authorization.accessible,
    placeholderData: (prev) => prev,
  });
}

type UnitQuantityComparisonInput = {
  anomalyId: bigint;
  pagination: PaginationInput;
};

export const getUnitQuantityAnomalyComparisonFn = createServerFn({
  method: "POST",
})
  .inputValidator((data: UnitQuantityComparisonInput) => data)
  .handler(async ({ data }) => {
    const client = createGoClient(RiskIndicatorsService);
    return client.getUnitQuantityAnomalyComparison(data);
  });

export function useUnitQuantityAnomalyComparison(
  req: UnitQuantityComparisonInput | null,
) {
  const getComparison = useServerFn(getUnitQuantityAnomalyComparisonFn);
  const authorization = useProtectedIndicatorAuthorization(
    SortIndicator.UNIT_QUANTITY_ANOMALIES,
  );
  return useQuery({
    queryKey: privateKey(
      QK,
      "unit-quantity-anomalies",
      "comparison",
      req?.anomalyId.toString(),
      req?.pagination.page,
      req?.pagination.limit,
      authorization.scope,
    ),
    queryFn: () => getComparison({ data: req! }),
    enabled: !!req && authorization.accessible,
    placeholderData: (prev) => prev,
    staleTime: 5 * 60 * 1000,
  });
}
