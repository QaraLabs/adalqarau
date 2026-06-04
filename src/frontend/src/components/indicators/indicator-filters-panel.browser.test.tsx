import { expect, test } from "vitest";
import { render } from "vitest-browser-react";
import { IndicatorFiltersPanel } from "@/components/indicators/indicator-filters-panel";

test("indicator filters panel preserves content and passes through div props", async () => {
  const screen = await render(
    <IndicatorFiltersPanel
      aria-label="Indicator filters"
      className="custom-filter-panel"
      data-testid="filters-panel"
    >
      <button type="button">Apply filters</button>
    </IndicatorFiltersPanel>,
  );

  const panel = screen.getByTestId("filters-panel");

  await expect
    .element(panel)
    .toHaveAttribute("aria-label", "Indicator filters");
  await expect.element(panel).toHaveClass("custom-filter-panel");
  await expect
    .element(screen.getByRole("button", { name: "Apply filters" }))
    .toBeInTheDocument();
});
