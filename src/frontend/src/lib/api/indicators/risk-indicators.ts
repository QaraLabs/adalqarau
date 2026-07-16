import type {
  DuplicatePlanCost,
  RiskIndicatorPlanEvidence,
  SeasonalContractEvidence,
  SeasonalYearEndSpike,
  UnitQuantityAnomaly,
  UnitQuantityComparisonPosition,
} from "@proto/risk_indicators/v1/risk_indicators_pb";
import { RiskIndicatorsService } from "@proto/risk_indicators/v1/risk_indicators_pb";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { createServerFn, useServerFn } from "@tanstack/react-start";
import { toast } from "sonner";
import { useAuth } from "@/lib/auth-context";
import { m } from "@/paraglide/messages.js";
import type {
  PaginationInput,
  SortCriteriaInput,
  SortOptionsInput,
} from "../proto";
import { getErrorMessage } from "../errors";
import { SortIndicator } from "../proto";
import {
  isIndicatorAccessVerified,
  privateKey,
  privateViewerScope,
} from "../query-keys";
import { createGoClient } from "../transport";

const QK = "risk-indicators";

export type RiskIndicatorFilters = {
  pagination: PaginationInput;
  searchText?: SortOptionsInput;
  year: number;
  status?: number;
  sortCriteria?: SortCriteriaInput[];
  truCode?: string;
};

type UpdateRiskIndicatorInput = {
  id: bigint;
  status: number;
  reason?: string;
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
  const { isAdmin, sessionRevision, user } = useAuth();
  const accessQuery = useIndicatorAccessFlags();
  const verified = isIndicatorAccessVerified(accessQuery);
  const accessible =
    verified &&
    isAdmin &&
    accessQuery.data?.flags.some(
      (flag) => flag.indicator === indicator && flag.accessible === true,
    ) === true;

  return {
    accessible,
    scope: {
      viewer: privateViewerScope(user, sessionRevision),
      indicator,
      accessRevision: verified ? accessQuery.dataUpdatedAt : 0,
      accessState: verified
        ? "ready"
        : accessQuery.isError
          ? "error"
          : "pending",
    },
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

export const listSeasonalYearEndSpikeYearsFn = createServerFn({
  method: "GET",
}).handler(async () => {
  const client = createGoClient(RiskIndicatorsService);
  return client.listSeasonalYearEndSpikeYears({});
});

export function useSeasonalYearEndSpikeYears() {
  const listSeasonalYearEndSpikeYears = useServerFn(
    listSeasonalYearEndSpikeYearsFn,
  );
  const authorization = useProtectedIndicatorAuthorization(
    SortIndicator.SEASONAL_YEAR_END_SPIKE,
  );
  return useQuery({
    queryKey: privateKey(
      QK,
      "seasonal-year-end-spike",
      "years",
      authorization.scope,
    ),
    queryFn: () => listSeasonalYearEndSpikeYears(),
    enabled: authorization.accessible,
    staleTime: Infinity,
  });
}

export const updateSeasonalYearEndSpikeFn = createServerFn({ method: "POST" })
  .inputValidator((data: UpdateRiskIndicatorInput) => data)
  .handler(async ({ data }) => {
    const client = createGoClient(RiskIndicatorsService);
    return client.updateSeasonalYearEndSpike(data);
  });

export function useUpdateSeasonalYearEndSpike() {
  const qc = useQueryClient();
  const updateSeasonalYearEndSpike = useServerFn(updateSeasonalYearEndSpikeFn);
  return useMutation({
    mutationFn: (vars: UpdateRiskIndicatorInput) =>
      updateSeasonalYearEndSpike({ data: vars }),
    onSuccess: () => {
      qc.invalidateQueries({
        queryKey: privateKey(QK, "seasonal-year-end-spike"),
      });
      qc.invalidateQueries({ queryKey: privateKey("home") });
      qc.invalidateQueries({ queryKey: privateKey("viz") });
      toast.success(m.toast_status_updated());
    },
    onError: (error) => toast.error(getErrorMessage(error)),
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

export const listDuplicatePlanCostYearsFn = createServerFn({
  method: "GET",
}).handler(async () => {
  const client = createGoClient(RiskIndicatorsService);
  return client.listDuplicatePlanCostYears({});
});

export function useDuplicatePlanCostYears() {
  const listDuplicatePlanCostYears = useServerFn(listDuplicatePlanCostYearsFn);
  const authorization = useProtectedIndicatorAuthorization(
    SortIndicator.DUPLICATE_PLAN_COSTS,
  );
  return useQuery({
    queryKey: privateKey(
      QK,
      "duplicate-plan-costs",
      "years",
      authorization.scope,
    ),
    queryFn: () => listDuplicatePlanCostYears(),
    enabled: authorization.accessible,
    staleTime: Infinity,
  });
}

export const updateDuplicatePlanCostFn = createServerFn({ method: "POST" })
  .inputValidator((data: UpdateRiskIndicatorInput) => data)
  .handler(async ({ data }) => {
    const client = createGoClient(RiskIndicatorsService);
    return client.updateDuplicatePlanCost(data);
  });

export function useUpdateDuplicatePlanCost() {
  const qc = useQueryClient();
  const updateDuplicatePlanCost = useServerFn(updateDuplicatePlanCostFn);
  return useMutation({
    mutationFn: (vars: UpdateRiskIndicatorInput) =>
      updateDuplicatePlanCost({ data: vars }),
    onSuccess: () => {
      qc.invalidateQueries({
        queryKey: privateKey(QK, "duplicate-plan-costs"),
      });
      qc.invalidateQueries({ queryKey: privateKey("home") });
      qc.invalidateQueries({ queryKey: privateKey("viz") });
      toast.success(m.toast_status_updated());
    },
    onError: (error) => toast.error(getErrorMessage(error)),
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

export const listUnitQuantityAnomalyYearsFn = createServerFn({
  method: "GET",
}).handler(async () => {
  const client = createGoClient(RiskIndicatorsService);
  return client.listUnitQuantityAnomalyYears({});
});

export function useUnitQuantityAnomalyYears() {
  const listUnitQuantityAnomalyYears = useServerFn(
    listUnitQuantityAnomalyYearsFn,
  );
  const authorization = useProtectedIndicatorAuthorization(
    SortIndicator.UNIT_QUANTITY_ANOMALIES,
  );
  return useQuery({
    queryKey: privateKey(
      QK,
      "unit-quantity-anomalies",
      "years",
      authorization.scope,
    ),
    queryFn: () => listUnitQuantityAnomalyYears(),
    enabled: authorization.accessible,
    staleTime: Infinity,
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

export const updateUnitQuantityAnomalyFn = createServerFn({ method: "POST" })
  .inputValidator((data: UpdateRiskIndicatorInput) => data)
  .handler(async ({ data }) => {
    const client = createGoClient(RiskIndicatorsService);
    return client.updateUnitQuantityAnomaly(data);
  });

export function useUpdateUnitQuantityAnomaly() {
  const qc = useQueryClient();
  const updateUnitQuantityAnomaly = useServerFn(updateUnitQuantityAnomalyFn);
  return useMutation({
    mutationFn: (vars: UpdateRiskIndicatorInput) =>
      updateUnitQuantityAnomaly({ data: vars }),
    onSuccess: () => {
      qc.invalidateQueries({
        queryKey: privateKey(QK, "unit-quantity-anomalies"),
      });
      qc.invalidateQueries({ queryKey: privateKey("home") });
      qc.invalidateQueries({ queryKey: privateKey("viz") });
      toast.success(m.toast_status_updated());
    },
    onError: (error) => toast.error(getErrorMessage(error)),
  });
}
