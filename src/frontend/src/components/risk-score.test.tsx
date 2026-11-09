import { renderToStaticMarkup } from "react-dom/server";
import { describe, expect, it } from "vitest";
import { RiskLevel } from "@/lib/api/company-indicators";
import { overwriteGetLocale } from "@/paraglide/runtime.js";
import { RiskScore } from "./risk-score";

describe("RiskScore", () => {
  it("distinguishes unavailable scores from a calculated zero", () => {
    overwriteGetLocale(() => "en");

    expect(
      renderToStaticMarkup(
        <RiskScore score={undefined} level={RiskLevel.UNSPECIFIED} />,
      ),
    ).toContain("—");
    expect(
      renderToStaticMarkup(<RiskScore score={0} level={RiskLevel.LOW} />),
    ).toContain(">0<");
    expect(
      renderToStaticMarkup(<RiskScore score={80} level="HIGH" />),
    ).toContain("High risk");
  });

  it("keeps the unknown label out of the visible text of a compact badge", () => {
    overwriteGetLocale(() => "en");

    const markup = renderToStaticMarkup(
      <RiskScore score={0} level="unknown" display="compact" />,
    );
    expect(markup).toContain(
      '<span class="sr-only">Insufficient data for risk assessment</span>',
    );
    expect(markup).toContain('title="Insufficient data for risk assessment"');
    expect(markup).toContain("<span>—</span>");
  });
});
