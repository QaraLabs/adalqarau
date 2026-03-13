<script setup lang="ts">
import { ref, computed } from "vue";
import { useMutation, useQuery, useQueryClient } from "@tanstack/vue-query";
import { watchDebounced, useElementSize } from "@vueuse/core";
import {
  RefreshCw,
  Trash2,
  Key,
  Pencil,
  Search as SearchIcon,
  Database,
  Activity,
  ChevronLeft,
  ChevronRight,
  Settings,
  Check,
  ChevronsUpDown,
} from "lucide-vue-next";
import type { UserAction } from "@/shared/api";
import { Page, PageHeader, PageContent, PageTitle } from "@/shared/ui/page";
import { Input } from "@/shared/ui/input";
import { Button } from "@/shared/ui/button";
import { Label } from "@/shared/ui/label";
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/shared/ui/card";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/shared/ui/dialog";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/shared/ui/select";
import { Popover, PopoverContent, PopoverTrigger } from "@/shared/ui/popover";
import {
  Command,
  CommandEmpty,
  CommandGroup,
  CommandInput,
  CommandItem,
  CommandList,
} from "@/shared/ui/command";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/shared/ui/table";
import { useToast } from "@/shared/ui/toast/use-toast";
import { useUserStore } from "@/shared/stores/user";
import { useRouter } from "vue-router";
import { RouteName } from "@/shared/router/pages";
import { api } from "@/shared/api";
import {
  SORT_INDICATOR_LABEL,
  INDICATOR_STATUS_LABEL,
} from "@/shared/lib/bindings";
import { dayjs } from "@/shared/lib/dayjs";
import AdminExportsCard from "./ui/AdminExportsCard.vue";

const router = useRouter();
const userStore = useUserStore();
const { toast } = useToast();

const isAdmin = computed(() =>
  userStore.user?.roles.includes("USER_ROLE_ADMIN"),
);

if (!isAdmin.value) {
  router.replace({ name: RouteName.Home });
}

// Sync users card height with registration card
const registrationCardRef = ref<HTMLElement | null>(null);
const { height: registrationCardHeight } = useElementSize(registrationCardRef);
const usersCardMaxHeight = computed(() =>
  registrationCardHeight.value > 0
    ? `${registrationCardHeight.value}px`
    : undefined,
);

const REGIONS = [
  { value: "REGION_UNSPECIFIED", label: "Не определённый регион" },
  { value: "REGION_ASTANA", label: "г. Астана" },
  { value: "REGION_ALMATY", label: "г. Алматы" },
  { value: "REGION_SHYMKENT", label: "г. Шымкент" },
  { value: "REGION_ABAI", label: "Область Абай" },
  { value: "REGION_AKMOLA", label: "Акмолинская область" },
  { value: "REGION_AKTOBE", label: "Актюбинская область" },
  { value: "REGION_ALMATY_REGION", label: "Алматинская область" },
  { value: "REGION_ATYRAU", label: "Атырауская область" },
  { value: "REGION_EAST_KAZAKHSTAN", label: "ВКО" },
  { value: "REGION_ZHAMBYL", label: "Жамбылская область" },
  { value: "REGION_JETISU", label: "Жетісу" },
  { value: "REGION_WEST_KAZAKHSTAN", label: "ЗКО" },
  { value: "REGION_KARAGANDA", label: "Карагандинская область" },
  { value: "REGION_KOSTANAY", label: "Костанайская область" },
  { value: "REGION_KYZYLORDA", label: "Кызылординская область" },
  { value: "REGION_MANGYSTAU", label: "Мангистауская область" },
  { value: "REGION_PAVLODAR", label: "Павлодарская область" },
  { value: "REGION_NORTH_KAZAKHSTAN", label: "СКО" },
  { value: "REGION_TURKESTAN", label: "Туркестанская область" },
  { value: "REGION_ULYTAU", label: "Ұлытау" },
] as const;

const ROLES = [
  { value: "USER_ROLE_USER", label: "Пользователь" },
  { value: "USER_ROLE_ADMIN", label: "Администратор" },
  { value: "USER_ROLE_VIEWER", label: "Наблюдатель" },
] as const;

type Region = (typeof REGIONS)[number]["value"];
type Role = (typeof ROLES)[number]["value"];

const form = ref({
  name: "",
  username: "",
  password: "",
  role: "USER_ROLE_USER" as Role,
});

const selectedRegions = ref<Region[]>([]);

const generatePassword = () => {
  const chars =
    "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789!@#$%^&*";
  let password = "";
  for (let i = 0; i < 16; i++) {
    password += chars.charAt(Math.floor(Math.random() * chars.length));
  }
  form.value.password = password;
};

const toggleRegion = (region: Region, pressed: boolean) => {
  if (pressed) {
    if (!selectedRegions.value.includes(region)) {
      selectedRegions.value.push(region);
    }
  } else {
    const index = selectedRegions.value.indexOf(region);
    if (index !== -1) {
      selectedRegions.value.splice(index, 1);
    }
  }
};

const selectAllRegions = () => {
  selectedRegions.value = REGIONS.map((r) => r.value);
};

const clearRegions = () => {
  selectedRegions.value = [];
};

const regionButtonClass = (isSelected: boolean) => {
  if (isSelected) {
    return "!border-primary !bg-primary/10 !text-primary hover:!bg-primary/20 hover:!text-primary hover:!border-primary";
  }
  return "";
};

const queryClient = useQueryClient();

const { mutate: register, isPending } = useMutation({
  mutationFn: () =>
    api.authRegister({
      name: form.value.name,
      username: form.value.username,
      password: form.value.password,
      regions: selectedRegions.value,
      roles: [form.value.role],
    }),
  onSuccess: () => {
    toast({
      title: "Пользователь создан",
      description: `Пользователь ${form.value.username} успешно зарегистрирован`,
    });
    form.value = {
      name: "",
      username: "",
      password: "",
      role: "USER_ROLE_USER",
    };
    selectedRegions.value = [];
    queryClient.invalidateQueries({ queryKey: ["users"] });
  },
  onError: (error) => {
    toast({
      title: "Ошибка регистрации",
      description: error.message,
      variant: "destructive",
    });
  },
});

