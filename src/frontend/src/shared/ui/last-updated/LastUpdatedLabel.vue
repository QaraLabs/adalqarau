<script setup lang="ts">
import { computed } from "vue";
import { useQuery } from "@tanstack/vue-query";
import { formatDate } from "@/shared/lib/formatters";
import { api } from "@/shared/api";
import { useUserStore } from "@/shared/stores/user";

type RefreshTarget =
  | "REFRESH_TARGET_CONTRACT_SUM_INCREASE"
  | "REFRESH_TARGET_CONTRACT_FRAGMENTATION"
  | "REFRESH_TARGET_PARTNERSHIP_INTENSITY"
  | "REFRESH_TARGET_ACCELERATED_PAYMENTS"
  | "REFRESH_TARGET_SUPER_DUMPING"
  | "REFRESH_TARGET_MINIMAL_DUMPING"
  | "REFRESH_TARGET_JOINT_BIDDERS"
  | "REFRESH_TARGET_ANOMALOUS_PRICES"
  | "REFRESH_TARGET_VISUALIZATION";

const props = defineProps<{
  value?: string | number | Date | null;
  refreshTarget?: RefreshTarget;
}>();

const userStore = useUserStore();
const isAdmin = computed(() =>
  userStore.user?.roles.includes("USER_ROLE_ADMIN"),
);

const { data: refreshStatusesData } = useQuery({
  queryKey: ["admin", "refreshStatuses", "last-updated"],
  queryFn: () => api.getRefreshStatuses(),
  enabled: computed(() => !!props.refreshTarget && isAdmin.value),
  refetchInterval: 5000,
});

const refreshStatus = computed(() => {
  if (!props.refreshTarget) return undefined;
  return refreshStatusesData.value?.statuses?.find(
    (status) => status.target === props.refreshTarget,
  );
});

const label = computed(() => {
  if (refreshStatus.value?.state === "REFRESH_STATE_RUNNING") {
    if (refreshStatus.value.lastUpdated) {
      return `в работе (обновлено ${formatDate(refreshStatus.value.lastUpdated, "dateTimeSeconds")})`;
    }
    if (refreshStatus.value.startedAt) {
      return `в работе с ${formatDate(refreshStatus.value.startedAt, "dateTimeSeconds")}`;
    }
    return "в работе";
  }

  if (refreshStatus.value?.lastUpdated) {
    return `завершено ${formatDate(refreshStatus.value.lastUpdated, "dateTimeSeconds")}`;
  }

  if (!props.value) return "";
  return formatDate(props.value, "dateTimeSeconds");
});
</script>

<template>
  <div
    v-if="label"
    class="text-xs whitespace-nowrap text-muted-foreground tabular-nums"
  >
    {{ props.refreshTarget ? "Статус:" : "Обновлено:" }} {{ label }}
  </div>
</template>
