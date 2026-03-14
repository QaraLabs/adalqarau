import { zodResolver } from "@hookform/resolvers/zod";
import { createFileRoute, useRouter } from "@tanstack/react-router";
import {
  AlertTriangle,
  ChevronLeft,
  ChevronRight,
  Plus,
  RefreshCw,
  Settings,
  Trash2,
  UserPen,
} from "lucide-react";
import { useEffect, useState } from "react";
import { useForm } from "react-hook-form";
import { z } from "zod";
import { STATUS_COLORS } from "@/components/indicators/status-actions";
import { Avatar, AvatarFallback } from "@/components/ui/avatar";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import { Checkbox } from "@/components/ui/checkbox";
import {
  Dialog,
  DialogContent,
  DialogFooter,
  DialogHeader,
  DialogTitle,
  DialogDescription,
} from "@/components/ui/dialog";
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
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs";
import { Textarea } from "@/components/ui/textarea";
import { useAuth } from "@/lib/auth-context";
import {
  ALL_REGIONS,
  ALL_ROLES,
  INDICATOR_STATUS_LABELS,
  REGION_LABELS,
  ROLE_LABELS,
} from "@/lib/bindings";
import { formatDateTime } from "@/lib/formatters";
import {
  IndicatorStatus,
  SortIndicator,
  useTableStats,
  useRecentUserActions,
  useRefreshStatuses,
  useTriggerRefresh,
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
import { RefreshState, RefreshTarget } from "@/shared/api/proto";

export const Route = createFileRoute("/_auth/admin")({
  component: AdminPageGuard,
});

const registerSchema = z.object({
  username: z.string().min(3),
  name: z.string().min(1),
  password: z.string().min(8),
  roles: z.array(z.number()).min(1),
  regions: z.array(z.number()).min(1),
});

const REFRESH_TARGETS: { value: RefreshTarget; label: string }[] = [
  { value: RefreshTarget.CONTRACT_SUM_INCREASE, label: "Изм. суммы" },
  { value: RefreshTarget.CONTRACT_FRAGMENTATION, label: "Дробление" },
  { value: RefreshTarget.SUPER_DUMPING, label: "Супер-демпинг" },
  { value: RefreshTarget.MINIMAL_DUMPING, label: "Мин. демпинг" },
  { value: RefreshTarget.ACCELERATED_PAYMENTS, label: "Уск. платежи" },
  { value: RefreshTarget.ANOMALOUS_PRICES, label: "Аном. цены" },
  { value: RefreshTarget.PARTNERSHIP_INTENSITY, label: "Партнёрство" },
  { value: RefreshTarget.JOINT_BIDDERS, label: "Совм. участники" },
  { value: RefreshTarget.SUSPICIOUS_CONTRACTS, label: "Подозр. договоры" },
  { value: RefreshTarget.VISUALIZATION, label: "Аналитика" },
];

const SORT_INDICATOR_LABELS: Record<number, string> = {
  [SortIndicator.CONTRACT_SUM_INCREASE]: "Изменение суммы контракта",
  [SortIndicator.PARTNERSHIP_INTENSITY]: "Интенсивность партнёрства",
  [SortIndicator.ACCELERATED_PAYMENTS]: "Ускоренные платежи",
  [SortIndicator.SUPER_DUMPING]: "Супер-демпинг",
  [SortIndicator.MINIMAL_DUMPING]: "Минимальный демпинг",
  [SortIndicator.JOINT_BIDDERS]: "Совместные участники",
  [SortIndicator.ANOMALOUS_PRICES]: "Аномальные цены",
  [SortIndicator.CONTRACT_FRAGMENTATION]: "Дробление контракта",
};

const UNLOAD_INDICATOR_LABELS: Record<number, string> = {
  1: "Изменение суммы",
  2: "Партнёрство",
  3: "Уск. платежи",
  4: "Все индикаторы",
  5: "Супер-демпинг",
  6: "Мин. демпинг",
  7: "Совм. участники",
  8: "Аном. цены",
  9: "Дробление",
  10: "Подозр. договоры",
};

const UNLOAD_STATUS_LABELS: Record<number, string> = {
  1: "Ожидание",
  2: "Обработка",
  3: "Готово",
  4: "Ошибка",
  5: "Отменено",
};

const UNLOAD_STATUS_COLORS: Record<number, string> = {
  1: "bg-yellow-100 text-yellow-700 dark:bg-yellow-900/30 dark:text-yellow-400",
  2: "bg-blue-100 text-blue-700 dark:bg-blue-900/30 dark:text-blue-400",
  3: "bg-green-100 text-green-700 dark:bg-green-900/30 dark:text-green-400",
  4: "bg-red-100 text-red-700 dark:bg-red-900/30 dark:text-red-400",
  5: "bg-gray-100 text-gray-700 dark:bg-gray-800 dark:text-gray-400",
};

const STATUS_OPTIONS = [
  { value: IndicatorStatus.IN_REVIEW, label: "На рассмотрении" },
  { value: IndicatorStatus.IN_PROGRESS, label: "В работе" },
  { value: IndicatorStatus.DONE, label: "Решено" },
  { value: IndicatorStatus.CANCELLED, label: "Отклонено" },
];

type UserInfo = {
  username: string;
  name: string;
  roles: number[];
  regions: number[];
};

function EditUserDialog({
  user,
  onClose,
}: {
  user: UserInfo;
  onClose: () => void;
}) {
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
    const ops: Promise<unknown>[] = [];
    if (name !== user.name)
      ops.push(nameMutation.mutateAsync({ username: user.username, name }));
    if (JSON.stringify(roles.sort()) !== JSON.stringify([...user.roles].sort()))
      ops.push(rolesMutation.mutateAsync({ username: user.username, roles }));
    if (
      JSON.stringify(regions.sort()) !==
      JSON.stringify([...user.regions].sort())
    )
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
    await Promise.all(ops).catch(() => {});
    onClose();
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
          <DialogTitle>Редактировать: @{user.username}</DialogTitle>
        </DialogHeader>
        <div className="space-y-4 py-2">
          <div className="space-y-1.5">
            <Label>Имя</Label>
            <Input
              value={name}
              onChange={(e) => setName(e.target.value)}
              placeholder="Иванов Иван"
            />
          </div>
          <div className="space-y-2">
            <Label>Роли</Label>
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
                  <span className="text-sm">{ROLE_LABELS[r]}</span>
                </label>
              ))}
            </div>
          </div>
          <div className="space-y-2">
            <Label>Регионы</Label>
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
                  <span className="text-xs">{REGION_LABELS[r]}</span>
                </label>
              ))}
            </div>
          </div>
          <div className="space-y-1.5">
            <Label>
              Новый пароль{" "}
              <span className="font-normal text-muted-foreground">
                (оставьте пустым чтобы не менять)
              </span>
            </Label>
            <Input
              type="password"
              value={newPassword}
              onChange={(e) => setNewPassword(e.target.value)}
              placeholder="Минимум 8 символов"
            />
          </div>
        </div>
        <DialogFooter>
          <Button type="button" variant="outline" onClick={onClose}>
            Отмена
          </Button>
          <Button onClick={handleSave} disabled={isPending}>
            {isPending ? "Сохранение..." : "Сохранить"}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}

