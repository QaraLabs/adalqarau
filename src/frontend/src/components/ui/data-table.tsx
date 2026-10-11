import type { ColumnDef, Row, RowData } from "@tanstack/react-table";
import {
  columnVisibilityFeature,
  flexRender,
  metaHelper,
  tableFeatures,
  useTable,
} from "@tanstack/react-table";
import { Fragment } from "react";
import { isKeyboardActivation } from "@/lib/accessibility";
import { cn } from "@/lib/utils";
import * as m from "@/paraglide/messages.js";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "./table";

type DataTableColumnMeta = {
  headerClassName?: string;
  cellClassName?: string;
};

const dataTableFeatures = tableFeatures({
  columnVisibilityFeature,
  columnMeta: metaHelper<DataTableColumnMeta>(),
});

export type DataTableColumnDef<
  TData extends RowData,
  TValue = unknown,
> = ColumnDef<typeof dataTableFeatures, TData, TValue>;

export type DataTableRow<TData extends RowData> = Row<
  typeof dataTableFeatures,
  TData
>;

interface DataTableBaseProps<TData extends RowData> {
  columns: DataTableColumnDef<TData>[];
  data: TData[];
  getRowId?: (row: TData, index: number) => string;
  emptyMessage?: React.ReactNode;
  className?: string;
  getRowClassName?: (row: DataTableRow<TData>) => string | undefined;
  renderSubRow?: (row: DataTableRow<TData>) => React.ReactNode;
}

type DataTableProps<TData extends RowData> = DataTableBaseProps<TData> &
  (
    | {
        onRowClick: (row: DataTableRow<TData>) => void;
        getRowAriaLabel: (row: DataTableRow<TData>) => string;
        getRowAriaExpanded?: (row: DataTableRow<TData>) => boolean;
      }
    | {
        onRowClick?: undefined;
        getRowAriaLabel?: undefined;
        getRowAriaExpanded?: undefined;
      }
  );

export function DataTable<TData extends RowData>({
  columns,
  data,
  getRowId,
  emptyMessage = m.common_no_results(),
  className,
  getRowClassName,
  onRowClick,
  getRowAriaLabel,
  getRowAriaExpanded,
  renderSubRow,
}: DataTableProps<TData>) {
  const table = useTable({
    features: dataTableFeatures,
    data,
    columns,
    getRowId,
  });

  return (
    <div
      className={cn(
        "min-w-0 overflow-hidden rounded-md border bg-background",
        className,
      )}
    >
      <Table className="[width:max-content] min-w-full">
        <TableHeader>
          {table.getHeaderGroups().map((headerGroup) => (
            <TableRow key={headerGroup.id}>
              {headerGroup.headers.map((header) => (
                <TableHead
                  key={header.id}
                  className={header.column.columnDef.meta?.headerClassName}
                >
                  {header.isPlaceholder
                    ? null
                    : flexRender(
                        header.column.columnDef.header,
                        header.getContext(),
                      )}
                </TableHead>
              ))}
            </TableRow>
          ))}
        </TableHeader>
        <TableBody>
          {table.getRowModel().rows.length ? (
            table.getRowModel().rows.map((row) => {
              const subRow = renderSubRow?.(row);

              return (
                <Fragment key={row.id}>
                  <TableRow
                    className={cn(
                      onRowClick &&
                        "focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-inset",
                      getRowClassName?.(row),
                    )}
                    tabIndex={onRowClick ? 0 : undefined}
                    aria-label={getRowAriaLabel?.(row)}
                    aria-expanded={getRowAriaExpanded?.(row)}
                    onClick={onRowClick ? () => onRowClick(row) : undefined}
                    onKeyDown={
                      onRowClick
                        ? (event) => {
                            if (
                              event.target !== event.currentTarget ||
                              !isKeyboardActivation(event.key)
                            ) {
                              return;
                            }
                            event.preventDefault();
                            onRowClick(row);
                          }
                        : undefined
                    }
                  >
                    {row.getVisibleCells().map((cell) => (
                      <TableCell
                        key={cell.id}
                        className={cell.column.columnDef.meta?.cellClassName}
                      >
                        {flexRender(
                          cell.column.columnDef.cell,
                          cell.getContext(),
                        )}
                      </TableCell>
                    ))}
                  </TableRow>
                  {subRow ? (
                    <TableRow>
                      <TableCell colSpan={columns.length} className="p-0">
                        {subRow}
                      </TableCell>
                    </TableRow>
                  ) : null}
                </Fragment>
              );
            })
          ) : (
            <TableRow>
              <TableCell
                colSpan={columns.length}
                className="h-24 text-center text-sm text-muted-foreground"
              >
                {emptyMessage}
              </TableCell>
            </TableRow>
          )}
        </TableBody>
      </Table>
    </div>
  );
}
