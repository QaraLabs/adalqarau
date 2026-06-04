import { expect, test, vi } from "vitest";
import { render } from "vitest-browser-react";
import {
  applyLegendSelection,
  getLegendItems,
  hideChartLegend,
  WrappedChartLegend,
} from "@/components/charts/wrapped-chart-legend";

test("renders legend items and toggles selected names", async () => {
  const onToggle = vi.fn();
  const screen = await render(
    <WrappedChartLegend
      items={[
        { name: "Contracts", color: "#2563eb" },
        { name: "Suppliers", color: "#059669" },
      ]}
      hiddenNames={new Set(["Suppliers"])}
      onToggle={onToggle}
    />,
  );

  await expect
    .element(screen.getByRole("button", { name: "Contracts" }))
    .toHaveAttribute("aria-pressed", "true");
  await expect
    .element(screen.getByRole("button", { name: "Suppliers" }))
    .toHaveAttribute("aria-pressed", "false");

  await screen.getByRole("button", { name: "Suppliers" }).click();

  expect(onToggle).toHaveBeenCalledWith("Suppliers");
});

test("hides single and multiple echarts legend definitions", () => {
  expect(hideChartLegend({ legend: { top: 8 } }, true)).toMatchObject({
    legend: { top: 8, show: false },
  });
  expect(
    hideChartLegend({ legend: [{ top: 8 }, { bottom: 4 }] }, true),
  ).toMatchObject({
    legend: [
      { top: 8, show: false },
      { bottom: 4, show: false },
    ],
  });
  const option = { legend: { top: 8 } };

  expect(hideChartLegend(option, false)).toBe(option);
});

test("applies hidden legend selections without losing existing selections", () => {
  expect(
    applyLegendSelection(
      {
        legend: {
          selected: {
            Contracts: true,
            Customers: true,
          },
        },
      },
      new Set(["Customers", "Suppliers"]),
    ),
  ).toMatchObject({
    legend: {
      show: false,
      selected: {
        Contracts: true,
        Customers: false,
        Suppliers: false,
      },
    },
  });
});

test("extracts legend item colors from legend, series, data, and fallback sources", () => {
  const items = getLegendItems(
    {
      legend: {
        data: [
          { name: "Legend color", itemStyle: { color: "#111111" } },
          "Datum color",
          "Series color",
          "Line color",
          "Fallback color",
        ],
      },
      series: [
        {
          name: "Datum color",
          data: [{ name: "Datum color", itemStyle: { color: "#222222" } }],
        },
        { name: "Series color", itemStyle: { color: "#333333" } },
        { name: "Line color", lineStyle: { color: "#444444" } },
      ],
    },
    (index) => `fallback-${index}`,
  );

  expect(items).toEqual([
    { name: "Legend color", color: "#111111" },
    { name: "Datum color", color: "#222222" },
    { name: "Series color", color: "#333333" },
    { name: "Line color", color: "#444444" },
    { name: "Fallback color", color: "fallback-4" },
  ]);
});
