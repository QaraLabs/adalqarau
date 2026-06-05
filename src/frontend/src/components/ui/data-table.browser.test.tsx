import type { ColumnDef } from "@tanstack/react-table";
import { expect, test } from "vitest";
import { render } from "vitest-browser-react";
import { DataTable } from "@/components/ui/data-table";

type Row = {
  id: string;
  name: string;
  amount: number;
};

const columns: ColumnDef<Row>[] = [
  {
    accessorKey: "name",
    header: "Name",
  },
  {
    accessorKey: "amount",
    header: () => <div className="text-right">Amount</div>,
    cell: ({ row }) => (
      <div className="text-right">{row.original.amount.toString()}</div>
    ),
    meta: {
      headerClassName: "text-right",
      cellClassName: "text-right",
    },
  },
];

test("data table renders rows and cell content", async () => {
  const screen = await render(
    <DataTable
      columns={columns}
      data={[{ id: "1", name: "Supplier", amount: 42 }]}
      getRowId={(row) => row.id}
    />,
  );

  await expect.element(screen.getByText("Name")).toBeInTheDocument();
  await expect
    .element(screen.getByRole("cell", { name: "Supplier" }))
    .toBeInTheDocument();
  await expect
    .element(screen.getByRole("cell", { name: "42" }))
    .toBeInTheDocument();
});

test("data table renders empty state", async () => {
  const screen = await render(
    <DataTable columns={columns} data={[]} emptyMessage="No rows" />,
  );

  await expect.element(screen.getByText("No rows")).toBeInTheDocument();
});
