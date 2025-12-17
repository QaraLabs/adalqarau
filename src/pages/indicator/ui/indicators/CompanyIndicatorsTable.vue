<script setup lang="ts">
import { computed, watch } from "vue";
import { useQuery, keepPreviousData } from "@tanstack/vue-query";
import { useRouteQuery } from "@vueuse/router";
import { useDebounce } from "@vueuse/core";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/shared/ui/table";
import { api, type Indicator, type UnloadIndicator } from "@/shared/api";
import { INDICATOR_LABEL } from "@/shared/lib/bindings";
import {
  formatDate,
  formatCurrency,
  formatPercent,
} from "@/shared/lib/formatters";
import {
  TablePagination,
  TableWrapper,
  YearPicker,
} from "@/entities/indicator";

const ROLE_LABEL: Record<string, string> = {
  COMPANY_ROLE_CUSTOMER: "Заказчик",
  COMPANY_ROLE_SUPPLIER: "Исполнитель",
  COMPANY_ROLE_UNSPECIFIED: "-",
};

function getIndicatorLabel(indicatorType: string): string {
  const key = indicatorType.replace(/^SORT_INDICATOR_/, "");
  return INDICATOR_LABEL[key as keyof typeof INDICATOR_LABEL] || indicatorType;
}

const bin = useRouteQuery<string>("bin", "");
const page = useRouteQuery<number>("page", 1, { transform: Number });
const year = useRouteQuery<string>("year", "");

const debouncedBin = useDebounce(
  computed(() => (bin.value || "").trim()),
  500,
);

const isBinValid = computed(() => /^\d{12}$/.test(debouncedBin.value));
const hasAnyBinInput = computed(() => (bin.value || "").trim().length > 0);

watch(
  () => bin.value,
  (newVal, oldVal) => {
    if ((newVal || "").trim() !== (oldVal || "").trim()) {
      page.value = 1;
    }
  },
);

watch(
  () => year.value,
  (newVal, oldVal) => {
    if (newVal !== oldVal) page.value = 1;
  },
);

const queryEnabled = computed(() => isBinValid.value);

const { data, isFetching, isPending } = useQuery({
  queryKey: computed(() => [
    "private",
    "company_indicators",
    debouncedBin.value,
    page.value,
    year.value,
  ]),
  enabled: queryEnabled,
  queryFn: () =>
    api.getCompanyIndicators(
      { bin: debouncedBin.value },
      {
        "pagination.page": page.value,
        year: year.value ? parseInt(year.value) : undefined,
      },
    ),
  placeholderData: keepPreviousData,
});
</script>

