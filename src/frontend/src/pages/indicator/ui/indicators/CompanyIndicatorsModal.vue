<script setup lang="ts">
import { computed, ref, watch } from "vue";
import { useQuery, keepPreviousData } from "@tanstack/vue-query";
import {
  ArrowDownUp,
  Users,
  AlertTriangle,
  TrendingDown,
  FileWarning,
  UserCheck,
  CircleDollarSign,
  Scissors,
  X,
  ExternalLink,
  Loader2,
} from "lucide-vue-next";
import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
} from "@/shared/ui/dialog";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/shared/ui/table";
import { Badge } from "@/shared/ui/badge";
import { Button } from "@/shared/ui/button";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/shared/ui/select";
import { Skeleton } from "@/shared/ui/skeleton";
import { api, type SortIndicator } from "@/shared/api";
import { TablePagination } from "@/entities/indicator";

interface Props {
  open: boolean;
  bin: string;
  companyName: string;
}

const props = defineProps<Props>();
const emit = defineEmits<{
  (e: "update:open", value: boolean): void;
}>();

const INDICATOR_CONFIG = {
  SORT_INDICATOR_CONTRACT_SUM_INCREASE: {
    label: "Увеличение суммы",
    icon: ArrowDownUp,
    color: "text-blue-500",
    bgColor: "bg-blue-500/10",
  },
  SORT_INDICATOR_PARTNERSHIP_INTENSITY: {
    label: "Интенсивность партнерства",
    icon: Users,
    color: "text-purple-500",
    bgColor: "bg-purple-500/10",
  },
  SORT_INDICATOR_ACCELERATED_PAYMENTS: {
    label: "Ускоренное согласование",
    icon: AlertTriangle,
    color: "text-amber-500",
    bgColor: "bg-amber-500/10",
  },
  SORT_INDICATOR_SUPER_DUMPING: {
    label: "Сверх демпинг",
    icon: TrendingDown,
    color: "text-red-500",
    bgColor: "bg-red-500/10",
  },
  SORT_INDICATOR_MINIMAL_DUMPING: {
    label: "Минимальный демпинг",
    icon: FileWarning,
    color: "text-orange-500",
    bgColor: "bg-orange-500/10",
  },
  SORT_INDICATOR_JOINT_BIDDERS: {
    label: "Совместное участие",
    icon: UserCheck,
    color: "text-green-500",
    bgColor: "bg-green-500/10",
  },
  SORT_INDICATOR_ANOMALOUS_PRICES: {
    label: "Аномальные суммы",
    icon: CircleDollarSign,
    color: "text-pink-500",
    bgColor: "bg-pink-500/10",
  },
  SORT_INDICATOR_CONTRACT_FRAGMENTATION: {
    label: "Фрагментация",
    icon: Scissors,
    color: "text-cyan-500",
    bgColor: "bg-cyan-500/10",
  },
} as const;

type IndicatorType = keyof typeof INDICATOR_CONFIG;

const page = ref(1);
const indicatorFilter = ref<SortIndicator | "all">("all");

watch(
  () => props.open,
  (newOpen) => {
    if (newOpen) {
      page.value = 1;
      indicatorFilter.value = "all";
    }
  },
);

const { data, isPending, isFetching } = useQuery({
  queryKey: computed(() => [
    "private",
    "company_indicators",
    props.bin,
    page.value,
    indicatorFilter.value,
  ]),
  enabled: computed(() => props.open && !!props.bin),
  queryFn: () =>
    api.getCompanyIndicators(
      { bin: props.bin },
      {
        "pagination.page": page.value,
        "pagination.limit": 10,
        indicatorType:
          indicatorFilter.value === "all" ? undefined : indicatorFilter.value,
      },
    ),
  placeholderData: keepPreviousData,
  staleTime: 2 * 60 * 1000,
  gcTime: 10 * 60 * 1000,
});

const appearances = computed(() => data.value?.appearances || []);
const pageInfo = computed(() => data.value?.page);

function getIndicatorConfig(type: string) {
  return (
    INDICATOR_CONFIG[type as IndicatorType] || {
      label: type,
      icon: AlertTriangle,
      color: "text-gray-500",
      bgColor: "bg-gray-500/10",
    }
  );
}

function getRoleLabel(role: string) {
  switch (role) {
    case "COMPANY_ROLE_CUSTOMER":
      return "Заказчик";
    case "COMPANY_ROLE_SUPPLIER":
      return "Поставщик";
    case "COMPANY_ROLE_TENDER_PARTICIPANT":
      return "Участник";
    default:
      return role;
  }
}

function formatDetails(appearance: (typeof appearances.value)[number]) {
  const details = appearance.details;
  if (!details) return "";

  if (details.dumpingContract) {
    const d = details.dumpingContract;
    return `Демпинг: ${d.dumpingPercentage?.toFixed(1)}%, Сумма: ${formatSum(d.totalContractSum)}`;
  }
  if (details.contractDiff) {
    const d = details.contractDiff;
    return `Разница: ${d.contractSumDiffPercent?.toFixed(1)}%, Кол-во договоров: ${d.contractCount}`;
  }
  if (details.customerSupplierPair) {
    const d = details.customerSupplierPair;
    return `Договоров: ${d.count}, Доля заказчика: ${d.customerPercentage?.toFixed(1)}%`;
  }
  if (details.problematicContract) {
    const d = details.problematicContract;
    return `Договор: ${d.contractNumberSys}, Сумма: ${formatSum(d.paySum)}`;
  }
  if (details.frequentCobidders) {
    const d = details.frequentCobidders;
    return `Совместных тендеров: ${d.jointTenderCount}, Доля: ${d.maxPercentage?.toFixed(1)}%`;
  }
  if (details.anomalousPrices) {
    const d = details.anomalousPrices;
    return `Цена: ${formatSum(d.actualPrice)}, Код ТРУ: ${d.refEnstruCode}`;
  }
  if (details.contractFragmentation) {
    const d = details.contractFragmentation;
    return `Договоров: ${d.contractCount}, Сумма: ${formatSum(d.totalSum)}`;
  }
  return "";
}

