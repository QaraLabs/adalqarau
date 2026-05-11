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
import { authSession } from "@/lib/auth-context";
import {
  ALL_REGIONS,
  ALL_ROLES,
  INDICATOR_STATUS_LABELS,
  REGION_LABELS,
  ROLE_LABELS,
  SORT_INDICATOR_LABELS,
  UNLOAD_INDICATOR_TOKEN_LABELS,
} from "@/lib/bindings";
import { formatDateTime, formatTimestamp } from "@/lib/formatters";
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

export const Route = createFileRoute("/_auth/admin")({
  beforeLoad: () => {
    if (typeof window === "undefined") return;
    if (!authSession.user?.roles?.includes(2)) {
      throw redirect({ to: "/home" });
    }
  },
  component: AdminPageContent,
});

const UNLOAD_INDICATOR_LABELS = UNLOAD_INDICATOR_TOKEN_LABELS;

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

const LEARNING_PHASE_LABELS: Record<IndicatorLearningPhase, string> = {
  [IndicatorLearningPhase.UNSPECIFIED]: "Не задана",
  [IndicatorLearningPhase.PRECISION]: "Precision",
  [IndicatorLearningPhase.LOGISTIC]: "LogReg",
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
  const { data, isLoading } = useIndicatorWeights();
  const resetMutation = useResetIndicatorWeight();

  return (
    <Card>
      <CardHeader className="pb-3">
        <CardTitle className="text-base">Обучаемые веса индикаторов</CardTitle>
        <CardDescription>
          Базовые веса, текущая автокоррекция и качество обратной связи.
        </CardDescription>
      </CardHeader>
      <CardContent className="p-0">
        {isLoading ? (
          <div className="space-y-2 p-4">
            {Array.from({ length: 5 }).map((_, i) => (
              <Skeleton key={i} className="h-10 w-full" />
            ))}
          </div>
        ) : !data?.items.length ? (
          <div className="py-8 text-center text-sm text-muted-foreground">
            Обратная связь по индикаторам ещё не накоплена.
          </div>
        ) : (
          <Table>
            <TableHeader>
              <TableRow>
                <TableHead>Индикатор</TableHead>
                <TableHead className="text-right">База</TableHead>
                <TableHead className="text-right">Текущий</TableHead>
                <TableHead className="text-right">Фидбэк</TableHead>
                <TableHead className="text-right">Точность</TableHead>
                <TableHead>Фаза</TableHead>
                <TableHead>Тренд</TableHead>
                <TableHead className="text-right">Обновлено</TableHead>
                <TableHead />
              </TableRow>
            </TableHeader>
            <TableBody>
              {data.items.map((item) => (
                <TableRow key={item.indicatorId}>
                  <TableCell>
                    <div>
                      <p className="font-medium">{item.label}</p>
                      <p className="font-mono text-xs text-muted-foreground">
                        {item.indicatorId}
                      </p>
                    </div>
                  </TableCell>
                  <TableCell className="text-right text-sm">
                    {item.baseWeight.toFixed(2)}
                  </TableCell>
                  <TableCell className="text-right text-sm font-medium">
                    {item.learnedWeight.toFixed(2)}
                  </TableCell>
                  <TableCell className="text-right text-sm">
                    {item.feedbackCount}
                  </TableCell>
                  <TableCell className="text-right text-sm">
                    {Math.round(item.precision * 100)}%
                  </TableCell>
                  <TableCell>
                    <span className="rounded bg-muted px-2 py-1 text-xs font-medium text-muted-foreground">
                      {LEARNING_PHASE_LABELS[item.phase] ?? String(item.phase)}
                    </span>
                  </TableCell>
                  <TableCell>
                    <div className="flex items-center gap-1 text-sm">
                      <WeightTrendIcon trend={item.trend} />
                      <span>
                        {item.trend === IndicatorWeightTrend.UP
                          ? "Растёт"
                          : item.trend === IndicatorWeightTrend.DOWN
                            ? "Падает"
                            : "Стабилен"}
                      </span>
                    </div>
                  </TableCell>
                  <TableCell className="text-right text-xs text-muted-foreground">
                    {formatTimestamp(item.updatedAt)}
                  </TableCell>
                  <TableCell>
                    <Button
                      size="sm"
                      variant="outline"
                      className="h-8"
                      onClick={() => resetMutation.mutate(item.indicatorId)}
                      disabled={resetMutation.isPending}
                    >
                      <RotateCcw className="mr-1 h-3.5 w-3.5" />
                      Сбросить
                    </Button>
                  </TableCell>
                </TableRow>
              ))}
            </TableBody>
          </Table>
        )}
      </CardContent>
    </Card>
  );
}