<template>
  <TableWrapper :is-pending="queryEnabled ? isPending : false">
    <template #search>
      <div class="flex items-center gap-2">
        <input
          v-model="bin"
          class="h-9 w-64 rounded-md border bg-background px-3 text-sm"
          placeholder="Введите BIN (12 цифр)"
          inputmode="numeric"
          autocomplete="off"
        />
        <span
          v-if="hasAnyBinInput && !/^\d{12}$/.test(bin.trim())"
          class="text-xs text-destructive"
        >
          BIN должен быть 12 цифр
        </span>
      </div>
    </template>

    <template #year>
      <YearPicker v-model="year" />
    </template>

    <Table class="table-auto">
      <TableHeader>
        <TableRow>
          <TableHead class="whitespace-nowrap">ID</TableHead>
          <TableHead class="whitespace-nowrap">Тип индикатора</TableHead>
          <TableHead class="whitespace-nowrap">Роль</TableHead>
          <TableHead class="whitespace-nowrap">Контрагент</TableHead>
          <TableHead class="whitespace-nowrap">Год</TableHead>
          <TableHead class="whitespace-nowrap">Детали</TableHead>
          <TableHead class="whitespace-nowrap">Дата создания</TableHead>
        </TableRow>
      </TableHeader>

      <TableBody :disabled="isFetching">
        <TableRow v-if="!hasAnyBinInput">
          <TableCell colspan="100%" class="text-center text-muted-foreground">
            Введите BIN (12 цифр), чтобы загрузить данные
          </TableCell>
        </TableRow>

        <TableRow v-else-if="!queryEnabled">
          <TableCell colspan="100%" class="text-center text-muted-foreground">
            BIN должен быть ровно 12 цифр
          </TableCell>
        </TableRow>

        <template v-else-if="data?.appearances?.length">
          <TableRow v-for="appearance in data.appearances" :key="appearance.id">
            <TableCell>{{ appearance.id }}</TableCell>

            <TableCell>
              {{ getIndicatorLabel(appearance.indicatorType) }}
            </TableCell>

            <TableCell>
              {{ ROLE_LABEL[appearance.role] ?? appearance.role }}
            </TableCell>

            <TableCell>
              <div v-if="appearance.counterparty.bin" class="space-y-1">
                <div class="font-mono">{{ appearance.counterparty.bin }}</div>
                <div
                  v-if="appearance.counterparty.name"
                  class="text-xs text-muted-foreground"
                >
                  {{ appearance.counterparty.name }}
                </div>
              </div>
              <span v-else class="text-muted-foreground">-</span>
            </TableCell>

            <TableCell>{{ appearance.year || "-" }}</TableCell>

            <TableCell>
              <div class="space-y-1 text-sm">
                <template v-if="appearance.details.dumpingContract">
                  <div>
                    Демпинг:
                    {{
                      formatPercent(
                        appearance.details.dumpingContract.dumpingPercentage,
                      )
                    }}
                  </div>
                  <div>
                    Сумма:
                    {{
                      formatCurrency(
                        appearance.details.dumpingContract.totalContractSum,
                      )
                    }}
                  </div>
                </template>

                <template v-else-if="appearance.details.contractDiff">
                  <div>
                    Разница суммы:
                    {{
                      formatPercent(
                        appearance.details.contractDiff.contractSumDiffPercent,
                      )
                    }}
                  </div>
                  <div>
                    Разница факт:
                    {{
                      formatPercent(
                        appearance.details.contractDiff.faktSumDiffPercent,
                      )
                    }}
                  </div>
                </template>

                <template v-else-if="appearance.details.customerSupplierPair">
                  <div>
                    Количество:
                    {{ appearance.details.customerSupplierPair.count }}
                  </div>
                  <div>
                    Заказчик:
                    {{
                      formatPercent(
                        appearance.details.customerSupplierPair
                          .customerPercentage,
                      )
                    }}
                  </div>
                </template>

                <template v-else-if="appearance.details.problematicContract">
                  <div>
                    Контракт:
                    {{
                      appearance.details.problematicContract.contractNumberSys
                    }}
                  </div>
                  <div>
                    Сумма оплаты:
                    {{
                      formatCurrency(
                        appearance.details.problematicContract.paySum,
                      )
                    }}
                  </div>
                </template>

                <template v-else-if="appearance.details.frequentCobidders">
                  <div>
                    Совместных тендеров:
                    {{ appearance.details.frequentCobidders.jointTenderCount }}
                  </div>
                  <div>
                    Процент:
                    {{
                      formatPercent(
                        appearance.details.frequentCobidders
                          .participantPercentage,
                      )
                    }}
                  </div>
                </template>

                <template v-else>-</template>
              </div>
            </TableCell>

            <TableCell>
              {{
                appearance.createdAt && appearance.createdAt.trim()
                  ? formatDate(appearance.createdAt, "shortDate")
                  : "-"
              }}
            </TableCell>
          </TableRow>
        </template>

        <TableRow v-else>
          <TableCell colspan="100%" class="text-center text-muted-foreground">
            Нет данных
          </TableCell>
        </TableRow>
      </TableBody>
    </Table>

    <template #pagination>
      <TablePagination v-model="page" :total="data?.page.totalPages" />
    </template>
  </TableWrapper>
</template>
