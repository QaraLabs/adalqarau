import { create } from "@bufbuild/protobuf";
import { ActiveTenderItemSchema } from "@proto/active_tenders/v1/active_tenders_pb";
import { expect, it } from "vitest";
import { activeTenderColumns } from "./active-tender-columns";

it("hides only columns empty across all items, keeping zero prices and empty table headers", () => {
  const empty = create(ActiveTenderItemSchema, {
    nameRu: " ",
    enstruCode: " ",
  });
  expect(activeTenderColumns([empty])).toEqual({
    name: false,
    enstru: false,
    averagePrice: false,
  });
  expect(
    activeTenderColumns([
      empty,
      create(ActiveTenderItemSchema, {
        nameKk: "Тауар",
        enstruCode: "123",
        historicalAveragePrice: 0,
      }),
    ]),
  ).toEqual({ name: true, enstru: true, averagePrice: true });
  expect(
    activeTenderColumns([
      create(ActiveTenderItemSchema, { enstruCode: "123" }),
    ]),
  ).toEqual({ name: false, enstru: true, averagePrice: false });
  expect(activeTenderColumns([])).toEqual({
    name: true,
    enstru: true,
    averagePrice: true,
  });
});
