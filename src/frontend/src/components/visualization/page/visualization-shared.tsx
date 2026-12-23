import type { ECharts, EChartsOption } from "echarts";
import type { CSSProperties, ReactNode } from "react";
import { useEffect, useMemo, useRef, useState } from "react";
import {
  ChartValuesTable,
  getChartValues,
} from "@/components/charts/chart-values-table";
import {
  applyLegendSelection,
  getLegendItems,
  WrappedChartLegend,
} from "@/components/charts/wrapped-chart-legend";
import {
  Card,
  CardAction,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import {
  Item,
  ItemActions,
  ItemContent,
  ItemDescription,
  ItemTitle,
} from "@/components/ui/item";
import { Skeleton } from "@/components/ui/skeleton";
import { Tabs, TabsList, TabsTrigger } from "@/components/ui/tabs";
import { formatNumber } from "@/lib/formatters";
import { prefersReducedMotion } from "@/lib/motion";
import type { IndicatorFamily } from "@/lib/product-catalog";
import { m } from "@/paraglide/messages.js";
import type { VisualizationCopy } from "./visualization-model";
import { init } from "./echarts-runtime";
import { categoricalColor } from "./visualization-model";

const EMPTY_DEFAULT_HIDDEN_NAMES: readonly string[] = [];

export function ActionSummaryCard({
  title,
  description,
  meta,
  action,
}: {
  title: string;
  description: string;
  meta: string;
  action?: ReactNode;
}) {
  return (
    <Card size="sm">
      <CardHeader>
        <Item size="sm" className="p-0">
          <ItemContent>
            <ItemTitle>{title}</ItemTitle>
            <ItemDescription className="line-clamp-none">
              {description}
            </ItemDescription>
          </ItemContent>
          {action ? (
            <ItemActions>
              <CardAction>{action}</CardAction>
            </ItemActions>
          ) : null}
        </Item>
      </CardHeader>
      <CardContent className="pt-0">
        <p className="text-xs text-muted-foreground">{meta}</p>
      </CardContent>
    </Card>
  );
}

export function IndicatorTabs({
  value,
  onChange,
  copy,
}: {
  value: IndicatorFamily;
  onChange: (value: IndicatorFamily) => void;
  copy: VisualizationCopy;
}) {
  return (
    <div className="max-w-full overflow-x-auto pb-1">
      <Tabs
        value={value}
        onValueChange={(next) => onChange(next as IndicatorFamily)}
      >
        <TabsList className="w-max">
          {(Object.entries(copy.tabs) as [IndicatorFamily, string][]).map(
            ([tab, label]) => (
              <TabsTrigger key={tab} value={tab}>
                {label}
              </TabsTrigger>
            ),
          )}
        </TabsList>
      </Tabs>
    </div>
  );
}

export function ChartCard({
  title,
  description,
  option,
  height,
  loading,
  defaultHiddenNames,
  formatValue = formatNumber,
}: {
  title: string;
  description: string;
  option: EChartsOption;
  height: string;
  loading?: boolean;
  defaultHiddenNames?: readonly string[];
  /** How the table of the values, one row per year, writes a value. */
  formatValue?: (value: number) => string;
}) {
  return (
    <Card>
      <CardHeader className="pb-2">
        <CardTitle>{title}</CardTitle>
        <CardDescription>{description}</CardDescription>
      </CardHeader>
      <CardContent>
        {loading ? (
          <ChartSkeleton height={height} />
        ) : (
          <>
            <LegendAwareChart
              option={option}
              ariaLabel={`${title}. ${description}`}
              className="w-full"
              style={{ height }}
              defaultHiddenNames={defaultHiddenNames}
            />
            <ChartValuesTable
              categoryLabel={m.visualization_year_label()}
              values={getChartValues(option, formatValue)}
            />
          </>
        )}
      </CardContent>
    </Card>
  );
}

export function MetricCardSkeleton() {
  return (
    <Card size="sm">
      <CardContent className="space-y-3 py-0">
        <Skeleton className="h-4 w-28 rounded-md" />
        <Skeleton className="h-9 w-44 max-w-full rounded-md" />
      </CardContent>
    </Card>
  );
}

function ChartSkeleton({ height }: { height: string }) {
  return (
    <div
      className="flex w-full flex-col rounded-lg px-1 py-3"
      style={{ height }}
    >
      <div className="flex flex-wrap gap-2 px-1">
        {Array.from({ length: 3 }).map((_, index) => (
          <div
            key={index}
            className="flex h-8 items-center gap-2 rounded-full border bg-background/40 px-3"
          >
            <Skeleton className="size-2.5 rounded-full" />
            <Skeleton className="h-3 w-20 rounded-md" />
          </div>
        ))}
      </div>
      <div className="relative mt-8 min-h-0 flex-1 overflow-hidden">
        <div className="absolute inset-x-10 inset-y-4 flex flex-col justify-between">
          {Array.from({ length: 5 }).map((_, index) => (
            <Skeleton
              key={index}
              className="h-px w-full rounded-none bg-border/70"
            />
          ))}
        </div>
        <div className="absolute inset-x-12 top-10 bottom-7 flex items-end justify-between gap-3">
          {[62, 78, 72, 58, 82, 70, 54, 46, 88].map((heightPercent, index) => (
            <Skeleton
              key={index}
              className="w-full max-w-5 rounded-t-sm rounded-b-none"
              style={{ height: `${heightPercent}%` }}
            />
          ))}
        </div>
        <div className="absolute inset-x-12 bottom-0 flex justify-between gap-3">
          {Array.from({ length: 9 }).map((_, index) => (
            <Skeleton key={index} className="h-3 w-8 rounded-md" />
          ))}
        </div>
      </div>
    </div>
  );
}

export function LegendAwareChart({
  option,
  ariaLabel,
  className,
  style,
  defaultHiddenNames = EMPTY_DEFAULT_HIDDEN_NAMES,
}: {
  option: EChartsOption;
  ariaLabel: string;
  className?: string;
  style?: CSSProperties;
  defaultHiddenNames?: readonly string[];
}) {
  const legendItems = useMemo(
    () => getLegendItems(option, categoricalColor),
    [option],
  );
  const [hiddenNames, setHiddenNames] = useState<Set<string>>(new Set());
  const appliedDefaultHiddenNames = useRef<Set<string>>(new Set());

  useEffect(() => {
    const names = new Set(legendItems.map((item) => item.name));
    const defaultsToHide = legendItems
      .map((item) => item.name)
      .filter(
        (name) =>
          isDefaultHiddenLegendName(name, defaultHiddenNames) &&
          !appliedDefaultHiddenNames.current.has(name),
      );
    defaultsToHide.forEach((name) =>
      appliedDefaultHiddenNames.current.add(name),
    );

    setHiddenNames((prev) => {
      const next = new Set(Array.from(prev).filter((name) => names.has(name)));
      defaultsToHide.forEach((name) => next.add(name));
      if (
        next.size === prev.size &&
        Array.from(next).every((name) => prev.has(name))
      ) {
        return prev;
      }
      return next;
    });
  }, [defaultHiddenNames, legendItems]);

  const appliedOption = useMemo(
    () => applyLegendSelection(option, hiddenNames),
    [option, hiddenNames],
  );

  return (
    <>
      {legendItems.length > 0 ? (
        <WrappedChartLegend
          items={legendItems}
          hiddenNames={hiddenNames}
          onToggle={(name) => {
            setHiddenNames((prev) => {
              const next = new Set(prev);
              if (next.has(name)) {
                next.delete(name);
              } else {
                next.add(name);
              }
              return next;
            });
          }}
        />
      ) : null}
      <EChart
        option={appliedOption}
        className={className}
        style={style}
        ariaLabel={ariaLabel}
      />
    </>
  );
}

function isDefaultHiddenLegendName(
  name: string,
  defaultHiddenNames: readonly string[],
) {
  const normalizedName = normalizeLegendName(name);
  return defaultHiddenNames.some(
    (defaultName) => normalizeLegendName(defaultName) === normalizedName,
  );
}

function normalizeLegendName(name: string) {
  return name.trim().toLowerCase();
}

/** The category (x-axis year or y-axis region) of a clicked chart mark. */
export type ChartCategoryClick = { name: string };

/** Canvas text cannot use CSS variables, so the theme tokens are read here. */
function readChartTheme() {
  const tokens = getComputedStyle(document.documentElement);
  const ink = tokens.getPropertyValue("--muted-foreground").trim();
  const grid = tokens.getPropertyValue("--border").trim();
  const axis = {
    axisLine: { lineStyle: { color: ink } },
    axisLabel: { color: ink },
    nameTextStyle: { color: ink },
    splitLine: { lineStyle: { color: grid } },
  };
  return {
    categoryAxis: axis,
    valueAxis: axis,
    logAxis: axis,
    scatter: { label: { color: ink } },
  };
}

export function EChart({
  option,
  className,
  style,
  onCategoryClick,
  ariaLabel,
}: {
  option: EChartsOption;
  className?: string;
  style?: CSSProperties;
  onCategoryClick?: (click: ChartCategoryClick) => void;
  ariaLabel: string;
}) {
  const ref = useRef<HTMLDivElement>(null);
  const chartRef = useRef<ECharts | null>(null);
  const onCategoryClickRef = useRef(onCategoryClick);

  useEffect(() => {
    onCategoryClickRef.current = onCategoryClick;
  }, [onCategoryClick]);

  useEffect(() => {
    if (!ref.current) return;
    if (!chartRef.current) {
      chartRef.current = init(ref.current, readChartTheme(), {
        renderer: "canvas",
      });
      // Mark clicks are a pointer shortcut; every chart that uses them also
      // renders an equivalent keyboard-reachable control.
      chartRef.current.on("click", (params) => {
        if (typeof params.name === "string" && params.name !== "") {
          onCategoryClickRef.current?.({ name: params.name });
        }
      });
    }
    chartRef.current.setOption(
      { ...option, animation: !prefersReducedMotion() },
      true,
    );
  }, [option]);

  useEffect(() => {
    const observer = new ResizeObserver(() => chartRef.current?.resize());
    if (ref.current) observer.observe(ref.current);
    // The theme toggle switches a class on the root element.
    const themeObserver = new MutationObserver(() =>
      chartRef.current?.setTheme(readChartTheme()),
    );
    themeObserver.observe(document.documentElement, {
      attributeFilter: ["class"],
    });
    return () => {
      observer.disconnect();
      themeObserver.disconnect();
      chartRef.current?.dispose();
      chartRef.current = null;
    };
  }, []);

  return (
    <div
      ref={ref}
      className={className}
      style={style}
      role="img"
      aria-label={ariaLabel}
    />
  );
}
