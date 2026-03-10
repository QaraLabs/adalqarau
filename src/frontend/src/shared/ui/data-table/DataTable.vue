<script setup lang="ts" generic="TData">
import {
  FlexRender,
  getCoreRowModel,
  useVueTable,
  type ColumnDef,
  type TableOptions,
} from "@tanstack/vue-table";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
  TableEmpty,
} from "@/shared/ui/table";

const props = withDefaults(
  defineProps<{
    columns: ColumnDef<TData, unknown>[];
    data: TData[];
    disabled?: boolean;
    onRowClick?: (row: TData) => void;
    tableOptions?: Partial<TableOptions<TData>>;
    tableClass?: string;
  }>(),
  {
    disabled: false,
    onRowClick: undefined,
    tableOptions: () => ({}),
    tableClass: undefined,
  },
);

const table = useVueTable({
  get columns() {
    return props.columns;
  },
  get data() {
    return props.data;
  },
  getCoreRowModel: getCoreRowModel(),
  manualSorting: true,
  manualFiltering: true,
  manualPagination: true,
  ...props.tableOptions,
});
</script>

<template>
  <Table :class="props.tableClass">
    <TableHeader>
      <TableRow
        v-for="headerGroup in table.getHeaderGroups()"
        :key="headerGroup.id"
      >
        <TableHead
          v-for="header in headerGroup.headers"
          :key="header.id"
          :style="{
            width:
              header.getSize() !== 150 ? `${header.getSize()}px` : undefined,
            minWidth: header.column.columnDef.minSize
              ? `${header.column.columnDef.minSize}px`
              : undefined,
            maxWidth: header.column.columnDef.maxSize
              ? `${header.column.columnDef.maxSize}px`
              : undefined,
          }"
          :class="header.column.columnDef.meta?.headerClass"
        >
          <FlexRender
            v-if="!header.isPlaceholder"
            :render="header.column.columnDef.header"
            :props="header.getContext()"
          />
        </TableHead>
      </TableRow>
    </TableHeader>
    <TableBody :disabled>
      <template v-if="table.getRowModel().rows?.length">
        <TableRow
          v-for="row in table.getRowModel().rows"
          :key="row.id"
          :data-state="row.getIsSelected() ? 'selected' : undefined"
          :class="
            props.onRowClick
              ? 'cursor-pointer transition-colors hover:bg-muted/40'
              : undefined
          "
          @click="props.onRowClick?.(row.original)"
        >
          <TableCell
            v-for="cell in row.getVisibleCells()"
            :key="cell.id"
            :class="cell.column.columnDef.meta?.cellClass"
          >
            <FlexRender
              :render="cell.column.columnDef.cell"
              :props="cell.getContext()"
            />
          </TableCell>
        </TableRow>
      </template>
      <template v-else>
        <TableRow>
          <TableCell :colspan="columns.length">
            <TableEmpty />
          </TableCell>
        </TableRow>
      </template>
    </TableBody>
  </Table>
</template>
