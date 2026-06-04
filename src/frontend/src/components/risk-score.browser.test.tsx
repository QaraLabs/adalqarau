import { expect, test } from "vitest";
import { render } from "vitest-browser-react";
import { RiskScore } from "@/components/risk-score";
import { setLocale } from "@/paraglide/runtime.js";
import { RiskLevel } from "@/shared/api/company-indicators";

test("renders a risk score in the browser", async () => {
  setLocale("en", { reload: false });

  const screen = await render(<RiskScore score={91} level={RiskLevel.HIGH} />);

  await expect.element(screen.getByText("91")).toBeVisible();
  await expect.element(screen.getByText("High risk")).toBeVisible();
});