const canSubmit = computed(() => {
  return (
    form.value.name.trim() &&
    form.value.username.trim() &&
    form.value.password.length >= 12 &&
    selectedRegions.value.length > 0
  );
});

// Search and filter
const searchQuery = ref("");
const debouncedSearch = ref("");
const roleFilter = ref<string>("all");

// Debounce search input
watchDebounced(
  searchQuery,
  (value) => {
    debouncedSearch.value = value;
  },
  { debounce: 300 },
);

// Users list with backend search
const { data: usersData, isPending: isUsersPending } = useQuery({
  queryKey: computed(() => [
    "users",
    "search",
    debouncedSearch.value,
    roleFilter.value,
  ]),
  queryFn: () =>
    api.searchUsers({
      search: debouncedSearch.value || undefined,
      role:
        roleFilter.value === "all"
          ? undefined
          : (roleFilter.value as
              | "USER_ROLE_UNSPECIFIED"
              | "USER_ROLE_USER"
              | "USER_ROLE_ADMIN"
              | "USER_ROLE_VIEWER"),
    }),
});

const filteredUsers = computed(() => usersData.value?.users || []);

// Table stats
const {
  data: tableStatsData,
  isPending: isTableStatsPending,
  refetch: refetchTableStats,
  isFetching: isTableStatsFetching,
} = useQuery({
  queryKey: ["admin", "tableStats"],
  queryFn: () => api.getTableStats(),
});

type RefreshTarget =
  | "REFRESH_TARGET_CONTRACT_SUM_INCREASE"
  | "REFRESH_TARGET_CONTRACT_FRAGMENTATION"
  | "REFRESH_TARGET_PARTNERSHIP_INTENSITY"
  | "REFRESH_TARGET_ACCELERATED_PAYMENTS"
  | "REFRESH_TARGET_SUPER_DUMPING"
  | "REFRESH_TARGET_MINIMAL_DUMPING"
  | "REFRESH_TARGET_JOINT_BIDDERS"
  | "REFRESH_TARGET_ANOMALOUS_PRICES"
  | "REFRESH_TARGET_VISUALIZATION"
  | "REFRESH_TARGET_SUSPICIOUS_CONTRACTS";

const refreshTargets: { target: RefreshTarget; label: string }[] = [
  {
    target: "REFRESH_TARGET_CONTRACT_SUM_INCREASE",
    label: "Увеличение суммы договора",
  },
  {
    target: "REFRESH_TARGET_CONTRACT_FRAGMENTATION",
    label: "Фрагментация договора",
  },
  {
    target: "REFRESH_TARGET_PARTNERSHIP_INTENSITY",
    label: "Интенсивность партнерства",
  },
  {
    target: "REFRESH_TARGET_ACCELERATED_PAYMENTS",
    label: "Ускоренные выплаты",
  },
  { target: "REFRESH_TARGET_SUPER_DUMPING", label: "Сверхдемпинг" },
  { target: "REFRESH_TARGET_MINIMAL_DUMPING", label: "Минимальный демпинг" },
  { target: "REFRESH_TARGET_JOINT_BIDDERS", label: "Совместные участники" },
  { target: "REFRESH_TARGET_ANOMALOUS_PRICES", label: "Аномальные цены" },
  { target: "REFRESH_TARGET_VISUALIZATION", label: "Визуализации" },
  {
    target: "REFRESH_TARGET_SUSPICIOUS_CONTRACTS",
    label: "Подозрительные договоры",
  },
];

const {
  data: refreshStatusesData,
  isFetching: isRefreshStatusesFetching,
  refetch: refetchRefreshStatuses,
} = useQuery({
  queryKey: ["admin", "refreshStatuses"],
  queryFn: () => api.getRefreshStatuses(),
  refetchInterval: 5000,
});

const refreshStatuses = computed(
  () =>
    new Map(
      (refreshStatusesData.value?.statuses || []).map((status) => [
        status.target,
        status,
      ]),
    ),
);

const getRefreshStatusLabel = (state: string) => {
  switch (state) {
    case "REFRESH_STATE_RUNNING":
      return "В работе";
    case "REFRESH_STATE_COMPLETED":
      return "Завершено";
    case "REFRESH_STATE_FAILED":
      return "Ошибка";
    case "REFRESH_STATE_IDLE":
      return "Нет запусков";
    default:
      return "Неизвестно";
  }
};

const getRefreshStatusClass = (state: string) => {
  switch (state) {
    case "REFRESH_STATE_RUNNING":
      return "bg-blue-100 text-blue-800 dark:bg-blue-900 dark:text-blue-200";
    case "REFRESH_STATE_COMPLETED":
      return "bg-green-100 text-green-800 dark:bg-green-900 dark:text-green-200";
    case "REFRESH_STATE_FAILED":
      return "bg-red-100 text-red-800 dark:bg-red-900 dark:text-red-200";
    default:
      return "bg-secondary";
  }
};

const formatRefreshDate = (value?: string) => {
  if (!value) return "—";
  return dayjs(value).format("DD.MM.YYYY HH:mm:ss");
};

const { mutate: triggerRefresh, isPending: isRefreshPending } = useMutation({
  mutationFn: (target: RefreshTarget) => api.triggerRefresh(target),
  onSuccess: () => {
    toast({
      title: "Обновление запущено",
      description: "Задача успешно поставлена в работу",
    });
    refetchRefreshStatuses();
  },
  onError: (error) => {
    toast({
      title: "Ошибка запуска",
      description: error.message,
      variant: "destructive",
    });
  },
});

