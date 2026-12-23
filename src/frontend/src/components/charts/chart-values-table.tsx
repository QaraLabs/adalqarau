import type { EChartsOption } from "echarts";
import type { ReactNode } from "react";
import {
  Accordion,
  AccordionContent,
  AccordionItem,
  AccordionTrigger,
} from "@/components/ui/accordion";
import { DataTable } from "@/components/ui/data-table";
import { m } from "@/paraglide/messages.js";

/** The values of a chart as text: a labelled row per category. */
export type ChartValues = {
  columns: readonly string[];
  rows: readonly { label: string; values: readonly string[] }[];
};

/**
 * The values of a chart with a category x axis, read from the option that
 * draws it, so that the table cannot differ from the picture.
 */
export function getChartValues(
  option: EChartsOption,
  formatValue: (value: number) => string,
): ChartValues {
  const axis = [option.xAxis].flat()[0];
  const categories =
    axis && "data" in axis && Array.isArray(axis.data) ? axis.data : [];
  const series = [option.series].flat().filter((item) => item != null);
  return {
    columns: series.map((item) => String(item.name ?? "")),
    rows: categories.map((category, index) => ({
      label: String(category),
      values: series.map((item) => {
        const value =
          "data" in item && Array.isArray(item.data) ? item.data[index] : null;
        return typeof value === "number" ? formatValue(value) : "—";
      }),
    })),
  };
}

/** A closed section under a canvas that holds its content as text. */
export function CanvasTextAlternative({
  label,
  children,
}: {
  label: string;
  children: ReactNode;
}) {
  return (
    <Accordion type="single" collapsible>
      <AccordionItem value="text" className="border-b-0">
        <AccordionTrigger className="items-center py-2 text-sm">
          {label}
        </AccordionTrigger>
        <AccordionContent className="h-auto pb-2">
          <div
            role="region"
            aria-label={label}
            tabIndex={0}
            className="max-h-96 overflow-y-auto rounded-md focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none"
          >
            {children}
          </div>
        </AccordionContent>
      </AccordionItem>
    </Accordion>
  );
}

export function ChartValuesTable({
  categoryLabel,
  values,
}: {
  /** What a row stands for: a year or a region. */
  categoryLabel: string;
  values: ChartValues;
}) {
  return (
    <CanvasTextAlternative label={m.chart_values_table()}>
      <DataTable
        columns={[
          {
            id: "category",
            header: categoryLabel,
            cell: ({ row }) => row.original.label,
          },
          ...values.columns.map((column, index) => ({
            id: String(index),
            header: column,
            cell: ({
              row,
            }: {
              row: { original: ChartValues["rows"][number] };
            }) => row.original.values[index],
            meta: { cellClassName: "tabular-nums" },
          })),
        ]}
        data={[...values.rows]}
        getRowId={(row) => row.label}
      />
    </CanvasTextAlternative>
  );
}
