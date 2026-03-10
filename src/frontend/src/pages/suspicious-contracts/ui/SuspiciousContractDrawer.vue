<script setup lang="ts">
import { computed } from "vue";
import { useQuery } from "@tanstack/vue-query";
import type { EChartsOption } from "echarts";
import { api } from "@/shared/api";
import type { components } from "@/shared/api/schema";
import {
  Sheet,
  SheetContent,
  SheetDescription,
  SheetHeader,
  SheetTitle,
} from "@/shared/ui/sheet";
import { Badge } from "@/shared/ui/badge";
import { Button } from "@/shared/ui/button";
import { BaseChart } from "@/shared/ui/chart";
import { formatCurrency, formatDate } from "@/shared/lib/formatters";
import { createCompanyURL, createContractURL } from "@/shared/lib/goszakup";

type SuspiciousContract =
  components["schemas"]["suspicious_contracts.v1.SuspiciousContract"];

const FACTOR_LABELS: Record<string, string> = {
  low_competition: "Низкая конкуренция",
  price_deviation: "Отклонение цены",
  fragmentation_risk: "Риск дробления",
  link_concentration: "Концентрация связи заказчика и поставщика",
  historical_issues: "Историческая проблемность",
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

function parseNumericId(value: string | number | null | undefined): number {
  if (typeof value === "number") return Number.isFinite(value) ? value : 0;
  if (typeof value === "string") {
    const parsed = Number(value);
    return Number.isFinite(parsed) ? parsed : 0;
  }
  return 0;
}

const customerUrl = computed(() => {
  const customerPid = parseNumericId(props.contract?.customerPid);
  if (customerPid <= 0) return "";
  return createCompanyURL(customerPid);
});

const supplierUrl = computed(() => {
  const supplierPid = parseNumericId(props.contract?.supplierPid);
  if (supplierPid <= 0) return "";
  return createCompanyURL(supplierPid);
});

const participants = computed(() => props.contract?.participants || []);

function formatFactorLabel(factor: string) {
  return FACTOR_LABELS[factor] || "Неизвестный фактор";
}

function toFiniteNumber(value: number | string | null | undefined): number | null {
  if (typeof value === "number") {
    return Number.isFinite(value) ? value : null;
  }

  if (typeof value === "string") {
    const parsed = Number(value);
    return Number.isFinite(parsed) ? parsed : null;
  }

  return null;
}

function formatWeight(weight: number | null | undefined) {
  const normalizedWeight = toFiniteNumber(weight);
  if (normalizedWeight === null) return "—";
  return `${Math.round(normalizedWeight * 100)}%`;
}

function formatContribution(contribution: number | null | undefined) {
  const normalizedContribution = toFiniteNumber(contribution);
  if (normalizedContribution === null) return "—";

  return normalizedContribution.toLocaleString("ru-RU", {
    minimumFractionDigits: 0,
    maximumFractionDigits: 2,
  });
}

function formatFactorValue(value: number | null | undefined) {
  const normalizedValue = toFiniteNumber(value);
  if (normalizedValue === null) return "—";
  return normalizedValue.toLocaleString("ru-RU", {
    minimumFractionDigits: 0,
    maximumFractionDigits: 2,
  });
}

function formatRiskLevel(riskLevel: string) {
  if (riskLevel === "high") return "Высокий";
  if (riskLevel === "medium") return "Средний";
  if (riskLevel === "low") return "Низкий";
  return "Не определен";
}

function factorBarWidth(contribution: number | null | undefined) {
  const normalizedContribution = toFiniteNumber(contribution);
  if (normalizedContribution === null) return "2%";
  return `${Math.max(2, Math.min(100, Math.round(normalizedContribution)))}%`;
}

function exportCaseAsText() {
  if (!props.contract) return;

  const participantsText = participants.value.length
    ? participants.value.map((item, index) => {
        const name = item.supplierName || "Без названия";
        const participantPid = parseNumericId(item.supplierPid);
        const pidText = participantPid > 0 ? `, PID ${participantPid}` : "";
        return `${index + 1}. ${name} (БИН ${item.supplierBin}${pidText})`;
      })
    : ["Участники не найдены"];

  const payload = [
    `Номер договора: ${props.contract.contractNumber || props.contract.contractId}`,
    `ID договора: ${props.contract.contractId}`,
    `Закупка: ${props.contract.trdBuyId}`,
    `Заказчик: ${props.contract.customerName || "Без названия"} (БИН ${props.contract.customerBin})`,
    `Поставщик: ${props.contract.supplierName || "Без названия"} (БИН ${props.contract.supplierBin})`,
    `Сумма договора: ${formatCurrency(props.contract.contractSum)} ₸`,
    `Статус договора: ${props.contract.statusId}`,
    `Итоговый балл: ${props.contract.score}`,
    `Уровень риска: ${formatRiskLevel(props.contract.riskLevel)}`,
    "",
    "Участники закупки:",
    ...participantsText,
    "",
    "Почему договор отмечен как рискованный:",
    ...props.contract.topReasons.map(
      (reason, index) => `${index + 1}. ${reason}`,
    ),
    "",
    "Расчет балла по факторам:",
    ...props.contract.factorBreakdowns.map(
      (factor) =>
        `- ${formatFactorLabel(factor.factor)}: оценка ${factor.value} из 100, вес ${formatWeight(factor.weight)}, вклад ${formatContribution(factor.contribution)}`,
    ),
  ].join("\n");

  const blob = new Blob([payload], { type: "text/plain;charset=utf-8" });
  const url = URL.createObjectURL(blob);
  const link = document.createElement("a");
  link.href = url;
  link.download = `kartochka-dogovora-${props.contract.contractId}.txt`;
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
          <div class="mb-3 flex items-center justify-between gap-2">
            <h3 class="text-sm font-semibold">Основная информация</h3>
            <Badge :class="scoreBadgeClass"
              >Балл {{ contract.score }} ·
              {{ formatRiskLevel(contract.riskLevel) }}</Badge
            >
          </div>

          <dl class="grid gap-x-6 gap-y-3 text-sm sm:grid-cols-2">
            <div>
              <dt class="text-xs text-muted-foreground">Номер договора</dt>
              <dd class="mt-0.5">
                <a
                  :href="createContractURL(contract.contractId)"
                  target="_blank"
                  rel="noopener noreferrer"
                  class="text-primary underline-offset-4 hover:underline"
                >
                  {{ contract.contractNumber || contract.contractId }}
                </a>
              </dd>
            </div>

            <div>
              <dt class="text-xs text-muted-foreground">Номер закупки</dt>
              <dd class="mt-0.5">
                <a
                  v-if="contract.trdBuyId"
                  :href="procurementUrl"
                  target="_blank"
                  rel="noopener noreferrer"
                  class="text-primary underline-offset-4 hover:underline"
                >
                  {{ contract.trdBuyId }}
                </a>
                <span v-else>—</span>
              </dd>
            </div>

            <div>
              <dt class="text-xs text-muted-foreground">Заказчик</dt>
              <dd class="mt-0.5">
                <a
                  v-if="customerUrl"
                  :href="customerUrl"
                  target="_blank"
                  rel="noopener noreferrer"
                  class="text-primary underline-offset-4 hover:underline"
                >
                  {{ contract.customerName || "Без названия" }} (БИН
                  {{ contract.customerBin }})
                </a>
                <span v-else>
                  {{ contract.customerName || "Без названия" }} (БИН
                  {{ contract.customerBin }})
                </span>
              </dd>
            </div>

            <div>
              <dt class="text-xs text-muted-foreground">Поставщик</dt>
              <dd class="mt-0.5">
                <a
                  v-if="supplierUrl"
                  :href="supplierUrl"
                  target="_blank"
                  rel="noopener noreferrer"
                  class="text-primary underline-offset-4 hover:underline"
                >
                  {{ contract.supplierName || "Без названия" }} (БИН
                  {{ contract.supplierBin }})
                </a>
                <span v-else>
                  {{ contract.supplierName || "Без названия" }} (БИН
                  {{ contract.supplierBin }})
                </span>
              </dd>
            </div>

            <div>
              <dt class="text-xs text-muted-foreground">Сумма договора</dt>
              <dd class="mt-0.5">
                {{ formatCurrency(contract.contractSum) }} ₸
              </dd>
            </div>

            <div>
              <dt class="text-xs text-muted-foreground">Статус договора</dt>
              <dd class="mt-0.5">{{ contract.statusId }}</dd>
            </div>
          </dl>

          <div class="mt-4 border-t pt-3">
            <h4 class="text-sm font-medium">
              Участники закупки ({{ participants.length }})
            </h4>
            <ul v-if="participants.length" class="mt-2 space-y-1 text-sm">
              <li
                v-for="(participant, index) in participants"
                :key="`${participant.supplierBin}-${index}`"
              >
                <a
                  v-if="parseNumericId(participant.supplierPid) > 0"
                  :href="
                    createCompanyURL(parseNumericId(participant.supplierPid))
                  "
                  target="_blank"
                  rel="noopener noreferrer"
                  class="text-primary underline-offset-4 hover:underline"
                >
                  {{ participant.supplierName || "Без названия" }} (БИН
                  {{ participant.supplierBin }})
                </a>
                <span v-else>
                  {{ participant.supplierName || "Без названия" }} (БИН
                  {{ participant.supplierBin }})
                </span>
              </li>
            </ul>
            <p v-else class="mt-2 text-sm text-muted-foreground">
              Нет данных по участникам для этой закупки.
            </p>
          </div>
        </div>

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
          <h3 class="mb-2 text-sm font-semibold">
            Как сформирован итоговый балл
          </h3>
          <p class="mb-3 text-xs text-muted-foreground">
            Итоговый балл складывается из вкладов факторов. Для каждого фактора
            система считает оценку от 0 до 100, применяет вес и получает вклад в
            общий балл.
          </p>

          <div class="space-y-3">
            <div
              v-for="factor in contract.factorBreakdowns"
              :key="factor.factor"
              class="space-y-1"
            >
              <div class="flex items-center justify-between gap-3 text-xs">
                <span class="font-medium">{{
                  formatFactorLabel(factor.factor)
                }}</span>
                <span class="text-right text-muted-foreground">
                  оценка {{ formatFactorValue(factor.value) }} из 100 · вес
                  {{ formatWeight(factor.weight) }} · вклад
                  {{ formatContribution(factor.contribution) }}
                </span>
              </div>
              <div class="h-2 w-full rounded bg-muted">
                <div
                  class="h-2 rounded bg-amber-500"
                  :style="{ width: factorBarWidth(factor.contribution) }"
                />
              </div>
            </div>
          </div>
        </div>

        <div class="rounded-lg border p-4">
          <h3 class="mb-3 text-sm font-semibold">Динамика балла</h3>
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
              Договор на портале
            </a>
            <a
              v-if="contract.trdBuyId"
              :href="procurementUrl"
              target="_blank"
              rel="noopener noreferrer"
              class="text-sm text-primary underline-offset-4 hover:underline"
            >
              Закупка на портале
            </a>
            <a
              v-if="customerUrl"
              :href="customerUrl"
              target="_blank"
              rel="noopener noreferrer"
              class="text-sm text-primary underline-offset-4 hover:underline"
            >
              Карточка заказчика
            </a>
            <a
              v-if="supplierUrl"
              :href="supplierUrl"
              target="_blank"
              rel="noopener noreferrer"
              class="text-sm text-primary underline-offset-4 hover:underline"
            >
              Карточка поставщика
            </a>
          </div>
        </div>

        <div class="flex justify-end">
          <Button variant="outline" @click="exportCaseAsText"
            >Скачать карточку</Button
          >
        </div>
      </div>
    </SheetContent>
  </Sheet>
</template>
