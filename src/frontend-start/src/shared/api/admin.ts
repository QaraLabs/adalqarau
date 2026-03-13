import { createClient } from "@connectrpc/connect";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { toast } from "sonner";
import { AcceleratedPaymentsService } from "@/gen/accelerated_payments/v1/accelerated_payments_pb";
import { AdminService } from "@/gen/admin/v1/admin_pb";
import type { RefreshTarget, UserAction } from "@/gen/admin/v1/admin_pb";
import { AnomalousPricesService } from "@/gen/anomalous_prices/v1/anomalous_prices_pb";
import { ContractFragmentationService } from "@/gen/contract_fragmentation/v1/contract_fragmentation_pb";
import { ContractSumIncreaseService } from "@/gen/contract_sum_increase/v1/contract_sum_increase_pb";
import { JointBiddersService } from "@/gen/joint_bidders/v1/joint_bidders_pb";
import { MinimalDumpingService } from "@/gen/minimal_dumping/v1/minimal_dumping_pb";
import { PartnershipIntensityService } from "@/gen/partnership_intensity/v1/partnership_intensity_pb";
import { IndicatorStatus, SortIndicator } from "@/gen/shared/v1/shared_pb";
import { SuperDumpingService } from "@/gen/super_dumping/v1/super_dumping_pb";
import { getErrorMessage } from "./errors";
import { privateKey } from "./query-keys";
import { transport } from "./transport";

const client = createClient(AdminService, transport);

export { IndicatorStatus, SortIndicator };
export type { RefreshTarget, UserAction };

export function useTableStats() {
  return useQuery({
    queryKey: privateKey("admin", "table-stats"),
    queryFn: () => client.getTableStats({}),
  });
}

export function useRecentUserActions(req?: { page?: number; login?: string }) {
  const page = req?.page ?? 1;
  const login = req?.login ?? "";
  return useQuery({
    queryKey: privateKey("admin", "user-actions", page, login),
    queryFn: () =>
      client.getRecentUserActions({ pagination: { page, limit: 10 }, login }),
    placeholderData: (prev) => prev,
  });
}

export function useAdminUpdateIndicatorStatus() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: async (vars: {
      indicator: SortIndicator;
      id: bigint;
      status: number;
      reason?: string;
      assignedTo?: string;
    }) => {
      const { indicator, id, status, reason, assignedTo } = vars;
      const args = { id, status, reason, assignedTo };
      switch (indicator) {
        case SortIndicator.CONTRACT_SUM_INCREASE:
          return createClient(
            ContractSumIncreaseService,
            transport,
          ).updateContractSumIncrease(args);
        case SortIndicator.SUPER_DUMPING:
          return createClient(
            SuperDumpingService,
            transport,
          ).updateSuperDumping(args);
        case SortIndicator.MINIMAL_DUMPING:
          return createClient(
            MinimalDumpingService,
            transport,
          ).updateMinimalDumping(args);
        case SortIndicator.ACCELERATED_PAYMENTS:
          return createClient(
            AcceleratedPaymentsService,
            transport,
          ).updateAcceleratedPayment(args);
        case SortIndicator.PARTNERSHIP_INTENSITY:
          return createClient(
            PartnershipIntensityService,
            transport,
          ).updatePartnershipIntensity(args);
        case SortIndicator.JOINT_BIDDERS:
          return createClient(JointBiddersService, transport).updateJointBidder(
            args,
          );
        case SortIndicator.ANOMALOUS_PRICES:
          return createClient(
            AnomalousPricesService,
            transport,
          ).updateAnomalousPrice(args);
        case SortIndicator.CONTRACT_FRAGMENTATION:
          return createClient(
            ContractFragmentationService,
            transport,
          ).updateContractFragmentation(args);
        default:
          throw new Error("Неподдерживаемый тип индикатора");
      }
    },
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: privateKey("admin", "user-actions") });
      toast.success("Статус обновлён");
    },
    onError: (error) => toast.error(getErrorMessage(error)),
  });
}

export function useRefreshStatuses() {
  return useQuery({
    queryKey: privateKey("admin", "refresh-statuses"),
    queryFn: () => client.getRefreshStatuses({}),
    refetchInterval: 5000,
  });
}

export function useTriggerRefresh() {
  return useMutation({
    mutationFn: (target: RefreshTarget) => client.triggerRefresh({ target }),
    onSuccess: () => toast.success("Обновление запущено"),
    onError: (error) => toast.error(getErrorMessage(error)),
  });
}

export function useAdminUnloads() {
  return useQuery({
    queryKey: privateKey("admin", "unloads"),
    queryFn: () => client.getUnloads({ pagination: { page: 1, limit: 100 } }),
  });
}

export function useAdminCompanyReports() {
  return useQuery({
    queryKey: privateKey("admin", "company-reports"),
    queryFn: () =>
      client.getCompanyReports({ pagination: { page: 1, limit: 100 } }),
  });
}

export function useDeleteUnload() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (id: bigint) => client.deleteUnload({ id }),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: privateKey("admin", "unloads") });
      qc.invalidateQueries({ queryKey: privateKey("unloads") });
      toast.success("Выгрузка удалена");
    },
    onError: (error) => toast.error(getErrorMessage(error)),
  });
}

export function useDeleteCompanyReport() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (id: bigint) => client.deleteCompanyReport({ id }),
    onSuccess: () => {
      qc.invalidateQueries({
        queryKey: privateKey("admin", "company-reports"),
      });
      qc.invalidateQueries({ queryKey: privateKey("my-company-reports") });
      toast.success("Отчёт удалён");
    },
    onError: (error) => toast.error(getErrorMessage(error)),
  });
}

export function useClearAllExports() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: () => client.clearAllExports({}),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: privateKey("admin", "unloads") });
      qc.invalidateQueries({
        queryKey: privateKey("admin", "company-reports"),
      });
      qc.invalidateQueries({ queryKey: privateKey("unloads") });
      qc.invalidateQueries({ queryKey: privateKey("my-company-reports") });
      toast.success("Все экспорты удалены");
    },
    onError: (error) => toast.error(getErrorMessage(error)),
  });
}
