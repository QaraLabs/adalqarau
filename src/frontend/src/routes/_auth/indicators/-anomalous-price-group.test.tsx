import { create } from "@bufbuild/protobuf";
import {
  AnomalousPriceSchema,
  GetAnomalousPriceComparisonResponseSchema,
} from "@proto/indicators/v1/anomalous_prices_pb";
import { renderToStaticMarkup } from "react-dom/server";
import { beforeEach, describe, expect, it } from "vitest";
import { formatPrice } from "@/lib/formatters";
import { m } from "@/paraglide/messages.js";
import { overwriteGetLocale } from "@/paraglide/runtime.js";
import { ItemPrice, PriceDecision, UsualRange } from "./-anomalous-price-group";

const comparison = {
  actual: { price: 64_000, comparedPrice: 184.76 },
  medianPrice: 105,
  deviationPercentage: 75.96,
  lowerQuartile: 90,
  upperQuartile: 120,
  boundaryPrice: 184.76,
  groupSize: 1_234n,
};

describe("anomalous price group", () => {
  beforeEach(() => overwriteGetLocale(() => "en"));

  it("shows every number the decision follows from", () => {
    const html = renderToStaticMarkup(
      <PriceDecision
        comparison={create(
          GetAnomalousPriceComparisonResponseSchema,
          comparison,
        )}
      />,
    );
    for (const price of [90, 105, 120]) {
      expect(html).toContain(formatPrice(price));
    }
    // The compared price and the boundary, to the tiyn.
    expect(html.split(formatPrice(184.76))).toHaveLength(3);
    expect(html).toContain("76.0%");
    expect(html).toContain("1,234");
    expect(html).not.toContain(m.anomalous_reference_price());
  });

  it("shows the reference price beside the group where there is one", () => {
    const html = renderToStaticMarkup(
      <PriceDecision
        comparison={create(
          GetAnomalousPriceComparisonResponseSchema,
          comparison,
        )}
        referencePrice={95.5}
      />,
    );
    expect(html).toContain(m.anomalous_reference_price());
    expect(html).toContain(formatPrice(95.5));
    expect(html).toContain(m.anomalous_comparison_reference_note());
  });

  it("shows the price per piece only when that is compared", () => {
    const perPiece = renderToStaticMarkup(
      <ItemPrice
        item={create(AnomalousPriceSchema, {
          actualPrice: 600_000,
          comparedPrice: 1_200,
        })}
      />,
    );
    expect(perPiece).toContain(formatPrice(600_000));
    expect(perPiece).toContain(
      m.anomalous_price_per_piece({ price: formatPrice(1_200) }),
    );
    const plain = renderToStaticMarkup(
      <ItemPrice
        item={create(AnomalousPriceSchema, {
          actualPrice: 600_000,
          comparedPrice: 600_000,
        })}
      />,
    );
    expect(plain.split(formatPrice(600_000))).toHaveLength(2);
  });

  it("keeps a dash while a server does not send the quartiles", () => {
    const html = renderToStaticMarkup(
      <UsualRange item={create(AnomalousPriceSchema, { actualPrice: 1 })} />,
    );
    expect(html).toBe("—");
  });
});
