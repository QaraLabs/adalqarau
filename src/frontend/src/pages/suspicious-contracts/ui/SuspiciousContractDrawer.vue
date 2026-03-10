<script setup lang="ts">
import { computed } from "vue";
import { useQuery } from "@tanstack/vue-query";
import type { EChartsOption } from "echarts";
import { api } from "@/shared/api";
import type { components } from "@/shared/api/schema";
import {
  Sheet,
  SheetContent,
  SheetHeader,
  SheetTitle,
  SheetDescription,
} from "@/shared/ui/sheet";
import { Badge } from "@/shared/ui/badge";
import { Button } from "@/shared/ui/button";
import { BaseChart } from "@/shared/ui/chart";
import { formatCurrency, formatDate } from "@/shared/lib/formatters";
import { createContractURL, createSearchByBinURL } from "@/shared/lib/goszakup";

type SuspiciousContract =
  components["schemas"]["suspicious_contracts.v1.SuspiciousContract"];

const FACTOR_LABELS: Record<string, string> = {
  low_competition: "Низкая конкуренция",
  price_deviation: "Отклонение цены",
  fragmentation_risk: "Риск дробления",
  link_concentration: "Концентрация связей",
  historical_issues: "Исторические нарушения",
};

const props = defineProps<{
  open: boolean;
  contract: SuspiciousContract | null;
}>();

const emit = defineEmits<{ (e: "update:open", value: boolean): void }>();

const scoreBadgeClass = computed(() => {
  const score = props.contract?.score ?? 0;
  if (score >= 80) return "bg-red-100 text-red-700 hover:bg-red-100";
  if (score >= 60) return "bg-amber-100 text-amber-700 hover:bg-amber-100";
  return "bg-emerald-100 text-emerald-700 hover:bg-emerald-100";
});

const historyQuery = useQuery({
  enabled: computed(() => props.open && !!props.contract?.contractId),
  queryKey: computed(() => [
    "private",
    "suspicious_contracts",
    "history",
    props.contract?.contractId,
  ]),
  queryFn: async () => {
    if (!props.contract?.contractId) return null;
    return api.getSuspiciousContractScoreHistory(
      { contractId: props.contract.contractId },
      { limit: 10 },
    );
  },
});

const timelineOption = computed<EChartsOption>(() => {
  const rows = [...(historyQuery.data.value?.items || [])].reverse();
  return {
    grid: { left: 40, right: 16, top: 20, bottom: 30 },
    tooltip: { trigger: "axis" },
    xAxis: {
      type: "category",
      data: rows.map((item) => formatDate(item.calculatedAt, "short")),
    },
    yAxis: { type: "value", min: 0, max: 100 },
    series: [
      {
        type: "line",
        smooth: true,
        data: rows.map((item) => item.score),
        lineStyle: { width: 3, color: "#f59e0b" },
        itemStyle: { color: "#f59e0b" },
        areaStyle: { opacity: 0.15, color: "#f59e0b" },
      },
    ],
  };
});

const procurementUrl = computed(() => {
  if (!props.contract?.trdBuyId) return "";
  return `https://goszakup.gov.kz/ru/announce/index/${props.contract.trdBuyId}`;
});

function formatFactorLabel(factor: string) {
  return FACTOR_LABELS[factor] || factor;
}

function exportCaseAsText() {
  if (!props.contract) return;

  const payload = [
    `Договор: ${props.contract.contractNumber || props.contract.contractId}`,
    `ID: ${props.contract.contractId}`,
    `Закупка (trdBuyId): ${props.contract.trdBuyId}`,
    `Заказчик: ${props.contract.customerBin}`,
    `Поставщик: ${props.contract.supplierBin}`,
    `Сумма: ${formatCurrency(props.contract.contractSum)} KZT`,
    `Статус: ${props.contract.statusId}`,
    `Балл: ${props.contract.score}`,
    `Уровень риска: ${props.contract.riskLevel}`,
    "",
    "Основные причины:",
    ...props.contract.topReasons.map(
      (reason, index) => `${index + 1}. ${reason}`,
    ),
    "",
    "Факторный вклад:",
    ...props.contract.factorBreakdowns.map(
      (factor) =>
        `- ${formatFactorLabel(factor.factor)}: значение=${factor.value}, вес=${factor.weight}, вклад=${factor.contribution}`,
    ),
  ].join("\n");

  const blob = new Blob([payload], { type: "text/plain;charset=utf-8" });
  const url = URL.createObjectURL(blob);
  const link = document.createElement("a");
  link.href = url;
  link.download = `suspicious-contract-${props.contract.contractId}.txt`;
  link.click();
  URL.revokeObjectURL(url);
}
</script>

