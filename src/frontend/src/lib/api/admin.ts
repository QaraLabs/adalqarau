import { AdminService } from "@proto/admin/v1/admin_pb";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { createServerFn, useServerFn } from "@tanstack/react-start";
import { toast } from "sonner";
import { m } from "@/paraglide/messages.js";
import { getErrorMessage } from "./errors";
import { privateKey } from "./query-keys";
import { createGoClient } from "./transport";

export const getAdminUnloadsFn = createServerFn({ method: "GET" }).handler(
  async () => {
    const client = createGoClient(AdminService);
    return client.getUnloads({ pagination: { page: 1, limit: 100 } });
  },
);

export function useAdminUnloads() {
  const getAdminUnloads = useServerFn(getAdminUnloadsFn);
  return useQuery({
    queryKey: privateKey("admin", "unloads"),
    queryFn: () => getAdminUnloads(),
  });
}

export const getAdminCompanyReportsFn = createServerFn({
  method: "GET",
}).handler(async () => {
  const client = createGoClient(AdminService);
  return client.getCompanyReports({ pagination: { page: 1, limit: 100 } });
});

export function useAdminCompanyReports() {
  const getAdminCompanyReports = useServerFn(getAdminCompanyReportsFn);
  return useQuery({
    queryKey: privateKey("admin", "company-reports"),
    queryFn: () => getAdminCompanyReports(),
  });
}

export const deleteUnloadFn = createServerFn({ method: "POST" })
  .inputValidator((data: { id: bigint }) => data)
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
  .inputValidator((data: { id: bigint }) => data)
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

export const listScheduledRunsFn = createServerFn({ method: "GET" }).handler(
  async () => {
    const client = createGoClient(AdminService);
    return client.listScheduledRuns({
      pagination: { page: 1, limit: 100 },
    });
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
  .inputValidator((data: { id: bigint }) => data)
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
      toast.success(m.admin_operations_retry_success());
    },
    onError: (error) => toast.error(getErrorMessage(error)),
  });
}
