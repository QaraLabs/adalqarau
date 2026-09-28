import { AdminService } from "@proto/admin/v1/admin_pb";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { createServerFn, useServerFn } from "@tanstack/react-start";
import { toast } from "sonner";
import { z } from "zod";
import { m } from "@/paraglide/messages.js";
import { getErrorMessage } from "./errors";
import { privateKey } from "./query-keys";
import { createGoClient } from "./transport";
import {
  nonEmptyTextSchema,
  paginationSchema,
  positiveBigIntSchema,
} from "./validation";

export const getAdminUnloadsFn = createServerFn({ method: "GET" })
  .validator(paginationSchema)
  .handler(async ({ data }) => {
    const client = createGoClient(AdminService);
    return client.getUnloads({ pagination: data });
  });

export function useAdminUnloads(page: number) {
  const getAdminUnloads = useServerFn(getAdminUnloadsFn);
  return useQuery({
    queryKey: privateKey("admin", "unloads", page),
    queryFn: () => getAdminUnloads({ data: { page, limit: 100 } }),
  });
}

export const getAdminCompanyReportsFn = createServerFn({ method: "GET" })
  .validator(paginationSchema)
  .handler(async ({ data }) => {
    const client = createGoClient(AdminService);
    return client.getCompanyReports({ pagination: data });
  });

export function useAdminCompanyReports(page: number) {
  const getAdminCompanyReports = useServerFn(getAdminCompanyReportsFn);
  return useQuery({
    queryKey: privateKey("admin", "company-reports", page),
    queryFn: () => getAdminCompanyReports({ data: { page, limit: 100 } }),
  });
}

export const deleteUnloadFn = createServerFn({ method: "POST" })
  .validator(z.object({ id: positiveBigIntSchema }))
  .handler(async ({ data }) => {
    const client = createGoClient(AdminService);
    return client.deleteUnload(data);
  });

export function useDeleteUnload() {
  const qc = useQueryClient();
  const deleteUnload = useServerFn(deleteUnloadFn);
  return useMutation({
    mutationFn: (id: bigint) => deleteUnload({ data: { id } }),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: privateKey("admin", "unloads") });
      qc.invalidateQueries({ queryKey: privateKey("unloads") });
      toast.success(m.toast_unload_deleted());
    },
    onError: (error) => toast.error(getErrorMessage(error)),
  });
}

export const deleteCompanyReportFn = createServerFn({ method: "POST" })
  .validator(z.object({ id: positiveBigIntSchema }))
  .handler(async ({ data }) => {
    const client = createGoClient(AdminService);
    return client.deleteCompanyReport(data);
  });

export function useDeleteCompanyReport() {
  const qc = useQueryClient();
  const deleteCompanyReport = useServerFn(deleteCompanyReportFn);
  return useMutation({
    mutationFn: (id: bigint) => deleteCompanyReport({ data: { id } }),
    onSuccess: () => {
      qc.invalidateQueries({
        queryKey: privateKey("admin", "company-reports"),
      });
      qc.invalidateQueries({ queryKey: privateKey("my-company-reports") });
      toast.success(m.toast_report_deleted());
    },
    onError: (error) => toast.error(getErrorMessage(error)),
  });
}

export const clearAllExportsFn = createServerFn({ method: "POST" }).handler(
  async () => {
    const client = createGoClient(AdminService);
    return client.clearAllExports({});
  },
);

export function useClearAllExports() {
  const qc = useQueryClient();
  const clearAllExports = useServerFn(clearAllExportsFn);
  return useMutation({
    mutationFn: () => clearAllExports(),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: privateKey("admin", "unloads") });
      qc.invalidateQueries({
        queryKey: privateKey("admin", "company-reports"),
      });
      qc.invalidateQueries({ queryKey: privateKey("unloads") });
      qc.invalidateQueries({ queryKey: privateKey("my-company-reports") });
      toast.success(m.toast_all_exports_deleted());
    },
    onError: (error) => toast.error(getErrorMessage(error)),
  });
}

export const listCronJobsFn = createServerFn({ method: "GET" }).handler(
  async () => {
    const client = createGoClient(AdminService);
    return client.listCronJobs({});
  },
);

export function useCronJobs() {
  const listCronJobs = useServerFn(listCronJobsFn);
  return useQuery({
    queryKey: privateKey("admin", "cron-jobs"),
    queryFn: () => listCronJobs(),
    refetchInterval: 30_000,
  });
}

export const runCronJobFn = createServerFn({ method: "POST" })
  .validator(z.object({ jobName: nonEmptyTextSchema }))
  .handler(async ({ data }) => {
    const client = createGoClient(AdminService);
    return client.runCronJob(data);
  });

export function useRunCronJob() {
  const queryClient = useQueryClient();
  const runCronJob = useServerFn(runCronJobFn);
  return useMutation({
    mutationFn: (jobName: string) => runCronJob({ data: { jobName } }),
    onSuccess: () => {
      queryClient.invalidateQueries({
        queryKey: privateKey("admin", "cron-jobs"),
      });
      toast.success(m.admin_operations_run_success());
    },
    onError: (error) => toast.error(getErrorMessage(error)),
  });
}