<template>
  <Sheet :open="open" @update:open="emit('update:open', $event)">
    <SheetContent side="right" class="w-full overflow-y-auto sm:max-w-2xl">
      <SheetHeader v-if="contract">
        <SheetTitle class="pr-8"
          >Кейс:
          {{ contract.contractNumber || contract.contractId }}</SheetTitle
        >
        <SheetDescription>
          Обновлено {{ formatDate(contract.lastUpdateDate, "dateTimeSeconds") }}
        </SheetDescription>
      </SheetHeader>

      <div v-if="contract" class="space-y-6 py-4">
        <div class="rounded-lg border p-4">
          <div class="mb-2 flex items-center justify-between">
            <h3 class="text-sm font-semibold">Почему кейс рискованный</h3>
            <Badge :class="scoreBadgeClass">Балл {{ contract.score }}</Badge>
          </div>

          <div class="space-y-2">
            <p
              v-for="(reason, index) in contract.topReasons"
              :key="`${contract.contractId}-${index}`"
              class="text-sm text-muted-foreground"
            >
              {{ index + 1 }}. {{ reason }}
            </p>
          </div>
        </div>

        <div class="rounded-lg border p-4">
          <h3 class="mb-3 text-sm font-semibold">Факторный вклад</h3>
          <div class="space-y-3">
            <div
              v-for="factor in contract.factorBreakdowns"
              :key="factor.factor"
              class="space-y-1"
            >
              <div class="flex items-center justify-between text-xs">
                <span class="font-medium">{{
                  formatFactorLabel(factor.factor)
                }}</span>
                <span class="text-muted-foreground">
                  значение {{ factor.value }} · вес {{ factor.weight }} · вклад
                  {{ factor.contribution }}
                </span>
              </div>
              <div class="h-2 w-full rounded bg-muted">
                <div
                  class="h-2 rounded bg-amber-500"
                  :style="{
                    width: `${Math.max(2, Math.min(100, factor.contribution))}%`,
                  }"
                />
              </div>
            </div>
          </div>
        </div>

        <div class="rounded-lg border p-4">
          <h3 class="mb-3 text-sm font-semibold">Мини-таймлайн балла</h3>
          <BaseChart
            v-if="historyQuery.data.value?.items?.length"
            :option="timelineOption"
            class="h-52"
          />
          <p v-else class="text-sm text-muted-foreground">
            История пока отсутствует
          </p>
        </div>

        <div class="rounded-lg border p-4">
          <h3 class="mb-3 text-sm font-semibold">Связанные ссылки</h3>
          <div class="flex flex-wrap gap-2">
            <a
              :href="createContractURL(contract.contractId)"
              target="_blank"
              rel="noopener noreferrer"
              class="text-sm text-primary underline-offset-4 hover:underline"
            >
              Договор
            </a>
            <a
              v-if="contract.trdBuyId"
              :href="procurementUrl"
              target="_blank"
              rel="noopener noreferrer"
              class="text-sm text-primary underline-offset-4 hover:underline"
            >
              Закупка
            </a>
            <a
              :href="createSearchByBinURL(contract.customerBin)"
              target="_blank"
              rel="noopener noreferrer"
              class="text-sm text-primary underline-offset-4 hover:underline"
            >
              Заказчик
            </a>
            <a
              :href="createSearchByBinURL(contract.supplierBin)"
              target="_blank"
              rel="noopener noreferrer"
              class="text-sm text-primary underline-offset-4 hover:underline"
            >
              Поставщик
            </a>
          </div>
        </div>

        <div class="flex justify-end">
          <Button variant="outline" @click="exportCaseAsText"
            >Экспорт карточки</Button
          >
        </div>
      </div>
    </SheetContent>
  </Sheet>
</template>