const formatRowCount = (count: string | number | undefined) => {
  if (!count) return "0";
  const num = parseInt(String(count), 10);
  if (isNaN(num)) return "0";
  return num.toLocaleString("ru-RU");
};

// Change password dialog
const changePasswordDialog = ref(false);
const changePasswordUsername = ref("");
const newPassword = ref("");

const openChangePasswordDialog = (username: string) => {
  changePasswordUsername.value = username;
  newPassword.value = "";
  changePasswordDialog.value = true;
};

const generateNewPassword = () => {
  const chars =
    "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789!@#$%^&*";
  let password = "";
  for (let i = 0; i < 16; i++) {
    password += chars.charAt(Math.floor(Math.random() * chars.length));
  }
  newPassword.value = password;
};

const { mutate: changePassword, isPending: isChangingPassword } = useMutation({
  mutationFn: () =>
    api.adminChangePassword(changePasswordUsername.value, newPassword.value),
  onSuccess: () => {
    toast({
      title: "Пароль изменен",
      description: `Пароль пользователя ${changePasswordUsername.value} успешно изменен`,
    });
    changePasswordDialog.value = false;
  },
  onError: (error) => {
    toast({
      title: "Ошибка изменения пароля",
      description: error.message,
      variant: "destructive",
    });
  },
});

// Delete user dialog
const deleteDialog = ref(false);
const deleteUsername = ref("");

const openDeleteDialog = (username: string) => {
  deleteUsername.value = username;
  deleteDialog.value = true;
};

const { mutate: deleteUser, isPending: isDeletingUser } = useMutation({
  mutationFn: () => api.deleteUser(deleteUsername.value),
  onSuccess: () => {
    toast({
      title: "Пользователь удален",
      description: `Пользователь ${deleteUsername.value} успешно удален`,
    });
    deleteDialog.value = false;
    queryClient.invalidateQueries({ queryKey: ["users"] });
  },
  onError: (error) => {
    toast({
      title: "Ошибка удаления",
      description: error.message,
      variant: "destructive",
    });
  },
});

// Edit user dialog
const editDialog = ref(false);
const editUser = ref<{
  username: string;
  name: string;
  role: Role;
  regions: Region[];
} | null>(null);
const originalEditUser = ref<{
  username: string;
  name: string;
  role: Role;
  regions: Region[];
} | null>(null);

const openEditDialog = (user: {
  username: string;
  name: string;
  roles: string[];
  regions: string[];
}) => {
  const userData = {
    username: user.username,
    name: user.name,
    role: (user.roles.find((r) => ROLES.some((role) => role.value === r)) ||
      "USER_ROLE_USER") as Role,
    regions: user.regions.filter((r) =>
      REGIONS.some((region) => region.value === r),
    ) as Region[],
  };
  editUser.value = { ...userData, regions: [...userData.regions] };
  originalEditUser.value = { ...userData, regions: [...userData.regions] };
  editDialog.value = true;
};

const toggleEditRegion = (region: Region, pressed: boolean) => {
  if (!editUser.value) return;
  if (pressed) {
    if (!editUser.value.regions.includes(region)) {
      editUser.value.regions.push(region);
    }
  } else {
    const index = editUser.value.regions.indexOf(region);
    if (index !== -1) {
      editUser.value.regions.splice(index, 1);
    }
  }
};

const selectAllEditRegions = () => {
  if (!editUser.value) return;
  editUser.value.regions = REGIONS.map((r) => r.value);
};

const clearEditRegions = () => {
  if (!editUser.value) return;
  editUser.value.regions = [];
};

const { mutate: updateUser, isPending: isUpdatingUser } = useMutation({
  mutationFn: async () => {
    if (!editUser.value || !originalEditUser.value) return;
    // Update name if changed
    if (editUser.value.name !== originalEditUser.value.name) {
      await api.updateUserName(editUser.value.username, editUser.value.name);
    }
    // Update roles if changed
    if (editUser.value.role !== originalEditUser.value.role) {
      await api.updateUserRoles(editUser.value.username, [editUser.value.role]);
    }
    // Update regions if changed
    const regionsChanged =
      editUser.value.regions.length !==
        originalEditUser.value?.regions.length ||
      editUser.value.regions.some(
        (r) => !originalEditUser.value?.regions.includes(r),
      );
    if (regionsChanged) {
      await api.updateUserRegions(
        editUser.value.username,
        editUser.value.regions,
      );
    }
  },
  onSuccess: () => {
    toast({
      title: "Пользователь обновлен",
      description: `Данные пользователя ${editUser.value?.username} успешно обновлены`,
    });
    editDialog.value = false;
    queryClient.invalidateQueries({ queryKey: ["users"] });
  },
  onError: (error) => {
    toast({
      title: "Ошибка обновления",
      description: error.message,
      variant: "destructive",
    });
  },
});

const canSaveEdit = computed(() => {
  return (
    editUser.value &&
    editUser.value.name.trim() &&
    editUser.value.regions.length > 0
  );
});

const getRoleLabel = (role: string) => {
  const found = ROLES.find((r) => r.value === role);
  return found?.label || role;
};

// User Actions
const actionsSearch = ref("");
const debouncedActionsSearch = ref("");
const actionsPage = ref(1);
const actionsLimit = 10;

watchDebounced(
  actionsSearch,
  (value) => {
    debouncedActionsSearch.value = value;
    actionsPage.value = 1;
  },
  { debounce: 300 },
);

const {
  data: userActionsData,
  isPending: isUserActionsPending,
  refetch: refetchUserActions,
  isFetching: isUserActionsFetching,
} = useQuery({
  queryKey: computed(() => [
    "admin",
    "userActions",
    actionsPage.value,
    debouncedActionsSearch.value,
  ]),
  queryFn: () =>
    api.getRecentUserActions({
      "pagination.page": actionsPage.value,
      "pagination.limit": actionsLimit,
      login: debouncedActionsSearch.value || undefined,
    }),
});

