import type { ColumnDef } from "@tanstack/react-table";
import { useForm } from "@tanstack/react-form";
import { createFileRoute, redirect } from "@tanstack/react-router";
import {
  AlertTriangle,
  ArrowDown,
  ArrowUp,
  ChevronLeft,
  ChevronRight,
  Minus,
  Plus,
  RotateCcw,
  Settings,
  Trash2,
  UserPen,
} from "lucide-react";
import { useEffect, useState } from "react";
import { STATUS_COLORS } from "@/components/indicators/status-actions";
import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from "@/components/ui/alert-dialog";
import { Avatar, AvatarFallback } from "@/components/ui/avatar";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Checkbox } from "@/components/ui/checkbox";
import { DataTable } from "@/components/ui/data-table";
import {
  Dialog,
  DialogContent,
  DialogFooter,
  DialogHeader,
  DialogTitle,
  DialogDescription,
} from "@/components/ui/dialog";
import { FieldError } from "@/components/ui/field";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import { Skeleton } from "@/components/ui/skeleton";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs";
import { Textarea } from "@/components/ui/textarea";
import { authSession } from "@/lib/auth-context";
import {
  ALL_REGIONS,
  ALL_ROLES,
  useIndicatorStatusLabels,
  useRegionLabels,
  useRoleLabels,
  useSortIndicatorLabels,
  useUnloadIndicatorTokenLabels,
} from "@/lib/bindings";
import { formatDateTime, formatTimestamp } from "@/lib/formatters";
import { getLocale } from "@/paraglide/runtime.js";
import {
  IndicatorStatus,
  useRecentUserActions,
  useAdminUnloads,
  useAdminCompanyReports,
  useDeleteUnload,
  useDeleteCompanyReport,
  useClearAllExports,
  useAdminUpdateIndicatorStatus,
} from "@/shared/api/admin";
import type { UserAction } from "@/shared/api/admin";
import {
  useGetUsers,
  useDeleteUser,
  useRegisterUser,
  useSetUserRoles,
  useUpdateUserRegions,
  useAdminChangePassword,
  useUpdateUserName,
} from "@/shared/api/auth";
import {
  IndicatorLearningPhase,
  IndicatorWeightTrend,
  useIndicatorWeights,
  useResetIndicatorWeight,
} from "@/shared/api/suspicious-contracts";
import type { IndicatorWeightInfo } from "@/shared/api/suspicious-contracts";

export const Route = createFileRoute("/_auth/admin")({
  beforeLoad: () => {
    if (typeof window === "undefined") return;
    if (!authSession.user?.roles?.includes(2)) {
      throw redirect({ to: "/home" });
    }
  },
  component: AdminPageContent,
});

const UNLOAD_STATUS_COLORS: Record<number, string> = {
  1: "bg-yellow-100 text-yellow-700 dark:bg-yellow-900/30 dark:text-yellow-400",
  2: "bg-blue-100 text-blue-700 dark:bg-blue-900/30 dark:text-blue-400",
  3: "bg-green-100 text-green-700 dark:bg-green-900/30 dark:text-green-400",
  4: "bg-red-100 text-red-700 dark:bg-red-900/30 dark:text-red-400",
  5: "bg-gray-100 text-gray-700 dark:bg-gray-800 dark:text-gray-400",
};

