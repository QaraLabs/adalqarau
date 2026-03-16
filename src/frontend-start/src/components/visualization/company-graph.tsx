import type {
  Simulation,
  SimulationLinkDatum,
  SimulationNodeDatum,
} from "d3-force";
import { Link } from "@tanstack/react-router";
import {
  forceCenter,
  forceLink,
  forceManyBody,
  forceSimulation,
} from "d3-force";
import {
  Check,
  Copy,
  ExternalLink,
  Filter,
  Network,
  RotateCcw,
  Search,
  ZoomOut,
  ZoomIn,
} from "lucide-react";
import {
  forwardRef,
  useCallback,
  useEffect,
  useImperativeHandle,
  useRef,
  useState,
} from "react";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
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
import { Skeleton } from "@/components/ui/skeleton";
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

interface GraphCanvasHandle {
  fit: () => void;
  focusNode: (id: string) => void;
  zoomIn: () => void;
  zoomOut: () => void;
  resetView: () => void;
}

const NODE_COLORS: Record<string, string> = {
  customer: "#fbbf24",
  supplier: "#6ee7b7",
  both: "#60a5fa",
};

function getNodeColor(nodeType: string) {
  return NODE_COLORS[nodeType] ?? "#94a3b8";
}

function getNodeRadius(value: number) {
  return Math.min(Math.max(Math.sqrt(value + 1) * 0.18, 2.5), 9);
}

