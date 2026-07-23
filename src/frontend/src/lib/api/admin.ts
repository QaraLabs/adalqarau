import type { UserAction } from "@proto/admin/v1/admin_pb";
import { AcceleratedPaymentsService } from "@proto/accelerated_payments/v1/accelerated_payments_pb";
import { AdminService, JointBidderArity } from "@proto/admin/v1/admin_pb";
import { AnomalousPricesService } from "@proto/anomalous_prices/v1/anomalous_prices_pb";
import { ContractFragmentationService } from "@proto/contract_fragmentation/v1/contract_fragmentation_pb";
import { ContractSumIncreaseService } from "@proto/contract_sum_increase/v1/contract_sum_increase_pb";
import { JointBiddersService } from "@proto/joint_bidders/v1/joint_bidders_pb";
import { MinimalDumpingService } from "@proto/minimal_dumping/v1/minimal_dumping_pb";
import { PartnershipIntensityService } from "@proto/partnership_intensity/v1/partnership_intensity_pb";
import { IndicatorStatus, SortIndicator } from "@proto/shared/v1/shared_pb";
import { SuperDumpingService } from "@proto/super_dumping/v1/super_dumping_pb";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { createServerFn, useServerFn } from "@tanstack/react-start";
import { toast } from "sonner";
import { m } from "@/paraglide/messages.js";
import { getErrorMessage } from "./errors";
import { privateKey } from "./query-keys";
import { createGoClient } from "./transport";

export { IndicatorStatus, SortIndicator };
export type { UserAction };

export const getRecentUserActionsFn = createServerFn({ method: "POST" })
  .inputValidator((data: { page: number; login: string }) => data)
  .handler(async ({ data }) => {
    const client = createGoClient(AdminService);
    return client.getRecentUserActions({
      pagination: { page: data.page, limit: 10 },
      login: data.login,
    });
  });

export function useRecentUserActions(req?: { page?: number; login?: string }) {
  const page = req?.page ?? 1;
  const login = req?.login ?? "";
  const getRecentUserActions = useServerFn(getRecentUserActionsFn);
  return useQuery({
    queryKey: privateKey("admin", "user-actions", page, login),
    queryFn: () => getRecentUserActions({ data: { page, login } }),
    placeholderData: (prev) => prev,
  });
}

type UpdateIndicatorStatusInput = {
  indicator: SortIndicator;
  id: bigint;
  status: number;
  reason?: string;
  assignedTo?: string;
  jointBidderArity?: JointBidderArity;
};

export const updateIndicatorStatusFn = createServerFn({ method: "POST" })
  .inputValidator((data: UpdateIndicatorStatusInput) => data)
  .handler(async ({ data }) => {
    const { indicator, id, status, reason, assignedTo, jointBidderArity } =
      data;
    const args = { id, status, reason, assignedTo };
    switch (indicator) {
      case SortIndicator.CONTRACT_SUM_INCREASE:
        return createGoClient(
          ContractSumIncreaseService,
        ).updateContractSumIncrease(args);
      case SortIndicator.SUPER_DUMPING:
        return createGoClient(SuperDumpingService).updateSuperDumping(args);
      case SortIndicator.MINIMAL_DUMPING:
        return createGoClient(MinimalDumpingService).updateMinimalDumping(args);
      case SortIndicator.ACCELERATED_PAYMENTS:
        return createGoClient(
          AcceleratedPaymentsService,
        ).updateAcceleratedPayment(args);
      case SortIndicator.PARTNERSHIP_INTENSITY:
        return createGoClient(
          PartnershipIntensityService,
        ).updatePartnershipIntensity(args);
      case SortIndicator.JOINT_BIDDERS:
        if (
          jointBidderArity !== JointBidderArity.PAIR &&
          jointBidderArity !== JointBidderArity.TRIPLE
        ) {
          throw new Error(m.toast_unsupported_indicator_type());
        }
        return createGoClient(JointBiddersService).updateJointBidder({
          ...args,
          participantCount: jointBidderArity,
        });
      case SortIndicator.ANOMALOUS_PRICES:
        return createGoClient(AnomalousPricesService).updateAnomalousPrice(
          args,
        );
      case SortIndicator.CONTRACT_FRAGMENTATION:
        return createGoClient(
          ContractFragmentationService,
        ).updateContractFragmentation(args);
      default:
        throw new Error(m.toast_unsupported_indicator_type());
    }
  });

export function useAdminUpdateIndicatorStatus() {
  const qc = useQueryClient();
  const updateIndicatorStatus = useServerFn(updateIndicatorStatusFn);
  return useMutation({
    mutationFn: (vars: UpdateIndicatorStatusInput) =>
      updateIndicatorStatus({ data: vars }),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: privateKey("admin", "user-actions") });
      qc.invalidateQueries({ queryKey: privateKey("home") });
      qc.invalidateQueries({ queryKey: privateKey("viz") });
      toast.success(m.toast_status_updated());
    },
    onError: (error) => toast.error(getErrorMessage(error)),
  });
}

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
