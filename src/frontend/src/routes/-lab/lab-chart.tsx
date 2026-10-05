import type { ECharts, EChartsOption } from "echarts";
import { ScatterChart } from "echarts/charts";
import { use as registerECharts } from "echarts/core";
import { useEffect, useRef, useState } from "react";
import { init } from "@/components/visualization/page/echarts-runtime";

// The shared runtime registers bar and line charts only. The funnel and the
// UpSet dot matrix also need scatter marks; registration is global and
// idempotent, so the lab adds it here without changing the shared runtime.
registerECharts([ScatterChart]);

/** Reference palette slots and neutral roles, light and dark. */
export function labChartColors(dark: boolean) {
  return {
    blue: dark ? "#3987e5" : "#2a78d6",
    orange: dark ? "#d95926" : "#eb6834",
    ink: dark ? "#ffffff" : "#0b0b0b",
    ink2: dark ? "#c3c2b7" : "#52514e",
    muted: dark ? "#6b6a64" : "#a3a29c",
    faint: dark ? "#3a3a37" : "#e4e3de",
    surface: dark ? "#1a1a19" : "#ffffff",
  };
}

export type LabChartColors = ReturnType<typeof labChartColors>;

/** Tracks the `dark` class that the theme toggle sets on <html>. */
export function useIsDark() {
  const [dark, setDark] = useState(false);
  useEffect(() => {
    const root = document.documentElement;
    const update = () => setDark(root.classList.contains("dark"));
    update();
    const observer = new MutationObserver(update);
    observer.observe(root, { attributes: true, attributeFilter: ["class"] });
    return () => observer.disconnect();
  }, []);
  return dark;
}

type ItemEvent = { name?: string };

/**
 * ECharts canvas with item hover and click callbacks keyed by data item name.
 * The canvas is exposed as one image with a text alternative; keyboard
 * selection lives in the linked HTML table next to every lab chart.
 */
export function LabChart({
  option,
  height,
  label,
  onItemHover,
  onItemClick,
}: {
  option: EChartsOption;
  height: number;
  label: string;
  onItemHover?: (name: string | null) => void;
  onItemClick?: (name: string) => void;
}) {
  const ref = useRef<HTMLDivElement>(null);
  const chartRef = useRef<ECharts | null>(null);
  const handlers = useRef({ onItemHover, onItemClick });
  useEffect(() => {
    handlers.current = { onItemHover, onItemClick };
  });

  useEffect(() => {
    if (!ref.current) return;
    const chart = init(ref.current, undefined, { renderer: "canvas" });
    chartRef.current = chart;
    chart.on("mouseover", (params: ItemEvent) => {
      if (params.name) handlers.current.onItemHover?.(params.name);
    });
    chart.on("mouseout", () => handlers.current.onItemHover?.(null));
    chart.on("click", (params: ItemEvent) => {
      if (params.name) handlers.current.onItemClick?.(params.name);
    });
    const observer = new ResizeObserver(() => chart.resize());
    observer.observe(ref.current);
    return () => {
      observer.disconnect();
      chart.dispose();
      chartRef.current = null;
    };
  }, []);

  useEffect(() => {
    chartRef.current?.setOption(option, true);
  }, [option]);

  return (
    <div
      ref={ref}
      role="img"
      aria-label={label}
      className="w-full"
      style={{ height }}
    />
  );
}
