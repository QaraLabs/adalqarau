import { computed, watch } from "vue";
import { useRouteQuery } from "@vueuse/router";
import { useRoute } from "vue-router";
import type {
  IndicatorStatus,
  SortIndicator,
  SortOrder,
  SortField,
} from "@/shared/api";
import {
  useIndicatorSearchStore,
  type SearchVariant,
} from "@/shared/stores/indicator-search";

export const SORT_DELIMETER = "::";

export const useTable = (options: {
  indicator: SortIndicator;
  defaultSortField: SortField;
  defaultSortOrder?: SortOrder;
  defaultSearchVariant?: string;
}) => {
  const {
    defaultSortField = "ID",
    defaultSortOrder = "ASC",
    defaultSearchVariant = "id",
  } = options || {};

  const route = useRoute();
  const searchStore = useIndicatorSearchStore();

  // Check if URL already has search params
  const hasUrlSearch = !!route.query.search;
  const hasUrlSearchType = !!route.query.searchType;

  const page = useRouteQuery<number>("page", 1, { transform: Number });

  const sort = useRouteQuery<string>("sort", "");

  const search = useRouteQuery<string>("search", "");
  const searchVariant = useRouteQuery<string>(
    "searchType",
    defaultSearchVariant,
  );

  // Apply stored search values to URL if not already present
  if (!hasUrlSearch && searchStore.search) {
    search.value = searchStore.search;
  }
  if (!hasUrlSearchType && searchStore.searchVariant !== defaultSearchVariant) {
    searchVariant.value = searchStore.searchVariant;
  }

  // Sync search state to store for persistence across indicators
  watch(
    search,
    (value) => {
      searchStore.setSearch(value);
    },
    { immediate: true },
  );

  watch(
    searchVariant,
    (value) => {
      searchStore.setSearchVariant(value as SearchVariant);
    },
    { immediate: true },
  );

  const year = useRouteQuery<string>("year", "");
  const method = useRouteQuery<string>("method", "");
  const status = useRouteQuery<IndicatorStatus>(
    "status",
    "INDICATOR_STATUS_IN_REVIEW",
  );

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

  watch(status, () => {
    page.value = 1;
  });

  const queryParams = computed(() => {
    return {
      page: page.value,
      searchText:
        search.value && searchVariant.value
          ? { [searchVariant.value]: search.value }
          : undefined,
      year: parseInt(year.value) || undefined,
      faktTradeMethod: method.value || undefined,
      status: status.value || undefined,
      ...(sort.value && {
        sortCriteria: [
          {
            sortField: (() => {
              const [field = defaultSortField] =
                sort.value.split(SORT_DELIMETER);
              return field;
            })(),
            indicator: options.indicator,
            sortOrder: (() => {
              const [, order = defaultSortOrder] =
                sort.value.split(SORT_DELIMETER);
              return order === "ASC" ? "SORT_ORDER_ASC" : "SORT_ORDER_DESC";
            })() as SortOrder,
          },
        ],
      }),
    };
  });

  const clear = () => {
    page.value = 1;
    sort.value = "";
    search.value = "";
    searchVariant.value = defaultSearchVariant;
    year.value = "";
    method.value = "";
    status.value = "INDICATOR_STATUS_IN_REVIEW";
  };

  // Don't auto-clear on mount - preserve URL query params from navigation
  // clear();

  return {
    page,
    year,
    sort,
    search,
    searchVariant,
    method,
    status,
    queryParams,
    clear,
  };
};
