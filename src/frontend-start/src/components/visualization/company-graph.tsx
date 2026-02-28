import type {
  Simulation,
  SimulationNodeDatum,
  SimulationLinkDatum,
} from "d3-force";
import { Link } from "@tanstack/react-router";
import {
  forceSimulation,
  forceLink,
  forceManyBody,
  forceCenter,
} from "d3-force";
import { ExternalLink, Filter, RotateCcw } from "lucide-react";
import { useRef, useEffect, useState, useCallback } from "react";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import { useCompanyGraph } from "@/shared/api/visualization";

interface NodeDatum extends SimulationNodeDatum {
  id: string;
  name: string;
  nodeType: string;
  value: number;
  regionId: number;
  degree: number;
  customerContracts: number;
  supplierContracts: number;
  uniquePartners: number;
}

interface LinkDatum extends SimulationLinkDatum<NodeDatum> {
  weight: number;
  percentage: number;
}

interface TooltipState {
  x: number;
  y: number;
  node: NodeDatum;
}

const NODE_COLORS: Record<string, string> = {
  customer: "#3b82f6",
  supplier: "#22c55e",
  both: "#f59e0b",
};

function getNodeColor(nodeType: string): string {
  return NODE_COLORS[nodeType] ?? "#94a3b8";
}

function getNodeRadius(value: number): number {
  const base = Math.sqrt(value + 1);
  return Math.min(Math.max(base * 0.8, 4), 20);
}