const copyByLocale = {
  ru: {
    common: {
      cancel: "Отмена",
      save: "Сохранить",
      saving: "Сохранение...",
      create: "Создать",
      creating: "Создание...",
      delete: "Удалить",
      deleting: "Удаление...",
      optional: "(необязательно)",
      noData: "Нет данных",
      notFound: "Ничего не найдено",
      connected: "✓ Подключён",
    },
    unloadStatuses: {
      1: "Ожидание",
      2: "Обработка",
      3: "Готово",
      4: "Ошибка",
      5: "Отменено",
    },
    editUser: {
      title: (username: string) => `Редактировать: @${username}`,
      name: "Имя",
      namePlaceholder: "Иванов Иван",
      roles: "Роли",
      regions: "Регионы",
      newPassword: "Новый пароль",
      passwordHint: "(оставьте пустым чтобы не менять)",
      passwordPlaceholder: "Минимум 8 символов",
    },
    weights: {
      title: "Обучаемые веса индикаторов",
      description:
        "Базовые веса, текущая автокоррекция и качество обратной связи.",
      empty: "Обратная связь по индикаторам ещё не накоплена.",
      indicator: "Индикатор",
      base: "База",
      current: "Текущий",
      feedback: "Фидбэк",
      precision: "Точность",
      phase: "Фаза",
      trend: "Тренд",
      updated: "Обновлено",
      reset: "Сбросить",
      phaseUnspecified: "Не задана",
      trendUp: "Растёт",
      trendDown: "Падает",
      trendStable: "Стабилен",
    },
    page: {
      title: "Администрация",
      users: "Пользователи",
      activity: "Активность",
      weights: "Веса индикаторов",
      exports: "Экспорты",
    },
    users: {
      searchPlaceholder: "Поиск по имени или логину...",
      add: "Добавить",
      user: "Пользователь",
      roles: "Роли",
      regions: "Регионы",
    },
    activity: {
      searchPlaceholder: "Поиск по логину...",
      user: "Пользователь",
      indicator: "Индикатор",
      status: "Статус",
      reason: "Причина",
      time: "Время",
      changeStatus: "Изменить статус",
      pageInfo: (page: number, totalPages: number, totalCount: number) =>
        `Стр. ${page} из ${totalPages} (всего ${totalCount})`,
    },
    exports: {
      description: "Управление выгрузками и отчётами всех пользователей",
      clearConfirm:
        "Удалить ВСЕ выгрузки и отчёты? Это действие нельзя отменить.",
      clearAll: "Очистить всё",
      unloads: "Выгрузки",
      unloadsDescription: "Все запросы на экспорт данных",
      noUnloads: "Выгрузок нет",
      reports: "Отчёты по компаниям",
      reportsDescription: "Сгенерированные отчёты",
      noReports: "Отчётов нет",
      bin: "БИН",
      created: "Создано",
      createdBy: "Создал",
    },
    deleteUser: {
      title: "Удалить пользователя?",
      description: (username: string) =>
        `Пользователь @${username} будет удалён без возможности восстановления.`,
    },
    statusDialog: {
      title: "Изменить статус",
      newStatus: "Новый статус",
      assignTo: "Назначить на",
      unassigned: "Не назначено",
      reason: "Причина",
      reasonPlaceholder: "Введите причину...",
    },
    register: {
      title: "Добавить пользователя",
      username: "Логин",
      name: "Имя",
      password: "Пароль",
      min3: "Минимум 3 символа",
      enterName: "Введите имя",
      min8: "Минимум 8 символов",
      chooseRole: "Выберите роль",
      chooseRegion: "Выберите регион",
    },
  },
  en: {
    common: {
      cancel: "Cancel",
      save: "Save",
      saving: "Saving...",
      create: "Create",
      creating: "Creating...",
      delete: "Delete",
      deleting: "Deleting...",
      optional: "(optional)",
      noData: "No data",
      notFound: "Nothing found",
      connected: "✓ Connected",
    },
    unloadStatuses: {
      1: "Pending",
      2: "Processing",
      3: "Ready",
      4: "Error",
      5: "Cancelled",
    },
    editUser: {
      title: (username: string) => `Edit: @${username}`,
      name: "Name",
      namePlaceholder: "John Smith",
      roles: "Roles",
      regions: "Regions",
      newPassword: "New password",
      passwordHint: "(leave blank to keep unchanged)",
      passwordPlaceholder: "At least 8 characters",
    },
    weights: {
      title: "Trainable indicator weights",
      description:
        "Base weights, current auto-adjustment, and feedback quality.",
      empty: "No indicator feedback has been collected yet.",
      indicator: "Indicator",
      base: "Base",
      current: "Current",
      feedback: "Feedback",
      precision: "Precision",
      phase: "Phase",
      trend: "Trend",
      updated: "Updated",
      reset: "Reset",
      phaseUnspecified: "Not set",
      trendUp: "Rising",
      trendDown: "Falling",
      trendStable: "Stable",
    },
    page: {
      title: "Administration",
      users: "Users",
      activity: "Activity",
      weights: "Indicator weights",
      exports: "Exports",
    },
    users: {
      searchPlaceholder: "Search by name or username...",
      add: "Add",
      user: "User",
      roles: "Roles",
      regions: "Regions",
    },
    activity: {
      searchPlaceholder: "Search by username...",
      user: "User",
      indicator: "Indicator",
      status: "Status",
      reason: "Reason",
      time: "Time",
      changeStatus: "Change status",
      pageInfo: (page: number, totalPages: number, totalCount: number) =>
        `Page ${page} of ${totalPages} (${totalCount} total)`,
    },
    exports: {
      description: "Manage all users' exports and reports",
      clearConfirm:
        "Delete ALL exports and reports? This action cannot be undone.",
      clearAll: "Clear all",
      unloads: "Exports",
      unloadsDescription: "All data export requests",
      noUnloads: "No exports",
      reports: "Company reports",
      reportsDescription: "Generated reports",
      noReports: "No reports",
      bin: "BIN",
      created: "Created",
      createdBy: "Created by",
    },
    deleteUser: {
      title: "Delete user?",
      description: (username: string) =>
        `User @${username} will be permanently deleted.`,
    },
    statusDialog: {
      title: "Change status",
      newStatus: "New status",
      assignTo: "Assign to",
      unassigned: "Unassigned",
      reason: "Reason",
      reasonPlaceholder: "Enter reason...",
    },
    register: {
      title: "Add user",
      username: "Username",
      name: "Name",
      password: "Password",
      min3: "At least 3 characters",
      enterName: "Enter a name",
      min8: "At least 8 characters",
      chooseRole: "Choose a role",
      chooseRegion: "Choose a region",
    },
  },
  kk: {
    common: {
      cancel: "Болдырмау",
      save: "Сақтау",
      saving: "Сақталуда...",
      create: "Жасау",
      creating: "Жасалуда...",
      delete: "Жою",
      deleting: "Жойылуда...",
      optional: "(міндетті емес)",
      noData: "Дерек жоқ",
      notFound: "Ештеңе табылмады",
      connected: "✓ Қосылған",
    },
    unloadStatuses: {
      1: "Күтуде",
      2: "Өңделуде",
      3: "Дайын",
      4: "Қате",
      5: "Болдырылмады",
    },
    editUser: {
      title: (username: string) => `Өңдеу: @${username}`,
      name: "Аты-жөні",
      namePlaceholder: "Иванов Иван",
      roles: "Рөлдер",
      regions: "Өңірлер",
      newPassword: "Жаңа құпиясөз",
      passwordHint: "(өзгертпеу үшін бос қалдырыңыз)",
      passwordPlaceholder: "Кемінде 8 таңба",
    },
    weights: {
      title: "Индикаторлардың оқытылатын салмақтары",
      description:
        "Базалық салмақтар, ағымдағы автотүзету және кері байланыс сапасы.",
      empty: "Индикаторлар бойынша кері байланыс әлі жиналған жоқ.",
      indicator: "Индикатор",
      base: "База",
      current: "Ағымдағы",
      feedback: "Фидбек",
      precision: "Дәлдік",
      phase: "Фаза",
      trend: "Тренд",
      updated: "Жаңартылды",
      reset: "Тастау",
      phaseUnspecified: "Берілмеген",
      trendUp: "Өсуде",
      trendDown: "Төмендеуде",
      trendStable: "Тұрақты",
    },
    page: {
      title: "Әкімшілік",
      users: "Пайдаланушылар",
      activity: "Белсенділік",
      weights: "Индикатор салмақтары",
      exports: "Экспорттар",
    },
    users: {
      searchPlaceholder: "Аты немесе логині бойынша іздеу...",
      add: "Қосу",
      user: "Пайдаланушы",
      roles: "Рөлдер",
      regions: "Өңірлер",
    },
    activity: {
      searchPlaceholder: "Логин бойынша іздеу...",
      user: "Пайдаланушы",
      indicator: "Индикатор",
      status: "Мәртебе",
      reason: "Себеп",
      time: "Уақыт",
      changeStatus: "Мәртебені өзгерту",
      pageInfo: (page: number, totalPages: number, totalCount: number) =>
        `${page}-бет / ${totalPages} (барлығы ${totalCount})`,
    },
    exports: {
      description: "Барлық пайдаланушылардың экспорттары мен есептерін басқару",
      clearConfirm:
        "БАРЛЫҚ экспорттар мен есептер жойылсын ба? Бұл әрекетті қайтару мүмкін емес.",
      clearAll: "Барлығын тазалау",
      unloads: "Экспорттар",
      unloadsDescription: "Деректерді экспорттау сұраулары",
      noUnloads: "Экспорт жоқ",
      reports: "Компаниялар бойынша есептер",
      reportsDescription: "Жасалған есептер",
      noReports: "Есеп жоқ",
      bin: "БСН",
      created: "Жасалды",
      createdBy: "Жасаған",
    },
    deleteUser: {
      title: "Пайдаланушы жойылсын ба?",
      description: (username: string) =>
        `@${username} пайдаланушысы қалпына келтіру мүмкіндігінсіз жойылады.`,
    },
    statusDialog: {
      title: "Мәртебені өзгерту",
      newStatus: "Жаңа мәртебе",
      assignTo: "Тағайындау",
      unassigned: "Тағайындалмаған",
      reason: "Себеп",
      reasonPlaceholder: "Себебін енгізіңіз...",
    },
    register: {
      title: "Пайдаланушы қосу",
      username: "Логин",
      name: "Аты-жөні",
      password: "Құпиясөз",
      min3: "Кемінде 3 таңба",
      enterName: "Аты-жөнін енгізіңіз",
      min8: "Кемінде 8 таңба",
      chooseRole: "Рөлді таңдаңыз",
      chooseRegion: "Өңірді таңдаңыз",
    },
  },
};

