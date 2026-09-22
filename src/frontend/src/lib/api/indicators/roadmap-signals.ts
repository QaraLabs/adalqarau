import type { RoadmapSignal } from "@proto/shared/v1/shared_pb";
import { AnomalousPrepaymentService } from "@proto/indicators/v1/anomalous_prepayment_pb";
import { DirectAwardConcentrationService } from "@proto/indicators/v1/direct_award_concentration_pb";
import { MultiSupplierFragmentationService } from "@proto/indicators/v1/multi_supplier_fragmentation_pb";
import { PaymentWithoutActService } from "@proto/indicators/v1/payment_without_act_pb";
import { RepeatedNeedService } from "@proto/indicators/v1/repeated_need_pb";
import { SharedSupplierContactsService } from "@proto/indicators/v1/shared_supplier_contacts_pb";
import { useQuery } from "@tanstack/react-query";
import { createServerFn, useServerFn } from "@tanstack/react-start";
import { z } from "zod";
import type {
  CommonFiltersInput,
  PaginationInput,
  SortOrder,
} from "@/lib/api/proto";
import { privateKey } from "@/lib/api/query-keys";
import { createGoClient } from "@/lib/api/transport";

export const ROADMAP_INDICATORS = [
  "direct_award_concentration",
  "repeated_need",
  "multi_supplier_fragmentation",
  "payment_without_act",
  "shared_supplier_contacts",
  "anomalous_prepayment",
] as const;

export type RoadmapIndicator = (typeof ROADMAP_INDICATORS)[number];
export type RoadmapSignalsInput = {
  indicator: RoadmapIndicator;
  pagination: PaginationInput;
  commonFilters?: CommonFiltersInput;
  sortField?: string;
  sortOrder?: SortOrder;
  truCode?: string;
};

export type { RoadmapSignal };

const roadmapIndicatorSchema = z.enum(ROADMAP_INDICATORS);

export const listRoadmapSignalsFn = createServerFn({ method: "POST" })
  .validator((data: RoadmapSignalsInput) => data)
  .handler(async ({ data }) => {
    const { indicator, ...request } = data;
    switch (indicator) {
      case "direct_award_concentration":
        return createGoClient(
          DirectAwardConcentrationService,
        ).listDirectAwardConcentrations(request);
      case "repeated_need":
        return createGoClient(RepeatedNeedService).listRepeatedNeeds(request);
      case "multi_supplier_fragmentation":
        return createGoClient(
          MultiSupplierFragmentationService,
        ).listMultiSupplierFragmentations(request);
      case "payment_without_act":
        return createGoClient(PaymentWithoutActService).listPaymentsWithoutAct(
          request,
        );
      case "shared_supplier_contacts":
        return createGoClient(
          SharedSupplierContactsService,
        ).listSharedSupplierContacts(request);
      case "anomalous_prepayment":
        return createGoClient(
          AnomalousPrepaymentService,
        ).listAnomalousPrepayments(request);
    }
  });

export const getRoadmapFilterOptionsFn = createServerFn({ method: "GET" })
  .validator(roadmapIndicatorSchema)
  .handler(async ({ data: indicator }) => {
    switch (indicator) {
      case "direct_award_concentration":
        return createGoClient(DirectAwardConcentrationService).getFilterOptions(
          {},
        );
      case "repeated_need":
        return createGoClient(RepeatedNeedService).getFilterOptions({});
      case "multi_supplier_fragmentation":
        return createGoClient(
          MultiSupplierFragmentationService,
        ).getFilterOptions({});
      case "payment_without_act":
        return createGoClient(PaymentWithoutActService).getFilterOptions({});
      case "shared_supplier_contacts":
        return createGoClient(SharedSupplierContactsService).getFilterOptions(
          {},
        );
      case "anomalous_prepayment":
        return createGoClient(AnomalousPrepaymentService).getFilterOptions({});
    }
  });

export function useRoadmapFilterOptions(indicator: RoadmapIndicator) {
  const getFilterOptions = useServerFn(getRoadmapFilterOptionsFn);
  return useQuery({
    queryKey: privateKey("indicators", indicator, "filter-options"),
    queryFn: () => getFilterOptions({ data: indicator }),
    staleTime: Infinity,
  });
}

export function useRoadmapSignals(input: RoadmapSignalsInput | null) {
  const listRoadmapSignals = useServerFn(listRoadmapSignalsFn);
  return useQuery({
    queryKey: privateKey("indicators", input?.indicator, input),
    queryFn: () => listRoadmapSignals({ data: input! }),
    enabled: input != null,
    retry: false,
    placeholderData: (previous) => previous,
  });
}
