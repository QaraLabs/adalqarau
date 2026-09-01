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
import {
  boundedTextSchema,
  commonFiltersSchema,
  paginationSchema,
  sortOrderSchema,
} from "@/lib/api/validation";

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
const roadmapSignalsInputSchema = z.object({
  indicator: roadmapIndicatorSchema,
  pagination: paginationSchema,
  commonFilters: commonFiltersSchema.optional(),
  sortField: boundedTextSchema.optional(),
  sortOrder: sortOrderSchema.optional(),
  truCode: boundedTextSchema.optional(),
});

function indicatorClient<T extends Parameters<typeof createGoClient>[0]>(
  service: T,
) {
  return createGoClient(service);
}

export const listRoadmapSignalsFn = createServerFn({ method: "POST" })
  .validator(roadmapSignalsInputSchema)
  .handler(async ({ data }) => {
    const { indicator, ...request } = data;
    switch (indicator) {
      case "direct_award_concentration":
        return indicatorClient(
          DirectAwardConcentrationService,
        ).listDirectAwardConcentrations(request);
      case "repeated_need":
        return indicatorClient(RepeatedNeedService).listRepeatedNeeds(request);
      case "multi_supplier_fragmentation":
        return indicatorClient(
          MultiSupplierFragmentationService,
        ).listMultiSupplierFragmentations(request);
      case "payment_without_act":
        return indicatorClient(PaymentWithoutActService).listPaymentsWithoutAct(
          request,
        );
      case "shared_supplier_contacts":
        return indicatorClient(
          SharedSupplierContactsService,
        ).listSharedSupplierContacts(request);
      case "anomalous_prepayment":
        return indicatorClient(
          AnomalousPrepaymentService,
        ).listAnomalousPrepayments(request);
    }
  });

export const getRoadmapFilterOptionsFn = createServerFn({ method: "GET" })
  .validator(roadmapIndicatorSchema)
  .handler(async ({ data: indicator }) => {
    switch (indicator) {
      case "direct_award_concentration":
        return indicatorClient(
          DirectAwardConcentrationService,
        ).getFilterOptions({});
      case "repeated_need":
        return indicatorClient(RepeatedNeedService).getFilterOptions({});
      case "multi_supplier_fragmentation":
        return indicatorClient(
          MultiSupplierFragmentationService,
        ).getFilterOptions({});
      case "payment_without_act":
        return indicatorClient(PaymentWithoutActService).getFilterOptions({});
      case "shared_supplier_contacts":
        return indicatorClient(SharedSupplierContactsService).getFilterOptions(
          {},
        );
      case "anomalous_prepayment":
        return indicatorClient(AnomalousPrepaymentService).getFilterOptions({});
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
