import { computed, watch } from "vue";
import { useRouteQuery } from "@vueuse/router";

export const useTable = (options?: {
  defaultSortField: string;
  defaultSortOrder: string;
}) => {
  const { defaultSortField = "ID", defaultSortOrder = "ASCENDING" } =
    options || {};

  const DELIMETER = "::";

  const page = useRouteQuery<number>("page", 1, { transform: Number });
  const sort = useRouteQuery<string>("sort", "");
  const search = useRouteQuery<string>("search", "");
  const year = useRouteQuery<string>("year", "");

  const changeSort = (field: string) => {
    const sortOrder =
      sort.value?.startsWith(field) && sort.value.includes("DESCENDING")
        ? "ASCENDING"
        : "DESCENDING";

    page.value = 1;

    sort.value = `${field}${DELIMETER}${sortOrder}`;
  };

  const queryParams = computed(() => {
    return {
      page: String(page.value),
      sortField: sort.value.split(DELIMETER)[0] || defaultSortField,
      sortOrder: sort.value.split(DELIMETER)[1] || defaultSortOrder,
      searchText: search.value || undefined,
      year: year.value || undefined,
    };
  });

  watch(search, () => {
    page.value = 1;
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
    queryParams,
    changeSort,
    clear,
  };
};
