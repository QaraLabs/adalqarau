import type { ColumnDef } from "@tanstack/react-table";
import { createFileRoute, redirect } from "@tanstack/react-router";
import {
  AlertTriangle,
  ArrowDown,
  ArrowUp,
  ChevronLeft,
  ChevronRight,
  Minus,
  RotateCcw,
  Settings,
  Trash2,
  UserPen,
} from "lucide-react";
import { useEffect, useState } from "react";
import { StatusBadge } from "@/components/indicators/status-actions";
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
import {
  IndicatorStatus,
  useRecentUserActions,
  useAdminUnloads,
  useAdminCompanyReports,
  useDeleteUnload,
  useDeleteCompanyReport,
  useClearAllExports,
  useAdminUpdateIndicatorStatus,
} from "@/lib/api/admin";
import type { UserAction } from "@/lib/api/admin";
import {
  getCurrentSessionFn,
  useGetUsers,
  useDeleteUser,
  useSetUserRoles,
  useUpdateUserRegions,
  useUpdateUserName,
} from "@/lib/api/auth";
import {
  IndicatorLearningPhase,
  IndicatorWeightTrend,
  useIndicatorWeights,
  useResetIndicatorWeight,
} from "@/lib/api/suspicious-contracts";
import type { IndicatorWeightInfo } from "@/lib/api/suspicious-contracts";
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
import { m } from "@/paraglide/messages.js";

export const Route = createFileRoute("/_auth/admin")({
  beforeLoad: async () => {
    const session = await getCurrentSessionFn();
    if (!session.user?.roles?.includes(2)) {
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

function getAdminCopy() {
  return {
    common: {
      cancel: m.common_cancel(),
      save: m.common_save(),
      saving: m.common_saving(),
      create: m.unloads_create(),
      creating: m.create_unload_button_creating(),
      delete: m.common_delete(),
      deleting: m.admin_deleting(),
      optional: m.admin_optional(),
      noData: m.admin_no_data(),
      notFound: m.common_no_results(),
      connected: m.admin_connected(),
    },
    unloadStatuses: {
      1: m.unloads_status_pending(),
      2: m.unloads_status_processing(),
      3: m.unloads_status_ready(),
      4: m.unloads_status_error(),
      5: m.unloads_status_cancelled(),
    },
    editUser: {
      title: (username: string) => m.admin_edit_user_title({ username }),
      name: m.admin_edit_user_name(),
      namePlaceholder: m.admin_edit_user_name_placeholder(),
      roles: m.account_roles(),
      regions: m.account_regions(),
    },
    weights: {
      title: m.admin_weights_title(),
      description: m.admin_weights_description(),
      empty: m.admin_weights_empty(),
      indicator: m.unloads_indicator(),
      base: m.admin_weights_base(),
      current: m.admin_weights_current(),
      feedback: m.admin_weights_feedback(),
      precision: m.admin_weights_precision(),
      phase: m.admin_weights_phase(),
      trend: m.admin_weights_trend(),
      updated: m.suspicious_contracts_updated(),
      reset: m.suspicious_contracts_reset(),
      phaseUnspecified: m.admin_weights_phase_unspecified(),
      trendUp: m.admin_weights_trend_up(),
      trendDown: m.admin_weights_trend_down(),
      trendStable: m.admin_weights_trend_stable(),
    },
    page: {
      title: m.common_admin(),
      users: m.admin_users(),
      activity: m.admin_activity(),
      weights: m.admin_page_weights(),
      exports: m.common_unloads(),
    },
    users: {
      searchPlaceholder: m.admin_users_search_placeholder(),
      add: m.admin_users_add(),
      user: m.admin_user(),
      roles: m.account_roles(),
      regions: m.account_regions(),
    },
    activity: {
      searchPlaceholder: m.admin_activity_search_placeholder(),
      user: m.admin_user(),
      indicator: m.unloads_indicator(),
      status: m.indicator_layout_status(),
      reason: m.status_actions_reason(),
      time: m.admin_activity_time(),
      changeStatus: m.admin_activity_change_status(),
      pageInfo: (page: number, totalPages: number, totalCount: number) =>
        m.admin_activity_page_info({ page, totalPages, totalCount }),
    },
    exports: {
      description: m.admin_exports_description(),
      clearConfirm: m.admin_exports_clear_confirm(),
      clearAll: m.admin_exports_clear_all(),
      unloads: m.unloads_data_unloads(),
      unloadsDescription: m.admin_exports_unloads_description(),
      noUnloads: m.unloads_no_data_unloads(),
      reports: m.unloads_company_reports(),
      reportsDescription: m.admin_exports_reports_description(),
      noReports: m.unloads_no_company_reports(),
      bin: m.common_bin(),
      created: m.unloads_created(),
      createdBy: m.admin_exports_created_by(),
    },
    deleteUser: {
      title: m.admin_delete_user_title(),
      description: (username: string) =>
        m.admin_delete_user_description({ username }),
    },
    statusDialog: {
      title: m.admin_status_dialog_title(),
      newStatus: m.admin_status_dialog_new_status(),
      assignTo: m.admin_status_dialog_assign_to(),
      unassigned: m.admin_status_dialog_unassigned(),
      reason: m.status_actions_reason(),
      reasonPlaceholder: m.status_actions_reason_placeholder(),
    },
  };
}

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
  const copy = getAdminCopy();
  const roleLabels = useRoleLabels();
  const regionLabels = useRegionLabels();
  const [name, setName] = useState(user.name);
  const [roles, setRoles] = useState<number[]>(user.roles);
  const [regions, setRegions] = useState<number[]>(user.regions);

  const nameMutation = useUpdateUserName({ onSuccess: onClose });
  const rolesMutation = useSetUserRoles();
  const regionsMutation = useUpdateUserRegions();

  const isPending =
    nameMutation.isPending ||
    rolesMutation.isPending ||
    regionsMutation.isPending;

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
  const copy = getAdminCopy();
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
  const copy = getAdminCopy();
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
            <Avatar size="sm">
              <AvatarFallback>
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
      cell: ({ row }) => <StatusBadge status={row.original.status} />,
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
          <div className="flex flex-col gap-2 sm:flex-row sm:items-center">
            <Input
              placeholder={copy.users.searchPlaceholder}
              value={usersSearch}
              onChange={(e) => setUsersSearch(e.target.value)}
              className={adminSearchInputClassName}
            />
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
    </div>
  );
}
