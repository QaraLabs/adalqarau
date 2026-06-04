import { expect, test, vi } from "vitest";
import { render } from "vitest-browser-react";
import { SortableHeader } from "@/components/indicators/sortable-header";

test("starts sorting a new field in descending order", async () => {
  const onSort = vi.fn();
  const screen = await render(
    <SortableHeader field="amount" sort="customer::ASC" onSort={onSort}>
      Amount
    </SortableHeader>,
  );

  await screen.getByRole("button", { name: "Amount" }).click();

  expect(onSort).toHaveBeenCalledWith("amount::DESC");
});

test("cycles an active field from descending to ascending to cleared", async () => {
  const onSort = vi.fn();
  const screen = await render(
    <SortableHeader field="amount" sort="amount::DESC" onSort={onSort}>
      Amount
    </SortableHeader>,
  );

  await screen.getByRole("button", { name: "Amount" }).click();
  await screen.rerender(
    <SortableHeader field="amount" sort="amount::ASC" onSort={onSort}>
      Amount
    </SortableHeader>,
  );
  await screen.getByRole("button", { name: "Amount" }).click();

  expect(onSort).toHaveBeenNthCalledWith(1, "amount::ASC");
  expect(onSort).toHaveBeenNthCalledWith(2, "");
});
