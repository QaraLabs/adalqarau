import { create } from "@bufbuild/protobuf";
import {
  CompanyWithIndicatorsSchema,
  GetCompanyIndicatorsResponseSchema,
  GetCompanyIndicatorsSummaryResponseSchema,
} from "@proto/company_indicators/v1/company_indicators_pb";
import { GetSuspiciousContractsResponseSchema } from "@proto/suspicious_contracts/v1/suspicious_contracts_pb";
import { createElement } from "react";
import { renderToStaticMarkup } from "react-dom/server";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { m } from "@/paraglide/messages.js";
import { overwriteGetLocale } from "@/paraglide/runtime.js";
import type { IndicatorKey } from "./-company-search.config";
import { CompanyIndicatorsTab } from "./-company-indicators";
import { CompanySearchResults } from "./-company-search-list-results";
import { COMPANY_SEARCH_COPY } from "./-company-search.config";

const queries = vi.hoisted(() => ({
  indicators: vi.fn(),
  summary: vi.fn(),
  suspicious: vi.fn(),
}));

vi.mock("@/lib/api/company-indicators", async () => ({
  ...(await import("@proto/company_indicators/v1/company_indicators_pb")),
  useCompanyIndicators: queries.indicators,
  useCompanyIndicatorsSummary: queries.summary,
  useGenerateCompanyReport: () => ({ isPending: false, mutate: vi.fn() }),
}));
vi.mock("@/lib/api/suspicious-contracts", () => ({
  useSuspiciousContracts: queries.suspicious,
}));
vi.mock("@/lib/bindings", () => ({
  useIndicatorLabels: () => ({}),
  useSortIndicatorLabels: () => ({}),
}));

const copy = COMPANY_SEARCH_COPY.en;
const retry = vi.fn();

function search(isError: boolean, cached = false, isPending = false) {
  return renderToStaticMarkup(
    createElement(CompanySearchResults, {
      indicatorConfig: [],
      locale: "en",
      companies: cached
        ? [
            create(CompanyWithIndicatorsSchema, {
              company: { bin: "123456789012", name: "Cached company" },
            }),
          ]
        : [],
      pageInfo: undefined,
      page: 1,
      onPageChange: vi.fn(),
      enabled: new Set<IndicatorKey>(),
      expandedRows: new Set<number>(),
      setExpandedRows: vi.fn(),
      queryEnabled: true,
      hasInput: false,
      isQueryValid: true,
      isPending,
      isError,
      isFetching: false,
      onRetry: retry,
      onOpenIndicators: vi.fn(),
    }),
  );
}

// Mock only the query boundary; render the real company views and empty/error states.
function query<T>(data: T, isError = false, isPending = false) {
  return { data, isError, isPending, isFetching: false, refetch: retry };
}

beforeEach(() => {
  overwriteGetLocale(() => "en");
  queries.indicators.mockReturnValue(
    query(create(GetCompanyIndicatorsResponseSchema)),
  );
  queries.summary.mockReturnValue(
    query(create(GetCompanyIndicatorsSummaryResponseSchema)),
  );
  queries.suspicious.mockReturnValue(query(undefined, false, true));
});

