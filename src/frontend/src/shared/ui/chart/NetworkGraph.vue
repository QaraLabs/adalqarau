<script setup lang="ts">
import {
  ref,
  onMounted,
  onBeforeUnmount,
  watch,
  type HTMLAttributes,
} from "vue";
import { Network, type Options, type Data } from "vis-network";
import { DataSet } from "vis-data";
import { useSettingsStore } from "@/shared/stores/settings";
import { cn } from "@/shared/ui/utils";

export interface NetworkNode {
  id: string;
  label: string;
  group?: string;
  value?: number;
  title?: string;
  // Custom data passed through on click
  data?: Record<string, unknown>;
}

export interface NetworkEdge {
  from: string;
  to: string;
  value?: number;
  title?: string;
  color?: string;
  // Custom data passed through on click
  data?: Record<string, unknown>;
}

const props = defineProps<{
  nodes: NetworkNode[];
  edges: NetworkEdge[];
  height?: string;
  class?: HTMLAttributes["class"];
  loading?: boolean;
}>();

const emit = defineEmits<{
  "node-click": [nodeId: string, nodeData: Record<string, unknown> | undefined];
  "edge-click": [edgeId: string, edgeData: Record<string, unknown> | undefined];
}>();

const containerRef = ref<HTMLDivElement | null>(null);
let network: Network | null = null;

const settingsStore = useSettingsStore();

function getOptions(): Options {
  const isDark = settingsStore.theme === "dark";
  const fontColor = isDark ? "#e5e7eb" : "#1f2937";
  const bgColor = isDark ? "#09090b" : "#ffffff";
  const borderColor = isDark ? "#27272a" : "#e5e7eb";

  return {
    autoResize: true,
    nodes: {
      shape: "dot",
      scaling: {
        min: 8,
        max: 40,
        label: { enabled: true, min: 11, max: 18 },
      },
      font: {
        color: fontColor,
        size: 12,
        face: "Inter, system-ui, sans-serif",
        strokeWidth: 3,
        strokeColor: bgColor,
      },
      borderWidth: 2,
      borderWidthSelected: 3,
      color: {
        border: borderColor,
        highlight: { border: "#3b82f6", background: "#60a5fa" },
        hover: { border: "#3b82f6", background: "#93bbfd" },
      },
    },
    edges: {
      scaling: {
        min: 1,
        max: 6,
      },
      smooth: {
        enabled: true,
        type: "continuous",
        roundness: 0.15,
      },
      hoverWidth: 1.5,
      selectionWidth: 2,
      color: {
        inherit: false,
        opacity: 0.6,
        highlight: "#3b82f6",
        hover: "#3b82f6",
      },
    },
    physics: {
      enabled: true,
      solver: "forceAtlas2Based",
      forceAtlas2Based: {
        gravitationalConstant: -40,
        centralGravity: 0.01,
        springLength: 100,
        springConstant: 0.04,
        damping: 0.4,
        avoidOverlap: 0.3,
      },
      stabilization: {
        enabled: true,
        iterations: 200,
        updateInterval: 25,
      },
      maxVelocity: 50,
      minVelocity: 0.5,
    },
    interaction: {
      hover: true,
      tooltipDelay: 150,
      hideEdgesOnDrag: true,
      hideEdgesOnZoom: true,
      multiselect: false,
      navigationButtons: false,
      keyboard: false,
    },
    groups: {
      customer: {
        color: {
          background: "#fbbf24",
          border: "#d97706",
          highlight: { background: "#fcd34d", border: "#b45309" },
          hover: { background: "#fde68a", border: "#d97706" },
        },
      },
      supplier: {
        color: {
          background: "#34d399",
          border: "#059669",
          highlight: { background: "#6ee7b7", border: "#047857" },
          hover: { background: "#a7f3d0", border: "#059669" },
        },
      },
      both: {
        color: {
          background: "#60a5fa",
          border: "#2563eb",
          highlight: { background: "#93c5fd", border: "#1d4ed8" },
          hover: { background: "#bfdbfe", border: "#2563eb" },
        },
      },
    },
    layout: {
      improvedLayout: true,
      randomSeed: 42,
    },
  };
}

