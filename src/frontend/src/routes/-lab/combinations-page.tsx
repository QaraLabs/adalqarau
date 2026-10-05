import type { EChartsOption } from "echarts";
import { useState } from "react";
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import { formatNumber } from "@/lib/formatters";
import { useLocale } from "@/lib/locale-context";
import { PRODUCT_INDICATOR_BY_ANALYTICS_KEY } from "@/lib/product-catalog";
import { cn } from "@/lib/utils";
import { m } from "@/paraglide/messages.js";
import type { Intersection, LabIndicator } from "./cooccurrence";
import type { LabChartColors } from "./lab-chart";
import {
  exactIntersections,
  generateMembership,
  inclusiveCount,
  LAB_INDICATORS,
  lift,
  pairs,
} from "./cooccurrence";
import { LabChart, labChartColors, useIsDark } from "./lab-chart";
import {
  BackendRequirements,
  formatFixed,
  LabFooter,
  LabIntro,
  LabMethodPage,
  ReadingRules,
} from "./lab-page";

const MEMBERSHIP = generateMembership();
const INTERSECTIONS = exactIntersections(MEMBERSHIP, LAB_INDICATORS);
const UNFLAGGED = MEMBERSHIP.filter(
  (row) => row.indicators.length === 0,
).length;
const SET_SIZES = LAB_INDICATORS.map((key) =>
  inclusiveCount(MEMBERSHIP, [key]),
);
const EXAMPLE_LIMIT = 12;
// Set-size bars are inclusive counts, so their item names must never match an
// exact intersection id and select it on click.
const SET_PREFIX = "set:";
const DEFAULT_INTERSECTION = "CONTRACT_SUM_INCREASE+SUPER_DUMPING";

const intersectionId = (intersection: Intersection<LabIndicator>) =>
  intersection.indicators.join("+");

const indicatorLabel = (key: LabIndicator) =>
  PRODUCT_INDICATOR_BY_ANALYTICS_KEY[key].message();

const combinationLabel = (indicators: readonly LabIndicator[]) =>
  indicators.map(indicatorLabel).join(" + ");

// Layout of the three grids, in pixels. The matrix and the set-size bars share
// rows; the intersection bars and the matrix share columns.
const SET_WIDTH = 110;
const LABEL_WIDTH = 190;
// Room left of the set-size bars for their value labels.
const SET_LEFT = 40;
const MATRIX_LEFT = SET_LEFT + SET_WIDTH + 12 + LABEL_WIDTH;
const BAR_TOP = 16;
const BAR_HEIGHT = 170;
const ROW_HEIGHT = 26;
const MATRIX_TOP = BAR_TOP + BAR_HEIGHT + 10;
const MATRIX_HEIGHT = ROW_HEIGHT * LAB_INDICATORS.length;
const CHART_HEIGHT = MATRIX_TOP + MATRIX_HEIGHT + 12;

