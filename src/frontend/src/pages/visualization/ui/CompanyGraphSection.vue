<script setup lang="ts">
import { computed, ref, watch } from "vue";
import { useQuery } from "@tanstack/vue-query";
import { Network, AlertTriangle, X, ZoomIn, Search } from "lucide-vue-next";
import {
  Card,
  CardHeader,
  CardTitle,
  CardDescription,
  CardContent,
} from "@/shared/ui/card";
import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
} from "@/shared/ui/dialog";
import {
  NetworkGraph,
  type NetworkNode,
  type NetworkEdge,
} from "@/shared/ui/chart";
import { Skeleton } from "@/shared/ui/skeleton";
import { Badge } from "@/shared/ui/badge";
import { Button } from "@/shared/ui/button";
import { Input } from "@/shared/ui/input";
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
const minPercentage = ref(70);
const participantCount = ref(2);
const focusBins = ref<string[]>([]);
const focusCompanyName = ref("");
const selectedNode = ref<GraphNodeData | null>(null);
const showNodeModal = ref(false);
const selectedEdge = ref<Record<string, unknown> | null>(null);
const showEdgeModal = ref(false);
const graphRef = ref<InstanceType<typeof NetworkGraph> | null>(null);

// Debounce timer
const debouncedMinEdgeWeight = ref(15);
const debouncedMinPercentage = ref(70);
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
      minPercentage: debouncedMinPercentage.value,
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

// Build vis-network data
const riskColors: Record<string, string> = {
  high: "#ef4444",
  medium: "#f97316",
  low: "#94a3b8",
};

const graphNodes = computed<NetworkNode[]>(() => {
  if (!data.value?.nodes?.length) return [];

  return data.value.nodes.map((n) => {
    const val = Number(n.value || 0);
    const id = n.id ?? "";
    const name = n.name || id;
    return {
      id,
      label: id,
      group: n.nodeType || "both",
      value: val,
      title: `<b>${name}</b><br>БИН: ${id}<br>Контракты: ${val}<br>Партнёры: ${Number(n.metadata?.uniquePartners || 0)}`,
      data: {
        id,
        name,
        nodeType: n.nodeType || "both",
        value: val,
        regionId: n.regionId,
        customerContracts: Number(n.metadata?.customerContracts || 0),
        supplierContracts: Number(n.metadata?.supplierContracts || 0),
        uniquePartners: Number(n.metadata?.uniquePartners || 0),
      } satisfies GraphNodeData,
    };
  });
});

const graphEdges = computed<NetworkEdge[]>(() => {
  if (!data.value?.edges?.length) return [];

  return data.value.edges.map((e) => ({
    from: e.source!,
    to: e.target!,
    value: Number(e.weight || 0),
    color: riskColors[e.metadata?.riskLevel || "low"] || "#94a3b8",
    title: `${e.source} → ${e.target}<br>Контрактов: ${e.weight}${e.percentage ? `<br>Процент: ${Number(e.percentage).toFixed(1)}%` : ""}`,
    data: {
      source: e.source,
      target: e.target,
      weight: Number(e.weight || 0),
      percentage: e.percentage || 0,
      riskLevel: e.metadata?.riskLevel || "low",
      customerPercentage: e.metadata?.customerPercentage || 0,
      supplierPercentage: e.metadata?.supplierPercentage || 0,
    },
  }));
});

// Click handler
const handleNodeClick = (
  _nodeId: string,
  nodeData: Record<string, unknown> | undefined,
) => {
  if (nodeData) {
    selectedNode.value = nodeData as unknown as GraphNodeData;
    showNodeModal.value = true;
  }
};

