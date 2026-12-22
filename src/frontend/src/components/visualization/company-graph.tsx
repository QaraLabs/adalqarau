import { GraphType } from "@proto/visualization/v1/visualization_pb";
import { Link } from "@tanstack/react-router";
import { ExternalLink, RotateCcw, ZoomIn } from "lucide-react";
import {
  forwardRef,
  useCallback,
  useEffect,
  useImperativeHandle,
  useMemo,
  useRef,
  useState,
} from "react";
import { ErrorState } from "@/components/data-state";
import { Alert, AlertDescription, AlertTitle } from "@/components/ui/alert";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardHeader } from "@/components/ui/card";
import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
import { Input } from "@/components/ui/input";
import {
  Item,
  ItemActions,
  ItemContent,
  ItemDescription,
  ItemTitle,
} from "@/components/ui/item";
import { Label } from "@/components/ui/label";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import { Skeleton } from "@/components/ui/skeleton";
import { useCompanyGraph, useIndicatorsByYear } from "@/lib/api/visualization";
import { formatNumber } from "@/lib/formatters";
import {
  getLatestAvailableYear,
  getSortedYearsDesc,
} from "@/lib/indicator-filters";
import { m } from "@/paraglide/messages.js";
import type {
  GraphEdgeInput,
  GraphNodeInput,
  LinkDatum,
  NodeDatum,
} from "./graph-model";
import { CompanyGraphTables } from "./company-graph-tables";
import {
  buildGraphModel,
  hasPosition,
  hasResolvedEndpoints,
} from "./graph-model";
import { useForceGraphSimulation } from "./use-force-graph-simulation";
import { fitBounds, hitTest, worldToScreen, zoomAroundPoint } from "./viewport";

interface TooltipState {
  x: number;
  y: number;
  node: NodeDatum;
}

interface GraphCanvasHandle {
  fit: () => void;
  focusNode: (id: string) => void;
  zoomIn: () => void;
  zoomOut: () => void;
  resetView: () => void;
}

function getCompanyGraphCopy() {
  return {
    graphTitle: m.company_graph_title(),
    graphDescription: m.company_graph_description(),
    nodesEdges: (nodes: number, edges: number) =>
      m.company_graph_nodes_edges({ nodes, edges }),
    graphType: m.company_graph_type(),
    partnership: m.company_graph_partnership(),
    jointBidders: m.company_graph_joint_bidders(),
    year: m.company_graph_year(),
    companyFocus: m.company_graph_company_focus(),
    companyBin: m.company_graph_company_bin(),
    show: m.company_graph_show(),
    reset: m.company_graph_reset(),
    stableThreshold: m.company_graph_stable_threshold(),
    thresholdDescription: m.company_graph_threshold_description(),
    truncatedWarning: m.company_graph_truncated_warning(),
    clear: m.company_graph_clear(),
    noCompanyFilter: m.company_graph_no_company_filter(),
    searchPlaceholder: m.company_graph_search_placeholder(),
    fit: m.company_graph_fit(),
    resetView: m.company_graph_reset_view(),
    empty: m.company_graph_empty(),
    loadError: m.company_graph_load_error(),
    customerContracts: m.company_graph_customer_contracts(),
    supplierContracts: m.company_graph_supplier_contracts(),
    uniquePartners: m.company_graph_unique_partners(),
    totalContracts: m.company_graph_total_contracts(),
    showNetwork: m.company_graph_show_network(),
    companyProfile: m.company_graph_company_profile(),
    bin: m.company_graph_bin(),
    links: m.company_graph_links(),
    contracts: m.company_graph_contracts(),
  };
}

const NODE_COLORS: Record<string, string> = {
  customer: "#2a78d6",
  supplier: "#d95926",
  both: "#199e70",
};
const MIN_COMPANY_GRAPH_EDGE_COUNT = 10;

