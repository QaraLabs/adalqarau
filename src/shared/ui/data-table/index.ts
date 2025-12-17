import type { RowData } from "@tanstack/vue-table";

export { default as DataTable } from "./DataTable.vue";
export { default as DataTableColumnHeader } from "./DataTableColumnHeader.vue";

declare module "@tanstack/vue-table" {
  // oxlint-disable-next-line no-unused-vars -- required for module augmentation
  interface ColumnMeta<TData extends RowData, TValue> {
    headerClass?: string;
    cellClass?: string;
  }
}
