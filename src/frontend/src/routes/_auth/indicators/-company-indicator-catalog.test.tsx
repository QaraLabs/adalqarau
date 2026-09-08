import { create } from "@bufbuild/protobuf";
import {
  IndicatorAppearanceSchema,
  CompanyRole,
} from "@proto/company_indicators/v1/company_indicators_pb";
import { renderToStaticMarkup } from "react-dom/server";
import { describe, expect, it, vi } from "vitest";
import { SortIndicator } from "@/lib/api/proto";
import { PRODUCT_INDICATOR_BY_SORT } from "@/lib/product-catalog";
import { m } from "@/paraglide/messages.js";
import { overwriteGetLocale } from "@/paraglide/runtime.js";
import { CompanyIndicatorAppearances } from "./-company-indicator-appearances";
import {
  CARD_KEY_TO_SORT_INDICATOR,
  COMPANY_SUMMARY_CARD_CONFIG,
} from "./-company-search.config";

const link = vi.hoisted(() => vi.fn(() => null));
vi.mock("@tanstack/react-router", () => ({ Link: link }));
vi.mock(
  "@/lib/api/company-indicators",
  async () => import("@proto/company_indicators/v1/company_indicators_pb"),
);

describe("company indicator navigation", () => {
  it.each([
    [SortIndicator.DIRECT_AWARD_CONCENTRATION, "direct_award_concentration"],
    [SortIndicator.REPEATED_NEED, "repeated_need"],
    [
      SortIndicator.MULTI_SUPPLIER_FRAGMENTATION,
      "multi_supplier_fragmentation",
    ],
    [SortIndicator.PAYMENT_WITHOUT_ACT, "payment_without_act"],
    [SortIndicator.SHARED_SUPPLIER_CONTACTS, "shared_supplier_contacts"],
    [SortIndicator.ANOMALOUS_PREPAYMENT, "anomalous_prepayment"],
  ])(
    "exposes a card and the exact roadmap destination for %s",
    (indicator, key) => {
      const card = COMPANY_SUMMARY_CARD_CONFIG.find(
        (item) => item.indicator === indicator,
      );
      expect(card?.key).toBe(key);
      expect(CARD_KEY_TO_SORT_INDICATOR[key]).toBe(indicator);
      expect(PRODUCT_INDICATOR_BY_SORT.get(indicator)).toMatchObject({
        route: "/indicators/roadmap-signals",
        search: { indicator: key },
      });
      overwriteGetLocale(() => "en");
      link.mockClear();
      const html = renderToStaticMarkup(
        <CompanyIndicatorAppearances
          locale="en"
          bin="123456789012"
          onBinChange={vi.fn()}
          hasInput
          isBinValid
          debouncedBin="123456789012"
          selectedYear={2024}
          onYearChange={vi.fn()}
          selectedCardLabel={null}
          clearSelectedCard={vi.fn()}
          appearances={[
            create(IndicatorAppearanceSchema, {
              id: 8141n,
              indicatorType: indicator,
              role: CompanyRole.TENDER_PARTICIPANT,
              year: 2024,
            }),
          ]}
          isFetching={false}
          isLoading={false}
          isError={false}
          onRetry={vi.fn()}
          page={1}
          totalPages={1}
          setPage={vi.fn()}
        />,
      );
      expect(link).toHaveBeenCalledWith(
        expect.objectContaining({
          to: "/indicators/roadmap-signals",
          search: {
            indicator: key,
            searchText: "8141",
            searchVariant: "id",
            year: 2024,
          },
        }),
        undefined,
      );
      expect(html).toContain(m.role_participant());
    },
  );
});
