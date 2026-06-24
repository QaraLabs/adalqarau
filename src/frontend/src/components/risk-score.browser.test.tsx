import { expect, test } from "vitest";
import { render } from "vitest-browser-react";
import { RiskScore } from "@/components/risk-score";
import { RiskLevel } from "@/lib/api/company-indicators";
import { setLocale } from "@/paraglide/runtime.js";

test("renders a risk score in the browser", async () => {
  setLocale("en", { reload: false });

  const screen = await render(<RiskScore score={91} level={RiskLevel.HIGH} />);

  await expect.element(screen.getByText("91")).toBeVisible();
  await expect.element(screen.getByText("High risk")).toBeVisible();
});
