import { computed } from "vue";
import { useUserStore } from "@/shared/stores/user";

export function useRoles() {
  const userStore = useUserStore();

  const isAdmin = computed(() =>
    userStore.user?.roles.includes("USER_ROLE_ADMIN"),
  );

  const isViewer = computed(() =>
    userStore.user?.roles.includes("USER_ROLE_VIEWER"),
  );

  const isUser = computed(() =>
    userStore.user?.roles.includes("USER_ROLE_USER"),
  );

  const canExport = computed(() => !isViewer.value);

  const canGenerateReport = computed(() => !isViewer.value);

  const canChangeStatus = computed(() => !isViewer.value);

  const canAssign = computed(() => !isViewer.value);

  return {
    isAdmin,
    isViewer,
    isUser,
    canExport,
    canGenerateReport,
    canChangeStatus,
    canAssign,
  };
}
