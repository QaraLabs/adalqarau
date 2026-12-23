import { describe, expect, it } from "vitest";
import { getRateChartValues } from "@/components/visualization/page/rate-charts";
import { getChartValues } from "./chart-values-table";

const copy = {
  countAxis: "Findings, contracts",
  count: "Findings",
  base: "Base",
  rate: "Rate",
  noRow: "no data",
  rateUnavailable: "rate unavailable",
};

describe("chart values as text", () => {
  it("reads every series of a chart by category", () => {
    const values = getChartValues(
      {
        xAxis: { type: "category", data: [2024, 2025] },
        series: [
          { name: "Contracts", type: "bar", data: [1200, 0] },
          { name: "Suppliers", type: "bar", data: [30] },
        ],
      },
      (value) => `${value}!`,
    );
    expect(values).toEqual({
      columns: ["Contracts", "Suppliers"],
      rows: [
        { label: "2024", values: ["1200!", "30!"] },
        { label: "2025", values: ["0!", "—"] },
      ],
    });
  });

  it("has no rows for a chart without data", () => {
    expect(getChartValues({}, String)).toEqual({ columns: [], rows: [] });
  });

  it("tells a missing count and a missing rate from zero", () => {
    const rows = [
      { key: 2024, count: null, base: null, rate: null },
      { key: 2025, count: 0, base: 500, rate: 0 },
    ];
    const contract = {
      status: "available",
      findingUnit: "contract",
      base: "contracts10m",
    } as const;
    expect(getRateChartValues(rows, ["2024", "2025"], contract, copy)).toEqual({
      columns: ["Findings", "Base", "Rate"],
      rows: [
        { label: "2024", values: ["no data", "—", "rate unavailable"] },
        { label: "2025", values: ["0", "500", "0"] },
      ],
    });
  });

  it("says that the rate is unavailable for an indicator without a base", () => {
    expect(
      getRateChartValues(
        [{ key: 2025, count: 7, base: null, rate: null }],
        ["2025"],
        {
          status: "unavailable",
          findingUnit: "contractGroup",
          base: null,
          reasons: ["noBase"],
        },
        copy,
      ).rows,
    ).toEqual([{ label: "2025", values: ["7", "rate unavailable"] }]);
  });
});
