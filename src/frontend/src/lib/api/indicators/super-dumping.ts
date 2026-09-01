import { SuperDumpingService } from "@proto/indicators/v1/super_dumping_pb";
import { createServerFn, useServerFn } from "@tanstack/react-start";
import type { DumpingFilters } from "./dumping";
import { createGoClient } from "../transport";
import { indicatorListFiltersSchema } from "../validation";
import {
  useDumpingContractsQuery,
  useDumpingFilterOptionsQuery,
} from "./dumping";

const QK = "super-dumping";

export type SuperDumpingFilters = DumpingFilters;

export const getSuperDumpingContractsFn = createServerFn({ method: "POST" })
  .validator(indicatorListFiltersSchema)
  .handler(async ({ data }) => {
    const client = createGoClient(SuperDumpingService);
    return client.getSuperDumpingContracts(data);
  });

export function useSuperDumpingContracts(req: SuperDumpingFilters | null) {
  const getSuperDumpingContracts = useServerFn(getSuperDumpingContractsFn);
  return useDumpingContractsQuery(QK, req, (data) =>
    getSuperDumpingContracts({ data }),
  );
}

export const getSuperDumpingFilterOptionsFn = createServerFn({
  method: "GET",
}).handler(async () => {
  const client = createGoClient(SuperDumpingService);
  return client.getFilterOptions({});
});

export function useSuperDumpingFilterOptions() {
  const getFilterOptions = useServerFn(getSuperDumpingFilterOptionsFn);
  return useDumpingFilterOptionsQuery(QK, () => getFilterOptions());
}