function buildUpsetOption(
  colors: LabChartColors,
  selectedId: string | null,
): EChartsOption {
  const columns = INTERSECTIONS.map(intersectionId);
  const labels = LAB_INDICATORS.map(indicatorLabel);
  const isSelected = (id: string) => id === selectedId;
  const connectors = INTERSECTIONS.filter(
    (item) => item.indicators.length > 1,
  ).map((item) => {
    const column = intersectionId(item);
    const rows = item.indicators.map((key) => LAB_INDICATORS.indexOf(key));
    return {
      type: "line" as const,
      xAxisIndex: 1,
      yAxisIndex: 1,
      silent: true,
      showSymbol: false,
      tooltip: { show: false },
      lineStyle: {
        color: isSelected(column) ? colors.blue : colors.ink2,
        width: 2,
      },
      data: [
        [column, labels[Math.min(...rows)]],
        [column, labels[Math.max(...rows)]],
      ],
    };
  });

  return {
    animation: false,
    textStyle: { fontFamily: "inherit" },
    tooltip: {
      trigger: "item",
      backgroundColor: colors.surface,
      borderColor: colors.faint,
      textStyle: { color: colors.ink, fontSize: 12 },
      formatter: (params) => {
        if (Array.isArray(params)) return "";
        const intersection = INTERSECTIONS.find(
          (item) => intersectionId(item) === params.name,
        );
        if (intersection) {
          return m.lab_combos_tooltip_exact({
            combination: combinationLabel(intersection.indicators),
            count: formatNumber(intersection.contractIds.length),
          });
        }
        const index = LAB_INDICATORS.findIndex(
          (key) => `${SET_PREFIX}${key}` === params.name,
        );
        const key = LAB_INDICATORS[index];
        return key
          ? m.lab_combos_tooltip_set({
              indicator: indicatorLabel(key),
              count: formatNumber(SET_SIZES[index]),
            })
          : "";
      },
    },
    grid: [
      { left: MATRIX_LEFT, right: 16, top: BAR_TOP, height: BAR_HEIGHT },
      { left: MATRIX_LEFT, right: 16, top: MATRIX_TOP, height: MATRIX_HEIGHT },
      {
        left: SET_LEFT,
        width: SET_WIDTH,
        top: MATRIX_TOP,
        height: MATRIX_HEIGHT,
      },
    ],
    xAxis: [
      {
        gridIndex: 0,
        type: "category",
        data: columns,
        axisLabel: { show: false },
        axisTick: { show: false },
        axisLine: { lineStyle: { color: colors.muted } },
      },
      {
        gridIndex: 1,
        type: "category",
        data: columns,
        axisLabel: { show: false },
        axisTick: { show: false },
        axisLine: { show: false },
      },
      {
        gridIndex: 2,
        type: "value",
        inverse: true,
        axisLabel: { show: false },
        splitLine: { show: false },
      },
    ],
    yAxis: [
      {
        gridIndex: 0,
        type: "value",
        name: m.lab_combos_axis_contracts(),
        nameTextStyle: { color: colors.ink2, fontSize: 11, align: "right" },
        axisLabel: { color: colors.ink2, fontSize: 11 },
        splitLine: { lineStyle: { color: colors.faint } },
      },
      {
        gridIndex: 1,
        type: "category",
        data: labels,
        inverse: true,
        axisTick: { show: false },
        axisLine: { show: false },
        axisLabel: {
          color: colors.ink,
          fontSize: 11,
          width: LABEL_WIDTH - 8,
          overflow: "truncate",
        },
      },
      {
        gridIndex: 2,
        type: "category",
        data: labels,
        inverse: true,
        axisLabel: { show: false },
        axisTick: { show: false },
        axisLine: { lineStyle: { color: colors.muted } },
      },
    ],
    series: [
      {
        type: "bar",
        xAxisIndex: 0,
        yAxisIndex: 0,
        barMaxWidth: 18,
        data: INTERSECTIONS.map((item) => {
          const id = intersectionId(item);
          return {
            name: id,
            value: item.contractIds.length,
            itemStyle: {
              color: colors.blue,
              opacity: selectedId === null || isSelected(id) ? 1 : 0.35,
              borderRadius: [4, 4, 0, 0],
            },
            label: {
              show: isSelected(id),
              position: "top",
              color: colors.ink,
              fontSize: 11,
            },
          };
        }),
      },
      ...connectors,
      {
        type: "scatter",
        xAxisIndex: 1,
        yAxisIndex: 1,
        symbolSize: 12,
        z: 5,
        data: INTERSECTIONS.flatMap((item) => {
          const id = intersectionId(item);
          return LAB_INDICATORS.map((key, row) => {
            const member = item.indicators.includes(key);
            return {
              name: id,
              value: [id, labels[row]],
              itemStyle: {
                color: member
                  ? isSelected(id)
                    ? colors.blue
                    : colors.ink2
                  : colors.faint,
              },
            };
          });
        }),
      },
      {
        type: "bar",
        xAxisIndex: 2,
        yAxisIndex: 2,
        barMaxWidth: 14,
        data: LAB_INDICATORS.map((key, index) => ({
          name: `${SET_PREFIX}${key}`,
          value: SET_SIZES[index],
          itemStyle: { color: colors.muted, borderRadius: [4, 0, 0, 4] },
        })),
        label: {
          show: true,
          position: "left",
          color: colors.ink2,
          fontSize: 10,
        },
      },
    ],
  };
}

