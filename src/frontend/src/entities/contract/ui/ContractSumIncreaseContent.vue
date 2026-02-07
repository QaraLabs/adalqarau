<script setup lang="ts">
import { computed } from "vue";
import { useQuery } from "@tanstack/vue-query";
import { api } from "@/shared/api";
import ContractSumIncreaseCard from "./ContractSumIncreaseCard.vue";

const props = defineProps<{
  id: string;
}>();

const { data, isPending, error } = useQuery({
  queryKey: ["private", "contract_sum_increase", props.id],
  queryFn: () =>
    api.getContractSumIncreaseByRootIds({ rootContractIds: [props.id] }),
  select: (data) => data.contracts[0],
});

const contracts = computed(() => {
  return [...(data.value?.contracts ?? [])].sort(
    (a, b) => new Date(b.crdate).getTime() - new Date(a.crdate).getTime(),
  );
});
</script>

<template>
  <div class="space-y-4">
    <div v-if="isPending" class="text-center text-muted-foreground">
      Загрузка...
    </div>
    <div v-else-if="error" class="text-center text-destructive">
      Ошибка загрузки данных
    </div>
    <template v-else>
      <div class="space-y-6">
        <ContractSumIncreaseCard
          v-for="(contract, index) in contracts"
          :key="contract.id"
          :contract="contract"
          :previous-contract="
            index === contracts.length ? undefined : contracts[index + 1]
          "
        />
      </div>
    </template>
  </div>
</template>