export function CompanyGraphSection() {
  const [graphType, setGraphType] = useState(1); // 1 = Partnership, 2 = Joint Bidders
  const [year, setYear] = useState<number | undefined>();
  const [minEdgeWeight, setMinEdgeWeight] = useState(5);
  const [minPercentage, setMinPercentage] = useState(50);
  const [focusBinInput, setFocusBinInput] = useState("");
  const [focusBins, setFocusBins] = useState<string[]>([]);
  const [selectedNode, setSelectedNode] = useState<NodeDatum | null>(null);

  const { data, isLoading } = useCompanyGraph({
    graphType,
    year,
    minEdgeWeight,
    minPercentage: graphType === 2 ? minPercentage : 0,
    focusBins: focusBins.length > 0 ? focusBins : undefined,
  });

  const currentYear = new Date().getFullYear();
  const years = Array.from(
    { length: currentYear - 2015 },
    (_, i) => currentYear - i,
  );

  const handleAddBin = () => {
    const trimmed = focusBinInput.trim();
    if (trimmed && !focusBins.includes(trimmed)) {
      setFocusBins((prev) => [...prev, trimmed]);
      setFocusBinInput("");
    }
  };

  const handleRemoveBin = (bin: string) => {
    setFocusBins((prev) => prev.filter((b) => b !== bin));
  };

  const nodes = data?.nodes ?? [];
  const edges = data?.edges ?? [];
  const meta = data?.metadata;

  return (
    <section className="space-y-4">
      <h3 className="text-base text-xs font-semibold tracking-wide text-muted-foreground uppercase">
        Граф связей компаний
      </h3>
      <Card>
        <CardHeader className="pb-3">
          <div className="flex flex-wrap items-start gap-4">
            <div>
              <CardTitle className="text-base">Сеть взаимодействий</CardTitle>
              {meta && (
                <p className="mt-0.5 text-xs text-muted-foreground">
                  {String(meta.returnedNodes)} узлов,{" "}
                  {String(meta.returnedEdges)} рёбер
                  {meta.truncated && " (усечено)"}
                </p>
              )}
            </div>
            <div className="ml-auto flex flex-wrap gap-3">
              {/* Graph type toggle */}
              <div className="flex gap-1">
                <Button
                  size="sm"
                  variant={graphType === 1 ? "default" : "outline"}
                  className="h-7 text-xs"
                  onClick={() => setGraphType(1)}
                >
                  Партнёрство
                </Button>
                <Button
                  size="sm"
                  variant={graphType === 2 ? "default" : "outline"}
                  className="h-7 text-xs"
                  onClick={() => setGraphType(2)}
                >
                  Совм. участие
                </Button>
              </div>

              {/* Year selector */}
              <Select
                value={year ? String(year) : "all"}
                onValueChange={(v) =>
                  setYear(v === "all" ? undefined : Number(v))
                }
              >
                <SelectTrigger className="h-7 w-28 text-xs">
                  <SelectValue placeholder="Все годы" />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value="all">Все годы</SelectItem>
                  {years.map((y) => (
                    <SelectItem key={y} value={String(y)}>
                      {y}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
            </div>
          </div>

          {/* Filter controls */}
          <div className="flex flex-wrap gap-4 pt-2">
            <div className="flex min-w-48 items-center gap-2">
              <Label className="text-xs whitespace-nowrap">
                Мин. рёбер: {minEdgeWeight}
              </Label>
              <input
                type="range"
                min={1}
                max={100}
                value={minEdgeWeight}
                onChange={(e) => setMinEdgeWeight(Number(e.target.value))}
                className="h-4 flex-1 cursor-pointer accent-primary"
              />
            </div>

            {graphType === 2 && (
              <div className="flex min-w-48 items-center gap-2">
                <Label className="text-xs whitespace-nowrap">
                  Мин. %: {minPercentage}
                </Label>
                <input
                  type="range"
                  min={0}
                  max={100}
                  value={minPercentage}
                  onChange={(e) => setMinPercentage(Number(e.target.value))}
                  className="h-4 flex-1 cursor-pointer accent-primary"
                />
              </div>
            )}

            <div className="flex items-center gap-1">
              <Input
                className="h-7 w-36 font-mono text-xs"
                placeholder="БИН для фокуса..."
                value={focusBinInput}
                onChange={(e) => setFocusBinInput(e.target.value)}
                onKeyDown={(e) => {
                  if (e.key === "Enter") {
                    e.preventDefault();
                    handleAddBin();
                  }
                }}
              />
              <Button
                size="sm"
                variant="outline"
                className="h-7 px-2 text-xs"
                onClick={handleAddBin}
                disabled={!focusBinInput.trim()}
              >
                +
              </Button>
              {focusBins.map((bin) => (
                <span
                  key={bin}
                  className="inline-flex items-center gap-1 rounded bg-secondary px-1.5 py-0.5 font-mono text-xs"
                >
                  {bin}
                  <button
                    onClick={() => handleRemoveBin(bin)}
                    className="hover:text-destructive"
                  >
                    ×
                  </button>
                </span>
              ))}
            </div>
          </div>
        </CardHeader>

        <CardContent className="p-0">
          {isLoading ? (
            <div className="flex h-[500px] items-center justify-center text-sm text-muted-foreground">
              Загрузка графа...
            </div>
          ) : nodes.length === 0 ? (
            <div className="flex h-[500px] items-center justify-center text-sm text-muted-foreground">
              Нет данных. Попробуйте уменьшить минимальный вес рёбер.
            </div>
          ) : (
            <GraphCanvas
              nodes={nodes}
              edges={edges}
              onNodeClick={setSelectedNode}
            />
          )}
        </CardContent>
      </Card>

      {/* Node detail modal */}
      <Dialog
        open={!!selectedNode}
        onOpenChange={(open) => !open && setSelectedNode(null)}
      >
        <DialogContent className="max-w-md">
          <DialogHeader>
            <DialogTitle className="text-base">
              {selectedNode?.name || selectedNode?.id}
            </DialogTitle>
          </DialogHeader>
          {selectedNode &&
            (() => {
              const nodeTypeBadgeVariant =
                selectedNode.nodeType === "customer"
                  ? "default"
                  : selectedNode.nodeType === "supplier"
                    ? "secondary"
                    : "outline";
              const nodeTypeLabel =
                selectedNode.nodeType === "customer"
                  ? "Заказчик"
                  : selectedNode.nodeType === "supplier"
                    ? "Поставщик"
                    : "Заказчик/Поставщик";
              return (
                <div className="space-y-4">
                  <div className="flex items-center gap-2">
                    <code className="rounded bg-muted px-2 py-0.5 text-sm">
                      {selectedNode.id}
                    </code>
                    <Badge variant={nodeTypeBadgeVariant}>
                      {nodeTypeLabel}
                    </Badge>
                  </div>
                  <div className="grid grid-cols-2 gap-3">
                    <div className="rounded-lg border p-3">
                      <div className="text-2xl font-bold">
                        {selectedNode.customerContracts.toLocaleString()}
                      </div>
                      <div className="text-xs text-muted-foreground">
                        Контракты (заказчик)
                      </div>
                    </div>
                    <div className="rounded-lg border p-3">
                      <div className="text-2xl font-bold">
                        {selectedNode.supplierContracts.toLocaleString()}
                      </div>
                      <div className="text-xs text-muted-foreground">
                        Контракты (поставщик)
                      </div>
                    </div>
                    <div className="rounded-lg border p-3">
                      <div className="text-2xl font-bold">
                        {selectedNode.uniquePartners.toLocaleString()}
                      </div>
                      <div className="text-xs text-muted-foreground">
                        Уникальных партнёров
                      </div>
                    </div>
                    <div className="rounded-lg border p-3">
                      <div className="text-2xl font-bold">
                        {selectedNode.value.toLocaleString()}
                      </div>
                      <div className="text-xs text-muted-foreground">
                        Всего контрактов
                      </div>
                    </div>
                  </div>
                  <div className="flex gap-2">
                    <Button
                      variant="outline"
                      size="sm"
                      className="flex-1"
                      onClick={() => {
                        if (!focusBins.includes(selectedNode.id)) {
                          setFocusBins((prev) => [...prev, selectedNode.id]);
                        }
                        setSelectedNode(null);
                      }}
                    >
                      <Filter className="mr-1.5 h-3.5 w-3.5" />
                      Показать связи
                    </Button>
                    <Link
                      to="/indicators/company-search"
                      search={{ bin: selectedNode.id, tab: "indicators" }}
                      target="_blank"
                      className="flex-1"
                      onClick={() => setSelectedNode(null)}
                    >
                      <Button variant="outline" size="sm" className="w-full">
                        <ExternalLink className="mr-1.5 h-3.5 w-3.5" />
                        Профиль компании
                      </Button>
                    </Link>
                  </div>
                </div>
              );
            })()}
        </DialogContent>
      </Dialog>
    </section>
  );
}

function GraphCanvas({
  nodes: rawNodes,
  edges: rawEdges,
  onNodeClick,
}: {
  nodes: Array<{
    id: string;
    name: string;
    nodeType: string;
    value: bigint;
    regionId: number;
    metadata?: {
      customerContracts: bigint;
      supplierContracts: bigint;
      uniquePartners: bigint;
    } | null;
  }>;
  edges: Array<{
    source: string;
    target: string;
    weight: bigint;
    percentage: number;
  }>;
  onNodeClick?: (node: NodeDatum) => void;
}) {
  const canvasRef = useRef<HTMLCanvasElement>(null);
  const containerRef = useRef<HTMLDivElement>(null);
  const simRef = useRef<Simulation<NodeDatum, LinkDatum> | null>(null);
  const tooltipRef = useRef<TooltipState | null>(null);
  const [tooltip, setTooltip] = useState<TooltipState | null>(null);
  const [dimensions, setDimensions] = useState({ width: 800, height: 500 });
  const nodesRef = useRef<NodeDatum[]>([]);
  const linksRef = useRef<LinkDatum[]>([]);
  const rafRef = useRef<number>(0);

  // Build degree map
  const buildGraph = useCallback(() => {
    const degreeMap: Record<string, number> = {};
    for (const e of rawEdges) {
      degreeMap[e.source] = (degreeMap[e.source] ?? 0) + 1;
      degreeMap[e.target] = (degreeMap[e.target] ?? 0) + 1;
    }

    const nodeDatums: NodeDatum[] = rawNodes.map((n) => ({
      id: n.id,
      name: n.name,
      nodeType: n.nodeType,
      value: Number(n.value),
      regionId: n.regionId,
      degree: degreeMap[n.id] ?? 0,
      customerContracts: Number(n.metadata?.customerContracts ?? 0),
      supplierContracts: Number(n.metadata?.supplierContracts ?? 0),
      uniquePartners: Number(n.metadata?.uniquePartners ?? 0),
    }));

    const nodeById = new Map(nodeDatums.map((n) => [n.id, n]));
    const linkDatums: LinkDatum[] = rawEdges
      .filter((e) => nodeById.has(e.source) && nodeById.has(e.target))
      .map((e) => ({
        source: nodeById.get(e.source)!,
        target: nodeById.get(e.target)!,
        weight: Number(e.weight),
        percentage: e.percentage,
      }));

    return { nodeDatums, linkDatums };
  }, [rawNodes, rawEdges]);

  const draw = useCallback(() => {
    const canvas = canvasRef.current;
    if (!canvas) return;
    const ctx = canvas.getContext("2d");
    if (!ctx) return;

    const { width, height } = dimensions;
    const dpr = window.devicePixelRatio || 1;
    ctx.clearRect(0, 0, width * dpr, height * dpr);
    ctx.save();
    ctx.scale(dpr, dpr);

    // Draw edges
    ctx.globalAlpha = 0.3;
    ctx.strokeStyle = "#94a3b8";
    ctx.lineWidth = 0.8;
    for (const link of linksRef.current) {
      const s = link.source as NodeDatum;
      const t = link.target as NodeDatum;
      if (s.x == null || s.y == null || t.x == null || t.y == null) continue;
      ctx.beginPath();
      ctx.moveTo(s.x, s.y);
      ctx.lineTo(t.x, t.y);
      ctx.stroke();
    }

    // Draw nodes
    ctx.globalAlpha = 1;
    for (const node of nodesRef.current) {
      if (node.x == null || node.y == null) continue;
      const r = getNodeRadius(node.value);
      const color = getNodeColor(node.nodeType);

      ctx.beginPath();
      ctx.arc(node.x, node.y, r, 0, Math.PI * 2);
      ctx.fillStyle = color;
      ctx.fill();
      ctx.strokeStyle = "rgba(255,255,255,0.6)";
      ctx.lineWidth = 0.5;
      ctx.stroke();
    }

    ctx.restore();
  }, [dimensions]);

  // Setup simulation
  useEffect(() => {
    const { nodeDatums, linkDatums } = buildGraph();
    nodesRef.current = nodeDatums;
    linksRef.current = linkDatums;

    if (simRef.current) simRef.current.stop();

    const { width, height } = dimensions;

    const sim = forceSimulation(nodeDatums)
      .force(
        "link",
        forceLink<NodeDatum, LinkDatum>(linkDatums)
          .id((d) => d.id)
          .distance(40)
          .strength(0.5),
      )
      .force("charge", forceManyBody().strength(-80))
      .force("center", forceCenter(width / 2, height / 2))
      .alphaDecay(0.03)
      .on("tick", () => {
        cancelAnimationFrame(rafRef.current);
        rafRef.current = requestAnimationFrame(draw);
      })
      .on("end", draw);

    simRef.current = sim;

    return () => {
      sim.stop();
      cancelAnimationFrame(rafRef.current);
    };
  }, [rawNodes, rawEdges, dimensions, buildGraph, draw]);

  // Handle resize
  useEffect(() => {
    const container = containerRef.current;
    if (!container) return;
    const observer = new ResizeObserver((entries) => {
      for (const entry of entries) {
        const { width } = entry.contentRect;
        setDimensions({ width, height: 500 });
      }
    });
    observer.observe(container);
    return () => observer.disconnect();
  }, []);

  // Resize canvas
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

  // Mouse interaction for tooltips
  const handleMouseMove = useCallback(
    (e: React.MouseEvent<HTMLCanvasElement>) => {
      const canvas = canvasRef.current;
      if (!canvas) return;
      const rect = canvas.getBoundingClientRect();
      const mx = e.clientX - rect.left;
      const my = e.clientY - rect.top;

      let found: NodeDatum | null = null;
      for (const node of nodesRef.current) {
        if (node.x == null || node.y == null) continue;
        const r = getNodeRadius(node.value);
        const dx = node.x - mx;
        const dy = node.y - my;
        if (dx * dx + dy * dy <= (r + 3) * (r + 3)) {
          found = node;
          break;
        }
      }

      if (found) {
        const newTooltip = { x: e.clientX, y: e.clientY, node: found };
        tooltipRef.current = newTooltip;
        setTooltip(newTooltip);
      } else {
        tooltipRef.current = null;
        setTooltip(null);
      }
    },
    [],
  );

  const handleMouseLeave = useCallback(() => {
    tooltipRef.current = null;
    setTooltip(null);
  }, []);

  const handleClick = useCallback(
    (e: React.MouseEvent<HTMLCanvasElement>) => {
      if (!onNodeClick) return;
      const canvas = canvasRef.current;
      if (!canvas) return;
      const rect = canvas.getBoundingClientRect();
      const mx = e.clientX - rect.left;
      const my = e.clientY - rect.top;

      for (const node of nodesRef.current) {
        if (node.x == null || node.y == null) continue;
        const r = getNodeRadius(node.value);
        const dx = node.x - mx;
        const dy = node.y - my;
        if (dx * dx + dy * dy <= (r + 3) * (r + 3)) {
          onNodeClick(node);
          break;
        }
      }
    },
    [onNodeClick],
  );

  const handleReset = useCallback(() => {
    simRef.current?.alpha(1).restart();
  }, []);

  const NODE_TYPE_LABELS: Record<string, string> = {
    customer: "Заказчик",
    supplier: "Поставщик",
    both: "Оба",
  };

  return (
    <div ref={containerRef} className="relative w-full">
      {/* Legend */}
      <div className="absolute top-2 left-3 z-10 flex gap-3 text-xs">
        {Object.entries(NODE_COLORS).map(([type, color]) => (
          <span key={type} className="flex items-center gap-1">
            <span
              className="inline-block h-2.5 w-2.5 rounded-full"
              style={{ backgroundColor: color }}
            />
            {NODE_TYPE_LABELS[type] ?? type}
          </span>
        ))}
      </div>

      {/* Reset button */}
      <button
        className="absolute top-2 right-3 z-10 rounded border bg-background/80 p-1 text-muted-foreground hover:bg-background hover:text-foreground"
        title="Перезапустить симуляцию"
        onClick={handleReset}
      >
        <RotateCcw className="h-3 w-3" />
      </button>

      <canvas
        ref={canvasRef}
        className="block w-full cursor-crosshair"
        onMouseMove={handleMouseMove}
        onMouseLeave={handleMouseLeave}
        onClick={handleClick}
        style={{ height: dimensions.height }}
      />

      {tooltip && (
        <div
          className="pointer-events-none fixed z-50 max-w-52 rounded-md border bg-popover px-3 py-2 text-xs text-popover-foreground shadow-md"
          style={{ left: tooltip.x + 12, top: tooltip.y - 40 }}
        >
          <p className="line-clamp-2 leading-tight font-medium">
            {tooltip.node.name || tooltip.node.id}
          </p>
          <p className="mt-0.5 text-muted-foreground">БИН: {tooltip.node.id}</p>
          <p className="text-muted-foreground">Связей: {tooltip.node.degree}</p>
          {tooltip.node.value > 0 && (
            <p className="text-muted-foreground">
              Контрактов: {tooltip.node.value.toLocaleString()}
            </p>
          )}
        </div>
      )}
    </div>
  );
}