export function CombinationsPage() {
  // Subscribes to locale changes; chart options embed localized labels.
  useLocale();
  const dark = useIsDark();
  const [selectedId, setSelectedId] = useState<string>(DEFAULT_INTERSECTION);
  const option = buildUpsetOption(labChartColors(dark), selectedId);
  const selected = INTERSECTIONS.find(
    (item) => intersectionId(item) === selectedId,
  );
  const selectIntersection = (name: string) => {
    if (INTERSECTIONS.some((item) => intersectionId(item) === name)) {
      setSelectedId(name);
    }
  };

  return (
    <LabMethodPage code="M4">
      <LabIntro>
        {m.lab_combos_intro({ count: formatNumber(MEMBERSHIP.length) })}
      </LabIntro>

      <Card className="min-w-0">
        <CardHeader>
          <CardTitle>{m.lab_combos_chart_title()}</CardTitle>
          <CardDescription>
            {m.lab_combos_chart_hint()}{" "}
            {m.lab_combos_no_flag({
              count: formatNumber(UNFLAGGED),
              total: formatNumber(MEMBERSHIP.length),
            })}
          </CardDescription>
        </CardHeader>
        <CardContent className="overflow-x-auto">
          <div className="min-w-[880px]">
            <LabChart
              option={option}
              height={CHART_HEIGHT}
              label={m.lab_combos_chart_label()}
              onItemClick={selectIntersection}
            />
          </div>
        </CardContent>
      </Card>

      <div className="grid min-w-0 gap-4 xl:grid-cols-[3fr_2fr]">
        <Card className="min-w-0">
          <CardHeader>
            <CardTitle>{m.lab_combos_table_title()}</CardTitle>
          </CardHeader>
          <CardContent className="max-h-[28rem] overflow-auto">
            <IntersectionTable
              selectedId={selectedId}
              onSelect={setSelectedId}
            />
          </CardContent>
        </Card>
        <SelectedIntersection intersection={selected} />
      </div>

      <PairLiftTable />

      <LabFooter>
        <ReadingRules
          items={[
            m.lab_combos_rule_1(),
            m.lab_combos_rule_2(),
            m.lab_combos_rule_3(),
          ]}
        />
        <BackendRequirements
          items={[
            {
              field:
                "contract_indicator_membership { contract_id, indicator_ids[] }",
              note: m.lab_combos_backend_membership(),
            },
            {
              field: "population { definition, contract_count, filters }",
              note: m.lab_combos_backend_population(),
            },
            {
              field:
                "evidence_link { indicator_id, source_unit, evidence_record_ids[] }",
              note: m.lab_combos_backend_evidence(),
            },
            {
              field: "combination -> contract_ids (paginated, same filters)",
              note: m.lab_combos_backend_page(),
            },
          ]}
        />
      </LabFooter>
    </LabMethodPage>
  );
}

function liftLabel(value: number | null) {
  return value === null ? m.lab_combos_unavailable() : formatFixed(value, 2);
}

function IntersectionTable({
  selectedId,
  onSelect,
}: {
  selectedId: string;
  onSelect: (id: string) => void;
}) {
  return (
    <Table className="min-w-[560px]">
      <TableHeader>
        <TableRow>
          <TableHead>{m.lab_combos_col_combination()}</TableHead>
          <TableHead className="text-right">
            {m.lab_combos_col_exact()}
          </TableHead>
          <TableHead className="text-right">
            {m.lab_combos_col_inclusive()}
          </TableHead>
          <TableHead className="text-right">
            {m.lab_combos_col_lift()}
          </TableHead>
        </TableRow>
      </TableHeader>
      <TableBody>
        {INTERSECTIONS.map((item) => {
          const id = intersectionId(item);
          const selected = id === selectedId;
          return (
            <TableRow key={id} data-state={selected ? "selected" : undefined}>
              <TableCell className="whitespace-normal">
                <button
                  type="button"
                  aria-pressed={selected}
                  onClick={() => onSelect(id)}
                  className={cn(
                    "rounded-md px-1 text-left text-sm focus-visible:ring-[3px] focus-visible:ring-ring/50 focus-visible:outline-none",
                    selected && "font-semibold",
                  )}
                >
                  {combinationLabel(item.indicators)}
                </button>
              </TableCell>
              <TableCell className="text-right tabular-nums">
                {formatNumber(item.contractIds.length)}
              </TableCell>
              <TableCell className="text-right tabular-nums">
                {formatNumber(inclusiveCount(MEMBERSHIP, item.indicators))}
              </TableCell>
              <TableCell className="text-right tabular-nums">
                {liftLabel(lift(MEMBERSHIP, item.indicators))}
              </TableCell>
            </TableRow>
          );
        })}
      </TableBody>
    </Table>
  );
}

