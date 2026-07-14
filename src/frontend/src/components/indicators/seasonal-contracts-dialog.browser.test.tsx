import { create } from "@bufbuild/protobuf";
import {
  SeasonalContractEvidenceSchema,
  SeasonalPaymentSchema,
} from "@proto/risk_indicators/v1/risk_indicators_pb";
import { beforeEach, expect, test } from "vitest";
import { render } from "vitest-browser-react";
import { SeasonalContractsCell } from "@/components/indicators/seasonal-contracts-dialog";
import { setLocale } from "@/paraglide/runtime.js";

function contract(id: bigint, number: string) {
  return create(SeasonalContractEvidenceSchema, {
    contractId: id,
    contractNumberSys: number,
    paymentSum: 123456,
    payments: [
      create(SeasonalPaymentSchema, {
        sum: 123456,
        date: "2025-12-15",
      }),
    ],
  });
}

beforeEach(() => {
  setLocale("en", { reload: false });
});

test("keeps singleton contract and payment details inside the modal", async () => {
  const screen = await render(
    <SeasonalContractsCell contracts={[contract(987654321n, "AQ-SINGLE")]} />,
  );

  const trigger = screen.getByRole("button", { name: "Contracts (1)" });
  await expect.element(trigger).toBeVisible();
  expect(document.body.textContent).not.toContain("AQ-SINGLE");
  expect(document.body.textContent).not.toContain("987654321");

  await trigger.click();

  await expect
    .element(screen.getByRole("dialog", { name: "Contracts and payments" }))
    .toBeVisible();
  await expect
    .element(screen.getByText("AQ-SINGLE", { exact: false }))
    .toBeVisible();
  await expect
    .element(screen.getByRole("link", { name: "987654321" }))
    .toBeVisible();
});

test("uses the localized count trigger for multiple contracts", async () => {
  const screen = await render(
    <SeasonalContractsCell
      contracts={[
        contract(111111111n, "AQ-FIRST"),
        contract(222222222n, "AQ-SECOND"),
      ]}
    />,
  );

  await expect
    .element(screen.getByRole("button", { name: "Contracts (2)" }))
    .toBeVisible();
  expect(document.body.textContent).not.toContain("AQ-FIRST");
  expect(document.body.textContent).not.toContain("AQ-SECOND");
});

test("keeps the dash for an empty contract list", async () => {
  const screen = await render(<SeasonalContractsCell contracts={[]} />);

  expect(screen.container.textContent).toBe("—");
  await expect.element(screen.getByRole("button")).not.toBeInTheDocument();
});
