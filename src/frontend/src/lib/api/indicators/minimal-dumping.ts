import { MinimalDumpingService } from "@proto/indicators/v1/minimal_dumping_pb";
import { createServerFn, useServerFn } from "@tanstack/react-start";
import type { DumpingFilters } from "./dumping";
import { createGoClient } from "../transport";
import { indicatorListFiltersSchema } from "../validation";
import {
  useDumpingContractsQuery,
  useDumpingFilterOptionsQuery,
} from "./dumping";

const QK = "minimal-dumping";

export type MinimalDumpingFilters = DumpingFilters;

export const getMinimalDumpingContractsFn = createServerFn({ method: "POST" })
  .validator(indicatorListFiltersSchema)
  .handler(async ({ data }) => {
    const client = createGoClient(MinimalDumpingService);
    return client.getMinimalDumpingContracts(data);
  });

export function useMinimalDumpingContracts(req: MinimalDumpingFilters | null) {
  const getMinimalDumpingContracts = useServerFn(getMinimalDumpingContractsFn);
  return useDumpingContractsQuery(QK, req, (data) =>
    getMinimalDumpingContracts({ data }),
  );
}

export const getMinimalDumpingFilterOptionsFn = createServerFn({
  method: "GET",
}).handler(async () => {
  const client = createGoClient(MinimalDumpingService);
  return client.getFilterOptions({});
});

export function useMinimalDumpingFilterOptions() {
  const getFilterOptions = useServerFn(getMinimalDumpingFilterOptionsFn);
  return useDumpingFilterOptionsQuery(QK, () => getFilterOptions());
}
