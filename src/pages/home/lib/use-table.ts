import { computed, watch } from "vue";
import { useRouteQuery } from "@vueuse/router";

export const SORT_DELIMETER = "::";

export const useTable = (options: {
  indicator: string;
  defaultSortField: string;
  defaultSortOrder?: string;
}) => {
  const { defaultSortField = "ID", defaultSortOrder = "ASC" } = options || {};

  const page = useRouteQuery<number>("page", 1, { transform: Number });
  const sort = useRouteQuery<string>("sort", "");
  const search = useRouteQuery<string>("search", "");
  const year = useRouteQuery<string>("year", "");
  const method = useRouteQuery<string>("method", "");

  watch(search, () => {
    page.value = 1;
  });

  watch(sort, () => {
    page.value = 1;
  });

  watch(year, () => {
    page.value = 1;
  });

  watch(method, () => {
    page.value = 1;
  });

  const queryParams = computed(() => {
    return {
      page: String(page.value),
      searchText: search.value || undefined,
      year: year.value || undefined,
      faktTradeMethod: method.value || undefined,
      ...(sort.value && {
        sortCriteria: [
          {
            sortField: sort.value.split(SORT_DELIMETER)[0] || defaultSortField,
            sortOrder: sort.value.split(SORT_DELIMETER)[1] || defaultSortOrder,
            indicator: options.indicator,
          },
        ],
      }),
    };
  });

  const clear = () => {
    page.value = 1;
    sort.value = "";
    search.value = "";
    year.value = "";
  };

  return {
    page,
    year,
    sort,
    search,
    method,
    queryParams,
    clear,
  };
};
