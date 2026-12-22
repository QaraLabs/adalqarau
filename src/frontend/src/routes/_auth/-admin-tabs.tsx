import { Region } from "@proto/shared/v1/shared_pb";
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
import { Page } from "@/components/page-shell";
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
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import { Skeleton } from "@/components/ui/skeleton";
import type { ManagedUser } from "@/components/users/edit-user-dialog";
import { EditUserDialog } from "@/components/users/edit-user-dialog";
import {
  useAdminCompanyReports,
  useAdminUnloads,
  useClearAllExports,
  jobStates,
  useCronJobs,
  useDeleteCompanyReport,
  useDeleteUnload,
  useJobs,
  useRetryJob,
  useRunCronJob,
  useSetSyncPipelinePaused,
} from "@/lib/api/admin";
import type { JobState } from "@/lib/api/admin";
import { useDeleteUser, useGetUsers } from "@/lib/api/auth";
import {
  getRegionAccessChoice,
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
      attempts: m.admin_operations_attempts(),
      loadError: m.admin_operations_load_error(),
      noJobs: m.admin_operations_no_jobs(),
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
      pause: m.admin_operations_pause(),
      resume: m.admin_operations_resume(),
      jobs: m.admin_operations_jobs(),
      scheduledJobs: m.admin_operations_scheduled_jobs(),
      allStates: m.admin_operations_all_states(),
      created: m.admin_operations_created(),
      finished: m.admin_operations_finished(),
      loadMore: m.admin_operations_load_more(),
      confirmTitle: m.admin_operations_confirm_title(),
      confirmRun: (jobName: string) =>
        m.admin_operations_confirm_run({ jobName }),
      confirmRetryJob: (kind: string, id: string) =>
        m.admin_operations_confirm_retry_job({ kind, id }),
      confirmPause: m.admin_operations_confirm_pause(),
      confirmResume: m.admin_operations_confirm_resume(),
      statuses: {
        pending: m.admin_operations_status_pending(),
        running: m.admin_operations_status_running(),
        completed: m.admin_operations_status_completed(),
        failed: m.admin_operations_status_failed(),
      } as Record<string, string>,
      jobStates: {
        available: m.admin_operations_job_state_available(),
        scheduled: m.admin_operations_job_state_scheduled(),
        pending: m.admin_operations_job_state_pending(),
        running: m.admin_operations_job_state_running(),
        retryable: m.admin_operations_job_state_retryable(),
        completed: m.admin_operations_job_state_completed(),
        cancelled: m.admin_operations_job_state_cancelled(),
        discarded: m.admin_operations_job_state_discarded(),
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
            <Badge key={role} variant="secondary">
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
          {getRegionAccessChoice(row.original.regions)
            .map((region) =>
              region === Region.UNSPECIFIED
                ? m.account_regions_all()
                : regionLabels[region],
            )
            .filter(Boolean)
            .join(", ")}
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
              ? "text-green-700 dark:text-green-400"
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
              size="icon-sm"
              variant="ghost"
              onClick={() => setEditingUser(userInfo)}
              aria-label={`${m.account_edit_profile()}: ${user.username}`}
            >
              <UserPen />
            </Button>
            <Button
              size="icon-sm"
              variant="destructive"
              onClick={() => setUserToDelete(userInfo)}
              disabled={deleteMutation.isPending}
              aria-label={`${copy.common.delete}: ${user.username}`}
            >
              <Trash2 />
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
            aria-label={copy.users.searchPlaceholder}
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
  | { type: "retry"; id: bigint; kind: string }
  | { type: "pipeline"; paused: boolean };

// A job in these states can be made to run again now.
const retryableJobStates = new Set<string>([
  "cancelled",
  "discarded",
  "retryable",
  "scheduled",
]);

export function AdminOperationsTab() {
  const copy = getAdminTabsCopy();
  const cronQuery = useCronJobs();
  const [jobState, setJobState] = useState<JobState | undefined>();
  const jobsQuery = useJobs(jobState);
  const runMutation = useRunCronJob();
  const retryMutation = useRetryJob();
  const pipelineMutation = useSetSyncPipelinePaused();
  const [action, setAction] = useState<OperationAction | null>(null);
  const cronJobs = cronQuery.data?.jobs ?? [];
  const jobs = jobsQuery.data?.pages.flatMap((page) => page.jobs) ?? [];
  const syncPaused = jobsQuery.data?.pages[0]?.syncPaused;
  const isError = cronQuery.isError || jobsQuery.isError;
  const isMutating =
    runMutation.isPending ||
    retryMutation.isPending ||
    pipelineMutation.isPending;
  const statusLabel = (status: string) =>
    copy.operations.statuses[status] ?? status;
  const stateLabel = (state: string) =>
    copy.operations.jobStates[state] ?? state;
  const confirmDescription = !action
    ? ""
    : action.type === "run"
      ? copy.operations.confirmRun(action.jobName)
      : action.type === "retry"
        ? copy.operations.confirmRetryJob(action.kind, String(action.id))
        : action.paused
          ? copy.operations.confirmPause
          : copy.operations.confirmResume;
  const confirmLabel =
    action?.type === "run"
      ? copy.operations.run
      : action?.type === "retry"
        ? copy.operations.retry
        : action?.paused
          ? copy.operations.pause
          : copy.operations.resume;
  const confirmAction = () => {
    if (!action) return;
    const options = { onSuccess: () => setAction(null) };
    if (action.type === "run") runMutation.mutate(action.jobName, options);
    if (action.type === "retry") retryMutation.mutate(action.id, options);
    if (action.type === "pipeline")
      pipelineMutation.mutate(action.paused, options);
  };

  return (
    <div className="space-y-6">
      <div>
        <Page.SectionHeading>{copy.operations.title}</Page.SectionHeading>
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
              if (jobsQuery.isError) void jobsQuery.refetch();
            }}
          >
            {copy.operations.retry}
          </Button>
        </div>
      ) : null}

      <section
        className="flex flex-wrap items-center justify-between gap-2"
        aria-labelledby="sync-pipeline-heading"
      >
        <div className="flex items-center gap-2">
          <h4 id="sync-pipeline-heading" className="font-medium">
            {copy.operations.pipeline}
          </h4>
          {syncPaused !== undefined ? (
            <Badge variant="outline">
              {syncPaused ? copy.operations.paused : copy.operations.active}
            </Badge>
          ) : null}
        </div>
        <div className="flex gap-2">
          <Button
            size="sm"
            variant="outline"
            onClick={() => setAction({ type: "pipeline", paused: true })}
            disabled={isMutating || syncPaused !== false}
          >
            <Pause data-icon="inline-start" />
            {copy.operations.pause}
          </Button>
          <Button
            size="sm"
            variant="outline"
            onClick={() => setAction({ type: "pipeline", paused: false })}
            disabled={isMutating || syncPaused !== true}
          >
            <Play data-icon="inline-start" />
            {copy.operations.resume}
          </Button>
        </div>
      </section>

      <section className="space-y-2" aria-labelledby="jobs-heading">
        <div className="flex flex-wrap items-center justify-between gap-2">
          <h4 id="jobs-heading" className="font-medium">
            {copy.operations.jobs}
          </h4>
          <Select
            value={jobState ?? "all"}
            onValueChange={(value) =>
              setJobState(value === "all" ? undefined : (value as JobState))
            }
          >
            <SelectTrigger
              className="w-full sm:w-[12rem]"
              aria-label={copy.operations.status}
            >
              <SelectValue />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value="all">{copy.operations.allStates}</SelectItem>
              {jobStates.map((state) => (
                <SelectItem key={state} value={state}>
                  {stateLabel(state)}
                </SelectItem>
              ))}
            </SelectContent>
          </Select>
        </div>
        {jobsQuery.isLoading ? <LoadingTable rows={4} /> : null}
        <div className="divide-y rounded-md border">
          {jobs.map((job) => (
            <div
              key={String(job.id)}
              className="flex flex-wrap items-start gap-3 p-3 text-xs"
            >
              <div className="min-w-0 flex-1 space-y-1">
                <div className="flex flex-wrap items-center gap-2">
                  <span className="font-mono">{job.kind}</span>
                  <span className="font-mono text-muted-foreground">
                    #{String(job.id)}
                  </span>
                  <Badge
                    variant={
                      job.state === "discarded" || job.state === "cancelled"
                        ? "destructive"
                        : "outline"
                    }
                  >
                    {stateLabel(job.state)}
                  </Badge>
                </div>
                <p className="font-mono break-all text-muted-foreground">
                  {job.args}
                </p>
                <p>
                  {copy.operations.created}: {formatDateTime(job.createdAt)} ·{" "}
                  {copy.operations.attempts}: {job.attempt}/{job.maxAttempts}
                  {job.finalizedAt
                    ? ` · ${copy.operations.finished}: ${formatDateTime(job.finalizedAt)}`
                    : ""}
                </p>
                {job.lastError ? (
                  <p className="break-words text-destructive">
                    {job.lastError}
                  </p>
                ) : null}
              </div>
              {retryableJobStates.has(job.state) ? (
                <Button
                  size="sm"
                  variant="outline"
                  onClick={() =>
                    setAction({ type: "retry", id: job.id, kind: job.kind })
                  }
                  disabled={isMutating}
                  aria-label={`${copy.operations.retry} #${String(job.id)}`}
                >
                  <RotateCcw data-icon="inline-start" />
                  {copy.operations.retry}
                </Button>
              ) : null}
            </div>
          ))}
          {!jobsQuery.isLoading && !jobsQuery.isError && jobs.length === 0 ? (
            <p className="p-3 text-sm text-muted-foreground">
              {copy.operations.noJobs}
            </p>
          ) : null}
        </div>
        {jobsQuery.hasNextPage ? (
          <Button
            size="sm"
            variant="outline"
            onClick={() => void jobsQuery.fetchNextPage()}
            disabled={jobsQuery.isFetchingNextPage}
          >
            {copy.operations.loadMore}
          </Button>
        ) : null}
      </section>

      <section className="space-y-2" aria-labelledby="cron-jobs-heading">
        <h4 id="cron-jobs-heading" className="font-medium">
          {copy.operations.scheduledJobs}
        </h4>
        {cronQuery.isLoading ? <LoadingTable rows={4} /> : null}
        {!cronQuery.isLoading && !cronQuery.isError && cronJobs.length === 0 ? (
          <p className="text-sm text-muted-foreground">
            {copy.operations.noJobs}
          </p>
        ) : null}
        <Accordion type="multiple">
          {cronJobs.map((job) => (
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
            size="icon-sm"
            variant="destructive"
            aria-label={copy.common.delete}
            onClick={() => {
              if (confirm(copy.exports.deleteConfirm))
                deleteUnloadMutation.mutate(row.original.id);
            }}
            disabled={deleteUnloadMutation.isPending}
          >
            <Trash2 />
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
            size="icon-sm"
            variant="destructive"
            aria-label={copy.common.delete}
            onClick={() => {
              if (confirm(copy.exports.deleteConfirm))
                deleteReportMutation.mutate(row.original.id);
            }}
            disabled={deleteReportMutation.isPending}
          >
            <Trash2 />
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
          <Page.SectionHeading>{copy.exports.unloads}</Page.SectionHeading>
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
          <Page.SectionHeading>{copy.exports.reports}</Page.SectionHeading>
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
