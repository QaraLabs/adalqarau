import type { RowData } from "@tanstack/vue-table";

export { default as DataTable } from "./DataTable.vue";
export { default as DataTableColumnHeader } from "./DataTableColumnHeader.vue";

declare module "@tanstack/vue-table" {
   
  interface ColumnMeta<_TData extends RowData, _TValue> {
    headerClass?: string;
    cellClass?: string;
  }
}