export function CompanyGraphSection() {
  const currentYear = new Date().getFullYear();
  const defaultYear = currentYear - 1;

  const [graphType, setGraphType] = useState(1);
  const [year, setYear] = useState<number | undefined>(defaultYear);
  const [minEdgeWeight, setMinEdgeWeight] = useState(15);
  const [minPercentage, setMinPercentage] = useState(70);
  const [participantCount, setParticipantCount] = useState(2);
  const [focusBinInput, setFocusBinInput] = useState("");
  const [focusBins, setFocusBins] = useState<string[]>([]);
  const [searchQuery, setSearchQuery] = useState("");
  const [selectedNode, setSelectedNode] = useState<NodeDatum | null>(null);
  const [copied, setCopied] = useState(false);
  const graphRef = useRef<GraphCanvasHandle | null>(null);

  useEffect(() => {
    setMinEdgeWeight(year === undefined ? 20 : 15);
  }, [year]);

  const { data, isLoading } = useCompanyGraph({
    graphType,
    year,
    minEdgeWeight,
    minPercentage,
    participantCount: graphType === 2 ? participantCount : undefined,
    focusBins: focusBins.length > 0 ? focusBins : undefined,
  });

  const nodes = data?.nodes ?? [];
  const edges = data?.edges ?? [];
  const meta = data?.metadata;
  const isTruncated = meta?.truncated === true;

  const years = Array.from(
    { length: currentYear - 2015 },
    (_, index) => currentYear - index,
  );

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

  const handleAddBin = () => {
    const trimmed = focusBinInput.trim();
    if (!trimmed || focusBins.includes(trimmed)) return;
    setFocusBins((prev) => [...prev, trimmed]);
    setFocusBinInput("");
  };

  const handleReset = () => {
    setGraphType(1);
    setYear(defaultYear);
    setMinEdgeWeight(15);
    setMinPercentage(70);
    setParticipantCount(2);
    setFocusBinInput("");
    setFocusBins([]);
    setSearchQuery("");
  };

  const handleCopyAsText = () => {
    const lines: string[] = [];
    lines.push(
      `Граф связей компаний (${nodes.length} узлов, ${edges.length} связей)`,
    );
    lines.push("");
    lines.push("Узлы:");
    for (const node of nodes) {
      const type =
        node.nodeType === "customer"
          ? "Заказчик"
          : node.nodeType === "supplier"
            ? "Поставщик"
            : "Заказчик/Поставщик";
      lines.push(`  ${node.id} — ${node.name} [${type}]`);
    }
    lines.push("");
    lines.push("Связи:");
    for (const edge of edges) {
      lines.push(
        `  ${edge.source} → ${edge.target} (контрактов: ${String(edge.weight)}, ${edge.percentage.toFixed(1)}%)`,
      );
    }
    void navigator.clipboard.writeText(lines.join("\n")).then(() => {
      setCopied(true);
      setTimeout(() => setCopied(false), 2000);
    });
  };

  return (
    <section className="space-y-4">
      <h3 className="text-xs font-semibold tracking-wide text-muted-foreground uppercase">
        Граф связей компаний
      </h3>
      <Card>
        <CardHeader>
          <div className="flex items-center justify-between gap-4">
            <div className="flex items-center gap-3">
              <div className="flex h-8 w-8 items-center justify-center rounded-lg bg-primary/10">
                <Network className="h-4 w-4 text-primary" />
              </div>
              <div>
                <CardTitle>Граф связей компаний</CardTitle>
                <CardDescription>
                  Интерактивная визуализация связей между компаниями
                </CardDescription>
              </div>
            </div>
            {meta ? (
              <Badge variant="secondary">
                {String(meta.returnedNodes)} узлов, {String(meta.returnedEdges)}{" "}
                связей
              </Badge>
            ) : null}
          </div>
        </CardHeader>

        <CardContent className="space-y-4">
          <div className="grid gap-4 lg:grid-cols-[180px_120px_1fr_1fr_auto]">
            <div className="space-y-2">
              <Label className="text-xs">Тип графа</Label>
              <Select
                value={String(graphType)}
                onValueChange={(value) => setGraphType(Number(value))}
              >
                <SelectTrigger>
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value="1">Партнёрство</SelectItem>
                  <SelectItem value="2">Совм. участие</SelectItem>
                </SelectContent>
              </Select>
            </div>

            <div className="space-y-2">
              <Label className="text-xs">Год</Label>
              <Select
                value={year ? String(year) : "all"}
                onValueChange={(value) =>
                  setYear(value === "all" ? undefined : Number(value))
                }
              >
                <SelectTrigger>
                  <SelectValue placeholder="Все годы" />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value="all">Все годы</SelectItem>
                  {years.map((item) => (
                    <SelectItem key={item} value={String(item)}>
                      {item}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
            </div>

            <div className="space-y-2">
              <Label className="text-xs">
                Мин. контрактов: {minEdgeWeight}
              </Label>
              <input
                type="range"
                min={1}
                max={100}
                value={minEdgeWeight}
                onChange={(event) =>
                  setMinEdgeWeight(Number(event.target.value))
                }
                className="h-10 w-full cursor-pointer accent-primary"
              />
            </div>

            <div className="space-y-2">
              <Label className="text-xs">Мин. процент: {minPercentage}%</Label>
              <input
                type="range"
                min={0}
                max={100}
                value={minPercentage}
                onChange={(event) =>
                  setMinPercentage(Number(event.target.value))
                }
                className="h-10 w-full cursor-pointer accent-primary"
              />
            </div>

            <div className="flex items-end">
              <Button variant="ghost" className="px-0" onClick={handleReset}>
                <RotateCcw className="mr-1.5 h-4 w-4" />
                Сбросить
              </Button>
            </div>
          </div>

          {graphType === 2 ? (
            <div className="max-w-xs space-y-2">
              <Label className="text-xs">
                Мин. участников: {participantCount}
              </Label>
              <input
                type="range"
                min={2}
                max={10}
                value={participantCount}
                onChange={(event) =>
                  setParticipantCount(Number(event.target.value))
                }
                className="h-10 w-full cursor-pointer accent-primary"
              />
            </div>
          ) : null}

          {year === undefined ? (
            <div className="rounded-lg border border-destructive/50 bg-destructive/10 px-4 py-3 text-sm text-destructive">
              Выбраны все годы. Для полной визуализации лучше выбрать конкретный
              год.
            </div>
          ) : null}

          {isTruncated ? (
            <div className="rounded-lg border border-orange-500/50 bg-orange-500/10 px-4 py-3 text-sm text-orange-700 dark:text-orange-400">
              Граф был обрезан. Увеличьте минимум контрактов или выберите
              конкретный год.
            </div>
          ) : null}

          <div className="flex flex-wrap items-center justify-between gap-4">
            <div className="flex flex-wrap items-center gap-2">
              <Input
                className="h-9 w-52 font-mono text-xs"
                placeholder="БИН для фокуса..."
                value={focusBinInput}
                onChange={(event) => setFocusBinInput(event.target.value)}
                onKeyDown={(event) => {
                  if (event.key === "Enter") {
                    event.preventDefault();
                    handleAddBin();
                  }
                }}
              />
              <Button
                size="sm"
                variant="outline"
                className="h-9 px-3 text-xs"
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
                    type="button"
                    onClick={() =>
                      setFocusBins((prev) =>
                        prev.filter((item) => item !== bin),
                      )
                    }
                    className="hover:text-destructive"
                  >
                    ×
                  </button>
                </span>
              ))}
            </div>

            <div className="flex items-center gap-3">
              <div className="relative w-72">
                <Search className="absolute top-1/2 left-2.5 h-4 w-4 -translate-y-1/2 text-muted-foreground" />
                <Input
                  className="pl-9"
                  placeholder="Поиск по БИН или названию..."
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

              <Button
                variant="outline"
                size="sm"
                onClick={() => graphRef.current?.fit()}
              >
                <ZoomIn className="mr-1.5 h-3.5 w-3.5" />
                Вписать в экран
              </Button>
              <Button
                variant="outline"
                size="icon"
                onClick={() => graphRef.current?.zoomIn()}
                title="Приблизить"
              >
                <ZoomIn className="h-4 w-4" />
              </Button>
              <Button
                variant="outline"
                size="icon"
                onClick={() => graphRef.current?.zoomOut()}
                title="Отдалить"
              >
                <ZoomOut className="h-4 w-4" />
              </Button>
              <Button
                variant="outline"
                size="icon"
                onClick={() => graphRef.current?.resetView()}
                title="Сбросить вид"
              >
                <RotateCcw className="h-4 w-4" />
              </Button>
              {nodes.length > 0 && (
                <Button
                  variant="outline"
                  size="sm"
                  onClick={handleCopyAsText}
                  title="Скопировать граф как текст"
                >
                  {copied ? (
                    <Check className="mr-1.5 h-3.5 w-3.5" />
                  ) : (
                    <Copy className="mr-1.5 h-3.5 w-3.5" />
                  )}
                  {copied ? "Скопировано" : "Текст"}
                </Button>
              )}
            </div>
          </div>

          {isLoading ? (
            <div className="space-y-4">
              <Skeleton className="h-10 w-72" />
              <Skeleton className="h-[700px] w-full rounded-xl" />
            </div>
          ) : nodes.length === 0 ? (
            <div className="flex h-[700px] items-center justify-center text-sm text-muted-foreground">
              Нет данных. Попробуйте уменьшить минимум контрактов.
            </div>
          ) : (
            <GraphCanvas
              ref={graphRef}
              nodes={nodes}
              edges={edges}
              onNodeClick={setSelectedNode}
            />
          )}
        </CardContent>
      </Card>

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
          {selectedNode ? (
            <div className="space-y-4">
              <div className="flex items-center gap-2">
                <code className="rounded bg-muted px-2 py-0.5 text-sm">
                  {selectedNode.id}
                </code>
                <Badge variant="outline">
                  {selectedNode.nodeType === "customer"
                    ? "Заказчик"
                    : selectedNode.nodeType === "supplier"
                      ? "Поставщик"
                      : "Заказчик/Поставщик"}
                </Badge>
              </div>

              <div className="grid grid-cols-2 gap-3">
                <MetricCard
                  label="Контракты (заказчик)"
                  value={selectedNode.customerContracts}
                />
                <MetricCard
                  label="Контракты (поставщик)"
                  value={selectedNode.supplierContracts}
                />
                <MetricCard
                  label="Уникальных партнёров"
                  value={selectedNode.uniquePartners}
                />
                <MetricCard
                  label="Всего контрактов"
                  value={selectedNode.value}
                />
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
          ) : null}
        </DialogContent>
      </Dialog>
    </section>
  );
}