describe("company query error rendering", () => {
  it("requests all years by default for company evidence and summary", () => {
    renderToStaticMarkup(
      createElement(CompanyIndicatorsTab, { initialBin: "123456789012" }),
    );
    expect(queries.indicators).toHaveBeenLastCalledWith({
      bin: "123456789012",
      page: 1,
      year: 0,
      indicatorType: undefined,
    });
    expect(queries.summary).toHaveBeenLastCalledWith({
      bin: "123456789012",
      year: 0,
    });
    expect(queries.suspicious).toHaveBeenLastCalledWith(
      expect.objectContaining({
        commonFilters: { years: [], search: { supplierBin: "123456789012" } },
      }),
    );
  });

  it("reserves the company empty state for successful searches", () => {
    expect(search(false)).toContain(copy.companiesNotFound);
    expect(search(true)).not.toContain(copy.companiesNotFound);
    expect(search(true)).toContain(m.contract_history_error());
    expect(search(true)).toContain(m.common_retry());
    expect(search(false, false, true)).not.toContain(copy.companiesNotFound);
  });

  it("keeps cached company rows visible with a background failure", () => {
    const html = search(true, true);
    expect(html).toContain("Cached company");
    expect(html).toContain(m.contract_history_error());
  });

  it("distinguishes failed appearances from successful empty evidence", () => {
    expect(
      renderToStaticMarkup(
        createElement(CompanyIndicatorsTab, { initialBin: "123456789012" }),
      ),
    ).toContain(copy.noData);
    queries.indicators.mockReturnValue(query(undefined, true));
    const html = renderToStaticMarkup(
      createElement(CompanyIndicatorsTab, { initialBin: "123456789012" }),
    );
    expect(html).not.toContain(copy.noData);
    expect(html).toContain(m.contract_history_error());
  });

  it("keeps cached appearances visible after a background failure", () => {
    queries.indicators.mockReturnValue(
      query(
        create(GetCompanyIndicatorsResponseSchema, {
          appearances: [{ id: 9001n, counterparty: { bin: "987654321098" } }],
        }),
        true,
      ),
    );
    const html = renderToStaticMarkup(
      createElement(CompanyIndicatorsTab, { initialBin: "123456789012" }),
    );
    expect(html).toContain("987654321098");
    expect(html).toContain(m.contract_history_error());
    expect(html).not.toContain(copy.noData);
  });

  it("keeps indicator hits separate when suspicious role counts are missing", () => {
    queries.summary.mockReturnValue(
      query(
        create(GetCompanyIndicatorsSummaryResponseSchema, {
          company: { bin: "123456789012" },
          summary: { totalCount: 42 },
        }),
      ),
    );
    queries.suspicious.mockReturnValue(query(undefined, true));
    const html = renderToStaticMarkup(
      createElement(CompanyIndicatorsTab, { initialBin: "123456789012" }),
    );
    expect(html).toContain(m.company_search_indicator_hits());
    expect(html).toContain(m.company_search_contract_role_matches());
    expect(html).toContain(">42<");
    expect(html).toContain("—");
    expect(html).toContain(m.contract_history_error());
  });

  it("labels indicator hits and contract role matches as separate counts", () => {
    queries.summary.mockReturnValue(
      query(
        create(GetCompanyIndicatorsSummaryResponseSchema, {
          company: { bin: "123456789012" },
          summary: { totalCount: 5 },
        }),
      ),
    );
    queries.suspicious.mockReturnValue(
      query(
        create(GetSuspiciousContractsResponseSchema, {
          meta: { total: 2n },
        }),
      ),
    );

    const html = renderToStaticMarkup(
      createElement(CompanyIndicatorsTab, { initialBin: "123456789012" }),
    );

    expect(html).toContain(m.company_search_indicator_hits());
    expect(html).toContain(m.company_search_contract_role_matches());
    expect(html).toContain(">5<");
    expect(html).toContain(">4<");
    expect(html).not.toContain(">9<");
  });

  it("surfaces summary failure without blocking successful appearances", () => {
    queries.summary.mockReturnValue(query(undefined, true));
    const html = renderToStaticMarkup(
      createElement(CompanyIndicatorsTab, { initialBin: "123456789012" }),
    );
    expect(html).toContain(m.contract_history_error());
    expect(html).toContain(copy.noData);
  });

  it("surfaces suspicious-contract failure instead of silently omitting it", () => {
    queries.suspicious.mockReturnValue(query(undefined, true));
    expect(
      renderToStaticMarkup(
        createElement(CompanyIndicatorsTab, { initialBin: "123456789012" }),
      ),
    ).toContain(m.contract_history_error());
  });
});
