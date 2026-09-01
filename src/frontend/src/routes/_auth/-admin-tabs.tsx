import { AlertTriangle, Play, Trash2, UserPen } from "lucide-react";
import { useEffect, useState } from "react";
import {
  Accordion,
  AccordionContent,
  AccordionItem,
  AccordionTrigger,
} from "@/components/ui/accordion";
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
import type { DataTableColumnDef } from "@/components/ui/data-table";
import { DataTable } from "@/components/ui/data-table";
import { Input } from "@/components/ui/input";
import { Skeleton } from "@/components/ui/skeleton";
import type { ManagedUser } from "@/components/users/edit-user-dialog";
import { EditUserDialog } from "@/components/users/edit-user-dialog";
import {
  useAdminCompanyReports,
  useAdminUnloads,
  useClearAllExports,
  useDeleteCompanyReport,
  useDeleteUnload,
  useCronJobs,
  useRunCronJob,
} from "@/lib/api/admin";
import { useDeleteUser, useGetUsers } from "@/lib/api/auth";
import {
  useRegionLabels,
  useRoleLabels,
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
      user: m.admin_user(),
      indicator: m.unloads_indicator(),
      status: m.indicator_layout_status(),
    },
    operations: {
      title: m.admin_operations(),
      description: m.admin_operations_description(),
      pending: m.admin_operations_pending(),
      queueLag: m.admin_operations_queue_lag(),
      terminalFailures: m.admin_operations_terminal_failures(),
      oldestPending: m.admin_operations_oldest_pending(),
      processHealth: m.admin_operations_process_health(),
      healthy: m.admin_operations_healthy(),
      stale: m.admin_operations_stale(),
      job: m.admin_operations_job(),
      attempts: m.admin_operations_attempts(),
      scheduled: m.admin_operations_scheduled(),
      started: m.admin_operations_started(),
      lastError: m.admin_operations_last_error(),
      noRuns: m.admin_operations_no_runs(),
      loadError: m.admin_operations_load_error(),
      retry: m.common_retry(),
      status: m.indicator_layout_status(),
      run: m.admin_operations_run(),
      nextRun: m.admin_operations_next_run(),
      lastRun: m.admin_operations_last_run(),
      disabled: m.admin_operations_disabled(),
      neverRun: m.admin_operations_never_run(),
    },
    deleteUser: {
      title: m.admin_delete_user_title(),
      description: (username: string) =>
        m.admin_delete_user_description({ username }),
    },
  };
}

type UserInfo = ManagedUser;

function LoadingTable({ rows = 5 }: { rows?: number }) {
  return (
    <div className="space-y-2">
      {Array.from({ length: rows }).map((_, index) => (
        <Skeleton key={index} className="h-10 w-full" />
      ))}
    </div>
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
  const columns: DataTableColumnDef<(typeof filteredUsers)[number]>[] = [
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
              aria-label={`${m.account_edit_profile()}: ${user.username}`}
            >
              <UserPen className="h-3.5 w-3.5" />
            </Button>
            <Button
              size="sm"
              variant="ghost"
              className="h-7 w-7 p-0 text-destructive hover:text-destructive"
              onClick={() => setUserToDelete(userInfo)}
              disabled={deleteMutation.isPending}
              aria-label={`${copy.common.delete}: ${user.username}`}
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

export function AdminOperationsTab() {
  const copy = getAdminTabsCopy();
  const { data, isLoading, isError, refetch } = useCronJobs();
  const runMutation = useRunCronJob();
  const jobs = data?.jobs ?? [];

  if (isError) {
    return (
      <div className="flex items-center justify-between gap-3 rounded-xl border p-4">
        <p className="text-sm text-destructive">{copy.operations.loadError}</p>
        <Button size="sm" variant="outline" onClick={() => void refetch()}>
          {copy.operations.retry}
        </Button>
      </div>
    );
  }

  return (
    <div className="space-y-6">
      <div>
        <h3 className="text-base font-medium">{copy.operations.title}</h3>
        <p className="text-sm text-muted-foreground">
          {copy.operations.description}
        </p>
      </div>

      {isLoading ? <LoadingTable rows={4} /> : null}
      {!isLoading && jobs.length === 0 ? (
        <p className="text-sm text-muted-foreground">
          {copy.operations.noRuns}
        </p>
      ) : null}
      <Accordion type="multiple">
        {jobs.map((job) => (
          <AccordionItem key={job.jobName} value={job.jobName}>
            <AccordionTrigger>
              <span className="flex min-w-0 flex-1 flex-wrap items-center gap-3">
                <span className="font-mono text-xs">{job.jobName}</span>
                <Badge variant={job.enabled ? "secondary" : "outline"}>
                  {job.enabled ? job.schedule : copy.operations.disabled}
                </Badge>
                <span className="ml-auto text-xs font-normal text-muted-foreground">
                  {copy.operations.nextRun}: {formatDateTime(job.nextRunAt)}
                </span>
              </span>
            </AccordionTrigger>
            <AccordionContent className="flex flex-col gap-3">
              {job.lastRun ? (
                <div className="grid gap-2 text-xs sm:grid-cols-2 lg:grid-cols-4">
                  <p>
                    {copy.operations.lastRun}:{" "}
                    {formatDateTime(job.lastRun.scheduledAt)}
                  </p>
                  <p>
                    {copy.operations.status}: {job.lastRun.status}
                  </p>
                  <p>
                    {copy.operations.attempts}: {job.lastRun.attempts}/
                    {job.lastRun.maxAttempts}
                  </p>
                  <p className="text-destructive">
                    {job.lastRun.lastError || "—"}
                  </p>
                </div>
              ) : (
                <p className="text-xs text-muted-foreground">
                  {copy.operations.neverRun}
                </p>
              )}
              <Button
                className="self-start"
                size="sm"
                onClick={() => runMutation.mutate(job.jobName)}
                disabled={runMutation.isPending}
              >
                <Play data-icon="inline-start" />
                {copy.operations.run}
              </Button>
            </AccordionContent>
          </AccordionItem>
        ))}
      </Accordion>
    </div>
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
  const unloadColumns: DataTableColumnDef<(typeof unloads)[number]>[] = [
    {
      accessorKey: "author",
      header: copy.exports.user,
      meta: { cellClassName: "text-sm" },
      cell: ({ row }) => row.original.author || "—",
    },
    {
      accessorKey: "indicator",
      header: copy.exports.indicator,
      meta: { cellClassName: "text-sm" },
      cell: ({ row }) =>
        unloadIndicatorLabels[row.original.indicator] ??
        String(row.original.indicator),
    },
    {
      accessorKey: "status",
      header: copy.exports.status,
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
  const reportColumns: DataTableColumnDef<(typeof reports)[number]>[] = [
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
