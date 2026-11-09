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
import { z } from "zod";
import { m } from "@/paraglide/messages.js";
import { getErrorMessage } from "./errors";
import { SortIndicator, SortOrder } from "./proto";
import { privateKey } from "./query-keys";
import { createGoClient } from "./transport";
import { binSchema, positiveIntegerSchema, yearSchema } from "./validation";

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

export const searchCompaniesInputSchema: z.ZodType<SearchCompaniesInput> =
  z.object({
    query: z.string().trim().max(500),
    page: positiveIntegerSchema.max(100_000).optional(),
    indicators: z.array(z.number().int().nonnegative()).max(20).optional(),
    // A company can have tens of thousands of signals; the field is an int32.
    minimumSignalCount: z
      .number()
      .int()
      .nonnegative()
      .max(2_147_483_647)
      .optional(),
    sortBy: z
      .union([
        z.literal(CompanySearchSort.UNSPECIFIED),
        z.literal(CompanySearchSort.TOTAL_INDICATORS),
        z.literal(CompanySearchSort.RISK_SCORE),
      ])
      .optional(),
  });

export const searchCompaniesFn = createServerFn({ method: "POST" })
  .validator(searchCompaniesInputSchema)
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
        // The backend matches the lower-case field name exactly; any other
        // value falls back to ranking by total indicator count.
        sortField:
          data.sortBy === CompanySearchSort.RISK_SCORE
            ? "risk_score"
            : "total_indicators",
        indicator: SortIndicator.ALL,
        sortOrder: SortOrder.DESC,
      },
    });
  });

export function useSearchCompanies(req: SearchCompaniesInput, enabled = true) {
  const searchCompanies = useServerFn(searchCompaniesFn);
  return useQuery({
    queryKey: privateKey("company-search", req),
    queryFn: () => searchCompanies({ data: req }),
    enabled: enabled && (req.query.length === 0 || req.query.length >= 2),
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

const companyYearSchema = z.union([z.literal(0), yearSchema]);

const companyIndicatorsInputSchema: z.ZodType<CompanyIndicatorsInput> =
  z.object({
    bin: binSchema,
    page: positiveIntegerSchema.max(100_000).optional(),
    year: companyYearSchema,
    indicatorType: z.number().int().nonnegative().optional(),
  });

export const getCompanyIndicatorsFn = createServerFn({ method: "POST" })
  .validator(companyIndicatorsInputSchema)
  .handler(async ({ data }) => {
    const client = createGoClient(CompanyIndicatorsService);
    return client.getCompanyIndicators({
      bin: data.bin,
      pagination: { page: data.page ?? 1, limit: 20 },
      commonFilters: { years: data.year ? [data.year] : [] },
      indicatorType: data.indicatorType,
    });
  });

export function useCompanyIndicators(req: CompanyIndicatorsInput | null) {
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
  .validator(z.object({ bin: binSchema, year: companyYearSchema }))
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
  .validator(
    z.object({
      bin: binSchema,
      year: yearSchema,
      indicators: z.array(z.number().int().nonnegative()).max(20).optional(),
    }),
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
