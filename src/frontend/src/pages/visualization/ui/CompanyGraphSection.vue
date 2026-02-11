<script setup lang="ts">
import { computed, ref, watch } from "vue";
import { useQuery } from "@tanstack/vue-query";
import { Network, AlertTriangle, Info, X } from "lucide-vue-next";
import {
  Card,
  CardHeader,
  CardTitle,
  CardDescription,
  CardContent,
} from "@/shared/ui/card";
import { GraphChart } from "@/shared/ui/chart";
import { Skeleton } from "@/shared/ui/skeleton";
import { Badge } from "@/shared/ui/badge";
import { Button } from "@/shared/ui/button";
import { api } from "@/shared/api";
import { getLastUpdated } from "@/shared/lib/last-updated";
import LastUpdatedLabel from "@/shared/ui/last-updated/LastUpdatedLabel.vue";
import CompanyGraphControls from "./CompanyGraphControls.vue";
import CompanyGraphNodeModal, {
  type GraphNodeData,
} from "./CompanyGraphNodeModal.vue";

const props = defineProps<{
  showCurrentYear: boolean;
  currentYear: number;
}>();

// State
const graphType = ref("partnership");
const defaultYear = computed(() =>
  props.showCurrentYear ? props.currentYear : props.currentYear - 1,
);
const selectedYear = ref(String(defaultYear.value));
const minEdgeWeight = ref(15);
const minPercentage = ref(50);
const participantCount = ref(2);
const focusBins = ref<string[]>([]);
const focusCompanyName = ref("");
const selectedNode = ref<GraphNodeData | null>(null);
const showNodeModal = ref(false);

// Debounce timer
const debouncedMinEdgeWeight = ref(15);
const debouncedMinPercentage = ref(50);
let debounceTimer: ReturnType<typeof setTimeout> | null = null;

watch(minEdgeWeight, (val) => {
  if (debounceTimer) clearTimeout(debounceTimer);
  debounceTimer = setTimeout(() => {
    debouncedMinEdgeWeight.value = val;
  }, 500);
});

watch(minPercentage, (val) => {
  if (debounceTimer) clearTimeout(debounceTimer);
  debounceTimer = setTimeout(() => {
    debouncedMinPercentage.value = val;
  }, 500);
});

// Update default year when toggle changes
watch(defaultYear, (val) => {
  selectedYear.value = String(val);
});

// Auto-adjust min edge weight when year changes
watch(selectedYear, (val) => {
  if (val === "all") {
    minEdgeWeight.value = 20;
    debouncedMinEdgeWeight.value = 20;
  } else {
    minEdgeWeight.value = 15;
    debouncedMinEdgeWeight.value = 15;
  }
});

const isAllYears = computed(() => selectedYear.value === "all");

// Data fetching
const { data, isPending } = useQuery({
  queryKey: computed(() => [
    "visualization",
    "company-graph",
    graphType.value,
    selectedYear.value,
    debouncedMinEdgeWeight.value,
    debouncedMinPercentage.value,
    participantCount.value,
    focusBins.value,
  ]),
  queryFn: () =>
    api.getCompanyGraph({
      graphType:
        graphType.value === "joint_bidders"
          ? "GRAPH_TYPE_JOINT_BIDDERS"
          : "GRAPH_TYPE_PARTNERSHIP",
      year:
        selectedYear.value !== "all" ? Number(selectedYear.value) : undefined,
      minEdgeWeight: debouncedMinEdgeWeight.value,
      minPercentage:
        graphType.value === "joint_bidders"
          ? debouncedMinPercentage.value
          : undefined,
      participantCount:
        graphType.value === "joint_bidders"
          ? participantCount.value
          : undefined,
      focusBins: focusBins.value.length > 0 ? focusBins.value : undefined,
    }),
  staleTime: 10 * 60 * 1000,
  gcTime: 30 * 60 * 1000,
});

const lastUpdated = computed(() => getLastUpdated(data.value));
const nodeCount = computed(() =>
  Number(data.value?.metadata?.returnedNodes || 0),
);
const edgeCount = computed(() =>
  Number(data.value?.metadata?.returnedEdges || 0),
);
const isTruncated = computed(() => data.value?.metadata?.truncated === true);
const isLargeGraph = computed(() => nodeCount.value > 300);

