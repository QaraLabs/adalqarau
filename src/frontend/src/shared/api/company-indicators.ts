import { createClient } from "@connectrpc/connect";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useNavigate } from "@tanstack/react-router";
import { toast } from "sonner";
import {
  CompanySearchSort,
  CompanyIndicatorsService,
  CompanyRole,
  RiskLevel,
} from "@/gen/company_indicators/v1/company_indicators_pb";
import type {
  CompanyRiskSummary,
  IndicatorCounts,
  IndicatorDetails,
  IndicatorSummaryStat,
  MyCompanyReport,
} from "@/gen/company_indicators/v1/company_indicators_pb";
import { m } from "@/paraglide/messages.js";
import { getErrorMessage } from "./errors";
import { privateKey } from "./query-keys";
import { transport } from "./transport";

const client = createClient(CompanyIndicatorsService, transport);

export { CompanyRole };
export { CompanySearchSort, RiskLevel };
export type {
  CompanyRiskSummary,
  IndicatorCounts,
  IndicatorDetails,
  IndicatorSummaryStat,
  MyCompanyReport,
};

export function useSearchCompanies(req: {
  query: string;
  page?: number;
  excludedIndicators?: number[];
  sortBy?: CompanySearchSort;
}) {
  return useQuery({
    queryKey: privateKey("company-search", req),
    queryFn: () =>
      client.searchCompanies({
        query: req.query,
        pagination: { page: req.page ?? 1, limit: 20 },
        excludedIndicators: req.excludedIndicators ?? [],
        sortBy: req.sortBy,
      }),
    enabled: req.query.length === 0 || req.query.length >= 2,
    placeholderData: (prev) => prev,
    staleTime: 2 * 60 * 1000,
  });
}

export function useCompanyIndicators(
  req: {
    bin: string;
    page?: number;
    year?: number;
    indicatorType?: number;
  } | null,
) {
  return useQuery({
    queryKey: privateKey("company-indicators", req),
    queryFn: () =>
      client.getCompanyIndicators({
        bin: req!.bin,
        pagination: { page: req!.page ?? 1, limit: 20 },
        year: req!.year,
        indicatorType: req!.indicatorType,
      }),
    enabled: !!req && /^\d{12}$/.test(req.bin),
    placeholderData: (prev) => prev,
    staleTime: 2 * 60 * 1000,
  });
}

export function useCompanyIndicatorsSummary(
  req: { bin: string; year?: number } | null,
) {
  return useQuery({
    queryKey: privateKey("company-indicators-summary", req),
    queryFn: () =>
      client.getCompanyIndicatorsSummary({
        bin: req!.bin,
        year: req!.year,
      }),
    enabled: !!req && /^\d{12}$/.test(req.bin),
    staleTime: 2 * 60 * 1000,
  });
}

export function useListMyCompanyReports(
  pollWhileGenerating = false,
  enabled = true,
) {
  return useQuery({
    queryKey: privateKey("my-company-reports"),
    queryFn: ({ signal }) => client.listMyCompanyReports({}, { signal }),
    enabled,
    staleTime: 30 * 1000,
    refetchInterval: (query) =>
      pollWhileGenerating && query.state.data?.reports.some((r) => !r.url)
        ? 3_000
        : false,
  });
}

export function useGenerateCompanyReport() {
  const qc = useQueryClient();
  const navigate = useNavigate();
  return useMutation({
    mutationFn: (req: { bin: string; indicators?: number[] }) =>
      client.generateCompanyReport({
        bin: req.bin,
        body: { indicators: req.indicators ?? [] },
      }),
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