function MetricCard({ label, value }: { label: string; value: number }) {
  return (
    <div className="rounded-lg border p-3">
      <div className="text-2xl font-bold">{value.toLocaleString()}</div>
      <div className="text-xs text-muted-foreground">{label}</div>
    </div>
  );
}

const GraphCanvas = forwardRef<
  GraphCanvasHandle,
  {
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
  }
>(function GraphCanvas({ nodes: rawNodes, edges: rawEdges, onNodeClick }, ref) {
  const canvasRef = useRef<HTMLCanvasElement>(null);
  const containerRef = useRef<HTMLDivElement>(null);
  const simRef = useRef<Simulation<NodeDatum, LinkDatum> | null>(null);
  const rafRef = useRef<number>(0);
  const nodesRef = useRef<NodeDatum[]>([]);
  const linksRef = useRef<LinkDatum[]>([]);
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

  const toScreen = useCallback((x: number, y: number) => {
    const transform = transformRef.current;
    return {
      x: x * transform.scale + transform.x,
      y: y * transform.scale + transform.y,
    };
  }, []);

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
      const source = link.source as NodeDatum;
      const target = link.target as NodeDatum;
      if (
        source.x == null ||
        source.y == null ||
        target.x == null ||
        target.y == null
      ) {
        continue;
      }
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
    const points = nodesRef.current.filter(
      (node) => node.x != null && node.y != null,
    );
    if (points.length === 0) return;
    const minX = Math.min(...points.map((node) => node.x as number));
    const maxX = Math.max(...points.map((node) => node.x as number));
    const minY = Math.min(...points.map((node) => node.y as number));
    const maxY = Math.max(...points.map((node) => node.y as number));
    const graphWidth = Math.max(maxX - minX, 1);
    const graphHeight = Math.max(maxY - minY, 1);
    const padding = 36;
    const scale = Math.min(
      (dimensions.width - padding * 2) / graphWidth,
      (dimensions.height - padding * 2) / graphHeight,
      2.4,
    );
    transformRef.current = {
      scale,
      x: dimensions.width / 2 - ((minX + maxX) / 2) * scale,
      y: dimensions.height / 2 - ((minY + maxY) / 2) * scale,
    };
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
      const prev = transformRef.current;
      const nextScale = Math.min(Math.max(prev.scale * factor, 0.45), 8);
      const scaleRatio = nextScale / prev.scale;
      transformRef.current = {
        scale: nextScale,
        x: centerX - (centerX - prev.x) * scaleRatio,
        y: centerY - (centerY - prev.y) * scaleRatio,
      };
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
  }, [fit]);

  useImperativeHandle(
    ref,
    () => ({ fit, focusNode, zoomIn, zoomOut, resetView }),
    [fit, focusNode, resetView, zoomIn, zoomOut],
  );

  useEffect(() => {
    const degreeMap: Record<string, number> = {};
    for (const edge of rawEdges) {
      degreeMap[edge.source] = (degreeMap[edge.source] ?? 0) + 1;
      degreeMap[edge.target] = (degreeMap[edge.target] ?? 0) + 1;
    }

    const builtNodes: NodeDatum[] = rawNodes.map((node) => ({
      id: node.id,
      name: node.name,
      nodeType: node.nodeType,
      value: Number(node.value),
      regionId: node.regionId,
      degree: degreeMap[node.id] ?? 0,
      customerContracts: Number(node.metadata?.customerContracts ?? 0),
      supplierContracts: Number(node.metadata?.supplierContracts ?? 0),
      uniquePartners: Number(node.metadata?.uniquePartners ?? 0),
    }));

    const nodeMap = new Map(builtNodes.map((node) => [node.id, node]));
    const builtLinks: LinkDatum[] = rawEdges
      .filter((edge) => nodeMap.has(edge.source) && nodeMap.has(edge.target))
      .map((edge) => ({
        source: nodeMap.get(edge.source)!,
        target: nodeMap.get(edge.target)!,
        weight: Number(edge.weight),
        percentage: edge.percentage,
      }));

    nodesRef.current = builtNodes;
    linksRef.current = builtLinks;
    simRef.current?.stop();

    const simulation = forceSimulation(builtNodes)
      .force(
        "link",
        forceLink<NodeDatum, LinkDatum>(builtLinks)
          .id((node) => node.id)
          .distance(24)
          .strength(0.7),
      )
      .force("charge", forceManyBody().strength(-26))
      .force("center", forceCenter(dimensions.width / 2, dimensions.height / 2))
      .alphaDecay(0.06)
      .on("tick", () => {
        cancelAnimationFrame(rafRef.current);
        rafRef.current = requestAnimationFrame(draw);
      })
      .on("end", () => {
        fit();
        draw();
      });

    simRef.current = simulation;
    return () => {
      simulation.stop();
      cancelAnimationFrame(rafRef.current);
    };
  }, [dimensions, draw, fit, rawEdges, rawNodes]);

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

  const findNodeAtPoint = useCallback(
    (clientX: number, clientY: number) => {
      const canvas = canvasRef.current;
      if (!canvas) return null;
      const rect = canvas.getBoundingClientRect();
      const x = clientX - rect.left;
      const y = clientY - rect.top;
      for (const node of nodesRef.current) {
        if (node.x == null || node.y == null) continue;
        const point = toScreen(node.x, node.y);
        const radius = Math.max(
          getNodeRadius(node.value) * transformRef.current.scale,
          4,
        );
        const dx = point.x - x;
        const dy = point.y - y;
        if (dx * dx + dy * dy <= radius * radius) {
          return node;
        }
      }
      return null;
    },
    [toScreen],
  );

  return (
    <div
      ref={containerRef}
      className="relative w-full overflow-hidden rounded-xl"
    >
      <div className="absolute top-4 left-4 z-10 flex gap-4 text-xs text-white/90">
        {Object.entries(NODE_COLORS).map(([type, color]) => (
          <span key={type} className="flex items-center gap-1">
            <span
              className="inline-block h-2.5 w-2.5 rounded-full"
              style={{ backgroundColor: color }}
            />
            {type === "customer"
              ? "Заказчик"
              : type === "supplier"
                ? "Поставщик"
                : "Заказчик/Поставщик"}
          </span>
        ))}
      </div>

      <button
        type="button"
        className="absolute top-4 right-4 z-10 rounded border bg-background/80 p-1 text-muted-foreground hover:bg-background hover:text-foreground"
        onClick={() => {
          simRef.current?.alpha(1).restart();
          resetView();
        }}
      >
        <RotateCcw className="h-3 w-3" />
      </button>

      <canvas
        ref={canvasRef}
        className="block w-full cursor-grab rounded-xl active:cursor-grabbing"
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
        onWheel={(event) => {
          event.preventDefault();
          const canvas = canvasRef.current;
          if (!canvas) return;
          const rect = canvas.getBoundingClientRect();
          const centerX = event.clientX - rect.left;
          const centerY = event.clientY - rect.top;
          zoomAtPoint(event.deltaY > 0 ? 1 / 1.12 : 1.12, centerX, centerY);
          setTooltip(null);
        }}
        onClick={(event) => {
          if (dragStateRef.current.moved) {
            dragStateRef.current.moved = false;
            return;
          }
          const node = findNodeAtPoint(event.clientX, event.clientY);
          if (node && onNodeClick) onNodeClick(node);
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
          <p className="mt-0.5 text-muted-foreground">БИН: {tooltip.node.id}</p>
          <p className="text-muted-foreground">Связей: {tooltip.node.degree}</p>
          <p className="text-muted-foreground">
            Контрактов: {tooltip.node.value.toLocaleString()}
          </p>
        </div>
      ) : null}
    </div>
  );
});