function AdminPageGuard() {
  const router = useRouter();
  const { isAdmin, isReady } = useAuth();

  useEffect(() => {
    if (isReady && !isAdmin) {
      void router.navigate({ to: "/home" });
    }
  }, [isAdmin, isReady, router]);

  if (!isReady || !isAdmin) {
    return null;
  }

  return <AdminPageContent />;
}

function AdminPageContent() {
  const [registerOpen, setRegisterOpen] = useState(false);
  const [editingUser, setEditingUser] = useState<UserInfo | null>(null);
  const [actionsPage, setActionsPage] = useState(1);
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
      setDebouncedSearch(actionsSearch);
      setActionsPage(1);
    }, 300);
    return () => clearTimeout(t);
  }, [actionsSearch]);

  const { data: usersData, isLoading: usersLoading } = useGetUsers();
  const { data: tableStats, isLoading: statsLoading } = useTableStats();
  const { data: actionsData, isLoading: actionsLoading } = useRecentUserActions(
    { page: actionsPage, login: debouncedSearch },
  );
  const { data: refreshStatuses } = useRefreshStatuses();
  const updateIndicatorStatus = useAdminUpdateIndicatorStatus();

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
  const triggerRefreshMutation = useTriggerRefresh();
  const registerMutation = useRegisterUser({
    onSuccess: () => {
      setRegisterOpen(false);
      reset();
    },
  });

  const {
    register,
    handleSubmit,
    watch,
    setValue,
    reset,
    formState: { isSubmitting },
  } = useForm({
    resolver: zodResolver(registerSchema),
    defaultValues: { roles: [1], regions: [] },
  });

  const selectedRoles = watch("roles");
  const selectedRegions = watch("regions");

  return (
    <div className="space-y-4 p-6">
      <h2 className="text-xl font-semibold">Администрация</h2>

      <Tabs defaultValue="users">
        <TabsList>
          <TabsTrigger value="users">Пользователи</TabsTrigger>
          <TabsTrigger value="stats">Статистика БД</TabsTrigger>
          <TabsTrigger value="activity">Активность</TabsTrigger>
          <TabsTrigger value="refresh">Обновление</TabsTrigger>
          <TabsTrigger value="exports">Экспорты</TabsTrigger>
        </TabsList>

        {/* Users tab */}
        <TabsContent value="users" className="mt-4 space-y-3">
          <div className="flex justify-end">
            <Button size="sm" onClick={() => setRegisterOpen(true)}>
              <Plus className="mr-2 h-4 w-4" />
              Добавить
            </Button>
          </div>
          <Card>
            <CardContent className="p-0">
              {usersLoading ? (
                <div className="space-y-2 p-4">
                  {Array.from({ length: 5 }).map((_, i) => (
                    <Skeleton key={i} className="h-10 w-full" />
                  ))}
                </div>
              ) : (
                <Table>
                  <TableHeader>
                    <TableRow>
                      <TableHead>Пользователь</TableHead>
                      <TableHead>Роли</TableHead>
                      <TableHead>Регионы</TableHead>
                      <TableHead>Telegram</TableHead>
                      <TableHead />
                    </TableRow>
                  </TableHeader>
                  <TableBody>
                    {usersData?.users.map((u) => (
                      <TableRow key={u.username}>
                        <TableCell>
                          <div className="flex items-center gap-2">
                            <Avatar className="h-7 w-7">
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
                              <p className="text-xs text-muted-foreground">
                                @{u.username}
                              </p>
                            </div>
                          </div>
                        </TableCell>
                        <TableCell>
                          <div className="flex flex-wrap gap-1">
                            {u.roles.map((r) => (
                              <Badge
                                key={r}
                                variant="secondary"
                                className="py-0 text-xs"
                              >
                                {ROLE_LABELS[r] ?? r}
                              </Badge>
                            ))}
                          </div>
                        </TableCell>
                        <TableCell>
                          <p className="text-xs text-muted-foreground">
                            {u.regions
                              .map((r) => REGION_LABELS[r])
                              .filter(Boolean)
                              .join(", ") || "—"}
                          </p>
                        </TableCell>
                        <TableCell>
                          <span
                            className={`text-xs ${u.telegramConnected ? "text-green-600 dark:text-green-400" : "text-muted-foreground"}`}
                          >
                            {u.telegramConnected ? "✓ Подключён" : "—"}
                          </span>
                        </TableCell>
                        <TableCell>
                          <div className="flex items-center gap-1">
                            <Button
                              size="sm"
                              variant="ghost"
                              className="h-7 w-7 p-0"
                              onClick={() =>
                                setEditingUser({
                                  username: u.username,
                                  name: u.name,
                                  roles: u.roles,
                                  regions: u.regions,
                                })
                              }
                            >
                              <UserPen className="h-3.5 w-3.5" />
                            </Button>
                            <Button
                              size="sm"
                              variant="ghost"
                              className="h-7 w-7 p-0 text-destructive hover:text-destructive"
                              onClick={() => {
                                if (confirm(`Удалить ${u.username}?`))
                                  deleteMutation.mutate(u.username);
                              }}
                            >
                              <Trash2 className="h-3.5 w-3.5" />
                            </Button>
                          </div>
                        </TableCell>
                      </TableRow>
                    ))}
                  </TableBody>
                </Table>
              )}
            </CardContent>
          </Card>
        </TabsContent>

        {/* DB Stats tab */}
        <TabsContent value="stats" className="mt-4">
          <Card>
            <CardHeader className="pb-3">
              <CardTitle className="text-base">Статистика таблиц</CardTitle>
              <CardDescription>
                Количество записей в базе данных
              </CardDescription>
            </CardHeader>
            <CardContent className="p-0">
              {statsLoading ? (
                <div className="space-y-2 p-4">
                  {Array.from({ length: 5 }).map((_, i) => (
                    <Skeleton key={i} className="h-8 w-full" />
                  ))}
                </div>
              ) : (
                <Table>
                  <TableHeader>
                    <TableRow>
                      <TableHead>Таблица</TableHead>
                      <TableHead className="text-right">Строк</TableHead>
                      <TableHead className="text-right">Размер</TableHead>
                    </TableRow>
                  </TableHeader>
                  <TableBody>
                    {tableStats?.tables?.map((t) => (
                      <TableRow key={t.name}>
                        <TableCell className="font-mono text-sm">
                          {t.name}
                        </TableCell>
                        <TableCell className="text-right text-sm">
                          {t.rowCount?.toLocaleString()}
                        </TableCell>
                        <TableCell className="text-right text-sm text-muted-foreground">
                          —
                        </TableCell>
                      </TableRow>
                    ))}
                  </TableBody>
                </Table>
              )}
            </CardContent>
          </Card>
        </TabsContent>

        {/* Activity tab */}
        <TabsContent value="activity" className="mt-4 space-y-3">
          <div className="flex items-center gap-2">
            <Input
              placeholder="Поиск по логину..."
              value={actionsSearch}
              onChange={(e) => setActionsSearch(e.target.value)}
              className="h-8 max-w-xs text-sm"
            />
          </div>
          <Card>
            <CardContent className="p-0">
              {actionsLoading ? (
                <div className="space-y-2 p-4">
                  {Array.from({ length: 5 }).map((_, i) => (
                    <Skeleton key={i} className="h-10 w-full" />
                  ))}
                </div>
              ) : (
                <Table>
                  <TableHeader>
                    <TableRow>
                      <TableHead>Пользователь</TableHead>
                      <TableHead>Индикатор</TableHead>
                      <TableHead>Статус</TableHead>
                      <TableHead>Причина</TableHead>
                      <TableHead>Время</TableHead>
                      <TableHead />
                    </TableRow>
                  </TableHeader>
                  <TableBody>
                    {userActions.map((item) => (
                      <TableRow key={String(item.id)}>
                        <TableCell className="text-sm">
                          <div>
                            <p className="font-medium">
                              {item.fullName || item.login}
                            </p>
                            {item.fullName && (
                              <p className="text-xs text-muted-foreground">
                                @{item.login}
                              </p>
                            )}
                          </div>
                        </TableCell>
                        <TableCell className="text-sm">
                          {SORT_INDICATOR_LABELS[item.indicator] ??
                            String(item.indicator)}
                        </TableCell>
                        <TableCell>
                          <span
                            className={`rounded px-1.5 py-0.5 text-xs font-medium ${STATUS_COLORS[item.status] ?? "bg-muted text-muted-foreground"}`}
                          >
                            {INDICATOR_STATUS_LABELS[item.status] ??
                              String(item.status)}
                          </span>
                        </TableCell>
                        <TableCell
                          className="max-w-[180px] truncate text-sm text-muted-foreground"
                          title={item.reason}
                        >
                          {item.reason || "—"}
                        </TableCell>
                        <TableCell className="text-xs text-muted-foreground">
                          {formatDateTime(item.createdAt)}
                        </TableCell>
                        <TableCell>
                          {item.isLatest && (
                            <Button
                              size="sm"
                              variant="ghost"
                              className="h-7 w-7 p-0"
                              title="Изменить статус"
                              onClick={() => openStatusDialog(item)}
                            >
                              <Settings className="h-3.5 w-3.5" />
                            </Button>
                          )}
                        </TableCell>
                      </TableRow>
                    ))}
                    {userActions.length === 0 && (
                      <TableRow>
                        <TableCell
                          colSpan={6}
                          className="py-8 text-center text-sm text-muted-foreground"
                        >
                          Нет данных
                        </TableCell>
                      </TableRow>
                    )}
                  </TableBody>
                </Table>
              )}
            </CardContent>
          </Card>
          {actionsPagination && actionsPagination.totalPages > 1 && (
            <div className="flex items-center justify-between text-sm text-muted-foreground">
              <span>
                Стр. {actionsPagination.currentPage} из{" "}
                {actionsPagination.totalPages} (всего{" "}
                {actionsPagination.totalCount})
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

        {/* Refresh tab */}
        <TabsContent value="refresh" className="mt-4">
          <Card>
            <CardHeader className="pb-3">
              <CardTitle className="text-base">Обновление данных</CardTitle>
              <CardDescription>Запуск пересчёта индикаторов</CardDescription>
            </CardHeader>
            <CardContent>
              <div className="grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
                {REFRESH_TARGETS.map((target) => {
                  const status = refreshStatuses?.statuses?.find(
                    (s) => s.target === target.value,
                  );
                  const isRunning = status?.state === RefreshState.RUNNING;
                  return (
                    <div
                      key={target.value}
                      className="flex items-center justify-between rounded-lg border px-3 py-2.5"
                    >
                      <div>
                        <p className="text-sm font-medium">{target.label}</p>
                        {status && (
                          <p className="mt-0.5 text-xs text-muted-foreground">
                            <span
                              className={`${isRunning ? "text-blue-600 dark:text-blue-400" : status.state === RefreshState.COMPLETED ? "text-green-600 dark:text-green-400" : status.state === RefreshState.FAILED ? "text-red-600 dark:text-red-400" : "text-muted-foreground"}`}
                            >
                              {isRunning
                                ? "Запущено"
                                : status.state === RefreshState.COMPLETED
                                  ? "Завершено"
                                  : status.state === RefreshState.FAILED
                                    ? "Ошибка"
                                    : "Ожидание"}
                            </span>
                          </p>
                        )}
                      </div>
                      <Button
                        size="sm"
                        variant="outline"
                        className="h-7 text-xs"
                        onClick={() =>
                          triggerRefreshMutation.mutate(target.value)
                        }
                        disabled={triggerRefreshMutation.isPending || isRunning}
                      >
                        <RefreshCw
                          className={`mr-1 h-3 w-3 ${isRunning ? "animate-spin" : ""}`}
                        />
                        Запустить
                      </Button>
                    </div>
                  );
                })}
              </div>
            </CardContent>
          </Card>
        </TabsContent>

        {/* Exports tab */}
        <TabsContent value="exports" className="mt-4 space-y-4">
          <div className="flex items-center justify-between">
            <p className="text-sm text-muted-foreground">
              Управление выгрузками и отчётами всех пользователей
            </p>
            <Button
              variant="destructive"
              size="sm"
              onClick={() => {
                if (
                  confirm(
                    "Удалить ВСЕ выгрузки и отчёты? Это действие нельзя отменить.",
                  )
                ) {
                  clearAllMutation.mutate();
                }
              }}
              disabled={clearAllMutation.isPending}
            >
              <AlertTriangle className="mr-2 h-3.5 w-3.5" />
              Очистить всё
            </Button>
          </div>

          {/* Unloads */}
          <Card>
            <CardHeader className="pb-3">
              <CardTitle className="text-base">Выгрузки</CardTitle>
              <CardDescription>Все запросы на экспорт данных</CardDescription>
            </CardHeader>
            <CardContent className="p-0">
              {unloadsLoading ? (
                <div className="space-y-2 p-4">
                  {Array.from({ length: 3 }).map((_, i) => (
                    <Skeleton key={i} className="h-10 w-full" />
                  ))}
                </div>
              ) : !adminUnloads?.unloads?.length ? (
                <div className="py-8 text-center text-sm text-muted-foreground">
                  Выгрузок нет
                </div>
              ) : (
                <Table>
                  <TableHeader>
                    <TableRow>
                      <TableHead>Пользователь</TableHead>
                      <TableHead>Индикатор</TableHead>
                      <TableHead>Статус</TableHead>
                      <TableHead>Создано</TableHead>
                      <TableHead />
                    </TableRow>
                  </TableHeader>
                  <TableBody>
                    {adminUnloads.unloads.map((u) => (
                      <TableRow key={String(u.id)}>
                        <TableCell className="text-sm">
                          {u.author || "—"}
                        </TableCell>
                        <TableCell className="text-sm">
                          {UNLOAD_INDICATOR_LABELS[u.indicator] ??
                            String(u.indicator)}
                        </TableCell>
                        <TableCell>
                          <span
                            className={`rounded px-1.5 py-0.5 text-xs font-medium ${UNLOAD_STATUS_COLORS[u.status] ?? "bg-muted text-muted-foreground"}`}
                          >
                            {UNLOAD_STATUS_LABELS[u.status] ?? String(u.status)}
                          </span>
                        </TableCell>
                        <TableCell className="text-xs text-muted-foreground">
                          {formatDateTime(u.createdAt)}
                        </TableCell>
                        <TableCell>
                          <Button
                            size="sm"
                            variant="ghost"
                            className="h-7 w-7 p-0 text-destructive hover:text-destructive"
                            onClick={() => deleteUnloadMutation.mutate(u.id)}
                            disabled={deleteUnloadMutation.isPending}
                          >
                            <Trash2 className="h-3.5 w-3.5" />
                          </Button>
                        </TableCell>
                      </TableRow>
                    ))}
                  </TableBody>
                </Table>
              )}
            </CardContent>
          </Card>

          {/* Company reports */}
          <Card>
            <CardHeader className="pb-3">
              <CardTitle className="text-base">Отчёты по компаниям</CardTitle>
              <CardDescription>Сгенерированные отчёты</CardDescription>
            </CardHeader>
            <CardContent className="p-0">
              {reportsLoading ? (
                <div className="space-y-2 p-4">
                  {Array.from({ length: 3 }).map((_, i) => (
                    <Skeleton key={i} className="h-10 w-full" />
                  ))}
                </div>
              ) : !adminReports?.reports?.length ? (
                <div className="py-8 text-center text-sm text-muted-foreground">
                  Отчётов нет
                </div>
              ) : (
                <Table>
                  <TableHeader>
                    <TableRow>
                      <TableHead>БИН</TableHead>
                      <TableHead>Создал</TableHead>
                      <TableHead>Создано</TableHead>
                      <TableHead />
                    </TableRow>
                  </TableHeader>
                  <TableBody>
                    {adminReports.reports.map((r) => (
                      <TableRow key={String(r.id)}>
                        <TableCell className="font-mono text-sm">
                          {r.bin}
                        </TableCell>
                        <TableCell className="text-sm">
                          {r.createdBy || "—"}
                        </TableCell>
                        <TableCell className="text-xs text-muted-foreground">
                          {formatDateTime(r.createdAt)}
                        </TableCell>
                        <TableCell>
                          <div className="flex items-center gap-1">
                            <Button
                              size="sm"
                              variant="ghost"
                              className="h-7 w-7 p-0 text-destructive hover:text-destructive"
                              onClick={() => deleteReportMutation.mutate(r.id)}
                              disabled={deleteReportMutation.isPending}
                            >
                              <Trash2 className="h-3.5 w-3.5" />
                            </Button>
                          </div>
                        </TableCell>
                      </TableRow>
                    ))}
                  </TableBody>
                </Table>
              )}
            </CardContent>
          </Card>
        </TabsContent>
      </Tabs>

      {/* Edit user dialog */}
      {editingUser && (
        <EditUserDialog
          user={editingUser}
          onClose={() => setEditingUser(null)}
        />
      )}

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
            <DialogTitle>Изменить статус</DialogTitle>
            {selectedAction && (
              <DialogDescription>
                {SORT_INDICATOR_LABELS[selectedAction.indicator] ??
                  String(selectedAction.indicator)}
              </DialogDescription>
            )}
          </DialogHeader>
          <div className="space-y-4 py-2">
            <div className="space-y-1.5">
              <Label>Новый статус</Label>
              <Select
                value={String(newStatus)}
                onValueChange={(v) => setNewStatus(Number(v))}
              >
                <SelectTrigger>
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  {STATUS_OPTIONS.map((opt) => (
                    <SelectItem key={opt.value} value={String(opt.value)}>
                      {opt.label}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
            </div>
            <div className="space-y-1.5">
              <Label>
                Назначить на{" "}
                <span className="font-normal text-muted-foreground">
                  (необязательно)
                </span>
              </Label>
              <Select
                value={assignedTo ?? "none"}
                onValueChange={(v) =>
                  setAssignedTo(v === "none" ? undefined : v)
                }
              >
                <SelectTrigger>
                  <SelectValue placeholder="Не назначено" />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value="none">Не назначено</SelectItem>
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
                Причина{" "}
                <span className="font-normal text-muted-foreground">
                  (необязательно)
                </span>
              </Label>
              <Textarea
                placeholder="Введите причину..."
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
              Отмена
            </Button>
            <Button
              onClick={handleStatusUpdate}
              disabled={updateIndicatorStatus.isPending}
            >
              {updateIndicatorStatus.isPending ? "Сохранение..." : "Сохранить"}
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>

      {/* Register user dialog */}
      <Dialog open={registerOpen} onOpenChange={setRegisterOpen}>
        <DialogContent className="max-w-lg">
          <DialogHeader>
            <DialogTitle>Добавить пользователя</DialogTitle>
          </DialogHeader>
          <form
            onSubmit={handleSubmit((d) => registerMutation.mutate(d))}
            className="space-y-4 py-2"
          >
            <div className="grid grid-cols-2 gap-3">
              <div className="space-y-1.5">
                <Label>Логин</Label>
                <Input {...register("username")} placeholder="username" />
              </div>
              <div className="space-y-1.5">
                <Label>Имя</Label>
                <Input {...register("name")} placeholder="Иванов Иван" />
              </div>
            </div>
            <div className="space-y-1.5">
              <Label>Пароль</Label>
              <Input type="password" {...register("password")} />
            </div>
            <div className="space-y-2">
              <Label>Роли</Label>
              <div className="flex gap-3">
                {ALL_ROLES.map((r) => (
                  <label
                    key={r}
                    className="flex cursor-pointer items-center gap-1.5"
                  >
                    <Checkbox
                      checked={selectedRoles.includes(r)}
                      onCheckedChange={(checked) => {
                        if (checked) setValue("roles", [...selectedRoles, r]);
                        else
                          setValue(
                            "roles",
                            selectedRoles.filter((x) => x !== r),
                          );
                      }}
                    />
                    <span className="text-sm">{ROLE_LABELS[r]}</span>
                  </label>
                ))}
              </div>
            </div>
            <div className="space-y-2">
              <Label>Регионы</Label>
              <div className="grid max-h-48 grid-cols-2 gap-1.5 overflow-y-auto">
                {ALL_REGIONS.map((r) => (
                  <label
                    key={r}
                    className="flex cursor-pointer items-center gap-1.5"
                  >
                    <Checkbox
                      checked={selectedRegions.includes(r)}
                      onCheckedChange={(checked) => {
                        if (checked)
                          setValue("regions", [...selectedRegions, r]);
                        else
                          setValue(
                            "regions",
                            selectedRegions.filter((x) => x !== r),
                          );
                      }}
                    />
                    <span className="text-xs">{REGION_LABELS[r]}</span>
                  </label>
                ))}
              </div>
            </div>
            <DialogFooter>
              <Button
                type="button"
                variant="outline"
                onClick={() => {
                  setRegisterOpen(false);
                  reset();
                }}
              >
                Отмена
              </Button>
              <Button
                type="submit"
                disabled={isSubmitting || registerMutation.isPending}
              >
                {registerMutation.isPending ? "Создание..." : "Создать"}
              </Button>
            </DialogFooter>
          </form>
        </DialogContent>
      </Dialog>
    </div>
  );
}