export const listSyncRunsFn = createServerFn({ method: "GET" }).handler(
  async () => {
    const client = createGoClient(AdminService);
    return client.listSyncRuns({ pagination: { page: 1, limit: 20 } });
  },
);

export function useSyncRuns() {
  const listSyncRuns = useServerFn(listSyncRunsFn);
  return useQuery({
    queryKey: privateKey("admin", "sync-runs"),
    queryFn: () => listSyncRuns(),
    refetchInterval: 30_000,
  });
}

export const listDeadLetterSyncTasksFn = createServerFn({
  method: "GET",
})
  .validator(paginationSchema)
  .handler(async ({ data }) => {
    const client = createGoClient(AdminService);
    return client.listSyncTasks({
      pagination: data,
      status: "error",
    });
  });

export function useDeadLetterSyncTasks(page: number) {
  const listDeadLetterSyncTasks = useServerFn(listDeadLetterSyncTasksFn);
  return useQuery({
    queryKey: privateKey("admin", "sync-tasks", "error", page),
    queryFn: () => listDeadLetterSyncTasks({ data: { page, limit: 100 } }),
    refetchInterval: 30_000,
  });
}

export const retryDeadLetterSyncTasksFn = createServerFn({ method: "POST" })
  .validator(
    z.object({ taskIds: z.array(positiveBigIntSchema).min(1).max(100) }),
  )
  .handler(async ({ data }) => {
    const client = createGoClient(AdminService);
    return client.retryDeadLetterSyncTasks(data);
  });

export function useRetryDeadLetterSyncTasks() {
  const queryClient = useQueryClient();
  const retryDeadLetterSyncTasks = useServerFn(retryDeadLetterSyncTasksFn);
  return useMutation({
    mutationFn: (taskIds: bigint[]) =>
      retryDeadLetterSyncTasks({ data: { taskIds } }),
    onSuccess: ({ retriedCount }) => {
      queryClient.invalidateQueries({
        queryKey: privateKey("admin", "sync-runs"),
      });
      queryClient.invalidateQueries({
        queryKey: privateKey("admin", "sync-tasks"),
      });
      if (retriedCount > 0n)
        toast.success(
          m.admin_operations_retry_tasks_success({
            count: Number(retriedCount),
          }),
        );
      else toast.error(m.admin_operations_retry_none());
    },
    onError: (error) => toast.error(getErrorMessage(error)),
  });
}

export const setSyncPipelinePausedFn = createServerFn({ method: "POST" })
  .validator(z.object({ paused: z.boolean() }))
  .handler(async ({ data }) => {
    const client = createGoClient(AdminService);
    return client.setSyncPipelinePaused(data);
  });

export function useSetSyncPipelinePaused() {
  const queryClient = useQueryClient();
  const setSyncPipelinePaused = useServerFn(setSyncPipelinePausedFn);
  return useMutation({
    mutationFn: (paused: boolean) =>
      setSyncPipelinePaused({ data: { paused } }),
    onSuccess: ({ paused }) => {
      void queryClient.invalidateQueries({
        queryKey: privateKey("admin", "sync-runs"),
      });
      toast.success(
        paused
          ? m.admin_operations_pipeline_paused()
          : m.admin_operations_pipeline_resumed(),
      );
    },
    onError: (error) => toast.error(getErrorMessage(error)),
  });
}

export const listScheduledRunsFn = createServerFn({ method: "GET" }).handler(
  async () => {
    const client = createGoClient(AdminService);
    return client.listScheduledRuns({ pagination: { page: 1, limit: 100 } });
  },
);

export function useScheduledRuns() {
  const listScheduledRuns = useServerFn(listScheduledRunsFn);
  return useQuery({
    queryKey: privateKey("admin", "scheduled-runs"),
    queryFn: () => listScheduledRuns(),
    refetchInterval: 30_000,
  });
}

export const retryScheduledRunFn = createServerFn({ method: "POST" })
  .validator(z.object({ id: positiveBigIntSchema }))
  .handler(async ({ data }) => {
    const client = createGoClient(AdminService);
    return client.retryScheduledRun(data);
  });

export function useRetryScheduledRun() {
  const queryClient = useQueryClient();
  const retryScheduledRun = useServerFn(retryScheduledRunFn);
  return useMutation({
    mutationFn: (id: bigint) => retryScheduledRun({ data: { id } }),
    onSuccess: () => {
      queryClient.invalidateQueries({
        queryKey: privateKey("admin", "scheduled-runs"),
      });
      queryClient.invalidateQueries({
        queryKey: privateKey("admin", "cron-jobs"),
      });
      toast.success(m.admin_operations_retry_success());
    },
    onError: (error) => toast.error(getErrorMessage(error)),
  });
}