function SelectedIntersection({
  intersection,
}: {
  intersection: Intersection<LabIndicator> | undefined;
}) {
  if (!intersection) {
    return (
      <Card className="min-w-0">
        <CardContent className="text-sm text-muted-foreground">
          {m.lab_combos_none_selected()}
        </CardContent>
      </Card>
    );
  }
  const liftValue = lift(MEMBERSHIP, intersection.indicators);
  const examples = intersection.contractIds.slice(0, EXAMPLE_LIMIT);
  return (
    <Card className="min-w-0" aria-live="polite">
      <CardHeader>
        <CardTitle>{m.lab_combos_selected_title()}</CardTitle>
        <CardDescription>
          {combinationLabel(intersection.indicators)}
        </CardDescription>
      </CardHeader>
      <CardContent className="space-y-4 text-sm">
        <dl className="grid grid-cols-[auto_1fr] gap-x-4 gap-y-1">
          <dt className="text-muted-foreground">{m.lab_combos_col_exact()}</dt>
          <dd className="tabular-nums">
            {formatNumber(intersection.contractIds.length)}
          </dd>
          <dt className="text-muted-foreground">
            {m.lab_combos_col_inclusive()}
          </dt>
          <dd className="tabular-nums">
            {formatNumber(inclusiveCount(MEMBERSHIP, intersection.indicators))}
          </dd>
          <dt className="text-muted-foreground">{m.lab_combos_col_lift()}</dt>
          <dd className="tabular-nums">
            {liftValue === null
              ? m.lab_combos_lift_single()
              : formatFixed(liftValue, 2)}
          </dd>
        </dl>
        <div className="space-y-2">
          <h3 className="font-medium">
            {m.lab_combos_examples({
              shown: examples.length,
              total: formatNumber(intersection.contractIds.length),
            })}
          </h3>
          <ul className="flex flex-wrap gap-1.5">
            {examples.map((id) => (
              <li key={id}>
                <code className="rounded bg-muted px-1.5 py-0.5 font-mono text-xs">
                  {id}
                </code>
              </li>
            ))}
          </ul>
        </div>
      </CardContent>
    </Card>
  );
}

function PairLiftTable() {
  const total = MEMBERSHIP.length;
  return (
    <Card className="min-w-0">
      <CardHeader>
        <CardTitle>{m.lab_combos_pairs_title()}</CardTitle>
        <CardDescription>{m.lab_combos_pairs_description()}</CardDescription>
      </CardHeader>
      <CardContent className="overflow-x-auto">
        <Table className="min-w-[640px]">
          <TableHeader>
            <TableRow>
              <TableHead>{m.lab_combos_col_pair()}</TableHead>
              <TableHead className="text-right">
                {m.lab_combos_col_support()}
              </TableHead>
              <TableHead className="text-right">
                {m.lab_combos_col_expected()}
              </TableHead>
              <TableHead className="text-right">
                {m.lab_combos_col_lift()}
              </TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {pairs(LAB_INDICATORS).map(([a, b]) => {
              const expected =
                (inclusiveCount(MEMBERSHIP, [a]) *
                  inclusiveCount(MEMBERSHIP, [b])) /
                total;
              return (
                <TableRow key={`${a}+${b}`}>
                  <TableCell className="whitespace-normal">
                    {combinationLabel([a, b])}
                  </TableCell>
                  <TableCell className="text-right tabular-nums">
                    {formatNumber(inclusiveCount(MEMBERSHIP, [a, b]))}
                  </TableCell>
                  <TableCell className="text-right tabular-nums">
                    {formatFixed(expected, 1)}
                  </TableCell>
                  <TableCell className="text-right tabular-nums">
                    {liftLabel(lift(MEMBERSHIP, [a, b]))}
                  </TableCell>
                </TableRow>
              );
            })}
          </TableBody>
        </Table>
      </CardContent>
    </Card>
  );
}