function AdminPageContent() {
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

  return (
    <div className="space-y-4">
      <h2 className="text-xl font-semibold">Администрация</h2>

      <Tabs defaultValue="users">
        <TabsList>
          <TabsTrigger value="users">Пользователи</TabsTrigger>
          <TabsTrigger value="activity">Активность</TabsTrigger>
          <TabsTrigger value="weights">Веса индикаторов</TabsTrigger>
          <TabsTrigger value="exports">Экспорты</TabsTrigger>
        </TabsList>

        {/* Users tab */}
        <TabsContent value="users" className="mt-4 space-y-3">
          <div className="flex flex-col gap-2 sm:flex-row sm:items-center sm:justify-between">
            <Input
              placeholder="Поиск по имени или логину..."
              value={usersSearch}
              onChange={(e) => setUsersSearch(e.target.value)}
              className="h-9 w-full sm:max-w-sm"
            />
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
                <div className="overflow-x-auto">
                  <Table>
                    <TableHeader>
                      <TableRow>
                        <TableHead>Пользователь</TableHead>
                        <TableHead>Роли</TableHead>
                        <TableHead className="hidden md:table-cell">
                          Регионы
                        </TableHead>
                        <TableHead className="hidden md:table-cell">
                          Telegram
                        </TableHead>
                        <TableHead />
                      </TableRow>
                    </TableHeader>
                    <TableBody>
                      {filteredUsers.map((u) => (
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
                          <TableCell className="hidden md:table-cell">
                            <p className="text-xs text-muted-foreground">
                              {u.regions
                                .map((r) => REGION_LABELS[r])
                                .filter(Boolean)
                                .join(", ") || "—"}
                            </p>
                          </TableCell>
                          <TableCell className="hidden md:table-cell">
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
                                onClick={() =>
                                  setUserToDelete({
                                    username: u.username,
                                    name: u.name,
                                    roles: u.roles,
                                    regions: u.regions,
                                  })
                                }
                                disabled={deleteMutation.isPending}
                              >
                                <Trash2 className="h-3.5 w-3.5" />
                              </Button>
                            </div>
                          </TableCell>
                        </TableRow>
                      ))}
                      {filteredUsers.length === 0 && (
                        <TableRow>
                          <TableCell
                            colSpan={5}
                            className="py-8 text-center text-sm text-muted-foreground"
                          >
                            Ничего не найдено
                          </TableCell>
                        </TableRow>
                      )}
                    </TableBody>
                  </Table>
                </div>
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

        <TabsContent value="weights" className="mt-4">
          <IndicatorWeightsTab />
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
            <AlertDialogTitle>Удалить пользователя?</AlertDialogTitle>
            <AlertDialogDescription>
              {userToDelete
                ? `Пользователь @${userToDelete.username} будет удалён без возможности восстановления.`
                : ""}
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel disabled={deleteMutation.isPending}>
              Отмена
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
              {deleteMutation.isPending ? "Удаление..." : "Удалить"}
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
                    value.trim().length >= 3 ? undefined : "Минимум 3 символа",
                }}
              >
                {(field) => (
                  <div className="space-y-1.5">
                    <Label htmlFor={field.name}>Логин</Label>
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
                    value.trim() ? undefined : "Введите имя",
                }}
              >
                {(field) => (
                  <div className="space-y-1.5">
                    <Label htmlFor={field.name}>Имя</Label>
                    <Input
                      id={field.name}
                      name={field.name}
                      value={field.state.value}
                      placeholder="Иванов Иван"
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
                  value.length >= 8 ? undefined : "Минимум 8 символов",
              }}
            >
              {(field) => (
                <div className="space-y-1.5">
                  <Label htmlFor={field.name}>Пароль</Label>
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
                  value.length ? undefined : "Выберите роль",
              }}
            >
              {(field) => (
                <div className="space-y-2">
                  <Label>Роли</Label>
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
                        <span className="text-sm">{ROLE_LABELS[r]}</span>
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
                  value.length ? undefined : "Выберите регион",
              }}
            >
              {(field) => (
                <div className="space-y-2">
                  <Label>Регионы</Label>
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
                        <span className="text-xs">{REGION_LABELS[r]}</span>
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
                Отмена
              </Button>
              <registerForm.Subscribe selector={(state) => state.isSubmitting}>
                {(isSubmitting) => (
                  <Button
                    type="submit"
                    disabled={isSubmitting || registerMutation.isPending}
                  >
                    {registerMutation.isPending ? "Создание..." : "Создать"}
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
