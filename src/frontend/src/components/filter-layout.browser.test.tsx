import { expect, test, vi } from "vitest";
import { render } from "vitest-browser-react";
import { ActiveFilters } from "@/components/filter-layout";

test("active filters remove one value or clear all", async () => {
  const removeYear = vi.fn();
  const clearAll = vi.fn();
  const screen = await render(
    <ActiveFilters
      appliedLabel="Applied filters"
      clearAllLabel="Clear all"
      filters={[
        {
          id: "year",
          label: "Year",
          value: "2025",
          onRemove: removeYear,
        },
        {
          id: "region",
          label: "Region",
          value: "Almaty",
          onRemove: vi.fn(),
        },
      ]}
      onClearAll={clearAll}
    />,
  );

  await expect.element(screen.getByText("Applied filters: 2")).toBeVisible();
  await screen.getByRole("button", { name: "Year: 2025" }).click();
  expect(removeYear).toHaveBeenCalledOnce();
  await screen.getByRole("button", { name: "Clear all" }).click();
  expect(clearAll).toHaveBeenCalledOnce();
});

test("active filters render nothing when no filters are applied", async () => {
  const screen = await render(
    <ActiveFilters
      appliedLabel="Applied filters"
      clearAllLabel="Clear all"
      filters={[]}
      onClearAll={vi.fn()}
    />,
  );

  expect(screen.container.textContent).toBe("");
});
