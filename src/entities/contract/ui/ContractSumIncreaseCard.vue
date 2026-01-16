<script setup lang="ts">
import type { Contract } from "@/shared/api";
import { Link } from "@/shared/ui/link";
import { formatDate, formatCurrency } from "@/shared/lib/formatters";
import { createContractURL } from "@/shared/lib/goszakup";
import ContractSumIncreaseCardDelta from "./ContractSumIncreaseCardDelta.vue";

defineProps<{
  contract: Contract;
  previousContract?: Contract;
}>();
</script>

<template>
  <div class="space-y-2">
    <div class="flex items-center justify-between">
      <Link :to="createContractURL(contract.id)" class="font-medium" hover>
        #{{ contract.id }}
      </Link>
      <span class="text-sm text-muted-foreground">
        {{ formatDate(contract.crdate, "medium") }}
      </span>
    </div>

    <div class="grid grid-cols-2 gap-4 rounded-lg border p-4 text-sm">
      <div>
        <div class="text-muted-foreground">Сумма договора</div>
        <div class="flex items-center gap-2">
          <span class="font-mono tabular-nums">
            {{ formatCurrency(contract.contractSum) }}
          </span>
          <ContractSumIncreaseCardDelta
            v-if="previousContract"
            :current="contract.contractSum"
            :previous="previousContract.contractSum"
          />
        </div>
      </div>
      <div>
        <div class="text-muted-foreground">Фактическая сумма</div>
        <div class="flex items-center gap-2">
          <span class="font-mono tabular-nums">
            {{ formatCurrency(contract.faktSum) }}
          </span>
          <ContractSumIncreaseCardDelta
            v-if="previousContract"
            :current="contract.faktSum"
            :previous="previousContract.faktSum"
          />
        </div>
      </div>
    </div>

    <!-- <div class="flex gap-4 text-sm text-muted-foreground">
      <div>
        Заказчик: <span class="font-mono">{{ contract.customerBin }}</span>
      </div>
      <div>
        Исполнитель:
        <span class="font-mono">{{ contract.supplierBin || "-" }}</span>
      </div>
    </div> -->

    <!-- <div
      v-if="contract.parentId !== '0'"
      class="relative pl-4 text-sm text-muted-foreground"
    >
      <div
        class="absolute left-0 top-1/2 h-full w-0.5 -translate-y-1/2 bg-border"
      ></div>
      Изменение
      <Link
        :to="createContractURL(contract.id)"
        class="font-medium"
        hover
        underline
      >
        #{{ contract.id }}
      </Link>
    </div> -->
  </div>
</template>