// Build ECharts graph options
// eslint-disable-next-line @typescript-eslint/no-explicit-any
const chartOption = computed<any>(() => {
  if (!data.value?.nodes?.length) return {};

  const nodes = data.value.nodes;
  const edges = data.value.edges || [];

  // Compute value threshold for labels (top 20%)
  const values = nodes.map((n) => Number(n.value || 0)).sort((a, b) => b - a);
  const labelThreshold = values[Math.floor(values.length * 0.2)] || 0;

  const categoryMap: Record<string, number> = {
    customer: 0,
    supplier: 1,
    both: 2,
  };

  const categories = [
    { name: "Заказчик", itemStyle: { color: "#f59e0b" } },
    { name: "Поставщик", itemStyle: { color: "#10b981" } },
    { name: "Заказчик/Поставщик", itemStyle: { color: "#3b82f6" } },
  ];

  const totalNodes = nodes.length;
  const useForceLayout = totalNodes <= 300;
  const disableAnimation = totalNodes > 300;

  const chartNodes = nodes.map((n) => {
    const val = Number(n.value || 0);
    return {
      id: n.id,
      name: n.name || n.id,
      value: val,
      symbolSize: Math.max(8, Math.sqrt(val) * 2),
      category: categoryMap[n.nodeType || "both"] ?? 2,
      label: {
        show: val > labelThreshold,
      },
      // Store full data for click handling
      nodeData: {
        id: n.id,
        name: n.name || n.id,
        nodeType: n.nodeType || "both",
        value: val,
        regionId: n.regionId,
        customerContracts: Number(n.metadata?.customerContracts || 0),
        supplierContracts: Number(n.metadata?.supplierContracts || 0),
        uniquePartners: Number(n.metadata?.uniquePartners || 0),
      } as GraphNodeData,
    };
  });

  const riskColors: Record<string, string> = {
    high: "#ef4444",
    medium: "#f97316",
    low: "#94a3b8",
  };

  const chartEdges = edges.map((e) => ({
    source: e.source,
    target: e.target,
    value: Number(e.weight || 0),
    lineStyle: {
      width: Math.max(1, Math.log(Number(e.weight || 1)) * 1.5),
      color: riskColors[e.metadata?.riskLevel || "low"] || "#94a3b8",
      curveness: 0.1,
    },
    edgeData: {
      weight: Number(e.weight || 0),
      percentage: e.percentage || 0,
      riskLevel: e.metadata?.riskLevel || "low",
      status: e.metadata?.status || "",
      customerPercentage: e.metadata?.customerPercentage || 0,
      supplierPercentage: e.metadata?.supplierPercentage || 0,
    },
  }));

  return {
    tooltip: {
      trigger: "item",
      formatter: (params: Record<string, unknown>) => {
        const data = params.data as Record<string, unknown>;
        if (params.dataType === "node") {
          const nd = data.nodeData as GraphNodeData | undefined;
          if (!nd) return "";
          return `<b>${nd.name}</b><br/>
            БИН: ${nd.id}<br/>
            Контракты: ${nd.value}<br/>
            Партнёры: ${nd.uniquePartners}`;
        }
        if (params.dataType === "edge") {
          const ed = data.edgeData as Record<string, unknown> | undefined;
          if (!ed) return "";
          const src = (data.source as string) || "";
          const tgt = (data.target as string) || "";
          return `${src} → ${tgt}<br/>
            Контрактов: ${ed.weight}<br/>
            ${ed.percentage ? `Процент: ${Number(ed.percentage).toFixed(1)}%` : ""}`;
        }
        return "";
      },
    },
    legend: {
      data: categories.map((c) => c.name),
      bottom: 0,
    },
    animationDuration: disableAnimation ? 0 : 1000,
    series: [
      {
        type: "graph",
        layout: useForceLayout ? "force" : "circular",
        circular: useForceLayout ? undefined : { rotateLabel: true },
        data: chartNodes,
        edges: chartEdges,
        categories,
        roam: true,
        draggable: true,
        label: {
          show: true,
          position: "right",
          fontSize: 10,
        },
        labelLayout: {
          hideOverlap: true,
        },
        emphasis: {
          focus: "adjacency",
          lineStyle: {
            width: 4,
          },
        },
        force: useForceLayout
          ? {
              repulsion: 100,
              edgeLength: [50, 150],
              gravity: 0.1,
              friction: 0.6,
              layoutAnimation: true,
            }
          : undefined,
      },
    ],
  };
});

// Click handler
const handleChartClick = (params: Record<string, unknown>) => {
  if (params.dataType === "node") {
    const data = params.data as { nodeData?: GraphNodeData };
    if (data?.nodeData) {
      selectedNode.value = data.nodeData;
      showNodeModal.value = true;
    }
  }
};

