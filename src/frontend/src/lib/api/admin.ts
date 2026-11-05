import { AdminService } from "@proto/admin/v1/admin_pb";
import {
  useInfiniteQuery,
  useMutation,
  useQuery,
  useQueryClient,
} from "@tanstack/react-query";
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
      void queryClient.invalidateQueries({
        queryKey: privateKey("admin", "cron-jobs"),
      });
      void queryClient.invalidateQueries({
        queryKey: privateKey("admin", "jobs"),
      });
      toast.success(m.admin_operations_run_success());
    },
    onError: (error) => toast.error(getErrorMessage(error)),
  });
}

// Background job states as River records them.
export const jobStates = [
  "available",
  "scheduled",
  "pending",
  "running",
  "retryable",
  "completed",
  "cancelled",
  "discarded",
] as const;
export type JobState = (typeof jobStates)[number];

export const listJobsFn = createServerFn({ method: "GET" })
  .validator(
    z.object({
      state: z.enum(jobStates).optional(),
      cursor: z.string().optional(),
    }),
  )
  .handler(async ({ data }) => {
    const client = createGoClient(AdminService);
    return client.listJobs({ ...data, limit: 50 });
  });

export function useJobs(state?: JobState) {
  const listJobs = useServerFn(listJobsFn);
  return useInfiniteQuery({
    queryKey: privateKey("admin", "jobs", state ?? "all"),
    queryFn: ({ pageParam }) =>
      listJobs({ data: { state, cursor: pageParam || undefined } }),
    initialPageParam: "",
    getNextPageParam: (lastPage) => lastPage.nextCursor || undefined,
    refetchInterval: 30_000,
  });
}

export const retryJobFn = createServerFn({ method: "POST" })
  .validator(z.object({ id: positiveBigIntSchema }))
  .handler(async ({ data }) => {
    const client = createGoClient(AdminService);
    return client.retryJob(data);
  });

export function useRetryJob() {
  const queryClient = useQueryClient();
  const retryJob = useServerFn(retryJobFn);
  return useMutation({
    mutationFn: (id: bigint) => retryJob({ data: { id } }),
    onSuccess: () => {
      void queryClient.invalidateQueries({
        queryKey: privateKey("admin", "jobs"),
      });
      void queryClient.invalidateQueries({
        queryKey: privateKey("admin", "cron-jobs"),
      });
      toast.success(m.admin_operations_retry_success());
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
        queryKey: privateKey("admin", "jobs"),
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
