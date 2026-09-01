import type { ECharts, EChartsOption } from "echarts";
import type { TrendingUp } from "lucide-react";
import type { CSSProperties, ReactNode } from "react";
import { Link } from "@tanstack/react-router";
import { AlertTriangle, ArrowRight } from "lucide-react";
import { useEffect, useRef, useState } from "react";
import {
  applyLegendSelection,
  getLegendItems,
  WrappedChartLegend,
} from "@/components/charts/wrapped-chart-legend";
import { Button } from "@/components/ui/button";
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
  ItemMedia,
  ItemTitle,
} from "@/components/ui/item";
import { Label } from "@/components/ui/label";
import { Skeleton } from "@/components/ui/skeleton";
import { Switch } from "@/components/ui/switch";
import { Tabs, TabsList, TabsTrigger } from "@/components/ui/tabs";
import { formatNumber } from "@/lib/formatters";
import type {
  IndicatorType,
  TopIndicatorYearStat,
  VisualizationCopy,
} from "./visualization-model";
import { init } from "./echarts-runtime";
import { generateDistinctColor } from "./visualization-model";

const EMPTY_DEFAULT_HIDDEN_NAMES: readonly string[] = [];

export function SectionTitle({
  icon: Icon,
  title,
}: {
  icon: typeof TrendingUp;
  title: string;
}) {
  return (
    <div className="flex items-center gap-2">
      <Icon className="h-5 w-5 text-primary" />
      <h2 className="text-lg font-semibold">{title}</h2>
    </div>
  );
}

export function ActionSummaryCard({
  icon: Icon,
  title,
  description,
  meta,
  action,
}: {
  icon: typeof TrendingUp;
  title: string;
  description: string;
  meta: string;
  action?: ReactNode;
}) {
  return (
    <Card size="sm">
      <CardHeader>
        <Item size="sm" className="p-0">
          <ItemMedia variant="icon">
            <Icon />
          </ItemMedia>
          <ItemContent>
            <ItemTitle>{title}</ItemTitle>
            <ItemDescription>{description}</ItemDescription>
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

export function IndicatorActionCard({
  stat,
  title,
  fallback,
  copy,
}: {
  stat: TopIndicatorYearStat | undefined;
  title: string;
  fallback: string;
  copy: VisualizationCopy;
}) {
  return (
    <ActionSummaryCard
      icon={AlertTriangle}
      title={title}
      description={
        stat
          ? copy.indicatorStatDescription(
              stat.label,
              formatNumber(stat.count),
              stat.year,
            )
          : fallback
      }
      meta={stat ? copy.indicatorActionMeta : copy.indicatorLoadingMeta}
      action={
        stat ? (
          <Button asChild size="sm" variant="outline">
            <Link to={stat.route} search={{ year: stat.year }}>
              {copy.goToIndicator}
              <ArrowRight data-icon="inline-end" />
            </Link>
          </Button>
        ) : null
      }
    />
  );
}

export function IndicatorTabs({
  value,
  onChange,
  copy,
}: {
  value: IndicatorType;
  onChange: (value: IndicatorType) => void;
  copy: VisualizationCopy;
}) {
  return (
    <div className="max-w-full overflow-x-auto pb-1">
      <Tabs
        value={value}
        onValueChange={(next) => onChange(next as IndicatorType)}
      >
        <TabsList className="h-9 w-max">
          {(Object.entries(copy.tabs) as [IndicatorType, string][]).map(
            ([tab, label]) => (
              <TabsTrigger key={tab} value={tab} className="px-3 text-xs">
                {label}
              </TabsTrigger>
            ),
          )}
        </TabsList>
      </Tabs>
    </div>
  );
}

export function LabeledSwitch({
  id,
  checked,
  onCheckedChange,
  label,
}: {
  id: string;
  checked: boolean;
  onCheckedChange: (checked: boolean) => void;
  label: string;
}) {
  return (
    <div className="flex items-center gap-2">
      <Switch id={id} checked={checked} onCheckedChange={onCheckedChange} />
      <Label htmlFor={id} className="cursor-pointer text-sm">
        {label}
      </Label>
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
}: {
  title: string;
  description: string;
  option: EChartsOption;
  height: string;
  loading?: boolean;
  defaultHiddenNames?: readonly string[];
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
          <LegendAwareChart
            option={option}
            className="w-full"
            style={{ height }}
            defaultHiddenNames={defaultHiddenNames}
          />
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
  className,
  style,
  defaultHiddenNames = EMPTY_DEFAULT_HIDDEN_NAMES,
}: {
  option: EChartsOption;
  className?: string;
  style?: CSSProperties;
  defaultHiddenNames?: readonly string[];
}) {
  const legendItems = getLegendItems(option, (index) =>
    generateDistinctColor(index, 12),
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
        option={applyLegendSelection(option, hiddenNames)}
        className={className}
        style={style}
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

function EChart({
  option,
  className,
  style,
}: {
  option: EChartsOption;
  className?: string;
  style?: CSSProperties;
}) {
  const ref = useRef<HTMLDivElement>(null);
  const chartRef = useRef<ECharts | null>(null);

  useEffect(() => {
    if (!ref.current) return;
    if (!chartRef.current) {
      chartRef.current = init(ref.current, undefined, {
        renderer: "canvas",
      });
    }
    chartRef.current.setOption(option, true);
  }, [option]);

  useEffect(() => {
    const observer = new ResizeObserver(() => chartRef.current?.resize());
    if (ref.current) observer.observe(ref.current);
    return () => {
      observer.disconnect();
      chartRef.current?.dispose();
      chartRef.current = null;
    };
  }, []);

  return <div ref={ref} className={className} style={style} />;
}
