import type { ColumnDef } from "@tanstack/react-table";
import {
  AlertTriangle,
  ChevronLeft,
  ChevronRight,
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
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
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
import { Textarea } from "@/components/ui/textarea";
import {
  IndicatorStatus,
  useAdminCompanyReports,
  useAdminUnloads,
  useAdminUpdateIndicatorStatus,
  useClearAllExports,
  useDeleteCompanyReport,
  useDeleteUnload,
  useRecentUserActions,
} from "@/lib/api/admin";
import type { UserAction } from "@/lib/api/admin";
import {
  useDeleteUser,
  useGetUsers,
  useSetUserRoles,
  useUpdateUserName,
  useUpdateUserRegions,
} from "@/lib/api/auth";
import {
  ALL_REGIONS,
  ALL_ROLES,
  useIndicatorStatusLabels,
  useRegionLabels,
  useRoleLabels,
  useSortIndicatorLabels,
  useUnloadIndicatorTokenLabels,
} from "@/lib/bindings";
import { formatDateTime } from "@/lib/formatters";
import { m } from "@/paraglide/messages.js";

const UNLOAD_STATUS_COLORS: Record<number, string> = {
  1: "bg-yellow-100 text-yellow-700 dark:bg-yellow-900/30 dark:text-yellow-400",
  2: "bg-blue-100 text-blue-700 dark:bg-blue-900/30 dark:text-blue-400",
  3: "bg-green-100 text-green-700 dark:bg-green-900/30 dark:text-green-400",
  4: "bg-red-100 text-red-700 dark:bg-red-900/30 dark:text-red-400",
  5: "bg-gray-100 text-gray-700 dark:bg-gray-800 dark:text-gray-400",
};

function getAdminTabsCopy() {
  return {
    common: {
      cancel: m.common_cancel(),
      save: m.common_save(),
      saving: m.common_saving(),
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
    users: {
      searchPlaceholder: m.admin_users_search_placeholder(),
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

function LoadingTable({ rows = 5 }: { rows?: number }) {
  return (
    <div className="space-y-2">
      {Array.from({ length: rows }).map((_, index) => (
        <Skeleton key={index} className="h-10 w-full" />
      ))}
    </div>
  );
}

function EditUserDialog({
  user,
  onClose,
}: {
  user: UserInfo;
  onClose: () => void;
}) {
  const copy = getAdminTabsCopy();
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
      onOpenChange={(open) => {
        if (!open) onClose();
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
              onChange={(event) => setName(event.target.value)}
              placeholder={copy.editUser.namePlaceholder}
            />
          </div>
          <div className="space-y-2">
            <Label>{copy.editUser.roles}</Label>
            <div className="flex gap-3">
              {ALL_ROLES.map((role) => (
                <label
                  key={role}
                  className="flex cursor-pointer items-center gap-1.5"
                >
                  <Checkbox
                    checked={roles.includes(role)}
                    onCheckedChange={(checked) => {
                      if (checked) setRoles([...roles, role]);
                      else setRoles(roles.filter((value) => value !== role));
                    }}
                  />
                  <span className="text-sm">{roleLabels[role]}</span>
                </label>
              ))}
            </div>
          </div>
          <div className="space-y-2">
            <Label>{copy.editUser.regions}</Label>
            <div className="grid max-h-48 grid-cols-2 gap-1.5 overflow-y-auto">
              {ALL_REGIONS.map((region) => (
                <label
                  key={region}
                  className="flex cursor-pointer items-center gap-1.5"
                >
                  <Checkbox
                    checked={regions.includes(region)}
                    onCheckedChange={(checked) => {
                      if (checked) setRegions([...regions, region]);
                      else
                        setRegions(regions.filter((value) => value !== region));
                    }}
                  />
                  <span className="text-xs">{regionLabels[region]}</span>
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

export function AdminUsersTab() {
  const copy = getAdminTabsCopy();
  const roleLabels = useRoleLabels();
  const regionLabels = useRegionLabels();
  const [editingUser, setEditingUser] = useState<UserInfo | null>(null);
  const [userToDelete, setUserToDelete] = useState<UserInfo | null>(null);
  const [search, setSearch] = useState("");
  const [debouncedSearch, setDebouncedSearch] = useState("");

  useEffect(() => {
    const timeout = setTimeout(() => setDebouncedSearch(search), 300);
    return () => clearTimeout(timeout);
  }, [search]);

  const { data, isLoading } = useGetUsers();
  const deleteMutation = useDeleteUser();
  const users = data?.users ?? [];
  const searchQuery = debouncedSearch.trim().toLowerCase();
  const filteredUsers = users.filter((user) => {
    if (!searchQuery) return true;

    return [user.name, user.username].some((value) =>
      value.toLowerCase().includes(searchQuery),
    );
  });
  const columns: ColumnDef<(typeof filteredUsers)[number]>[] = [
    {
      accessorKey: "name",
      header: copy.users.user,
      cell: ({ row }) => {
        const user = row.original;
        return (
          <div className="flex items-center gap-2">
            <Avatar size="sm">
              <AvatarFallback>
                {user.name
                  ?.split(" ")
                  .map((part) => part[0])
                  .join("")
                  .slice(0, 2)
                  .toUpperCase()}
              </AvatarFallback>
            </Avatar>
            <div>
              <p className="text-sm font-medium">{user.name}</p>
              <p className="text-xs text-muted-foreground">@{user.username}</p>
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
        const user = row.original;
        const userInfo = {
          username: user.username,
          name: user.name,
          roles: user.roles,
          regions: user.regions,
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

  return (
    <>
      <div className="space-y-3">
        <div className="flex flex-col gap-2 sm:flex-row sm:items-center">
          <Input
            placeholder={copy.users.searchPlaceholder}
            value={search}
            onChange={(event) => setSearch(event.target.value)}
            className="h-9 w-full sm:max-w-sm"
          />
        </div>
        {isLoading ? (
          <LoadingTable />
        ) : (
          <DataTable
            columns={columns}
            data={filteredUsers}
            getRowId={(user) => user.username}
            emptyMessage={copy.common.notFound}
          />
        )}
      </div>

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
    </>
  );
}

export function AdminActivityTab() {
  const copy = getAdminTabsCopy();
  const indicatorStatusLabels = useIndicatorStatusLabels();
  const sortIndicatorLabels = useSortIndicatorLabels();
  const [page, setPage] = useState(1);
  const [search, setSearch] = useState("");
  const [debouncedSearch, setDebouncedSearch] = useState("");
  const [selectedAction, setSelectedAction] = useState<UserAction | null>(null);
  const [newStatus, setNewStatus] = useState<number>(
    IndicatorStatus.IN_PROGRESS,
  );
  const [statusReason, setStatusReason] = useState("");
  const [assignedTo, setAssignedTo] = useState<string | undefined>();

  useEffect(() => {
    const timeout = setTimeout(() => {
      setDebouncedSearch(search);
      setPage(1);
    }, 300);
    return () => clearTimeout(timeout);
  }, [search]);

  const { data, isLoading } = useRecentUserActions({
    page,
    login: debouncedSearch,
  });
  const { data: usersData } = useGetUsers();
  const updateIndicatorStatus = useAdminUpdateIndicatorStatus();
  const actions = data?.actions ?? [];
  const pagination = data?.page;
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
        jointBidderArity: selectedAction.jointBidderArity,
      },
      {
        onSuccess: () => {
          setSelectedAction(null);
          setStatusReason("");
        },
      },
    );
  };
  const columns: ColumnDef<UserAction>[] = [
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
    <>
      <div className="space-y-3">
        <div className="flex items-center gap-2">
          <Input
            placeholder={copy.activity.searchPlaceholder}
            value={search}
            onChange={(event) => setSearch(event.target.value)}
            className="h-9 w-full sm:max-w-sm"
          />
        </div>
        {isLoading ? (
          <LoadingTable />
        ) : (
          <DataTable
            columns={columns}
            data={actions}
            getRowId={(action) => String(action.id)}
            emptyMessage={copy.common.noData}
          />
        )}
        {pagination && pagination.totalPages > 1 && (
          <div className="flex items-center justify-between text-sm text-muted-foreground">
            <span>
              {copy.activity.pageInfo(
                pagination.currentPage,
                pagination.totalPages,
                pagination.totalCount,
              )}
            </span>
            <div className="flex items-center gap-1">
              <Button
                size="sm"
                variant="outline"
                className="h-7 w-7 p-0"
                onClick={() => setPage(page - 1)}
                disabled={page <= 1}
              >
                <ChevronLeft className="h-3.5 w-3.5" />
              </Button>
              <Button
                size="sm"
                variant="outline"
                className="h-7 w-7 p-0"
                onClick={() => setPage(page + 1)}
                disabled={page >= pagination.totalPages}
              >
                <ChevronRight className="h-3.5 w-3.5" />
              </Button>
            </div>
          </div>
        )}
      </div>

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
                onValueChange={(value) => setNewStatus(Number(value))}
              >
                <SelectTrigger>
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  {statusOptions.map((option) => (
                    <SelectItem key={option.value} value={String(option.value)}>
                      {option.label}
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
                onValueChange={(value) =>
                  setAssignedTo(value === "none" ? undefined : value)
                }
              >
                <SelectTrigger>
                  <SelectValue placeholder={copy.statusDialog.unassigned} />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value="none">
                    {copy.statusDialog.unassigned}
                  </SelectItem>
                  {(usersData?.users ?? []).map((user) => (
                    <SelectItem key={user.username} value={user.username}>
                      {user.name || user.username}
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
                onChange={(event) => setStatusReason(event.target.value)}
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
    </>
  );
}

export function AdminExportsTab() {
  const copy = getAdminTabsCopy();
  const unloadIndicatorLabels = useUnloadIndicatorTokenLabels();
  const { data: adminUnloads, isLoading: unloadsLoading } = useAdminUnloads();
  const { data: adminReports, isLoading: reportsLoading } =
    useAdminCompanyReports();
  const deleteUnloadMutation = useDeleteUnload();
  const deleteReportMutation = useDeleteCompanyReport();
  const clearAllMutation = useClearAllExports();
  const unloads = adminUnloads?.unloads ?? [];
  const reports = adminReports?.reports ?? [];
  const unloadColumns: ColumnDef<(typeof unloads)[number]>[] = [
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
  const reportColumns: ColumnDef<(typeof reports)[number]>[] = [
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

  return (
    <div className="space-y-4">
      <div className="flex items-center justify-between">
        <p className="text-sm text-muted-foreground">
          {copy.exports.description}
        </p>
        <Button
          variant="destructive"
          size="sm"
          onClick={() => {
            if (confirm(copy.exports.clearConfirm)) clearAllMutation.mutate();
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
          <LoadingTable rows={3} />
        ) : (
          <DataTable
            columns={unloadColumns}
            data={unloads}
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
          <LoadingTable rows={3} />
        ) : (
          <DataTable
            columns={reportColumns}
            data={reports}
            getRowId={(report) => String(report.id)}
            emptyMessage={copy.exports.noReports}
          />
        )}
      </section>
    </div>
  );
}
