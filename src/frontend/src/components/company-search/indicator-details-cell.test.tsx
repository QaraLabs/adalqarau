import { create } from "@bufbuild/protobuf";
import { IndicatorDetailsSchema } from "@proto/company_indicators/v1/company_indicators_pb";
import { renderToStaticMarkup } from "react-dom/server";
import { describe, expect, it } from "vitest";
import { TooltipProvider } from "@/components/ui/tooltip";
import { formatCurrency } from "@/lib/formatters";
import { m } from "@/paraglide/messages.js";
import { overwriteGetLocale } from "@/paraglide/runtime.js";
import { IndicatorDetailsCell } from "./indicator-details-cell";

describe("IndicatorDetailsCell", () => {
  it("shows the measured values of an indicator without details of its own", () => {
    overwriteGetLocale(() => "en");
    // The app provides tooltips at its root; the TRU code shows one.
    const html = renderToStaticMarkup(
      <TooltipProvider>
        <IndicatorDetailsCell
          details={create(IndicatorDetailsSchema, {
            signalMetrics: {
              refEnstruCode: "802010.000.000003",
              amounts: { paid_sum: 18_000_000 },
              shares: { paid_share: 0.955 },
              counts: { comparison_group_size: 40n },
            },
          })}
          copy={{}}
          locale="en"
        />
      </TooltipProvider>,
    );

    expect(html).toContain(m.roadmap_metric_paid_sum());
    expect(html).toContain(formatCurrency(18_000_000));
    expect(html).toContain(m.roadmap_metric_paid_share());
    expect(html).toContain("95.5%");
    expect(html).toContain(m.roadmap_metric_comparison_group_size());
    expect(html).toContain("40");
    expect(html).toContain("802010.000.000003");
  });

  it("shows on which side of the reference price an unusually high price is", () => {
    overwriteGetLocale(() => "en");
    const html = renderToStaticMarkup(
      <IndicatorDetailsCell
        details={create(IndicatorDetailsSchema, {
          anomalousPrices: {
            actualPrice: 500_000,
            goszakupDeviationPercentage: 212.2,
            enstruDeviationPercentage: -20,
          },
        })}
        copy={{ goszakupDeviation: "Goszakup", enstruDeviation: "ENS-TRU" }}
        locale="en"
      />,
    );

    expect(html).toContain("212.2%");
    expect(html).toMatch(/[-−]20\.0%/);
  });

  it("keeps a dash when a signal carries no value", () => {
    const html = renderToStaticMarkup(
      <IndicatorDetailsCell
        details={create(IndicatorDetailsSchema, { signalMetrics: {} })}
        copy={{}}
        locale="en"
      />,
    );

    expect(html).toBe('<span class="text-muted-foreground">-</span>');
  });
});