function buildData(): Data {
  const nodes = props.nodes.map((n) => ({
    id: n.id,
    label: n.label,
    group: n.group,
    value: n.value || 1,
    title: n.title,
  }));

  const edges = props.edges.map((e, i) => ({
    id: `e-${i}`,
    from: e.from,
    to: e.to,
    value: e.value,
    title: e.title,
    color: e.color
      ? { color: e.color, opacity: 0.6 }
      : { color: "#94a3b8", opacity: 0.4 },
  }));

  return {
    nodes: new DataSet(nodes),
    edges: new DataSet(edges),
  };
}

function initNetwork() {
  if (!containerRef.value) return;
  if (network) {
    network.destroy();
    network = null;
  }

  if (props.nodes.length === 0) return;

  const data = buildData();
  const options = getOptions();

  network = new Network(containerRef.value, data, options);

  network.on("click", (params) => {
    if (params.nodes?.length > 0) {
      const nodeId = params.nodes[0] as string;
      const node = props.nodes.find((n) => n.id === nodeId);
      emit("node-click", nodeId, node?.data);
    } else if (params.edges?.length > 0) {
      const edgeId = params.edges[0] as string;
      const idx = Number(edgeId.replace("e-", ""));
      emit("edge-click", edgeId, props.edges[idx]?.data);
    }
  });

  // After stabilization, keep physics but reduce velocity for calmer layout
  network.once("stabilizationIterationsDone", () => {
    network?.setOptions({ physics: { maxVelocity: 30, minVelocity: 0.75 } });
  });

  // Re-enable active physics on drag, settle after release
  network.on("dragStart", () => {
    network?.setOptions({ physics: { enabled: true } });
  });
  network.on("dragEnd", () => {
    // Let the graph settle briefly, then calm down
    setTimeout(() => {
      network?.setOptions({ physics: { maxVelocity: 30, minVelocity: 0.75 } });
    }, 1500);
  });
}

onMounted(() => {
  initNetwork();
});

onBeforeUnmount(() => {
  if (network) {
    network.destroy();
    network = null;
  }
});

// Re-init when data changes
watch(
  () => [props.nodes, props.edges],
  () => {
    initNetwork();
  },
);

// Re-init on theme change
watch(
  () => settingsStore.theme,
  () => {
    initNetwork();
  },
);

defineExpose({
  fit: () =>
    network?.fit({
      animation: { duration: 300, easingFunction: "easeInOutQuad" },
    }),
  network: () => network,
});
</script>

<template>
  <div
    :class="cn('relative w-full rounded-lg border bg-background', props.class)"
    :style="{ height: height || '700px' }"
  >
    <div
      v-if="loading"
      class="absolute inset-0 z-10 flex items-center justify-center rounded-lg bg-background/80"
    >
      <div class="flex flex-col items-center gap-2 text-muted-foreground">
        <div
          class="h-8 w-8 animate-spin rounded-full border-4 border-muted border-t-primary"
        />
        <span class="text-sm">Загрузка графа...</span>
      </div>
    </div>
    <div ref="containerRef" class="h-full w-full" />
    <!-- Legend -->
    <div
      v-if="nodes.length > 0"
      class="absolute bottom-3 left-3 flex items-center gap-4 rounded-md bg-background/90 px-3 py-1.5 text-xs backdrop-blur"
    >
      <span class="flex items-center gap-1.5">
        <span class="inline-block h-3 w-3 rounded-full bg-amber-400" />
        Заказчик
      </span>
      <span class="flex items-center gap-1.5">
        <span class="inline-block h-3 w-3 rounded-full bg-emerald-400" />
        Поставщик
      </span>
      <span class="flex items-center gap-1.5">
        <span class="inline-block h-3 w-3 rounded-full bg-blue-400" />
        Заказчик/Поставщик
      </span>
    </div>
  </div>
</template>
