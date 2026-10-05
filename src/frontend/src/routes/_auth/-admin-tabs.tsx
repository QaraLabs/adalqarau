import {
  AlertTriangle,
  Pause,
  Play,
  RotateCcw,
  Trash2,
  UserPen,
} from "lucide-react";
import { useEffect, useState } from "react";
import { IndicatorLayout } from "@/components/indicators/indicator-layout";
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
  useCronJobs,
  useDeadLetterSyncTasks,
  useDeleteCompanyReport,
  useDeleteUnload,
  useRetryDeadLetterSyncTasks,
  useRetryScheduledRun,
  useRunCronJob,
  useScheduledRuns,
  useSetSyncPipelinePaused,
  useSyncRuns,
} from "@/lib/api/admin";
import { useDeleteUser, useGetUsers } from "@/lib/api/auth";
import {
  useRegionLabels,
  useRoleLabels,
  useUnloadIndicatorTokenLabels,
} from "@/lib/bindings";
import { formatDateTime } from "@/lib/formatters";
import { UNLOAD_STATUS_COLORS } from "@/lib/unload-status";
import { m } from "@/paraglide/messages.js";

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
      loadError: m.admin_load_error(),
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
      deleteConfirm: m.admin_exports_delete_confirm(),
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
      pipeline: m.admin_operations_pipeline(),
      paused: m.admin_operations_state_paused(),
      active: m.admin_operations_state_active(),
      scheduledQueue: m.admin_operations_scheduled_queue(),
      pause: m.admin_operations_pause(),
      resume: m.admin_operations_resume(),
      syncRuns: m.admin_operations_sync_runs(),
      syncTasks: m.admin_operations_sync_tasks(),
      scheduledRuns: m.admin_operations_scheduled_runs(),
      total: m.admin_operations_total(),
      running: m.admin_operations_running(),
      completed: m.admin_operations_completed(),
      failed: m.admin_operations_failed(),
      synced: m.admin_operations_synced(),
      confirmTitle: m.admin_operations_confirm_title(),
      confirmRun: (jobName: string) =>
        m.admin_operations_confirm_run({ jobName }),
      confirmRetryScheduled: (jobName: string) =>
        m.admin_operations_confirm_retry_scheduled({ jobName }),
      confirmRetrySync: (id: string) =>
        m.admin_operations_confirm_retry_sync({ id }),
      retryPage: m.admin_operations_retry_page(),
      confirmRetryPage: (count: number) =>
        m.admin_operations_confirm_retry_page({ count }),
      confirmPause: m.admin_operations_confirm_pause(),
      confirmResume: m.admin_operations_confirm_resume(),
      statuses: {
        pending: m.admin_operations_status_pending(),
        running: m.admin_operations_status_running(),
        completed: m.admin_operations_status_completed(),
        error: m.admin_operations_status_error(),
        failed: m.admin_operations_status_failed(),
      } as Record<string, string>,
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

  const { data, isLoading, isError, refetch } = useGetUsers();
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
        {isError ? (
          <div className="flex items-center justify-between gap-3 rounded-md border p-4">
            <p className="text-sm text-destructive">
              {copy.operations.loadError}
            </p>
            <Button size="sm" variant="outline" onClick={() => void refetch()}>
              {copy.operations.retry}
            </Button>
          </div>
        ) : isLoading ? (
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

type OperationAction =
  | { type: "run"; jobName: string }
  | { type: "retry-scheduled"; id: bigint; jobName: string }
  | { type: "retry-sync"; id: bigint }
  | { type: "retry-sync-page"; ids: bigint[] }
  | { type: "pipeline"; paused: boolean };

export function AdminOperationsTab() {
  const copy = getAdminTabsCopy();
  const cronQuery = useCronJobs();
  const scheduledQuery = useScheduledRuns();
  const syncRunsQuery = useSyncRuns();
  const [syncTasksPage, setSyncTasksPage] = useState(1);
  const syncTasksQuery = useDeadLetterSyncTasks(syncTasksPage);
  useEffect(() => {
    const totalPages = syncTasksQuery.data?.page?.totalPages;
    if (totalPages != null)
      setSyncTasksPage((page) => Math.min(page, Math.max(1, totalPages)));
  }, [syncTasksQuery.data?.page]);
  const runMutation = useRunCronJob();
  const retryScheduledMutation = useRetryScheduledRun();
  const retrySyncMutation = useRetryDeadLetterSyncTasks();
  const pipelineMutation = useSetSyncPipelinePaused();
  const [action, setAction] = useState<OperationAction | null>(null);
  const jobs = cronQuery.data?.jobs ?? [];
  const scheduledRuns = scheduledQuery.data?.runs ?? [];
  const syncRuns = syncRunsQuery.data?.runs ?? [];
  const failedSyncTasks = syncTasksQuery.data?.tasks ?? [];
  const health = scheduledQuery.data?.health;
  const isError =
    cronQuery.isError ||
    scheduledQuery.isError ||
    syncRunsQuery.isError ||
    syncTasksQuery.isError;
  const isMutating =
    runMutation.isPending ||
    retryScheduledMutation.isPending ||
    retrySyncMutation.isPending ||
    pipelineMutation.isPending;
  const statusLabel = (status: string) =>
    copy.operations.statuses[status] ?? status;
  const confirmDescription = !action
    ? ""
    : action.type === "run"
      ? copy.operations.confirmRun(action.jobName)
      : action.type === "retry-scheduled"
        ? copy.operations.confirmRetryScheduled(action.jobName)
        : action.type === "retry-sync"
          ? copy.operations.confirmRetrySync(String(action.id))
          : action.type === "retry-sync-page"
            ? copy.operations.confirmRetryPage(action.ids.length)
            : action.paused
              ? copy.operations.confirmPause
              : copy.operations.confirmResume;
  const confirmLabel =
    action?.type === "run"
      ? copy.operations.run
      : action?.type === "retry-scheduled" ||
          action?.type === "retry-sync" ||
          action?.type === "retry-sync-page"
        ? copy.operations.retry
        : action?.paused
          ? copy.operations.pause
          : copy.operations.resume;
  const confirmAction = () => {
    if (!action) return;
    const options = { onSuccess: () => setAction(null) };
    if (action.type === "run") runMutation.mutate(action.jobName, options);
    if (action.type === "retry-scheduled")
      retryScheduledMutation.mutate(action.id, options);
    if (action.type === "retry-sync")
      retrySyncMutation.mutate([action.id], {
        onSuccess: ({ retriedCount }) => {
          if (retriedCount > 0n) setAction(null);
        },
      });
    if (action.type === "retry-sync-page")
      retrySyncMutation.mutate(action.ids, {
        onSuccess: ({ retriedCount }) => {
          if (retriedCount > 0n) setAction(null);
        },
      });
    if (action.type === "pipeline")
      pipelineMutation.mutate(action.paused, options);
  };

  return (
    <div className="space-y-6">
      <div>
        <h3 className="text-base font-medium">{copy.operations.title}</h3>
        <p className="text-sm text-muted-foreground">
          {copy.operations.description}
        </p>
      </div>
      {isError ? (
        <div className="flex items-center justify-between gap-3 rounded-md border p-4">
          <p className="text-sm text-destructive">{copy.common.loadError}</p>
          <Button
            size="sm"
            variant="outline"
            onClick={() => {
              if (cronQuery.isError) void cronQuery.refetch();
              if (scheduledQuery.isError) void scheduledQuery.refetch();
              if (syncRunsQuery.isError) void syncRunsQuery.refetch();
              if (syncTasksQuery.isError) void syncTasksQuery.refetch();
            }}
          >
            {copy.operations.retry}
          </Button>
        </div>
      ) : null}

      <section className="space-y-3" aria-labelledby="sync-pipeline-heading">
        <div className="flex flex-wrap items-center justify-between gap-2">
          <h4 id="sync-pipeline-heading" className="font-medium">
            {copy.operations.pipeline}
          </h4>
          {syncRunsQuery.data ? (
            <Badge variant="outline">
              {syncRunsQuery.data.paused
                ? copy.operations.paused
                : copy.operations.active}
            </Badge>
          ) : null}
          <div className="flex gap-2">
            <Button
              size="sm"
              variant="outline"
              onClick={() => setAction({ type: "pipeline", paused: true })}
              disabled={
                isMutating || !syncRunsQuery.data || syncRunsQuery.data.paused
              }
            >
              <Pause data-icon="inline-start" />
              {copy.operations.pause}
            </Button>
            <Button
              size="sm"
              variant="outline"
              onClick={() => setAction({ type: "pipeline", paused: false })}
              disabled={
                isMutating || !syncRunsQuery.data || !syncRunsQuery.data.paused
              }
            >
              <Play data-icon="inline-start" />
              {copy.operations.resume}
            </Button>
          </div>
        </div>

        <h5 className="text-sm font-medium">
          {copy.operations.scheduledQueue}
        </h5>
        <div className="grid gap-2 sm:grid-cols-3">
          <div className="rounded-md border p-3">
            <p className="text-xs text-muted-foreground">
              {copy.operations.pending}
            </p>
            <p className="text-xl font-medium tabular-nums">
              {health ? String(health.pendingCount) : "—"}
            </p>
          </div>
          <div className="rounded-md border p-3">
            <p className="text-xs text-muted-foreground">
              {copy.operations.terminalFailures}
            </p>
            <p className="text-xl font-medium tabular-nums">
              {health ? String(health.terminalFailureCount) : "—"}
            </p>
          </div>
          <div className="rounded-md border p-3">
            <p className="text-xs text-muted-foreground">
              {copy.operations.oldestPending}
            </p>
            <p className="text-sm font-medium">
              {formatDateTime(health?.oldestPendingAt)}
            </p>
            {health?.oldestPendingAt ? (
              <p className="text-xs text-muted-foreground">
                {copy.operations.queueLag}:{" "}
                {String(health.oldestPendingAgeSeconds)}s
              </p>
            ) : null}
          </div>
        </div>

        {health?.processes.length ? (
          <div className="space-y-1">
            <p className="text-xs text-muted-foreground">
              {copy.operations.processHealth}
            </p>
            <div className="flex flex-wrap gap-2 text-xs text-muted-foreground">
              {health.processes.map((process) => (
                <Badge key={process.processName} variant="outline">
                  {process.processName}: {formatDateTime(process.heartbeatAt)}
                </Badge>
              ))}
            </div>
          </div>
        ) : null}
      </section>

      <section className="space-y-2" aria-labelledby="sync-runs-heading">
        <h4 id="sync-runs-heading" className="font-medium">
          {copy.operations.syncRuns}
        </h4>
        {syncRunsQuery.isLoading ? <LoadingTable rows={3} /> : null}
        {!syncRunsQuery.isLoading &&
        !syncRunsQuery.isError &&
        syncRuns.length === 0 ? (
          <p className="text-sm text-muted-foreground">
            {copy.operations.noRuns}
          </p>
        ) : null}
        <Accordion type="multiple">
          {syncRuns.map((run) => (
            <AccordionItem key={String(run.id)} value={String(run.id)}>
              <AccordionTrigger>
                <span className="flex min-w-0 flex-1 flex-wrap items-center gap-3">
                  <span className="font-mono text-xs">#{String(run.id)}</span>
                  <Badge variant="outline">{run.mode}</Badge>
                  <Badge
                    variant={
                      run.status === "error" ? "destructive" : "secondary"
                    }
                  >
                    {statusLabel(run.status)}
                  </Badge>
                  <span className="ml-auto text-xs font-normal text-muted-foreground">
                    {formatDateTime(run.updatedAt)}
                  </span>
                </span>
              </AccordionTrigger>
              <AccordionContent className="grid gap-2 text-xs sm:grid-cols-2 lg:grid-cols-5">
                <p>
                  {copy.operations.total}: {String(run.totalTasks)}
                </p>
                <p>
                  {copy.operations.pending}: {String(run.pendingTasks)}
                </p>
                <p>
                  {copy.operations.running}: {String(run.runningTasks)}
                </p>
                <p>
                  {copy.operations.completed}: {String(run.completedTasks)}
                </p>
                <p className={run.errorTasks ? "text-destructive" : undefined}>
                  {copy.operations.failed}: {String(run.errorTasks)}
                </p>
                {run.errorMessage ? (
                  <p className="text-destructive sm:col-span-2 lg:col-span-5">
                    {run.errorMessage}
                  </p>
                ) : null}
              </AccordionContent>
            </AccordionItem>
          ))}
        </Accordion>
      </section>

      <section className="space-y-2" aria-labelledby="sync-tasks-heading">
        <div className="flex flex-wrap items-center justify-between gap-2">
          <h4 id="sync-tasks-heading" className="font-medium">
            {copy.operations.syncTasks} (
            {syncTasksQuery.data?.page?.totalCount ?? "—"})
          </h4>
          {failedSyncTasks.length > 0 ? (
            <Button
              size="sm"
              variant="outline"
              disabled={isMutating}
              onClick={() =>
                setAction({
                  type: "retry-sync-page",
                  ids: failedSyncTasks.map((task) => task.id),
                })
              }
            >
              <RotateCcw data-icon="inline-start" />
              {copy.operations.retryPage}
            </Button>
          ) : null}
        </div>
        <div className="divide-y rounded-md border">
          {failedSyncTasks.map((task) => (
            <div
              key={String(task.id)}
              className="flex flex-wrap items-start gap-3 p-3 text-xs"
            >
              <div className="min-w-0 flex-1 space-y-1">
                <p className="font-mono">
                  #{String(task.id)} · run #{String(task.runId)}
                </p>
                <p>
                  {copy.operations.attempts}: {task.attempts} ·{" "}
                  {copy.operations.synced}: {task.contractsSynced}
                </p>
                <p className="break-words text-destructive">
                  {task.lastError || "—"}
                </p>
              </div>
              <Button
                size="sm"
                variant="outline"
                onClick={() => setAction({ type: "retry-sync", id: task.id })}
                disabled={isMutating}
                aria-label={`${copy.operations.retry} #${String(task.id)}`}
              >
                <RotateCcw data-icon="inline-start" />
                {copy.operations.retry}
              </Button>
            </div>
          ))}
          {!syncTasksQuery.isLoading &&
          !syncTasksQuery.isError &&
          failedSyncTasks.length === 0 ? (
            <p className="p-3 text-sm text-muted-foreground">
              {copy.common.noData}
            </p>
          ) : null}
        </div>
        {syncTasksQuery.data?.page ? (
          <IndicatorLayout.Pagination
            page={syncTasksPage}
            totalPages={syncTasksQuery.data.page.totalPages}
            totalCount={syncTasksQuery.data.page.totalCount}
            onPageChange={setSyncTasksPage}
          />
        ) : null}
      </section>

      <section className="space-y-2" aria-labelledby="scheduled-runs-heading">
        <h4 id="scheduled-runs-heading" className="font-medium">
          {copy.operations.scheduledRuns}
        </h4>
        <div className="divide-y rounded-md border">
          {scheduledRuns.map((run) => (
            <div
              key={String(run.id)}
              className="flex flex-wrap items-start gap-3 p-3 text-xs"
            >
              <div className="min-w-0 flex-1 space-y-1">
                <div className="flex flex-wrap items-center gap-2">
                  <span className="font-mono">{run.jobName}</span>
                  <Badge
                    variant={
                      run.status === "failed" ? "destructive" : "outline"
                    }
                  >
                    {statusLabel(run.status)}
                  </Badge>
                </div>
                <p>
                  {copy.operations.scheduled}: {formatDateTime(run.scheduledAt)}{" "}
                  · {copy.operations.attempts}: {run.attempts}/{run.maxAttempts}
                </p>
                {run.lastError ? (
                  <p className="break-words text-destructive">
                    {run.lastError}
                  </p>
                ) : null}
              </div>
              {run.status === "failed" ? (
                <Button
                  size="sm"
                  variant="outline"
                  onClick={() =>
                    setAction({
                      type: "retry-scheduled",
                      id: run.id,
                      jobName: run.jobName,
                    })
                  }
                  disabled={isMutating}
                >
                  <RotateCcw data-icon="inline-start" />
                  {copy.operations.retry}
                </Button>
              ) : null}
            </div>
          ))}
          {!scheduledQuery.isLoading &&
          !scheduledQuery.isError &&
          scheduledRuns.length === 0 ? (
            <p className="p-3 text-sm text-muted-foreground">
              {copy.operations.noRuns}
            </p>
          ) : null}
        </div>
      </section>

      <section className="space-y-2">
        {cronQuery.isLoading ? <LoadingTable rows={4} /> : null}
        {!cronQuery.isLoading && !cronQuery.isError && jobs.length === 0 ? (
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
                      {copy.operations.status}:{" "}
                      {statusLabel(job.lastRun.status)}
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
                  onClick={() =>
                    setAction({ type: "run", jobName: job.jobName })
                  }
                  disabled={isMutating || !job.enabled}
                >
                  <Play data-icon="inline-start" />
                  {copy.operations.run}
                </Button>
              </AccordionContent>
            </AccordionItem>
          ))}
        </Accordion>
      </section>

      <AlertDialog
        open={!!action}
        onOpenChange={(open) => {
          if (!open && !isMutating) setAction(null);
        }}
      >
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>{copy.operations.confirmTitle}</AlertDialogTitle>
            <AlertDialogDescription>
              {confirmDescription}
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel disabled={isMutating}>
              {copy.common.cancel}
            </AlertDialogCancel>
            <AlertDialogAction
              disabled={isMutating}
              onClick={(event) => {
                event.preventDefault();
                confirmAction();
              }}
            >
              {confirmLabel}
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </div>
  );
}

export function AdminExportsTab() {
  const copy = getAdminTabsCopy();
  const unloadIndicatorLabels = useUnloadIndicatorTokenLabels();
  const [unloadsPage, setUnloadsPage] = useState(1);
  const [reportsPage, setReportsPage] = useState(1);
  const {
    data: adminUnloads,
    isLoading: unloadsLoading,
    isError: unloadsError,
    refetch: refetchUnloads,
  } = useAdminUnloads(unloadsPage);
  const {
    data: adminReports,
    isLoading: reportsLoading,
    isError: reportsError,
    refetch: refetchReports,
  } = useAdminCompanyReports(reportsPage);
  useEffect(() => {
    const totalPages = adminUnloads?.page?.totalPages;
    if (totalPages != null) {
      setUnloadsPage((page) => Math.min(page, Math.max(1, totalPages)));
    }
  }, [adminUnloads?.page]);
  useEffect(() => {
    const totalPages = adminReports?.page?.totalPages;
    if (totalPages != null) {
      setReportsPage((page) => Math.min(page, Math.max(1, totalPages)));
    }
  }, [adminReports?.page]);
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
            aria-label={copy.common.delete}
            onClick={() => {
              if (confirm(copy.exports.deleteConfirm))
                deleteUnloadMutation.mutate(row.original.id);
            }}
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
            aria-label={copy.common.delete}
            onClick={() => {
              if (confirm(copy.exports.deleteConfirm))
                deleteReportMutation.mutate(row.original.id);
            }}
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
      <div className="flex flex-wrap items-center justify-between gap-2">
        <p className="text-sm text-muted-foreground">
          {copy.exports.description}
        </p>
        <Button
          variant="destructive"
          size="sm"
          onClick={() => {
            if (confirm(copy.exports.clearConfirm))
              clearAllMutation.mutate(undefined, {
                onSuccess: () => {
                  setUnloadsPage(1);
                  setReportsPage(1);
                },
              });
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
        {unloadsError ? (
          <div className="flex items-center justify-between gap-3 rounded-md border p-4">
            <p className="text-sm text-destructive">{copy.common.loadError}</p>
            <Button
              size="sm"
              variant="outline"
              onClick={() => void refetchUnloads()}
            >
              {copy.operations.retry}
            </Button>
          </div>
        ) : unloadsLoading ? (
          <LoadingTable rows={3} />
        ) : (
          <DataTable
            columns={unloadColumns}
            data={unloads}
            getRowId={(unload) => String(unload.id)}
            emptyMessage={copy.exports.noUnloads}
          />
        )}
        {adminUnloads?.page && (
          <IndicatorLayout.Pagination
            page={unloadsPage}
            totalPages={adminUnloads.page.totalPages}
            totalCount={adminUnloads.page.totalCount}
            onPageChange={setUnloadsPage}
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
        {reportsError ? (
          <div className="flex items-center justify-between gap-3 rounded-md border p-4">
            <p className="text-sm text-destructive">{copy.common.loadError}</p>
            <Button
              size="sm"
              variant="outline"
              onClick={() => void refetchReports()}
            >
              {copy.operations.retry}
            </Button>
          </div>
        ) : reportsLoading ? (
          <LoadingTable rows={3} />
        ) : (
          <DataTable
            columns={reportColumns}
            data={reports}
            getRowId={(report) => String(report.id)}
            emptyMessage={copy.exports.noReports}
          />
        )}
        {adminReports?.page && (
          <IndicatorLayout.Pagination
            page={reportsPage}
            totalPages={adminReports.page.totalPages}
            totalCount={adminReports.page.totalCount}
            onPageChange={setReportsPage}
          />
        )}
      </section>
    </div>
  );
}
