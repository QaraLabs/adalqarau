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
    expect(
      renderToStaticMarkup(
        <RiskScore score={0} level="unknown" display="compact" />,
      ),
    ).toContain("Insufficient data for risk assessment");
  });
});