function formatSum(sum: number | undefined): string {
  if (sum === undefined) return "N/A";
  return new Intl.NumberFormat("ru-RU", {
    style: "currency",
    currency: "KZT",
    maximumFractionDigits: 0,
  }).format(sum);
}

function closeModal() {
  emit("update:open", false);
}
</script>

<template>
  <Dialog :open="open" @update:open="emit('update:open', $event)">
    <DialogContent class="flex max-h-[90vh] max-w-4xl flex-col">
      <DialogHeader class="flex-shrink-0">
        <div class="flex items-center justify-between">
          <DialogTitle class="text-lg font-semibold">
            {{ companyName }}
            <span class="ml-2 font-mono text-sm text-muted-foreground">{{
              bin
            }}</span>
          </DialogTitle>
          <Button variant="ghost" size="icon" @click="closeModal">
            <X class="h-4 w-4" />
          </Button>
        </div>
      </DialogHeader>

      <div
        class="flex flex-shrink-0 flex-wrap items-center gap-3 border-b py-2"
      >
        <div class="flex w-full min-w-0 flex-wrap items-center gap-2 sm:w-auto">
          <span class="text-sm text-muted-foreground">Фильтр:</span>
          <Select v-model="indicatorFilter" @update:model-value="page = 1">
            <SelectTrigger class="w-full sm:w-56">
              <SelectValue placeholder="Все индикаторы" />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value="all">Все индикаторы</SelectItem>
              <SelectItem
                v-for="(config, key) in INDICATOR_CONFIG"
                :key="key"
                :value="key"
              >
                <div class="flex items-center gap-2">
                  <component
                    :is="config.icon"
                    :class="['h-4 w-4', config.color]"
                  />
                  {{ config.label }}
                </div>
              </SelectItem>
            </SelectContent>
          </Select>
        </div>

        <a
          :href="`https://goszakup.gov.kz/ru/registry/company/${data?.company?.pid}`"
          target="_blank"
          rel="noopener noreferrer"
          class="flex w-full items-center justify-end gap-1 text-sm text-primary hover:underline sm:ml-auto sm:w-auto"
        >
          Открыть на GosZakup
          <ExternalLink class="h-3 w-3" />
        </a>
      </div>

      <div class="min-h-0 flex-1 overflow-auto py-4">
        <div v-if="isPending && !isFetching" class="space-y-3">
          <Skeleton v-for="i in 5" :key="i" class="h-16 w-full" />
        </div>

        <div
          v-else-if="appearances.length === 0"
          class="py-12 text-center text-muted-foreground"
        >
          <AlertTriangle class="mx-auto mb-4 h-12 w-12 opacity-50" />
          <p>Индикаторы не найдены</p>
        </div>

        <div v-else class="relative rounded-md border">
          <Table>
            <TableHeader>
              <TableRow>
                <TableHead class="w-40">Индикатор</TableHead>
                <TableHead class="w-24">Роль</TableHead>
                <TableHead>Контрагент</TableHead>
                <TableHead class="w-20">Год</TableHead>
                <TableHead>Детали</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              <TableRow v-for="appearance in appearances" :key="appearance.id">
                <TableCell>
                  <div
                    :class="[
                      'flex items-center gap-2 rounded-md px-2 py-1',
                      getIndicatorConfig(appearance.indicatorType || '')
                        .bgColor,
                    ]"
                  >
                    <component
                      :is="
                        getIndicatorConfig(appearance.indicatorType || '').icon
                      "
                      :class="[
                        'h-4 w-4',
                        getIndicatorConfig(appearance.indicatorType || '')
                          .color,
                      ]"
                    />
                    <span class="text-xs">{{
                      getIndicatorConfig(appearance.indicatorType || "").label
                    }}</span>
                  </div>
                </TableCell>
                <TableCell>
                  <Badge variant="outline">
                    {{ getRoleLabel(appearance.role || "") }}
                  </Badge>
                </TableCell>
                <TableCell>
                  <div class="flex flex-col">
                    <span class="text-sm font-medium">{{
                      appearance.counterparty?.name
                    }}</span>
                    <span class="font-mono text-xs text-muted-foreground">{{
                      appearance.counterparty?.bin
                    }}</span>
                  </div>
                </TableCell>
                <TableCell>
                  <Badge variant="secondary">{{ appearance.year }}</Badge>
                </TableCell>
                <TableCell>
                  <span class="text-sm text-muted-foreground">
                    {{ formatDetails(appearance) }}
                  </span>
                </TableCell>
              </TableRow>
            </TableBody>
          </Table>
          <!-- Loading overlay for pagination -->
          <div
            v-if="isFetching && !isPending"
            class="absolute inset-0 z-10 flex items-center justify-center rounded-md bg-background/60 backdrop-blur-[1px]"
          >
            <Loader2 class="h-8 w-8 animate-spin text-muted-foreground" />
          </div>
        </div>
      </div>

      <div v-if="pageInfo && appearances.length > 0" class="flex-shrink-0 pt-2">
        <TablePagination v-model="page" :total="pageInfo?.totalPages" />
      </div>
    </DialogContent>
  </Dialog>
</template>