// Filter to company (ego network)
const handleFilterToCompany = (bin: string) => {
  const node = data.value?.nodes?.find((n) => n.id === bin);
  focusBins.value = [bin];
  focusCompanyName.value = node?.name || bin;
  showNodeModal.value = false;
};

const clearFocusBins = () => {
  focusBins.value = [];
  focusCompanyName.value = "";
};

// Reset all filters
const handleReset = () => {
  graphType.value = "partnership";
  selectedYear.value = String(defaultYear.value);
  minEdgeWeight.value = 15;
  debouncedMinEdgeWeight.value = 15;
  minPercentage.value = 50;
  debouncedMinPercentage.value = 50;
  participantCount.value = 2;
  focusBins.value = [];
  focusCompanyName.value = "";
};
</script>

<template>
  <Card>
    <CardHeader>
      <div class="flex items-center justify-between">
        <div class="flex items-center gap-3">
          <div
            class="flex h-8 w-8 items-center justify-center rounded-lg bg-primary/10"
          >
            <Network class="h-4 w-4 text-primary" />
          </div>
          <div>
            <CardTitle>Граф связей компаний</CardTitle>
            <CardDescription>
              Интерактивная визуализация связей между компаниями
            </CardDescription>
          </div>
        </div>
        <div class="flex items-center gap-2">
          <Badge v-if="nodeCount > 0" variant="secondary">
            {{ nodeCount }} узлов, {{ edgeCount }} связей
          </Badge>
          <LastUpdatedLabel :value="lastUpdated" />
        </div>
      </div>
    </CardHeader>

    <CardContent class="space-y-4">
      <!-- Controls -->
      <CompanyGraphControls
        :graph-type="graphType"
        :selected-year="selectedYear"
        :min-edge-weight="minEdgeWeight"
        :min-percentage="minPercentage"
        :participant-count="participantCount"
        :current-year="currentYear"
        @update:graph-type="graphType = $event"
        @update:selected-year="selectedYear = $event"
        @update:min-edge-weight="minEdgeWeight = $event"
        @update:min-percentage="minPercentage = $event"
        @update:participant-count="participantCount = $event"
        @reset="handleReset"
      />

      <!-- Warnings -->
      <div
        v-if="isAllYears"
        class="flex items-center gap-2 rounded-lg border border-destructive/50 bg-destructive/10 px-4 py-3 text-sm text-destructive"
      >
        <AlertTriangle class="h-4 w-4 shrink-0" />
        <span>
          Выбраны все годы (2013-{{ currentYear }}). Для лучшей читаемости
          выберите конкретный год. Минимум контрактов установлен на 20+.
        </span>
      </div>

      <div
        v-if="isTruncated"
        class="flex items-center gap-2 rounded-lg border border-orange-500/50 bg-orange-500/10 px-4 py-3 text-sm text-orange-700 dark:text-orange-400"
      >
        <AlertTriangle class="h-4 w-4 shrink-0" />
        <span>
          Граф был обрезан. Увеличьте минимум контрактов или выберите конкретный
          год для полной визуализации.
        </span>
      </div>

      <div
        v-if="isLargeGraph && !isPending"
        class="flex items-center gap-2 rounded-lg border px-4 py-3 text-sm text-muted-foreground"
      >
        <Info class="h-4 w-4 shrink-0" />
        <span>
          Большой граф ({{ nodeCount }} узлов) — используется круговая
          раскладка. Увеличьте минимум контрактов для графа с физикой (&le;300
          узлов).
        </span>
      </div>

      <!-- Ego network banner -->
      <div
        v-if="focusBins.length > 0"
        class="flex items-center gap-2 rounded-lg border bg-muted/50 px-4 py-2"
      >
        <span class="text-sm">
          Связи компании:
          <strong>{{ focusCompanyName }}</strong>
        </span>
        <Button variant="ghost" size="sm" @click="clearFocusBins">
          <X class="mr-1 h-3.5 w-3.5" />
          Показать все
        </Button>
      </div>

      <!-- Chart -->
      <div v-if="isPending" class="flex items-center justify-center py-20">
        <Skeleton class="h-[600px] w-full rounded-xl" />
      </div>

      <GraphChart
        v-else-if="chartOption.series"
        :option="chartOption"
        height="600px"
        @click="handleChartClick"
      />

      <div
        v-else
        class="flex items-center justify-center py-20 text-muted-foreground"
      >
        Нет данных для отображения
      </div>
    </CardContent>
  </Card>

  <!-- Node details modal -->
  <CompanyGraphNodeModal
    v-model:open="showNodeModal"
    :node="selectedNode"
    @filter-to-company="handleFilterToCompany"
  />
</template>