const userActions = computed(() => userActionsData.value?.actions || []);
const actionsPagination = computed(() => userActionsData.value?.page);

const formatActionDate = (date: string) => {
  return dayjs(date).format("DD.MM.YYYY HH:mm");
};

type UserActionIndicator = keyof typeof SORT_INDICATOR_LABEL;
type UserActionStatus = keyof typeof INDICATOR_STATUS_LABEL;

const getIndicatorLabel = (indicator: string) => {
  return SORT_INDICATOR_LABEL[indicator as UserActionIndicator] || indicator;
};

const getStatusLabel = (status: string) => {
  return INDICATOR_STATUS_LABEL[status as UserActionStatus] || status;
};

const getStatusVariant = (status: string) => {
  switch (status) {
    case "INDICATOR_STATUS_DONE":
      return "bg-green-100 text-green-800 dark:bg-green-900 dark:text-green-200";
    case "INDICATOR_STATUS_IN_PROGRESS":
      return "bg-blue-100 text-blue-800 dark:bg-blue-900 dark:text-blue-200";
    case "INDICATOR_STATUS_IN_REVIEW":
      return "bg-yellow-100 text-yellow-800 dark:bg-yellow-900 dark:text-yellow-200";
    case "INDICATOR_STATUS_CANCELLED":
      return "bg-red-100 text-red-800 dark:bg-red-900 dark:text-red-200";
    default:
      return "bg-secondary";
  }
};

// Status change modal
const statusChangeDialog = ref(false);
const selectedAction = ref<UserAction | null>(null);
const newStatus = ref<string>("INDICATOR_STATUS_IN_PROGRESS");
const statusReason = ref("");
const selectedAssignee = ref<string>("");
const assigneePopoverOpen = ref(false);
const assigneeSearch = ref("");

const STATUS_OPTIONS = [
  { value: "INDICATOR_STATUS_IN_REVIEW", label: "Ожидает рассмотрения" },
  { value: "INDICATOR_STATUS_IN_PROGRESS", label: "В работе" },
  { value: "INDICATOR_STATUS_DONE", label: "Завершено" },
  { value: "INDICATOR_STATUS_CANCELLED", label: "Отменено" },
] as const;

// Fetch all users for assignee selection
const { data: allUsersData } = useQuery({
  queryKey: ["users", "all"],
  queryFn: () => api.getUsers(),
});

const availableUsers = computed(() => {
  const users = allUsersData.value?.users || [];
  const search = assigneeSearch.value.toLowerCase();
  if (!search) return users;
  return users.filter(
    (u) =>
      u.username.toLowerCase().includes(search) ||
      u.name.toLowerCase().includes(search),
  );
});

const getSelectedAssigneeName = computed(() => {
  if (!selectedAssignee.value) return "";
  const user = allUsersData.value?.users?.find(
    (u) => u.username === selectedAssignee.value,
  );
  return user ? `${user.name} (${user.username})` : selectedAssignee.value;
});

const openStatusChangeDialog = (action: UserAction) => {
  selectedAction.value = action;
  newStatus.value = "INDICATOR_STATUS_IN_PROGRESS";
  statusReason.value = action.reason || "";
  selectedAssignee.value = "";
  assigneeSearch.value = "";
  statusChangeDialog.value = true;
};

const getUpdateFunction = (indicator: string) => {
  switch (indicator) {
    case "SORT_INDICATOR_CONTRACT_SUM_INCREASE":
      return api.updateContractSumIncrease.bind(api);
    case "SORT_INDICATOR_SUPER_DUMPING":
      return api.updateSuperDumping.bind(api);
    case "SORT_INDICATOR_MINIMAL_DUMPING":
      return api.updateMinimalDumping.bind(api);
    case "SORT_INDICATOR_ACCELERATED_PAYMENTS":
      return api.updateAcceleratedPayment.bind(api);
    case "SORT_INDICATOR_PARTNERSHIP_INTENSITY":
      return api.updatePartnershipIntensity.bind(api);
    case "SORT_INDICATOR_JOINT_BIDDERS":
      return api.updateJointBidder.bind(api);
    default:
      return null;
  }
};

const { mutate: updateStatus, isPending: isUpdatingStatus } = useMutation({
  mutationFn: async () => {
    if (!selectedAction.value) return;

    const updateFn = getUpdateFunction(selectedAction.value.indicator);
    if (!updateFn) {
      throw new Error("Неподдерживаемый тип индикатора");
    }

    await updateFn({
      id: selectedAction.value.indicatorId,
      status: newStatus.value as
        | "INDICATOR_STATUS_UNSPECIFIED"
        | "INDICATOR_STATUS_IN_REVIEW"
        | "INDICATOR_STATUS_IN_PROGRESS"
        | "INDICATOR_STATUS_DONE"
        | "INDICATOR_STATUS_CANCELLED",
      reason: statusReason.value || undefined,
      assignedTo:
        newStatus.value === "INDICATOR_STATUS_IN_PROGRESS" &&
        selectedAssignee.value
          ? selectedAssignee.value
          : undefined,
    });
  },
  onSuccess: () => {
    toast({
      title: "Статус обновлен",
      description: "Статус индикатора успешно изменен",
    });
    statusChangeDialog.value = false;
    refetchUserActions();
  },
  onError: (error) => {
    toast({
      title: "Ошибка обновления",
      description: error.message,
      variant: "destructive",
    });
  },
});

const canSubmitStatusChange = computed(() => {
  if (!selectedAction.value) return false;
  return true;
});
</script>