function getNodeTypeLabel(nodeType: string) {
  if (nodeType === "customer") return m.company_graph_customer();
  if (nodeType === "supplier") return m.company_graph_supplier();
  return m.company_graph_both();
}

function getNodeColor(nodeType: string) {
  return NODE_COLORS[nodeType] ?? "#8a8986";
}

function getNodeRadius(value: number) {
  return Math.min(Math.max(Math.sqrt(value + 1) * 0.18, 2.5), 9);
}

function getCompanyGraphYears(
  indicators:
    | Array<{
        indicator: string;
        years: Array<{ year: number; count: bigint | number | string }>;
      }>
    | undefined,
  graphType: GraphType,
) {
  const indicatorKey =
    graphType === GraphType.JOINT_BIDDERS
      ? "JOINT_BIDDERS"
      : "PARTNERSHIP_INTENSITY";

  const indicator = indicators?.find((item) => item.indicator === indicatorKey);
  return getSortedYearsDesc(
    indicator?.years
      .filter((item) => Number(item.count) > MIN_COMPANY_GRAPH_EDGE_COUNT)
      .map((item) => item.year),
  );
}

export function CompanyGraphSection() {
  const copy = getCompanyGraphCopy();
  const { data: indicatorsByYear } = useIndicatorsByYear();

  const [graphType, setGraphType] = useState(GraphType.PARTNERSHIP);
  const years = useMemo(
    () => getCompanyGraphYears(indicatorsByYear?.indicators, graphType),
    [graphType, indicatorsByYear?.indicators],
  );
  const defaultYear = getLatestAvailableYear(years);
  const [year, setYear] = useState<number | undefined>();
  const [focusBinInput, setFocusBinInput] = useState("");
  const [focusBin, setFocusBin] = useState<string>();
  const [searchQuery, setSearchQuery] = useState("");
  const [selectedNode, setSelectedNode] = useState<NodeDatum | null>(null);
  // The dialog has no trigger of its own to give the focus back to.
  const dialogOpenerRef = useRef<Element | null>(null);
  const graphRef = useRef<GraphCanvasHandle | null>(null);

  const { data, isError, isLoading, refetch } = useCompanyGraph({
    graphType,
    year,
    focusBin,
  });

  const nodes = data?.nodes ?? [];
  const edges = data?.edges ?? [];
  const meta = data?.metadata;
  const isTruncated = meta?.truncated === true;

  useEffect(() => {
    if (defaultYear != null && year == null) {
      setYear(defaultYear);
    }
  }, [defaultYear, year]);

  useEffect(() => {
    if (year != null && years.length > 0 && !years.includes(year)) {
      setYear(defaultYear);
    }
  }, [defaultYear, year, years]);

  const searchResults =
    searchQuery.trim().length < 3
      ? []
      : nodes
          .filter((node) => {
            const query = searchQuery.trim().toLowerCase();
            return (
              node.id.toLowerCase().includes(query) ||
              node.name.toLowerCase().includes(query)
            );
          })
          .slice(0, 8);

  const handleApplyFocus = () => {
    const trimmed = focusBinInput.trim();
    if (!trimmed) return;
    setFocusBin(trimmed);
    setFocusBinInput("");
  };

  const handleReset = () => {
    setGraphType(GraphType.PARTNERSHIP);
    setYear(defaultYear);
    setFocusBinInput("");
    setFocusBin(undefined);
    setSearchQuery("");
  };

  return (
    <section className="space-y-4">
      <Card>
        <CardHeader>
          <Item size="sm" className="p-0">
            <ItemContent>
              <ItemTitle>{copy.graphTitle}</ItemTitle>
              <ItemDescription>{copy.graphDescription}</ItemDescription>
            </ItemContent>
            {meta ? (
              <ItemActions>
                <Badge variant="secondary">
                  {copy.nodesEdges(
                    Number(meta.returnedNodes),
                    Number(meta.returnedEdges),
                  )}
                </Badge>
              </ItemActions>
            ) : null}
          </Item>
        </CardHeader>

        <CardContent className="space-y-4">
          <div className="grid gap-4 lg:grid-cols-[180px_140px_minmax(0,1fr)_auto]">
            <div className="space-y-2">
              <Label htmlFor="company-graph-type" className="text-xs">
                {copy.graphType}
              </Label>
              <Select
                value={String(graphType)}
                onValueChange={(value) => setGraphType(Number(value))}
              >
                <SelectTrigger id="company-graph-type">
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value={String(GraphType.PARTNERSHIP)}>
                    {copy.partnership}
                  </SelectItem>
                  <SelectItem value={String(GraphType.JOINT_BIDDERS)}>
                    {copy.jointBidders}
                  </SelectItem>
                </SelectContent>
              </Select>
            </div>

            <div className="space-y-2">
              <Label htmlFor="company-graph-year" className="text-xs">
                {copy.year}
              </Label>
              <Select
                value={year != null ? String(year) : undefined}
                onValueChange={(value) => setYear(Number(value))}
                disabled={years.length === 0}
              >
                <SelectTrigger id="company-graph-year">
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  {years.map((item) => (
                    <SelectItem key={item} value={String(item)}>
                      {item}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
            </div>

            <div className="space-y-2">
              <Label htmlFor="company-graph-bin" className="text-xs">
                {copy.companyFocus}
              </Label>
              <div className="flex gap-2">
                <Input
                  id="company-graph-bin"
                  className="font-mono"
                  placeholder={copy.companyBin}
                  value={focusBinInput}
                  onChange={(event) => setFocusBinInput(event.target.value)}
                  onKeyDown={(event) => {
                    if (event.key === "Enter") {
                      event.preventDefault();
                      handleApplyFocus();
                    }
                  }}
                />
                <Button
                  variant="outline"
                  onClick={handleApplyFocus}
                  disabled={!focusBinInput.trim()}
                >
                  {copy.show}
                </Button>
              </div>
            </div>

            <div className="flex items-end">
              <Button variant="ghost" className="px-0" onClick={handleReset}>
                <RotateCcw data-icon="inline-start" />
                {copy.reset}
              </Button>
            </div>
          </div>

          <div className="text-sm text-muted-foreground">
            <span className="font-medium text-foreground">
              {copy.stableThreshold}
            </span>{" "}
            {copy.thresholdDescription}
          </div>

          {isTruncated ? (
            <Alert>
              <AlertTitle>{copy.stableThreshold}</AlertTitle>
              <AlertDescription>{copy.truncatedWarning}</AlertDescription>
            </Alert>
          ) : null}

          <div className="flex flex-wrap items-center justify-between gap-4">
            <div className="flex min-h-9 items-center">
              {focusBin ? (
                <span className="inline-flex items-center gap-2 rounded-full bg-secondary px-3 py-1 font-mono text-xs">
                  {focusBin}
                  <button
                    type="button"
                    onClick={() => setFocusBin(undefined)}
                    className="text-muted-foreground transition-colors hover:text-foreground"
                  >
                    {copy.clear}
                  </button>
                </span>
              ) : (
                <span className="text-sm text-muted-foreground">
                  {copy.noCompanyFilter}
                </span>
              )}
            </div>

            <div className="flex flex-wrap items-center gap-3">
              <div className="relative w-72 max-w-full">
                <Input
                  aria-label={copy.searchPlaceholder}
                  placeholder={copy.searchPlaceholder}
                  value={searchQuery}
                  onChange={(event) => setSearchQuery(event.target.value)}
                />
                {searchResults.length > 0 ? (
                  <div className="absolute z-20 mt-1 w-full rounded-md border bg-popover p-1 shadow-md">
                    {searchResults.map((result) => (
                      <button
                        key={result.id}
                        type="button"
                        className="flex w-full flex-col items-start rounded-sm px-2 py-1.5 text-left text-sm hover:bg-accent"
                        onClick={() => {
                          graphRef.current?.focusNode(result.id);
                          setSearchQuery("");
                        }}
                      >
                        <span className="font-medium">{result.name}</span>
                        <span className="text-xs text-muted-foreground">
                          {result.id}
                        </span>
                      </button>
                    ))}
                  </div>
                ) : null}
              </div>

              <Button variant="outline" onClick={() => graphRef.current?.fit()}>
                <ZoomIn data-icon="inline-start" />
                {copy.fit}
              </Button>
              <Button
                variant="outline"
                onClick={() => graphRef.current?.resetView()}
              >
                <RotateCcw data-icon="inline-start" />
                {copy.resetView}
              </Button>
            </div>
          </div>

          {isLoading ? (
            <div className="space-y-4">
              <Skeleton className="h-10 w-72" />
              <Skeleton className="h-[700px] w-full rounded-md" />
            </div>
          ) : isError ? (
            <div className="space-y-3">
              <ErrorState title={copy.loadError} />
              <Button
                type="button"
                variant="outline"
                onClick={() => void refetch()}
              >
                {m.common_retry()}
              </Button>
            </div>
          ) : nodes.length === 0 ? (
            <div className="flex h-[700px] items-center justify-center text-sm text-muted-foreground">
              {copy.empty}
            </div>
          ) : (
            <GraphCanvas
              ref={graphRef}
              nodes={nodes}
              edges={edges}
              linkWeightLabel={
                graphType === GraphType.JOINT_BIDDERS
                  ? m.public_indicators_joint_tenders()
                  : copy.contracts
              }
              onNodeClick={(node) => {
                dialogOpenerRef.current = document.activeElement;
                setSelectedNode(node);
              }}
            />
          )}
        </CardContent>
      </Card>

      <Dialog
        open={!!selectedNode}
        onOpenChange={(open) => !open && setSelectedNode(null)}
      >
        <DialogContent
          className="max-w-md"
          onCloseAutoFocus={() => {
            const opener = dialogOpenerRef.current;
            if (opener instanceof HTMLElement) opener.focus();
          }}
        >
          <DialogHeader>
            <DialogTitle className="text-base">
              {selectedNode?.name || selectedNode?.id}
            </DialogTitle>
          </DialogHeader>
          {selectedNode ? (
            <div className="space-y-4">
              <div className="flex items-center gap-2">
                <code className="rounded bg-muted px-2 py-0.5 text-sm">
                  {selectedNode.id}
                </code>
                <Badge variant="outline">
                  {getNodeTypeLabel(selectedNode.nodeType)}
                </Badge>
              </div>

              <div className="grid grid-cols-2 gap-3">
                <MetricCard
                  label={copy.customerContracts}
                  value={selectedNode.customerContracts}
                />
                <MetricCard
                  label={copy.supplierContracts}
                  value={selectedNode.supplierContracts}
                />
                <MetricCard
                  label={copy.uniquePartners}
                  value={selectedNode.uniquePartners}
                />
                <MetricCard
                  label={copy.totalContracts}
                  value={selectedNode.value}
                />
              </div>

              <div className="flex gap-2">
                <Button
                  variant="outline"
                  size="sm"
                  className="flex-1"
                  onClick={() => {
                    setFocusBin(selectedNode.id);
                    setSelectedNode(null);
                  }}
                >
                  {copy.showNetwork}
                </Button>
                <Button asChild variant="outline" size="sm" className="flex-1">
                  <Link
                    to="/organizations/$bin"
                    params={{ bin: selectedNode.id }}
                    target="_blank"
                    onClick={() => setSelectedNode(null)}
                  >
                    <ExternalLink data-icon="inline-start" />
                    {copy.companyProfile}
                  </Link>
                </Button>
              </div>
            </div>
          ) : null}
        </DialogContent>
      </Dialog>
    </section>
  );
}

function MetricCard({ label, value }: { label: string; value: number }) {
  return (
    <Card size="sm">
      <CardContent>
        <div className="text-2xl font-bold">{formatNumber(value)}</div>
        <div className="text-xs text-muted-foreground">{label}</div>
      </CardContent>
    </Card>
  );
}

const GraphCanvas = forwardRef<
  GraphCanvasHandle,
  {
    nodes: GraphNodeInput[];
    edges: GraphEdgeInput[];
    linkWeightLabel: string;
    onNodeClick: (node: NodeDatum) => void;
  }
>(function GraphCanvas(
  { nodes: rawNodes, edges: rawEdges, linkWeightLabel, onNodeClick },
  ref,
) {
  const copy = getCompanyGraphCopy();
  const canvasRef = useRef<HTMLCanvasElement>(null);
  const containerRef = useRef<HTMLDivElement>(null);
  const model = useMemo(
    () => buildGraphModel(rawNodes, rawEdges),
    [rawEdges, rawNodes],
  );
  const nodesRef = useRef<NodeDatum[]>(model.nodes);
  const linksRef = useRef<LinkDatum[]>(model.links);
  const transformRef = useRef({ x: 0, y: 0, scale: 1 });
  const [dimensions, setDimensions] = useState({ width: 800, height: 700 });
  const [tooltip, setTooltip] = useState<TooltipState | null>(null);
  const dragStateRef = useRef<{
    active: boolean;
    moved: boolean;
    startX: number;
    startY: number;
  }>({
    active: false,
    moved: false,
    startX: 0,
    startY: 0,
  });

  useEffect(() => {
    nodesRef.current = model.nodes;
    linksRef.current = model.links;
  }, [model]);

  const toScreen = useCallback(
    (x: number, y: number) => worldToScreen({ x, y }, transformRef.current),
    [],
  );

  const draw = useCallback(() => {
    const canvas = canvasRef.current;
    if (!canvas) return;
    const ctx = canvas.getContext("2d");
    if (!ctx) return;

    const dpr = window.devicePixelRatio || 1;
    ctx.clearRect(0, 0, dimensions.width * dpr, dimensions.height * dpr);
    ctx.save();
    ctx.scale(dpr, dpr);
    const isDark = document.documentElement.classList.contains("dark");
    ctx.fillStyle = isDark ? "#020817" : "#f8fafc";
    ctx.fillRect(0, 0, dimensions.width, dimensions.height);

    ctx.globalAlpha = 1;
    for (const link of linksRef.current) {
      if (
        !hasResolvedEndpoints(link) ||
        !hasPosition(link.source) ||
        !hasPosition(link.target)
      ) {
        continue;
      }
      const source = link.source;
      const target = link.target;
      const start = toScreen(source.x, source.y);
      const end = toScreen(target.x, target.y);
      const normalizedWeight = Math.min(Math.max(link.weight / 12, 0.8), 3.8);
      const normalizedOpacity = Math.min(
        Math.max(0.3 + link.percentage / 180, 0.38),
        0.85,
      );
      ctx.beginPath();
      ctx.strokeStyle = isDark
        ? `rgba(241, 245, 249, ${normalizedOpacity})`
        : `rgba(30, 41, 59, ${normalizedOpacity})`;
      ctx.lineWidth = normalizedWeight;
      ctx.moveTo(start.x, start.y);
      ctx.lineTo(end.x, end.y);
      ctx.stroke();
    }

    ctx.globalAlpha = 1;
    for (const node of nodesRef.current) {
      if (node.x == null || node.y == null) continue;
      const point = toScreen(node.x, node.y);
      const radius = getNodeRadius(node.value) * transformRef.current.scale;
      ctx.beginPath();
      ctx.arc(point.x, point.y, Math.max(radius, 2.5), 0, Math.PI * 2);
      ctx.fillStyle = getNodeColor(node.nodeType);
      ctx.fill();
      ctx.strokeStyle = isDark ? "rgba(255,255,255,0.6)" : "rgba(0,0,0,0.25)";
      ctx.lineWidth = 0.4;
      ctx.stroke();
    }

    ctx.restore();
  }, [dimensions, toScreen]);

  const fit = useCallback(() => {
    const nextTransform = fitBounds(nodesRef.current, dimensions);
    if (!nextTransform) return;
    transformRef.current = nextTransform;
    draw();
  }, [dimensions, draw]);

  const focusNode = useCallback(
    (id: string) => {
      const node = nodesRef.current.find((item) => item.id === id);
      if (node?.x == null || node.y == null) return;
      transformRef.current = {
        scale: 3,
        x: dimensions.width / 2 - node.x * 3,
        y: dimensions.height / 2 - node.y * 3,
      };
      draw();
    },
    [dimensions, draw],
  );

  const zoomAtPoint = useCallback(
    (
      factor: number,
      centerX = dimensions.width / 2,
      centerY = dimensions.height / 2,
    ) => {
      transformRef.current = zoomAroundPoint(transformRef.current, factor, {
        x: centerX,
        y: centerY,
      });
      draw();
    },
    [dimensions, draw],
  );

  const zoomIn = useCallback(() => {
    zoomAtPoint(1.2);
  }, [zoomAtPoint]);

  const zoomOut = useCallback(() => {
    zoomAtPoint(1 / 1.2);
  }, [zoomAtPoint]);

  const resetView = useCallback(() => {
    fit();
    setTooltip(null);
  }, [fit, setTooltip]);

  useImperativeHandle(
    ref,
    () => ({ fit, focusNode, zoomIn, zoomOut, resetView }),
    [fit, focusNode, resetView, zoomIn, zoomOut],
  );

  const handleSimulationEnd = useCallback(() => {
    fit();
    draw();
  }, [draw, fit]);
  const simulationRef = useForceGraphSimulation({
    nodes: model.nodes,
    links: model.links,
    width: dimensions.width,
    height: dimensions.height,
    onTick: draw,
    onEnd: handleSimulationEnd,
  });

  useEffect(() => {
    const container = containerRef.current;
    if (!container) return;
    const observer = new ResizeObserver((entries) => {
      const entry = entries[0];
      if (!entry) return;
      setDimensions({ width: entry.contentRect.width, height: 700 });
    });
    observer.observe(container);
    return () => observer.disconnect();
  }, []);

  useEffect(() => {
    const canvas = canvasRef.current;
    if (!canvas) return;
    const dpr = window.devicePixelRatio || 1;
    canvas.width = dimensions.width * dpr;
    canvas.height = dimensions.height * dpr;
    canvas.style.width = `${dimensions.width}px`;
    canvas.style.height = `${dimensions.height}px`;
    draw();
  }, [dimensions, draw]);

  const findNodeAtPoint = useCallback((clientX: number, clientY: number) => {
    const canvas = canvasRef.current;
    if (!canvas) return null;
    const rect = canvas.getBoundingClientRect();
    const x = clientX - rect.left;
    const y = clientY - rect.top;
    return hitTest(nodesRef.current, { x, y }, transformRef.current, (node) =>
      getNodeRadius(node.value),
    );
  }, []);

  // React listens to the wheel passively, so its handler cannot stop the page
  // from scrolling while the graph zooms.
  useEffect(() => {
    const canvas = canvasRef.current;
    if (!canvas) return;
    const onWheel = (event: WheelEvent) => {
      event.preventDefault();
      const rect = canvas.getBoundingClientRect();
      zoomAtPoint(
        event.deltaY > 0 ? 1 / 1.12 : 1.12,
        event.clientX - rect.left,
        event.clientY - rect.top,
      );
      setTooltip(null);
    };
    canvas.addEventListener("wheel", onWheel, { passive: false });
    return () => canvas.removeEventListener("wheel", onWheel);
  }, [zoomAtPoint]);

  return (
    <>
      <div
        ref={containerRef}
        className="relative w-full overflow-hidden rounded-md"
      >
        <div className="absolute top-4 right-14 left-4 z-10 flex flex-wrap gap-x-4 gap-y-1 text-xs text-foreground">
          {Object.entries(NODE_COLORS).map(([type, color]) => (
            <span
              key={type}
              className="flex items-center gap-1 whitespace-nowrap"
            >
              <span
                className="inline-block h-2.5 w-2.5 rounded-full"
                style={{ backgroundColor: color }}
              />
              {getNodeTypeLabel(type)}
            </span>
          ))}
        </div>

        <Button
          type="button"
          variant="outline"
          size="icon-xs"
          className="absolute top-4 right-4 z-10 bg-background/80"
          aria-label={copy.resetView}
          onClick={() => {
            simulationRef.current?.alpha(1).restart();
            resetView();
          }}
        >
          <RotateCcw />
        </Button>

        <canvas
          ref={canvasRef}
          role="img"
          aria-label={`${copy.graphTitle}. ${copy.nodesEdges(rawNodes.length, rawEdges.length)}`}
          className="block w-full cursor-grab rounded-md active:cursor-grabbing"
          style={{ height: dimensions.height }}
          onMouseDown={(event) => {
            dragStateRef.current = {
              active: true,
              moved: false,
              startX: event.clientX,
              startY: event.clientY,
            };
            setTooltip(null);
          }}
          onMouseLeave={() => {
            dragStateRef.current.active = false;
            setTooltip(null);
          }}
          onMouseMove={(event) => {
            if (dragStateRef.current.active) {
              const dx = event.clientX - dragStateRef.current.startX;
              const dy = event.clientY - dragStateRef.current.startY;
              if (Math.abs(dx) > 1 || Math.abs(dy) > 1) {
                dragStateRef.current.moved = true;
              }
              transformRef.current = {
                ...transformRef.current,
                x: transformRef.current.x + dx,
                y: transformRef.current.y + dy,
              };
              dragStateRef.current.startX = event.clientX;
              dragStateRef.current.startY = event.clientY;
              draw();
              return;
            }
            const node = findNodeAtPoint(event.clientX, event.clientY);
            setTooltip(
              node
                ? {
                    x: event.clientX,
                    y: event.clientY,
                    node,
                  }
                : null,
            );
          }}
          onMouseUp={() => {
            dragStateRef.current.active = false;
          }}
          onClick={(event) => {
            if (dragStateRef.current.moved) {
              dragStateRef.current.moved = false;
              return;
            }
            const node = findNodeAtPoint(event.clientX, event.clientY);
            if (node) onNodeClick(node);
          }}
        />

        {tooltip ? (
          <div
            className="pointer-events-none fixed z-50 max-w-56 rounded-md border bg-popover px-3 py-2 text-xs text-popover-foreground shadow-md"
            style={{ left: tooltip.x + 12, top: tooltip.y - 40 }}
          >
            <p className="line-clamp-2 leading-tight font-medium">
              {tooltip.node.name || tooltip.node.id}
            </p>
            <p className="mt-0.5 text-muted-foreground">
              {copy.bin}: {tooltip.node.id}
            </p>
            <p className="text-muted-foreground">
              {copy.links}: {tooltip.node.degree}
            </p>
            <p className="text-muted-foreground">
              {copy.contracts}: {formatNumber(tooltip.node.value)}
            </p>
          </div>
        ) : null}
      </div>
      <CompanyGraphTables
        nodes={model.nodes}
        links={model.links}
        linkWeightLabel={linkWeightLabel}
        getNodeTypeLabel={getNodeTypeLabel}
        onOpenNode={onNodeClick}
      />
    </>
  );
});