// Edge click handler
const handleEdgeClick = (
  _edgeId: string,
  edgeData: Record<string, unknown> | undefined,
) => {
  if (edgeData) {
    // Enrich with company names
    const srcNode = data.value?.nodes?.find((n) => n.id === edgeData.source);
    const tgtNode = data.value?.nodes?.find((n) => n.id === edgeData.target);
    selectedEdge.value = {
      ...edgeData,
      sourceName: srcNode?.name || edgeData.source,
      targetName: tgtNode?.name || edgeData.target,
    };
    showEdgeModal.value = true;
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
  minPercentage.value = 70;
  debouncedMinPercentage.value = 70;
  participantCount.value = 2;
  focusBins.value = [];
  focusCompanyName.value = "";
};

const handleFitGraph = () => {
  graphRef.value?.fit();
};

// Search
const searchQuery = ref("");
const searchResults = computed(() => {
  const q = searchQuery.value.trim().toLowerCase();
  if (!q || q.length < 3 || !data.value?.nodes?.length) return [];
  return data.value.nodes
    .filter(
      (n) =>
        n.id?.toLowerCase().includes(q) || n.name?.toLowerCase().includes(q),
    )
    .slice(0, 8);
});

const handleSearchSelect = (bin: string) => {
  searchQuery.value = "";
  const net = graphRef.value?.network();
  if (net) {
    net.selectNodes([bin], true);
    net.focus(bin, {
      scale: 1.5,
      animation: { duration: 500, easingFunction: "easeInOutQuad" },
    });
  }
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
          <LastUpdatedLabel
            :value="lastUpdated"
            refresh-target="REFRESH_TARGET_VISUALIZATION"
          />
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

      <!-- Graph -->
      <div v-if="isPending" class="flex items-center justify-center py-20">
        <Skeleton class="h-[700px] w-full rounded-xl" />
      </div>

      <template v-else-if="graphNodes.length > 0">
        <div class="flex items-end justify-between gap-4">
          <!-- Search -->
          <div class="relative w-72">
            <div class="relative">
              <Search
                class="absolute top-1/2 left-2.5 h-4 w-4 -translate-y-1/2 text-muted-foreground"
              />
              <Input
                v-model="searchQuery"
                placeholder="Поиск по БИН или названию..."
                class="pl-9"
              />
            </div>
            <div
              v-if="searchResults.length > 0"
              class="absolute z-20 mt-1 w-full rounded-md border bg-popover p-1 shadow-md"
            >
              <button
                v-for="result in searchResults"
                :key="result.id"
                class="flex w-full flex-col items-start rounded-sm px-2 py-1.5 text-left text-sm hover:bg-accent"
                @click="handleSearchSelect(result.id!)"
              >
                <span class="font-medium">{{ result.name }}</span>
                <span class="text-xs text-muted-foreground">{{
                  result.id
                }}</span>
              </button>
            </div>
          </div>
          <Button variant="outline" size="sm" @click="handleFitGraph">
            <ZoomIn class="mr-1.5 h-3.5 w-3.5" />
            Вписать в экран
          </Button>
        </div>
        <NetworkGraph
          ref="graphRef"
          :nodes="graphNodes"
          :edges="graphEdges"
          height="700px"
          @node-click="handleNodeClick"
          @edge-click="handleEdgeClick"
        />
      </template>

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

  <!-- Edge details modal -->
  <Dialog :open="showEdgeModal" @update:open="showEdgeModal = $event">
    <DialogContent class="max-w-md">
      <DialogHeader>
        <DialogTitle class="text-base">Связь между компаниями</DialogTitle>
      </DialogHeader>
      <div v-if="selectedEdge" class="space-y-4">
        <div class="space-y-2">
          <div class="rounded-lg border p-3">
            <div class="text-xs text-muted-foreground">Заказчик</div>
            <div class="font-medium">{{ selectedEdge.sourceName }}</div>
            <code class="text-xs text-muted-foreground">{{
              selectedEdge.source
            }}</code>
          </div>
          <div class="rounded-lg border p-3">
            <div class="text-xs text-muted-foreground">Поставщик</div>
            <div class="font-medium">{{ selectedEdge.targetName }}</div>
            <code class="text-xs text-muted-foreground">{{
              selectedEdge.target
            }}</code>
          </div>
        </div>
        <div class="grid grid-cols-3 gap-3">
          <div class="rounded-lg border p-3 text-center">
            <div class="text-2xl font-bold">{{ selectedEdge.weight }}</div>
            <div class="text-xs text-muted-foreground">Контрактов</div>
          </div>
          <div class="rounded-lg border p-3 text-center">
            <div class="text-2xl font-bold">
              {{ Number(selectedEdge.customerPercentage).toFixed(1) }}%
            </div>
            <div class="text-xs text-muted-foreground">% заказчика</div>
          </div>
          <div class="rounded-lg border p-3 text-center">
            <div class="text-2xl font-bold">
              {{ Number(selectedEdge.supplierPercentage).toFixed(1) }}%
            </div>
            <div class="text-xs text-muted-foreground">% поставщика</div>
          </div>
        </div>
      </div>
    </DialogContent>
  </Dialog>
</template>