type UserInfo = {
  username: string;
  name: string;
  roles: number[];
  regions: number[];
};

function fieldErrors(errors: unknown[]) {
  return errors.map((error) => ({ message: String(error) }));
}

function EditUserDialog({
  user,
  onClose,
}: {
  user: UserInfo;
  onClose: () => void;
}) {
  const locale = getLocale();
  const copy = copyByLocale[locale];
  const roleLabels = useRoleLabels();
  const regionLabels = useRegionLabels();
  const [name, setName] = useState(user.name);
  const [roles, setRoles] = useState<number[]>(user.roles);
  const [regions, setRegions] = useState<number[]>(user.regions);
  const [newPassword, setNewPassword] = useState("");

  const nameMutation = useUpdateUserName({ onSuccess: onClose });
  const rolesMutation = useSetUserRoles();
  const regionsMutation = useUpdateUserRegions();
  const passwordMutation = useAdminChangePassword();

  const isPending =
    nameMutation.isPending ||
    rolesMutation.isPending ||
    regionsMutation.isPending ||
    passwordMutation.isPending;

  const handleSave = async () => {
    const nextRoles = [...roles].sort((a, b) => a - b);
    const prevRoles = [...user.roles].sort((a, b) => a - b);
    const nextRegions = [...regions].sort((a, b) => a - b);
    const prevRegions = [...user.regions].sort((a, b) => a - b);
    const ops: Promise<unknown>[] = [];
    if (name !== user.name)
      ops.push(nameMutation.mutateAsync({ username: user.username, name }));
    if (JSON.stringify(nextRoles) !== JSON.stringify(prevRoles))
      ops.push(rolesMutation.mutateAsync({ username: user.username, roles }));
    if (JSON.stringify(nextRegions) !== JSON.stringify(prevRegions))
      ops.push(
        regionsMutation.mutateAsync({ username: user.username, regions }),
      );
    if (newPassword)
      ops.push(
        passwordMutation.mutateAsync({ username: user.username, newPassword }),
      );
    if (ops.length === 0) {
      onClose();
      return;
    }

    try {
      await Promise.all(ops);
      onClose();
    } catch {}
  };

  return (
    <Dialog
      open
      onOpenChange={(o) => {
        if (!o) onClose();
      }}
    >
      <DialogContent className="max-w-lg">
        <DialogHeader>
          <DialogTitle>{copy.editUser.title(user.username)}</DialogTitle>
        </DialogHeader>
        <div className="space-y-4 py-2">
          <div className="space-y-1.5">
            <Label>{copy.editUser.name}</Label>
            <Input
              value={name}
              onChange={(e) => setName(e.target.value)}
              placeholder={copy.editUser.namePlaceholder}
            />
          </div>
          <div className="space-y-2">
            <Label>{copy.editUser.roles}</Label>
            <div className="flex gap-3">
              {ALL_ROLES.map((r) => (
                <label
                  key={r}
                  className="flex cursor-pointer items-center gap-1.5"
                >
                  <Checkbox
                    checked={roles.includes(r)}
                    onCheckedChange={(checked) => {
                      if (checked) setRoles([...roles, r]);
                      else setRoles(roles.filter((x) => x !== r));
                    }}
                  />
                  <span className="text-sm">{roleLabels[r]}</span>
                </label>
              ))}
            </div>
          </div>
          <div className="space-y-2">
            <Label>{copy.editUser.regions}</Label>
            <div className="grid max-h-48 grid-cols-2 gap-1.5 overflow-y-auto">
              {ALL_REGIONS.map((r) => (
                <label
                  key={r}
                  className="flex cursor-pointer items-center gap-1.5"
                >
                  <Checkbox
                    checked={regions.includes(r)}
                    onCheckedChange={(checked) => {
                      if (checked) setRegions([...regions, r]);
                      else setRegions(regions.filter((x) => x !== r));
                    }}
                  />
                  <span className="text-xs">{regionLabels[r]}</span>
                </label>
              ))}
            </div>
          </div>
          <div className="space-y-1.5">
            <Label>
              {copy.editUser.newPassword}{" "}
              <span className="font-normal text-muted-foreground">
                {copy.editUser.passwordHint}
              </span>
            </Label>
            <Input
              type="password"
              value={newPassword}
              onChange={(e) => setNewPassword(e.target.value)}
              placeholder={copy.editUser.passwordPlaceholder}
            />
          </div>
        </div>
        <DialogFooter>
          <Button type="button" variant="outline" onClick={onClose}>
            {copy.common.cancel}
          </Button>
          <Button onClick={handleSave} disabled={isPending}>
            {isPending ? copy.common.saving : copy.common.save}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}

function WeightTrendIcon({ trend }: { trend: IndicatorWeightTrend }) {
  if (trend === IndicatorWeightTrend.UP) {
    return <ArrowUp className="h-3.5 w-3.5 text-emerald-600" />;
  }
  if (trend === IndicatorWeightTrend.DOWN) {
    return <ArrowDown className="h-3.5 w-3.5 text-rose-600" />;
  }
  return <Minus className="h-3.5 w-3.5 text-muted-foreground" />;
}

function IndicatorWeightsTab() {
  const locale = getLocale();
  const copy = copyByLocale[locale];
  const { data, isLoading } = useIndicatorWeights();
  const resetMutation = useResetIndicatorWeight();
  const phaseLabels: Record<IndicatorLearningPhase, string> = {
    [IndicatorLearningPhase.UNSPECIFIED]: copy.weights.phaseUnspecified,
    [IndicatorLearningPhase.PRECISION]: "Precision",
    [IndicatorLearningPhase.LOGISTIC]: "LogReg",
  };
  const columns: ColumnDef<IndicatorWeightInfo>[] = [
    {
      accessorKey: "label",
      header: copy.weights.indicator,
      cell: ({ row }) => (
        <div>
          <p className="font-medium">{row.original.label}</p>
          <p className="font-mono text-xs text-muted-foreground">
            {row.original.indicatorId}
          </p>
        </div>
      ),
    },
    {
      accessorKey: "baseWeight",
      header: copy.weights.base,
      meta: {
        headerClassName: "text-right",
        cellClassName: "text-right text-sm",
      },
      cell: ({ row }) => row.original.baseWeight.toFixed(2),
    },
    {
      accessorKey: "learnedWeight",
      header: copy.weights.current,
      meta: {
        headerClassName: "text-right",
        cellClassName: "text-right text-sm font-medium",
      },
      cell: ({ row }) => row.original.learnedWeight.toFixed(2),
    },
    {
      accessorKey: "feedbackCount",
      header: copy.weights.feedback,
      meta: {
        headerClassName: "text-right",
        cellClassName: "text-right text-sm",
      },
    },
    {
      accessorKey: "precision",
      header: copy.weights.precision,
      meta: {
        headerClassName: "text-right",
        cellClassName: "text-right text-sm",
      },
      cell: ({ row }) => `${Math.round(row.original.precision * 100)}%`,
    },
    {
      accessorKey: "phase",
      header: copy.weights.phase,
      cell: ({ row }) => (
        <span className="rounded bg-muted px-2 py-1 text-xs font-medium text-muted-foreground">
          {phaseLabels[row.original.phase] ?? String(row.original.phase)}
        </span>
      ),
    },
    {
      accessorKey: "trend",
      header: copy.weights.trend,
      cell: ({ row }) => (
        <div className="flex items-center gap-1 text-sm">
          <WeightTrendIcon trend={row.original.trend} />
          <span>
            {row.original.trend === IndicatorWeightTrend.UP
              ? copy.weights.trendUp
              : row.original.trend === IndicatorWeightTrend.DOWN
                ? copy.weights.trendDown
                : copy.weights.trendStable}
          </span>
        </div>
      ),
    },
    {
      accessorKey: "updatedAt",
      header: copy.weights.updated,
      meta: {
        headerClassName: "text-right",
        cellClassName: "text-right text-xs text-muted-foreground",
      },
      cell: ({ row }) => formatTimestamp(row.original.updatedAt),
    },
    {
      id: "actions",
      header: "",
      cell: ({ row }) => (
        <div className="flex justify-end">
          <Button
            size="sm"
            variant="outline"
            className="h-8"
            onClick={() => resetMutation.mutate(row.original.indicatorId)}
            disabled={resetMutation.isPending}
          >
            <RotateCcw className="mr-1 h-3.5 w-3.5" />
            {copy.weights.reset}
          </Button>
        </div>
      ),
    },
  ];

  return (
    <section className="space-y-3">
      <div>
        <h3 className="text-base font-medium">{copy.weights.title}</h3>
        <p className="text-sm text-muted-foreground">
          {copy.weights.description}
        </p>
      </div>
      {isLoading ? (
        <div className="space-y-2">
          {Array.from({ length: 5 }).map((_, i) => (
            <Skeleton key={i} className="h-10 w-full" />
          ))}
        </div>
      ) : (
        <DataTable
          columns={columns}
          data={data?.items ?? []}
          getRowId={(item) => item.indicatorId}
          emptyMessage={copy.weights.empty}
        />
      )}
    </section>
  );
}

function AdminPageContent() {
  const locale = getLocale();
  const copy = copyByLocale[locale];
  const roleLabels = useRoleLabels();
  const regionLabels = useRegionLabels();
  const indicatorStatusLabels = useIndicatorStatusLabels();
  const sortIndicatorLabels = useSortIndicatorLabels();
  const unloadIndicatorLabels = useUnloadIndicatorTokenLabels();
  const adminSearchInputClassName = "h-9 w-full sm:max-w-sm";
  const statusOptions = [
    {
      value: IndicatorStatus.IN_REVIEW,
      label: indicatorStatusLabels[IndicatorStatus.IN_REVIEW],
    },
    {
      value: IndicatorStatus.IN_PROGRESS,
      label: indicatorStatusLabels[IndicatorStatus.IN_PROGRESS],
    },
    {
      value: IndicatorStatus.DONE,
      label: indicatorStatusLabels[IndicatorStatus.DONE],
    },
    {
      value: IndicatorStatus.CANCELLED,
      label: indicatorStatusLabels[IndicatorStatus.CANCELLED],
    },
  ];
  const [registerOpen, setRegisterOpen] = useState(false);
  const [editingUser, setEditingUser] = useState<UserInfo | null>(null);
  const [userToDelete, setUserToDelete] = useState<UserInfo | null>(null);
  const [actionsPage, setActionsPage] = useState(1);
  const [usersSearch, setUsersSearch] = useState("");
  const [debouncedUsersSearch, setDebouncedUsersSearch] = useState("");
  const [actionsSearch, setActionsSearch] = useState("");
  const [debouncedSearch, setDebouncedSearch] = useState("");
  const [selectedAction, setSelectedAction] = useState<UserAction | null>(null);
  const [newStatus, setNewStatus] = useState<number>(
    IndicatorStatus.IN_PROGRESS,
  );
  const [statusReason, setStatusReason] = useState("");
  const [assignedTo, setAssignedTo] = useState<string | undefined>();

  useEffect(() => {
    const t = setTimeout(() => {
      setDebouncedUsersSearch(usersSearch);
    }, 300);
    return () => clearTimeout(t);
  }, [usersSearch]);

  useEffect(() => {
    const t = setTimeout(() => {
      setDebouncedSearch(actionsSearch);
      setActionsPage(1);
    }, 300);
    return () => clearTimeout(t);
  }, [actionsSearch]);

  const { data: usersData, isLoading: usersLoading } = useGetUsers();
  const { data: actionsData, isLoading: actionsLoading } = useRecentUserActions(
    { page: actionsPage, login: debouncedSearch },
  );
  const updateIndicatorStatus = useAdminUpdateIndicatorStatus();

  const users = usersData?.users ?? [];
  const usersSearchQuery = debouncedUsersSearch.trim().toLowerCase();
  const filteredUsers = users.filter((user) => {
    if (!usersSearchQuery) return true;

    return [user.name, user.username].some((value) =>
      value.toLowerCase().includes(usersSearchQuery),
    );
  });
  const userActions = actionsData?.actions ?? [];
  const actionsPagination = actionsData?.page;

  const openStatusDialog = (action: UserAction) => {
    setSelectedAction(action);
    setNewStatus(IndicatorStatus.IN_PROGRESS);
    setStatusReason(action.reason ?? "");
    setAssignedTo(undefined);
  };

  const handleStatusUpdate = () => {
    if (!selectedAction) return;
    updateIndicatorStatus.mutate(
      {
        indicator: selectedAction.indicator,
        id: selectedAction.indicatorId,
        status: newStatus,
        reason: statusReason || undefined,
        assignedTo: assignedTo || undefined,
      },
      {
        onSuccess: () => {
          setSelectedAction(null);
          setStatusReason("");
        },
      },
    );
  };
  const { data: adminUnloads, isLoading: unloadsLoading } = useAdminUnloads();
  const { data: adminReports, isLoading: reportsLoading } =
    useAdminCompanyReports();
  const deleteMutation = useDeleteUser();
  const deleteUnloadMutation = useDeleteUnload();
  const deleteReportMutation = useDeleteCompanyReport();
  const clearAllMutation = useClearAllExports();
  const registerForm = useForm({
    defaultValues: {
      username: "",
      name: "",
      password: "",
      roles: [1],
      regions: [] as number[],
    },
    onSubmit: async ({ value }) => {
      await registerMutation.mutateAsync(value);
    },
  });
  const registerMutation = useRegisterUser({
    onSuccess: () => {
      setRegisterOpen(false);
      registerForm.reset();
    },
  });
  const adminUnloadRows = adminUnloads?.unloads ?? [];
  const adminReportRows = adminReports?.reports ?? [];
  const userColumns: ColumnDef<(typeof filteredUsers)[number]>[] = [
    {
      accessorKey: "name",
      header: copy.users.user,
      cell: ({ row }) => {
        const u = row.original;
        return (
          <div className="flex items-center gap-2">
            <Avatar className="size-7">
              <AvatarFallback className="text-[10px]">
                {u.name
                  ?.split(" ")
                  .map((n) => n[0])
                  .join("")
                  .slice(0, 2)
                  .toUpperCase()}
              </AvatarFallback>
            </Avatar>
            <div>
              <p className="text-sm font-medium">{u.name}</p>
              <p className="text-xs text-muted-foreground">@{u.username}</p>
            </div>
          </div>
        );
      },
    },
    {
      accessorKey: "roles",
      header: copy.users.roles,
      cell: ({ row }) => (
        <div className="flex flex-wrap gap-1">
          {row.original.roles.map((role) => (
            <Badge key={role} variant="secondary" className="py-0 text-xs">
              {roleLabels[role] ?? role}
            </Badge>
          ))}
        </div>
      ),
    },
    {
      accessorKey: "regions",
      header: copy.users.regions,
      meta: {
        headerClassName: "hidden md:table-cell",
        cellClassName: "hidden md:table-cell max-w-[680px]",
      },
      cell: ({ row }) => (
        <p className="text-xs text-muted-foreground">
          {row.original.regions
            .map((region) => regionLabels[region])
            .filter(Boolean)
            .join(", ") || "—"}
        </p>
      ),
    },
    {
      accessorKey: "telegramConnected",
      header: "Telegram",
      meta: {
        headerClassName: "hidden md:table-cell",
        cellClassName: "hidden md:table-cell",
      },
      cell: ({ row }) => (
        <span
          className={`text-xs ${
            row.original.telegramConnected
              ? "text-green-600 dark:text-green-400"
              : "text-muted-foreground"
          }`}
        >
          {row.original.telegramConnected ? copy.common.connected : "—"}
        </span>
      ),
    },
    {
      id: "actions",
      header: "",
      cell: ({ row }) => {
        const u = row.original;
        const userInfo = {
          username: u.username,
          name: u.name,
          roles: u.roles,
          regions: u.regions,
        };
        return (
          <div className="flex items-center justify-end gap-1">
            <Button
              size="sm"
              variant="ghost"
              className="h-7 w-7 p-0"
              onClick={() => setEditingUser(userInfo)}
            >
              <UserPen className="h-3.5 w-3.5" />
            </Button>
            <Button
              size="sm"
              variant="ghost"
              className="h-7 w-7 p-0 text-destructive hover:text-destructive"
              onClick={() => setUserToDelete(userInfo)}
              disabled={deleteMutation.isPending}
            >
              <Trash2 className="h-3.5 w-3.5" />
            </Button>
          </div>
        );
      },
    },
  ];
  const adminUnloadColumns: ColumnDef<(typeof adminUnloadRows)[number]>[] = [
    {
      accessorKey: "author",
      header: copy.activity.user,
      meta: { cellClassName: "text-sm" },
      cell: ({ row }) => row.original.author || "—",
    },
    {
      accessorKey: "indicator",
      header: copy.activity.indicator,
      meta: { cellClassName: "text-sm" },
      cell: ({ row }) =>
        unloadIndicatorLabels[row.original.indicator] ??
        String(row.original.indicator),
    },
    {
      accessorKey: "status",
      header: copy.activity.status,
      cell: ({ row }) => (
        <span
          className={`rounded px-1.5 py-0.5 text-xs font-medium ${UNLOAD_STATUS_COLORS[row.original.status] ?? "bg-muted text-muted-foreground"}`}
        >
          {copy.unloadStatuses[
            row.original.status as keyof typeof copy.unloadStatuses
          ] ?? String(row.original.status)}
        </span>
      ),
    },
    {
      accessorKey: "createdAt",
      header: copy.exports.created,
      meta: { cellClassName: "text-xs text-muted-foreground" },
      cell: ({ row }) => formatDateTime(row.original.createdAt),
    },
    {
      id: "actions",
      header: "",
      cell: ({ row }) => (
        <div className="flex justify-end">
          <Button
            size="sm"
            variant="ghost"
            className="h-7 w-7 p-0 text-destructive hover:text-destructive"
            onClick={() => deleteUnloadMutation.mutate(row.original.id)}
            disabled={deleteUnloadMutation.isPending}
          >
            <Trash2 className="h-3.5 w-3.5" />
          </Button>
        </div>
      ),
    },
  ];
  const adminReportColumns: ColumnDef<(typeof adminReportRows)[number]>[] = [
    {
      accessorKey: "bin",
      header: copy.exports.bin,
      cell: ({ row }) => (
        <span className="font-mono text-sm">{row.original.bin}</span>
      ),
    },
    {
      accessorKey: "createdBy",
      header: copy.exports.createdBy,
      meta: { cellClassName: "text-sm" },
      cell: ({ row }) => row.original.createdBy || "—",
    },
    {
      accessorKey: "createdAt",
      header: copy.exports.created,
      meta: { cellClassName: "text-xs text-muted-foreground" },
      cell: ({ row }) => formatDateTime(row.original.createdAt),
    },
    {
      id: "actions",
      header: "",
      cell: ({ row }) => (
        <div className="flex justify-end">
          <Button
            size="sm"
            variant="ghost"
            className="h-7 w-7 p-0 text-destructive hover:text-destructive"
            onClick={() => deleteReportMutation.mutate(row.original.id)}
            disabled={deleteReportMutation.isPending}
          >
            <Trash2 className="h-3.5 w-3.5" />
          </Button>
        </div>
      ),
    },
  ];
  const actionColumns: ColumnDef<UserAction>[] = [
    {
      accessorKey: "login",
      header: copy.activity.user,
      meta: { cellClassName: "text-sm" },
      cell: ({ row }) => (
        <div>
          <p className="font-medium">
            {row.original.fullName || row.original.login}
          </p>
          {row.original.fullName && (
            <p className="text-xs text-muted-foreground">
              @{row.original.login}
            </p>
          )}
        </div>
      ),
    },
    {
      accessorKey: "indicator",
      header: copy.activity.indicator,
      meta: { cellClassName: "text-sm" },
      cell: ({ row }) =>
        sortIndicatorLabels[row.original.indicator] ??
        String(row.original.indicator),
    },
    {
      accessorKey: "status",
      header: copy.activity.status,
      cell: ({ row }) => (
        <span
          className={`rounded px-1.5 py-0.5 text-xs font-medium ${STATUS_COLORS[row.original.status] ?? "bg-muted text-muted-foreground"}`}
        >
          {indicatorStatusLabels[row.original.status] ??
            String(row.original.status)}
        </span>
      ),
    },
    {
      accessorKey: "reason",
      header: copy.activity.reason,
      meta: {
        cellClassName: "max-w-[240px] truncate text-sm text-muted-foreground",
      },
      cell: ({ row }) => (
        <span title={row.original.reason}>{row.original.reason || "—"}</span>
      ),
    },
    {
      accessorKey: "createdAt",
      header: copy.activity.time,
      meta: { cellClassName: "text-xs text-muted-foreground" },
      cell: ({ row }) => formatDateTime(row.original.createdAt),
    },
    {
      id: "actions",
      header: "",
      cell: ({ row }) =>
        row.original.isLatest ? (
          <div className="flex justify-end">
            <Button
              size="sm"
              variant="ghost"
              className="h-7 w-7 p-0"
              title={copy.activity.changeStatus}
              onClick={() => openStatusDialog(row.original)}
            >
              <Settings className="h-3.5 w-3.5" />
            </Button>
          </div>
        ) : null,
    },
  ];

  return (
    <div className="space-y-4">
      <h2 className="text-xl font-semibold">{copy.page.title}</h2>

      <Tabs defaultValue="users">
        <TabsList>
          <TabsTrigger value="users">{copy.page.users}</TabsTrigger>
          <TabsTrigger value="activity">{copy.page.activity}</TabsTrigger>
          <TabsTrigger value="weights">{copy.page.weights}</TabsTrigger>
          <TabsTrigger value="exports">{copy.page.exports}</TabsTrigger>
        </TabsList>

        {/* Users tab */}
        <TabsContent value="users" className="mt-4 space-y-3">
          <div className="flex flex-col gap-2 sm:flex-row sm:items-center sm:justify-between">
            <Input
              placeholder={copy.users.searchPlaceholder}
              value={usersSearch}
              onChange={(e) => setUsersSearch(e.target.value)}
              className={adminSearchInputClassName}
            />
            <Button size="sm" onClick={() => setRegisterOpen(true)}>
              <Plus className="mr-2 h-4 w-4" />
              {copy.users.add}
            </Button>
          </div>
          {usersLoading ? (
            <div className="space-y-2">
              {Array.from({ length: 5 }).map((_, i) => (
                <Skeleton key={i} className="h-10 w-full" />
              ))}
            </div>
          ) : (
            <DataTable
              columns={userColumns}
              data={filteredUsers}
              getRowId={(user) => user.username}
              emptyMessage={copy.common.notFound}
            />
          )}
        </TabsContent>

        {/* Activity tab */}
        <TabsContent value="activity" className="mt-4 space-y-3">
          <div className="flex items-center gap-2">
            <Input
              placeholder={copy.activity.searchPlaceholder}
              value={actionsSearch}
              onChange={(e) => setActionsSearch(e.target.value)}
              className={adminSearchInputClassName}
            />
          </div>
          {actionsLoading ? (
            <div className="space-y-2">
              {Array.from({ length: 5 }).map((_, i) => (
                <Skeleton key={i} className="h-10 w-full" />
              ))}
            </div>
          ) : (
            <DataTable
              columns={actionColumns}
              data={userActions}
              getRowId={(action) => String(action.id)}
              emptyMessage={copy.common.noData}
            />
          )}
          {actionsPagination && actionsPagination.totalPages > 1 && (
            <div className="flex items-center justify-between text-sm text-muted-foreground">
              <span>
                {copy.activity.pageInfo(
                  actionsPagination.currentPage,
                  actionsPagination.totalPages,
                  actionsPagination.totalCount,
                )}
              </span>
              <div className="flex items-center gap-1">
                <Button
                  size="sm"
                  variant="outline"
                  className="h-7 w-7 p-0"
                  onClick={() => setActionsPage((p) => p - 1)}
                  disabled={actionsPage <= 1}
                >
                  <ChevronLeft className="h-3.5 w-3.5" />
                </Button>
                <Button
                  size="sm"
                  variant="outline"
                  className="h-7 w-7 p-0"
                  onClick={() => setActionsPage((p) => p + 1)}
                  disabled={actionsPage >= (actionsPagination.totalPages ?? 1)}
                >
                  <ChevronRight className="h-3.5 w-3.5" />
                </Button>
              </div>
            </div>
          )}
        </TabsContent>

        <TabsContent value="weights" className="mt-4">
          <IndicatorWeightsTab />
        </TabsContent>

        {/* Exports tab */}
        <TabsContent value="exports" className="mt-4 space-y-4">
          <div className="flex items-center justify-between">
            <p className="text-sm text-muted-foreground">
              {copy.exports.description}
            </p>
            <Button
              variant="destructive"
              size="sm"
              onClick={() => {
                if (confirm(copy.exports.clearConfirm)) {
                  clearAllMutation.mutate();
                }
              }}
              disabled={clearAllMutation.isPending}
            >
              <AlertTriangle className="mr-2 h-3.5 w-3.5" />
              {copy.exports.clearAll}
            </Button>
          </div>

          <section className="space-y-2">
            <div>
              <h3 className="text-base font-medium">{copy.exports.unloads}</h3>
              <p className="text-sm text-muted-foreground">
                {copy.exports.unloadsDescription}
              </p>
            </div>
            {unloadsLoading ? (
              <div className="space-y-2">
                {Array.from({ length: 3 }).map((_, i) => (
                  <Skeleton key={i} className="h-10 w-full" />
                ))}
              </div>
            ) : (
              <DataTable
                columns={adminUnloadColumns}
                data={adminUnloadRows}
                getRowId={(unload) => String(unload.id)}
                emptyMessage={copy.exports.noUnloads}
              />
            )}
          </section>

          <section className="space-y-2">
            <div>
              <h3 className="text-base font-medium">{copy.exports.reports}</h3>
              <p className="text-sm text-muted-foreground">
                {copy.exports.reportsDescription}
              </p>
            </div>
            {reportsLoading ? (
              <div className="space-y-2">
                {Array.from({ length: 3 }).map((_, i) => (
                  <Skeleton key={i} className="h-10 w-full" />
                ))}
              </div>
            ) : (
              <DataTable
                columns={adminReportColumns}
                data={adminReportRows}
                getRowId={(report) => String(report.id)}
                emptyMessage={copy.exports.noReports}
              />
            )}
          </section>
        </TabsContent>
      </Tabs>

      {/* Edit user dialog */}
      {editingUser && (
        <EditUserDialog
          user={editingUser}
          onClose={() => setEditingUser(null)}
        />
      )}

      <AlertDialog
        open={!!userToDelete}
        onOpenChange={(open) => {
          if (!open && !deleteMutation.isPending) {
            setUserToDelete(null);
          }
        }}
      >
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>{copy.deleteUser.title}</AlertDialogTitle>
            <AlertDialogDescription>
              {userToDelete
                ? copy.deleteUser.description(userToDelete.username)
                : ""}
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel disabled={deleteMutation.isPending}>
              {copy.common.cancel}
            </AlertDialogCancel>
            <AlertDialogAction
              disabled={deleteMutation.isPending || !userToDelete}
              onClick={(event) => {
                event.preventDefault();
                if (!userToDelete) return;

                deleteMutation.mutate(userToDelete.username, {
                  onSuccess: () => setUserToDelete(null),
                });
              }}
            >
              {deleteMutation.isPending
                ? copy.common.deleting
                : copy.common.delete}
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>

      {/* Status change dialog */}
      <Dialog
        open={!!selectedAction}
        onOpenChange={(open) => {
          if (!open) {
            setSelectedAction(null);
            setStatusReason("");
            setAssignedTo(undefined);
          }
        }}
      >
        <DialogContent className="max-w-sm">
          <DialogHeader>
            <DialogTitle>{copy.statusDialog.title}</DialogTitle>
            {selectedAction && (
              <DialogDescription>
                {sortIndicatorLabels[selectedAction.indicator] ??
                  String(selectedAction.indicator)}
              </DialogDescription>
            )}
          </DialogHeader>
          <div className="space-y-4 py-2">
            <div className="space-y-1.5">
              <Label>{copy.statusDialog.newStatus}</Label>
              <Select
                value={String(newStatus)}
                onValueChange={(v) => setNewStatus(Number(v))}
              >
                <SelectTrigger>
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  {statusOptions.map((opt) => (
                    <SelectItem key={opt.value} value={String(opt.value)}>
                      {opt.label}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
            </div>
            <div className="space-y-1.5">
              <Label>
                {copy.statusDialog.assignTo}{" "}
                <span className="font-normal text-muted-foreground">
                  {copy.common.optional}
                </span>
              </Label>
              <Select
                value={assignedTo ?? "none"}
                onValueChange={(v) =>
                  setAssignedTo(v === "none" ? undefined : v)
                }
              >
                <SelectTrigger>
                  <SelectValue placeholder={copy.statusDialog.unassigned} />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value="none">
                    {copy.statusDialog.unassigned}
                  </SelectItem>
                  {(usersData?.users ?? []).map((u) => (
                    <SelectItem key={u.username} value={u.username}>
                      {u.name || u.username}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
            </div>
            <div className="space-y-1.5">
              <Label>
                {copy.statusDialog.reason}{" "}
                <span className="font-normal text-muted-foreground">
                  {copy.common.optional}
                </span>
              </Label>
              <Textarea
                placeholder={copy.statusDialog.reasonPlaceholder}
                value={statusReason}
                onChange={(e) => setStatusReason(e.target.value)}
                rows={3}
                className="resize-none text-sm"
              />
            </div>
          </div>
          <DialogFooter>
            <Button
              variant="outline"
              onClick={() => {
                setSelectedAction(null);
                setStatusReason("");
                setAssignedTo(undefined);
              }}
            >
              {copy.common.cancel}
            </Button>
            <Button
              onClick={handleStatusUpdate}
              disabled={updateIndicatorStatus.isPending}
            >
              {updateIndicatorStatus.isPending
                ? copy.common.saving
                : copy.common.save}
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>

      {/* Register user dialog */}
      <Dialog open={registerOpen} onOpenChange={setRegisterOpen}>
        <DialogContent className="max-w-lg">
          <DialogHeader>
            <DialogTitle>{copy.register.title}</DialogTitle>
          </DialogHeader>
          <form
            onSubmit={(event) => {
              event.preventDefault();
              event.stopPropagation();
              void registerForm.handleSubmit();
            }}
            className="space-y-4 py-2"
          >
            <div className="grid grid-cols-2 gap-3">
              <registerForm.Field
                name="username"
                validators={{
                  onSubmit: ({ value }) =>
                    value.trim().length >= 3 ? undefined : copy.register.min3,
                }}
              >
                {(field) => (
                  <div className="space-y-1.5">
                    <Label htmlFor={field.name}>{copy.register.username}</Label>
                    <Input
                      id={field.name}
                      name={field.name}
                      value={field.state.value}
                      placeholder="username"
                      onBlur={field.handleBlur}
                      onChange={(event) =>
                        field.handleChange(event.target.value)
                      }
                    />
                    <FieldError errors={fieldErrors(field.state.meta.errors)} />
                  </div>
                )}
              </registerForm.Field>
              <registerForm.Field
                name="name"
                validators={{
                  onSubmit: ({ value }) =>
                    value.trim() ? undefined : copy.register.enterName,
                }}
              >
                {(field) => (
                  <div className="space-y-1.5">
                    <Label htmlFor={field.name}>{copy.register.name}</Label>
                    <Input
                      id={field.name}
                      name={field.name}
                      value={field.state.value}
                      placeholder={copy.editUser.namePlaceholder}
                      onBlur={field.handleBlur}
                      onChange={(event) =>
                        field.handleChange(event.target.value)
                      }
                    />
                    <FieldError errors={fieldErrors(field.state.meta.errors)} />
                  </div>
                )}
              </registerForm.Field>
            </div>
            <registerForm.Field
              name="password"
              validators={{
                onSubmit: ({ value }) =>
                  value.length >= 8 ? undefined : copy.register.min8,
              }}
            >
              {(field) => (
                <div className="space-y-1.5">
                  <Label htmlFor={field.name}>{copy.register.password}</Label>
                  <Input
                    id={field.name}
                    name={field.name}
                    type="password"
                    value={field.state.value}
                    onBlur={field.handleBlur}
                    onChange={(event) => field.handleChange(event.target.value)}
                  />
                  <FieldError errors={fieldErrors(field.state.meta.errors)} />
                </div>
              )}
            </registerForm.Field>
            <registerForm.Field
              name="roles"
              validators={{
                onSubmit: ({ value }) =>
                  value.length ? undefined : copy.register.chooseRole,
              }}
            >
              {(field) => (
                <div className="space-y-2">
                  <Label>{copy.editUser.roles}</Label>
                  <div className="flex gap-3">
                    {ALL_ROLES.map((r) => (
                      <label
                        key={r}
                        className="flex cursor-pointer items-center gap-1.5"
                      >
                        <Checkbox
                          checked={field.state.value.includes(r)}
                          onCheckedChange={(checked) => {
                            field.handleChange(
                              checked
                                ? [...field.state.value, r]
                                : field.state.value.filter((x) => x !== r),
                            );
                          }}
                        />
                        <span className="text-sm">{roleLabels[r]}</span>
                      </label>
                    ))}
                  </div>
                  <FieldError errors={fieldErrors(field.state.meta.errors)} />
                </div>
              )}
            </registerForm.Field>
            <registerForm.Field
              name="regions"
              validators={{
                onSubmit: ({ value }) =>
                  value.length ? undefined : copy.register.chooseRegion,
              }}
            >
              {(field) => (
                <div className="space-y-2">
                  <Label>{copy.editUser.regions}</Label>
                  <div className="grid max-h-48 grid-cols-2 gap-1.5 overflow-y-auto">
                    {ALL_REGIONS.map((r) => (
                      <label
                        key={r}
                        className="flex cursor-pointer items-center gap-1.5"
                      >
                        <Checkbox
                          checked={field.state.value.includes(r)}
                          onCheckedChange={(checked) => {
                            field.handleChange(
                              checked
                                ? [...field.state.value, r]
                                : field.state.value.filter((x) => x !== r),
                            );
                          }}
                        />
                        <span className="text-xs">{regionLabels[r]}</span>
                      </label>
                    ))}
                  </div>
                  <FieldError errors={fieldErrors(field.state.meta.errors)} />
                </div>
              )}
            </registerForm.Field>
            <DialogFooter>
              <Button
                type="button"
                variant="outline"
                onClick={() => {
                  setRegisterOpen(false);
                  registerForm.reset();
                }}
              >
                {copy.common.cancel}
              </Button>
              <registerForm.Subscribe selector={(state) => state.isSubmitting}>
                {(isSubmitting) => (
                  <Button
                    type="submit"
                    disabled={isSubmitting || registerMutation.isPending}
                  >
                    {registerMutation.isPending
                      ? copy.common.creating
                      : copy.common.create}
                  </Button>
                )}
              </registerForm.Subscribe>
            </DialogFooter>
          </form>
        </DialogContent>
      </Dialog>
    </div>
  );
}
