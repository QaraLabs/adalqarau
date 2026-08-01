import type { Request as UnloadRequest } from "@proto/unload_excel/v1/unload_excel_pb";
import {
  Indicator,
  UnloadExcelService,
} from "@proto/unload_excel/v1/unload_excel_pb";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useNavigate } from "@tanstack/react-router";
import { createServerFn, useServerFn } from "@tanstack/react-start";
import { toast } from "sonner";
import { m } from "@/paraglide/messages.js";
import type {
  CommonFiltersInput,
  PaginationInput,
  SortCriteriaInput,
} from "./proto";
import { getErrorMessage } from "./errors";
import { privateKey } from "./query-keys";
import { createGoClient } from "./transport";

export { Indicator };
export type { UnloadRequest };
export type UnloadRequestInput = {
  isFetchAll?: boolean;
  commonFilters?: CommonFiltersInput;
  sort?: SortCriteriaInput;
  pagination?: PaginationInput;
  truCode?: string;
  participantCount?: number;
  participantBins?: string[];
  minRiskScore?: number;
  maxRiskScore?: number;
  deviationType?: number;
  minDeviation?: number;
  maxDeviation?: number;
  minimumJointTenderCount?: number;
};
export type CreateUnloadParams = {
  indicator: Indicator;
  author: string;
  request: UnloadRequestInput;
};

export const getUnloadListFn = createServerFn({ method: "POST" })
  .inputValidator((data: { login: string }) => data)
  .handler(async ({ data }) => {
    const client = createGoClient(UnloadExcelService);
    return client.getUnloadList(data);
  });

export function useUnloadList(
  login: string,
  pollWhileActive = false,
  enabled = true,
) {
  const getUnloadList = useServerFn(getUnloadListFn);
  return useQuery({
    queryKey: privateKey("unloads", login),
    queryFn: () => getUnloadList({ data: { login } }),
    enabled: enabled && !!login,
    refetchInterval: (query) =>
      pollWhileActive &&
      query.state.data?.unloads.some((u) => u.status === 1 || u.status === 2)
        ? 3_000
        : false,
    staleTime: 30_000,
  });
}

export const createUnloadFn = createServerFn({ method: "POST" })
  .inputValidator((data: CreateUnloadParams) => data)
  .handler(async ({ data }) => {
    const client = createGoClient(UnloadExcelService);
    return client.createUnload({
      ...data,
    });
  });

export function useCreateUnload(opts?: { onSuccess?: () => void }) {
  const qc = useQueryClient();
  const navigate = useNavigate();
  const createUnload = useServerFn(createUnloadFn);
  return useMutation({
    mutationFn: (params: CreateUnloadParams) => createUnload({ data: params }),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: privateKey("unloads") });
      qc.invalidateQueries({ queryKey: privateKey("admin", "unloads") });
      opts?.onSuccess?.();
      toast.success(m.toast_unload_created(), {
        action: {
          label: m.common_go(),
          onClick: () => void navigate({ to: "/unloads" }),
        },
      });
    },
    onError: (error) => toast.error(getErrorMessage(error)),
  });
}

export const cancelUnloadFn = createServerFn({ method: "POST" })
  .inputValidator((data: { unloadId: bigint }) => data)
  .handler(async ({ data }) => {
    const client = createGoClient(UnloadExcelService);
    return client.cancelUnload(data);
  });

export function useCancelUnload() {
  const qc = useQueryClient();
  const cancelUnload = useServerFn(cancelUnloadFn);
  return useMutation({
    mutationFn: (unloadId: bigint) => cancelUnload({ data: { unloadId } }),
    onSuccess: () => {
      toast.success(m.toast_unload_cancelled());
      qc.invalidateQueries({ queryKey: privateKey("unloads") });
      qc.invalidateQueries({ queryKey: privateKey("admin", "unloads") });
    },
    onError: (error) => toast.error(getErrorMessage(error)),
  });
}

export const downloadUnloadFn = createServerFn({ method: "POST" })
  .inputValidator((data: { unloadId: bigint }) => data)
  .handler(async ({ data }) => {
    const client = createGoClient(UnloadExcelService);
    return client.downloadUnload(data);
  });

export function useDownloadUnload() {
  const downloadUnload = useServerFn(downloadUnloadFn);
  return useMutation({
    mutationFn: (unloadId: bigint) => downloadUnload({ data: { unloadId } }),
    onSuccess: (res) => window.open(res.url, "_blank"),
    onError: (error) => toast.error(getErrorMessage(error)),
  });
}
