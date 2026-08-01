import type {
  CompanyRiskSummary,
  IndicatorCounts,
  IndicatorDetails,
  IndicatorSummaryStat,
  MyCompanyReport,
} from "@proto/company_indicators/v1/company_indicators_pb";
import {
  CompanySearchSort,
  CompanyIndicatorsService,
  CompanyRole,
  RiskLevel,
} from "@proto/company_indicators/v1/company_indicators_pb";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useNavigate } from "@tanstack/react-router";
import { createServerFn, useServerFn } from "@tanstack/react-start";
import { toast } from "sonner";
import { m } from "@/paraglide/messages.js";
import { getErrorMessage } from "./errors";
import { SortIndicator, SortOrder } from "./proto";
import { privateKey } from "./query-keys";
import { createGoClient } from "./transport";

export { CompanyRole };
export { CompanySearchSort, RiskLevel };
export type {
  CompanyRiskSummary,
  IndicatorCounts,
  IndicatorDetails,
  IndicatorSummaryStat,
  MyCompanyReport,
};

type SearchCompaniesInput = {
  query: string;
  page?: number;
  indicators?: number[];
  minimumSignalCount?: number;
  sortBy?: CompanySearchSort;
};

export const searchCompaniesFn = createServerFn({ method: "POST" })
  .inputValidator((data: SearchCompaniesInput) => data)
  .handler(async ({ data }) => {
    const client = createGoClient(CompanyIndicatorsService);
    return client.searchCompanies({
      pagination: { page: data.page ?? 1, limit: 20 },
      commonFilters: {
        search: data.query ? { customer: data.query } : undefined,
      },
      indicators: data.indicators ?? [],
      minimumSignalCount: data.minimumSignalCount,
      sort: {
        sortField:
          data.sortBy === CompanySearchSort.RISK_SCORE
            ? "RISK_SCORE"
            : "TOTAL_INDICATORS",
        indicator: SortIndicator.ALL,
        sortOrder: SortOrder.DESC,
      },
    });
  });

export function useSearchCompanies(req: {
  query: string;
  page?: number;
  indicators?: number[];
  minimumSignalCount?: number;
  sortBy?: CompanySearchSort;
}) {
  const searchCompanies = useServerFn(searchCompaniesFn);
  return useQuery({
    queryKey: privateKey("company-search", req),
    queryFn: () => searchCompanies({ data: req }),
    enabled: req.query.length === 0 || req.query.length >= 2,
    placeholderData: (prev) => prev,
    staleTime: 2 * 60 * 1000,
  });
}

type CompanyIndicatorsInput = {
  bin: string;
  page?: number;
  year: number;
  indicatorType?: number;
};

export const getCompanyIndicatorsFn = createServerFn({ method: "POST" })
  .inputValidator((data: CompanyIndicatorsInput) => data)
  .handler(async ({ data }) => {
    const client = createGoClient(CompanyIndicatorsService);
    return client.getCompanyIndicators({
      bin: data.bin,
      pagination: { page: data.page ?? 1, limit: 20 },
      commonFilters: { years: [data.year] },
      indicatorType: data.indicatorType,
    });
  });

export function useCompanyIndicators(
  req: {
    bin: string;
    page?: number;
    year: number;
    indicatorType?: number;
  } | null,
) {
  const getCompanyIndicators = useServerFn(getCompanyIndicatorsFn);
  return useQuery({
    queryKey: privateKey("company-indicators", req),
    queryFn: () => getCompanyIndicators({ data: req! }),
    enabled: !!req && /^\d{12}$/.test(req.bin),
    placeholderData: (prev) => prev,
    staleTime: 2 * 60 * 1000,
  });
}

export const getCompanyIndicatorsSummaryFn = createServerFn({ method: "POST" })
  .inputValidator((data: { bin: string; year: number }) => data)
  .handler(async ({ data }) => {
    const client = createGoClient(CompanyIndicatorsService);
    return client.getCompanyIndicatorsSummary(data);
  });

export function useCompanyIndicatorsSummary(
  req: { bin: string; year: number } | null,
) {
  const getCompanyIndicatorsSummary = useServerFn(
    getCompanyIndicatorsSummaryFn,
  );
  return useQuery({
    queryKey: privateKey("company-indicators-summary", req),
    queryFn: () => getCompanyIndicatorsSummary({ data: req! }),
    enabled: !!req && /^\d{12}$/.test(req.bin),
    staleTime: 2 * 60 * 1000,
  });
}

export const listMyCompanyReportsFn = createServerFn({ method: "GET" }).handler(
  async () => {
    const client = createGoClient(CompanyIndicatorsService);
    return client.listMyCompanyReports({});
  },
);

export function useListMyCompanyReports(
  pollWhileGenerating = false,
  enabled = true,
) {
  const listMyCompanyReports = useServerFn(listMyCompanyReportsFn);
  return useQuery({
    queryKey: privateKey("my-company-reports"),
    queryFn: () => listMyCompanyReports(),
    enabled,
    staleTime: 30 * 1000,
    refetchInterval: (query) =>
      pollWhileGenerating && query.state.data?.reports.some((r) => !r.url)
        ? 3_000
        : false,
  });
}

export const generateCompanyReportFn = createServerFn({ method: "POST" })
  .inputValidator(
    (data: { bin: string; year: number; indicators?: number[] }) => data,
  )
  .handler(async ({ data }) => {
    const client = createGoClient(CompanyIndicatorsService);
    return client.generateCompanyReport({
      bin: data.bin,
      body: { indicators: data.indicators ?? [], year: data.year },
    });
  });

export function useGenerateCompanyReport() {
  const qc = useQueryClient();
  const navigate = useNavigate();
  const generateCompanyReport = useServerFn(generateCompanyReportFn);
  return useMutation({
    mutationFn: (req: { bin: string; year: number; indicators?: number[] }) =>
      generateCompanyReport({ data: req }),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: privateKey("my-company-reports") });
      qc.invalidateQueries({
        queryKey: privateKey("admin", "company-reports"),
      });
      toast.success(m.toast_report_creating(), {
        action: {
          label: m.common_go(),
          onClick: () => void navigate({ to: "/unloads" }),
        },
      });
    },
    onError: (error) =>
      toast.error(getErrorMessage(error, m.toast_report_create_error())),
  });
}
