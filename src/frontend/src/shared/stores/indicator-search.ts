import { defineStore } from "pinia";
import { useStorage } from "@vueuse/core";
import { getStorageKey } from "@/shared/lib/utils";

export type SearchVariant = "id" | "customer" | "supplier";

/**
 * Store for persisting indicator search state across indicator navigation.
 * Search text and variant are preserved when switching between indicators.
 */
export const useIndicatorSearchStore = defineStore("indicator-search", () => {
  const search = useStorage<string>(getStorageKey("indicator-search"), "");
  const searchVariant = useStorage<SearchVariant>(
    getStorageKey("indicator-search-variant"),
    "id",
  );

  const setSearch = (value: string) => {
    search.value = value;
  };

  const setSearchVariant = (value: SearchVariant) => {
    searchVariant.value = value;
  };

  const clear = () => {
    search.value = "";
    searchVariant.value = "id";
  };

  return {
    search,
    searchVariant,
    setSearch,
    setSearchVariant,
    clear,
  };
});
