import type {
  Request as UnloadRequest,
  UnloadInfo,
} from "@proto/unload_excel/v1/unload_excel_pb";
import { DeviationType } from "@proto/indicators/v1/anomalous_prices_pb";
import {
  Indicator,
  UnloadExcelService,
} from "@proto/unload_excel/v1/unload_excel_pb";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useNavigate } from "@tanstack/react-router";
import { createServerFn, useServerFn } from "@tanstack/react-start";
import { toast } from "sonner";
import { z } from "zod";
import type { RiskBand } from "@/lib/risk-band";
import { RISK_BANDS } from "@/lib/risk-band";
import { m } from "@/paraglide/messages.js";
import type {
  CommonFiltersInput,
  PaginationInput,
  SortCriteriaInput,
} from "./proto";
import { getErrorMessage } from "./errors";
import { privateKey } from "./query-keys";
import { createGoClient } from "./transport";
import {
  binSchema,
  boundedTextSchema,
  commonFiltersSchema,
  numericEnumSchema,
  paginationSchema,
  percentageSchema,
  positiveBigIntSchema,
  positiveIntegerSchema,
  sortCriteriaSchema,
} from "./validation";

export { Indicator };
export type { UnloadRequest };
export type UnloadRequestInput = {
  isFetchAll?: boolean;
  commonFilters?: CommonFiltersInput;
  sort?: SortCriteriaInput;
  pagination?: PaginationInput;
  truCode?: string;
  exactId?: bigint;
  participantCount?: number;
  participantBins?: string[];
  minRiskScore?: number;
  maxRiskScore?: number;
  minDeviation?: number;
  maxDeviation?: number;
  minimumJointTenderCount?: number;
  suspiciousUpdatedFrom?: string;
  suspiciousUpdatedThrough?: string;
  suspiciousContractStatusIds?: bigint[];
  suspiciousPriorityLevel?: RiskBand;
};
export type CreateUnloadParams = {
  indicator: Indicator;
  author: string;
  request: UnloadRequestInput;
};

const unloadRequestSchema: z.ZodType<UnloadRequestInput> = z.object({
  isFetchAll: z.boolean().optional(),
  commonFilters: commonFiltersSchema.optional(),
  sort: sortCriteriaSchema.optional(),
  pagination: paginationSchema.optional(),
  truCode: boundedTextSchema.optional(),
  exactId: positiveBigIntSchema.optional(),
  participantCount: positiveIntegerSchema.max(10).optional(),
  participantBins: z.array(binSchema).max(10).optional(),
  minRiskScore: percentageSchema.optional(),
  maxRiskScore: percentageSchema.optional(),
  minDeviation: z.number().finite().optional(),
  maxDeviation: z.number().finite().optional(),
  minimumJointTenderCount: positiveIntegerSchema.optional(),
  suspiciousUpdatedFrom: z.string().date().optional(),
  suspiciousUpdatedThrough: z.string().date().optional(),
  suspiciousContractStatusIds: z.array(z.bigint().positive()).optional(),
  suspiciousPriorityLevel: z.enum(RISK_BANDS).optional(),
});

const createUnloadParamsSchema: z.ZodType<CreateUnloadParams> = z.object({
  indicator: numericEnumSchema<Indicator>(Indicator),
  author: z.string().trim().min(1).max(500),
  request: unloadRequestSchema,
});

/**
 * Whether the same export can still be made. Low prices were listed until
 * backend 3.0.7. An export of them asked again without its direction would
 * return high prices, and with it nothing.
 */
export function isUnloadRepeatable(unload: UnloadInfo): boolean {
  return unload.request?.deviationType !== DeviationType.UNDERPRICED;
}

export function buildRepeatUnloadParams(
  unload: UnloadInfo,
  author: string,
): CreateUnloadParams {
  const request = unload.request;
  const pagination = request?.pagination;
  return createUnloadParamsSchema.parse({
    indicator: unload.indicator,
    author,
    request: {
      isFetchAll: request?.isFetchAll ?? true,
      commonFilters: request?.commonFilters,
      sort: request?.sort,
      pagination:
        pagination && pagination.page > 0 && pagination.limit > 0
          ? pagination
          : undefined,
      truCode: request?.truCode,
      exactId:
        request?.exactId && request.exactId > 0n ? request.exactId : undefined,
      participantCount:
        request && request.participantCount > 0
          ? request.participantCount
          : undefined,
      participantBins: request?.participantBins,
      minRiskScore: request?.minRiskScore,
      maxRiskScore: request?.maxRiskScore,
      minDeviation: request?.minDeviation,
      maxDeviation: request?.maxDeviation,
      minimumJointTenderCount:
        request && request.minimumJointTenderCount > 0
          ? request.minimumJointTenderCount
          : undefined,
      suspiciousUpdatedFrom: request?.suspiciousUpdatedFrom,
      suspiciousUpdatedThrough: request?.suspiciousUpdatedThrough,
      suspiciousContractStatusIds: request?.suspiciousContractStatusIds,
      suspiciousPriorityLevel: request?.suspiciousPriorityLevel,
    },
  });
}

export const getUnloadListFn = createServerFn({ method: "POST" })
  .validator(z.object({ login: z.string().trim().min(1).max(500) }))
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
  .validator(createUnloadParamsSchema)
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
  .validator(z.object({ unloadId: positiveBigIntSchema }))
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
  .validator(z.object({ unloadId: positiveBigIntSchema }))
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