<template>
  <Page v-if="isAdmin">
    <PageHeader>
      <PageTitle>Админ панель</PageTitle>
    </PageHeader>
    <PageContent>
      <div class="grid gap-6 lg:grid-cols-2 lg:items-start">
        <div ref="registrationCardRef">
          <Card class="flex flex-col">
            <CardHeader>
              <CardTitle>Регистрация пользователя</CardTitle>
              <CardDescription>
                Создайте нового пользователя системы
              </CardDescription>
            </CardHeader>
            <CardContent class="flex-1">
              <form class="space-y-6" @submit.prevent="register()">
                <div class="grid gap-4">
                  <div class="grid gap-2">
                    <Label for="name">Имя</Label>
                    <Input
                      id="name"
                      v-model="form.name"
                      placeholder="Полное имя пользователя"
                      :disabled="isPending"
                      required
                    />
                  </div>

                  <div class="grid gap-2">
                    <Label for="username">Логин</Label>
                    <Input
                      id="username"
                      v-model="form.username"
                      placeholder="Логин для входа"
                      :disabled="isPending"
                      required
                    />
                  </div>

                  <div class="grid gap-2">
                    <Label for="password">Пароль</Label>
                    <div class="flex gap-2">
                      <Input
                        id="password"
                        v-model="form.password"
                        type="text"
                        placeholder="Минимум 12 символов"
                        :disabled="isPending"
                        required
                      />
                      <Button
                        type="button"
                        variant="outline"
                        size="icon"
                        :disabled="isPending"
                        @click="generatePassword"
                      >
                        <RefreshCw class="h-4 w-4" />
                      </Button>
                    </div>
                  </div>

                  <div class="grid gap-2">
                    <Label for="role">Тип пользователя</Label>
                    <Select v-model="form.role" :disabled="isPending">
                      <SelectTrigger>
                        <SelectValue placeholder="Выберите тип" />
                      </SelectTrigger>
                      <SelectContent>
                        <SelectItem
                          v-for="role in ROLES"
                          :key="role.value"
                          :value="role.value"
                        >
                          {{ role.label }}
                        </SelectItem>
                      </SelectContent>
                    </Select>
                  </div>

                  <div class="grid gap-2">
                    <div class="flex items-center justify-between">
                      <Label>Регионы</Label>
                      <div class="flex gap-2">
                        <Button
                          type="button"
                          variant="ghost"
                          size="sm"
                          :disabled="isPending"
                          @click="selectAllRegions"
                        >
                          Выбрать все
                        </Button>
                        <Button
                          type="button"
                          variant="ghost"
                          size="sm"
                          :disabled="isPending"
                          @click="clearRegions"
                        >
                          Очистить
                        </Button>
                      </div>
                    </div>
                    <div class="flex flex-wrap gap-2">
                      <Button
                        v-for="region in REGIONS"
                        :key="region.value"
                        type="button"
                        variant="outline"
                        :class="
                          regionButtonClass(
                            selectedRegions.includes(region.value),
                          )
                        "
                        size="sm"
                        :disabled="isPending"
                        @click="
                          toggleRegion(
                            region.value,
                            !selectedRegions.includes(region.value),
                          )
                        "
                      >
                        {{ region.label }}
                      </Button>
                    </div>
                  </div>
                </div>

                <Button
                  type="submit"
                  :disabled="isPending || !canSubmit"
                  class="w-full"
                >
                  {{ isPending ? "Создание..." : "Создать пользователя" }}
                </Button>
              </form>
            </CardContent>
          </Card>
        </div>

        <Card
          class="flex min-h-0 flex-col overflow-hidden"
          :style="{ maxHeight: usersCardMaxHeight }"
        >
          <CardHeader class="flex-shrink-0">
            <CardTitle>Пользователи системы</CardTitle>
            <CardDescription>
              Список всех пользователей с возможностью управления
            </CardDescription>
          </CardHeader>
          <CardContent class="flex min-h-0 flex-1 flex-col overflow-hidden">
            <!-- Search and filter -->
            <div class="mb-4 flex flex-wrap items-center gap-2">
              <div class="relative flex-1">
                <SearchIcon
                  class="absolute top-1/2 left-3 h-4 w-4 -translate-y-1/2 text-muted-foreground"
                />
                <Input
                  v-model="searchQuery"
                  class="pl-9"
                  placeholder="Поиск по логину или имени..."
                />
              </div>
              <Select v-model="roleFilter">
                <SelectTrigger class="w-[180px]">
                  <SelectValue placeholder="Тип пользователя" />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value="all">Все типы</SelectItem>
                  <SelectItem
                    v-for="role in ROLES"
                    :key="role.value"
                    :value="role.value"
                  >
                    {{ role.label }}
                  </SelectItem>
                </SelectContent>
              </Select>
            </div>

            <div
              v-if="isUsersPending"
              class="py-4 text-center text-muted-foreground"
            >
              Загрузка...
            </div>
            <div v-else class="min-h-0 flex-1 overflow-auto">
              <Table>
                <TableHeader>
                  <TableRow>
                    <TableHead>Логин</TableHead>
                    <TableHead>Имя</TableHead>
                    <TableHead>Тип</TableHead>
                    <TableHead class="w-[120px]">Действия</TableHead>
                  </TableRow>
                </TableHeader>
                <TableBody>
                  <TableRow v-if="filteredUsers.length === 0">
                    <TableCell
                      colspan="4"
                      class="py-8 text-center text-muted-foreground"
                    >
                      {{
                        searchQuery || roleFilter !== "all"
                          ? "Пользователи не найдены"
                          : "Нет пользователей"
                      }}
                    </TableCell>
                  </TableRow>
                  <TableRow v-for="user in filteredUsers" :key="user.username">
                    <TableCell class="font-medium">{{
                      user.username
                    }}</TableCell>
                    <TableCell>{{ user.name }}</TableCell>
                    <TableCell>
                      <span
                        v-for="role in user.roles"
                        :key="role"
                        class="mr-1 inline-flex items-center rounded-full bg-secondary px-2 py-1 text-xs font-medium"
                      >
                        {{ getRoleLabel(role) }}
                      </span>
                    </TableCell>
                    <TableCell>
                      <div class="flex gap-1">
                        <Button
                          variant="ghost"
                          size="icon"
                          title="Редактировать"
                          @click="openEditDialog(user)"
                        >
                          <Pencil class="h-4 w-4" />
                        </Button>
                        <Button
                          variant="ghost"
                          size="icon"
                          title="Изменить пароль"
                          @click="openChangePasswordDialog(user.username)"
                        >
                          <Key class="h-4 w-4" />
                        </Button>
                        <Button
                          variant="ghost"
                          size="icon"
                          title="Удалить пользователя"
                          :disabled="user.username === userStore.user?.username"
                          @click="openDeleteDialog(user.username)"
                        >
                          <Trash2 class="h-4 w-4 text-destructive" />
                        </Button>
                      </div>
                    </TableCell>
                  </TableRow>
                </TableBody>
              </Table>
            </div>
          </CardContent>
        </Card>
      </div>

      <!-- Recent User Actions -->
      <Card class="mt-6">
        <CardHeader>
          <div class="flex items-center justify-between">
            <div class="flex items-center gap-3">
              <div
                class="flex h-10 w-10 items-center justify-center rounded-lg bg-primary/10"
              >
                <Activity class="h-5 w-5 text-primary" />
              </div>
              <div>
                <CardTitle>Последние действия пользователей</CardTitle>
                <CardDescription>
                  История изменений статусов индикаторов
                </CardDescription>
              </div>
            </div>
            <Button
              variant="outline"
              size="icon"
              :disabled="isUserActionsFetching"
              @click="refetchUserActions()"
            >
              <RefreshCw
                class="h-4 w-4"
                :class="{ 'animate-spin': isUserActionsFetching }"
              />
            </Button>
          </div>
        </CardHeader>
        <CardContent>
          <!-- Search -->
          <div class="mb-4">
            <div class="relative max-w-sm">
              <SearchIcon
                class="absolute top-1/2 left-3 h-4 w-4 -translate-y-1/2 text-muted-foreground"
              />
              <Input
                v-model="actionsSearch"
                class="pl-9"
                placeholder="Поиск по логину или имени..."
              />
            </div>
          </div>

          <div
            v-if="isUserActionsPending"
            class="py-4 text-center text-muted-foreground"
          >
            Загрузка...
          </div>
          <div v-else>
            <div class="max-h-[500px] overflow-auto">
              <Table>
                <TableHeader>
                  <TableRow>
                    <TableHead>Пользователь</TableHead>
                    <TableHead>Индикатор</TableHead>
                    <TableHead>Статус</TableHead>
                    <TableHead>Причина</TableHead>
                    <TableHead>Дата</TableHead>
                    <TableHead class="w-[80px]">Действия</TableHead>
                  </TableRow>
                </TableHeader>
                <TableBody>
                  <TableRow v-if="userActions.length === 0">
                    <TableCell
                      colspan="6"
                      class="py-8 text-center text-muted-foreground"
                    >
                      {{
                        actionsSearch ? "Действия не найдены" : "Нет действий"
                      }}
                    </TableCell>
                  </TableRow>
                  <TableRow v-for="action in userActions" :key="action.id">
                    <TableCell>
                      <div>
                        <div class="font-medium">{{ action.login }}</div>
                        <div class="text-xs text-muted-foreground">
                          {{ action.fullName }}
                        </div>
                      </div>
                    </TableCell>
                    <TableCell>
                      <span class="text-sm">
                        {{ getIndicatorLabel(action.indicator) }}
                      </span>
                    </TableCell>
                    <TableCell>
                      <span
                        class="inline-flex items-center rounded-full px-2 py-1 text-xs font-medium"
                        :class="getStatusVariant(action.status)"
                      >
                        {{ getStatusLabel(action.status) }}
                      </span>
                    </TableCell>
                    <TableCell>
                      <span
                        class="max-w-[200px] truncate text-sm"
                        :title="action.reason"
                      >
                        {{ action.reason || "—" }}
                      </span>
                    </TableCell>
                    <TableCell class="text-sm text-muted-foreground">
                      {{ formatActionDate(action.createdAt) }}
                    </TableCell>
                    <TableCell>
                      <Button
                        v-if="action.isLatest"
                        variant="ghost"
                        size="icon"
                        title="Изменить статус"
                        @click="openStatusChangeDialog(action)"
                      >
                        <Settings class="h-4 w-4" />
                      </Button>
                    </TableCell>
                  </TableRow>
                </TableBody>
              </Table>
            </div>

            <!-- Pagination -->
            <div
              v-if="actionsPagination && actionsPagination.totalPages > 1"
              class="mt-4 flex items-center justify-between"
            >
              <div class="text-sm text-muted-foreground">
                Страница {{ actionsPagination.currentPage }} из
                {{ actionsPagination.totalPages }}
                (всего {{ actionsPagination.totalCount }})
              </div>
              <div class="flex gap-2">
                <Button
                  variant="outline"
                  size="icon"
                  :disabled="actionsPage <= 1"
                  @click="actionsPage--"
                >
                  <ChevronLeft class="h-4 w-4" />
                </Button>
                <Button
                  variant="outline"
                  size="icon"
                  :disabled="
                    actionsPage >= (actionsPagination?.totalPages || 1)
                  "
                  @click="actionsPage++"
                >
                  <ChevronRight class="h-4 w-4" />
                </Button>
              </div>
            </div>
          </div>
        </CardContent>
      </Card>

      <!-- Database Stats -->
      <Card class="mt-6">
        <CardHeader>
          <div class="flex items-center justify-between">
            <div class="flex items-center gap-3">
              <div
                class="flex h-10 w-10 items-center justify-center rounded-lg bg-primary/10"
              >
                <Database class="h-5 w-5 text-primary" />
              </div>
              <div>
                <CardTitle>Статистика базы данных</CardTitle>
                <CardDescription>
                  Количество записей в таблицах
                </CardDescription>
              </div>
            </div>
            <Button
              variant="outline"
              size="icon"
              :disabled="isTableStatsFetching"
              @click="refetchTableStats()"
            >
              <RefreshCw
                class="h-4 w-4"
                :class="{ 'animate-spin': isTableStatsFetching }"
              />
            </Button>
          </div>
        </CardHeader>
        <CardContent>
          <div
            v-if="isTableStatsPending"
            class="py-4 text-center text-muted-foreground"
          >
            Загрузка...
          </div>
          <div v-else class="max-h-96 overflow-auto">
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead>Таблица</TableHead>
                  <TableHead class="text-right">Записей</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                <TableRow
                  v-for="table in tableStatsData?.tables"
                  :key="table.name"
                >
                  <TableCell class="font-mono text-sm">{{
                    table.name
                  }}</TableCell>
                  <TableCell class="text-right font-medium">{{
                    formatRowCount(table.rowCount)
                  }}</TableCell>
                </TableRow>
              </TableBody>
            </Table>
          </div>
        </CardContent>
      </Card>

      <AdminExportsCard />

      <Card class="mt-6">
        <CardHeader>
          <div class="flex items-center justify-between gap-3">
            <div>
              <CardTitle>Обновление индикаторов и визуализаций</CardTitle>
              <CardDescription>
                Ручной запуск пересчета и мониторинг статусов
              </CardDescription>
            </div>
            <Button
              variant="outline"
              size="icon"
              :disabled="isRefreshStatusesFetching"
              @click="refetchRefreshStatuses()"
            >
              <RefreshCw
                class="h-4 w-4"
                :class="{ 'animate-spin': isRefreshStatusesFetching }"
              />
            </Button>
          </div>
        </CardHeader>
        <CardContent>
          <Table>
            <TableHeader>
              <TableRow>
                <TableHead>Блок</TableHead>
                <TableHead>Статус</TableHead>
                <TableHead>Последнее обновление</TableHead>
                <TableHead class="w-[130px] text-right">Действие</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              <TableRow
                v-for="item in refreshTargets"
                :key="item.target"
                class="align-middle"
              >
                <TableCell class="font-medium">{{ item.label }}</TableCell>
                <TableCell>
                  <span
                    class="inline-flex items-center rounded-full px-2 py-1 text-xs font-medium"
                    :class="
                      getRefreshStatusClass(
                        refreshStatuses.get(item.target)?.state ||
                          'REFRESH_STATE_UNSPECIFIED',
                      )
                    "
                  >
                    {{
                      getRefreshStatusLabel(
                        refreshStatuses.get(item.target)?.state ||
                          "REFRESH_STATE_UNSPECIFIED",
                      )
                    }}
                  </span>
                </TableCell>
                <TableCell class="text-sm text-muted-foreground">
                  {{
                    formatRefreshDate(
                      refreshStatuses.get(item.target)?.lastUpdated,
                    )
                  }}
                </TableCell>
                <TableCell class="text-right">
                  <Button
                    variant="outline"
                    size="sm"
                    :disabled="
                      isRefreshPending ||
                      refreshStatuses.get(item.target)?.state ===
                        'REFRESH_STATE_RUNNING'
                    "
                    @click="triggerRefresh(item.target)"
                  >
                    <RefreshCw
                      class="mr-1 h-3 w-3"
                      :class="{ 'animate-spin': isRefreshPending }"
                    />
                    Обновить
                  </Button>
                </TableCell>
              </TableRow>
            </TableBody>
          </Table>
        </CardContent>
      </Card>

      <!-- Change Password Dialog -->
      <Dialog v-model:open="changePasswordDialog">
        <DialogContent>
          <DialogHeader>
            <DialogTitle>Изменить пароль</DialogTitle>
            <DialogDescription>
              Введите новый пароль для пользователя {{ changePasswordUsername }}
            </DialogDescription>
          </DialogHeader>
          <div class="grid gap-4 py-4">
            <div class="grid gap-2">
              <Label for="new-password">Новый пароль</Label>
              <div class="flex gap-2">
                <Input
                  id="new-password"
                  v-model="newPassword"
                  type="text"
                  placeholder="Минимум 12 символов"
                  :disabled="isChangingPassword"
                />
                <Button
                  type="button"
                  variant="outline"
                  size="icon"
                  :disabled="isChangingPassword"
                  @click="generateNewPassword"
                >
                  <RefreshCw class="h-4 w-4" />
                </Button>
              </div>
            </div>
          </div>
          <DialogFooter>
            <Button
              variant="outline"
              :disabled="isChangingPassword"
              @click="changePasswordDialog = false"
            >
              Отмена
            </Button>
            <Button
              :disabled="isChangingPassword || newPassword.length < 12"
              @click="changePassword()"
            >
              {{ isChangingPassword ? "Сохранение..." : "Сохранить" }}
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>

      <!-- Delete User Dialog -->
      <Dialog v-model:open="deleteDialog">
        <DialogContent>
          <DialogHeader>
            <DialogTitle>Удалить пользователя</DialogTitle>
            <DialogDescription>
              Вы уверены, что хотите удалить пользователя {{ deleteUsername }}?
              Это действие нельзя отменить.
            </DialogDescription>
          </DialogHeader>
          <DialogFooter>
            <Button
              variant="outline"
              :disabled="isDeletingUser"
              @click="deleteDialog = false"
            >
              Отмена
            </Button>
            <Button
              variant="destructive"
              :disabled="isDeletingUser"
              @click="deleteUser()"
            >
              {{ isDeletingUser ? "Удаление..." : "Удалить" }}
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>

      <!-- Edit User Dialog -->
      <Dialog v-model:open="editDialog">
        <DialogContent class="max-w-2xl">
          <DialogHeader>
            <DialogTitle>Редактировать пользователя</DialogTitle>
            <DialogDescription>
              Изменение данных пользователя {{ editUser?.username }}
            </DialogDescription>
          </DialogHeader>
          <div v-if="editUser" class="grid gap-4 py-4">
            <div class="grid gap-2">
              <Label>Имя</Label>
              <Input
                v-model="editUser.name"
                placeholder="Полное имя пользователя"
                :disabled="isUpdatingUser"
              />
            </div>

            <div class="grid gap-2">
              <Label>Тип пользователя</Label>
              <Select v-model="editUser.role" :disabled="isUpdatingUser">
                <SelectTrigger>
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem
                    v-for="role in ROLES"
                    :key="role.value"
                    :value="role.value"
                  >
                    {{ role.label }}
                  </SelectItem>
                </SelectContent>
              </Select>
            </div>

            <div class="grid gap-2">
              <div class="flex items-center justify-between">
                <Label>Регионы</Label>
                <div class="flex gap-2">
                  <Button
                    type="button"
                    variant="ghost"
                    size="sm"
                    :disabled="isUpdatingUser"
                    @click="selectAllEditRegions"
                  >
                    Выбрать все
                  </Button>
                  <Button
                    type="button"
                    variant="ghost"
                    size="sm"
                    :disabled="isUpdatingUser"
                    @click="clearEditRegions"
                  >
                    Очистить
                  </Button>
                </div>
              </div>
              <div class="flex flex-wrap gap-2">
                <Button
                  v-for="region in REGIONS"
                  :key="region.value"
                  type="button"
                  variant="outline"
                  :class="
                    regionButtonClass(editUser.regions.includes(region.value))
                  "
                  size="sm"
                  :disabled="isUpdatingUser"
                  @click="
                    toggleEditRegion(
                      region.value,
                      !editUser.regions.includes(region.value),
                    )
                  "
                >
                  {{ region.label }}
                </Button>
              </div>
              <p
                v-if="editUser.regions.length === 0"
                class="text-xs text-destructive"
              >
                Выберите хотя бы один регион
              </p>
            </div>
          </div>
          <DialogFooter>
            <Button
              variant="outline"
              :disabled="isUpdatingUser"
              @click="editDialog = false"
            >
              Отмена
            </Button>
            <Button
              :disabled="isUpdatingUser || !canSaveEdit"
              @click="updateUser()"
            >
              {{ isUpdatingUser ? "Сохранение..." : "Сохранить" }}
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>

      <!-- Status Change Dialog -->
      <Dialog v-model:open="statusChangeDialog">
        <DialogContent>
          <DialogHeader>
            <DialogTitle>Изменить статус</DialogTitle>
            <DialogDescription>
              Изменение статуса для
              {{ getIndicatorLabel(selectedAction?.indicator || "") }}
            </DialogDescription>
          </DialogHeader>
          <div class="grid gap-4 py-4">
            <div class="grid gap-2">
              <Label>Новый статус</Label>
              <Select v-model="newStatus" :disabled="isUpdatingStatus">
                <SelectTrigger>
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem
                    v-for="status in STATUS_OPTIONS"
                    :key="status.value"
                    :value="status.value"
                  >
                    {{ status.label }}
                  </SelectItem>
                </SelectContent>
              </Select>
            </div>

            <!-- Assignee selection for IN_PROGRESS status -->
            <div
              v-if="newStatus === 'INDICATOR_STATUS_IN_PROGRESS'"
              class="grid gap-2"
            >
              <Label>Назначить на пользователя</Label>
              <Popover v-model:open="assigneePopoverOpen">
                <PopoverTrigger as-child>
                  <Button
                    variant="outline"
                    role="combobox"
                    :aria-expanded="assigneePopoverOpen"
                    class="w-full justify-between"
                    :disabled="isUpdatingStatus"
                  >
                    {{
                      selectedAssignee
                        ? getSelectedAssigneeName
                        : "Выберите пользователя..."
                    }}
                    <ChevronsUpDown class="ml-2 h-4 w-4 shrink-0 opacity-50" />
                  </Button>
                </PopoverTrigger>
                <PopoverContent class="w-full p-0">
                  <Command>
                    <CommandInput
                      v-model="assigneeSearch"
                      placeholder="Поиск пользователя..."
                    />
                    <CommandList>
                      <CommandEmpty>Пользователь не найден</CommandEmpty>
                      <CommandGroup>
                        <CommandItem
                          v-for="user in availableUsers"
                          :key="user.username"
                          :value="user.username"
                          @select="
                            () => {
                              selectedAssignee = user.username;
                              assigneePopoverOpen = false;
                            }
                          "
                        >
                          <Check
                            :class="[
                              'mr-2 h-4 w-4',
                              selectedAssignee === user.username
                                ? 'opacity-100'
                                : 'opacity-0',
                            ]"
                          />
                          {{ user.name }} ({{ user.username }})
                        </CommandItem>
                      </CommandGroup>
                    </CommandList>
                  </Command>
                </PopoverContent>
              </Popover>
              <p class="text-xs text-muted-foreground">
                Оставьте пустым, чтобы не назначать
              </p>
            </div>

            <div class="grid gap-2">
              <Label>Причина (необязательно)</Label>
              <Input
                v-model="statusReason"
                placeholder="Введите причину изменения статуса"
                :disabled="isUpdatingStatus"
              />
            </div>
          </div>
          <DialogFooter>
            <Button
              variant="outline"
              :disabled="isUpdatingStatus"
              @click="statusChangeDialog = false"
            >
              Отмена
            </Button>
            <Button
              :disabled="isUpdatingStatus || !canSubmitStatusChange"
              @click="updateStatus()"
            >
              {{ isUpdatingStatus ? "Сохранение..." : "Сохранить" }}
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </PageContent>
  </Page>
</template>
