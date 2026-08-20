import type * as ReactRouter from "@tanstack/react-router";
import type { MouseEventHandler, ReactNode } from "react";
import { create } from "@bufbuild/protobuf";
import { SuspiciousContractSchema } from "@proto/suspicious_contracts/v1/suspicious_contracts_pb";
import { useState } from "react";
import { beforeEach, expect, test, vi } from "vitest";
import { render } from "vitest-browser-react";
import { userEvent } from "vitest/browser";
import { setLocale } from "@/paraglide/runtime.js";
import { SuspiciousContractsDetailSheet } from "./-suspicious-contracts-detail-sheet";
import { SuspiciousContractsTable } from "./-suspicious-contracts-table";
import { getSuspiciousContractsCopy } from "./-suspicious-contracts.copy";

vi.mock("@tanstack/react-router", async (importOriginal) => ({
  ...(await importOriginal<typeof ReactRouter>()),
  Link: ({
    children,
    to,
    search,
    className,
    onClick,
  }: {
    children: ReactNode;
    to: string;
    search?: { bin?: string };
    className?: string;
    onClick?: MouseEventHandler<HTMLAnchorElement>;
  }) => (
    <a
      href={`${to}${search?.bin ? `?bin=${search.bin}` : ""}`}
      className={className}
      onClick={onClick}
    >
      {children}
    </a>
  ),
}));

vi.mock("@/components/indicators/contract-sum-increase-history-dialog", () => ({
  ContractSumIncreaseHistoryDialog: () => (
    <button type="button" aria-label="История изменений договора" />
  ),
}));

const contract = create(SuspiciousContractSchema, {
  contractId: 42n,
  contractNumber: "AQ-42",
  customerBin: "111111111111",
  customerName: "Заказчик",
  supplierBin: "222222222222",
  supplierName: "Поставщик",
  contractSum: 1_000_000,
  score: 10,
  riskLevel: "HIGH",
  topReasons: [
    "Демпинг 22.5%, рост суммы 28.8% через 14 дн.",
    "Оплата без сведений об акте",
  ],
  factorBreakdowns: [
    {
      factor: "low_competition",
      weight: 0.5,
      value: 2,
      contribution: 25,
    },
    {
      factor: "dumping_early_sum_increase",
      weight: 0.15,
      value: 100,
      contribution: 15,
    },
    {
      factor: "price_deviation",
      weight: 0.5,
      value: 5,
      contribution: 0,
    },
    {
      factor: "direct_award_concentration",
      weight: 0,
      value: 100,
      contribution: 0,
    },
    ...[
      "repeated_need",
      "multi_supplier_fragmentation",
      "payment_without_act",
      "shared_supplier_contacts",
      "anomalous_prepayment",
    ].map((factor) => ({
      factor,
      weight: 0,
      value: 100,
      contribution: 0,
    })),
  ],
});

beforeEach(() => {
  setLocale("ru", { reload: false });
});

function Harness() {
  const copy = getSuspiciousContractsCopy();
  const [selectedId, setSelectedId] = useState<bigint | null>(null);

  return (
    <div className="w-[390px]">
      <SuspiciousContractsTable
        view={{
          copy,
          locale: "ru",
          items: [contract],
          isLoading: false,
          isAdmin: false,
          selectedId,
          sortBy: "score",
          sortOrder: "desc",
          formattedTotal: "1",
          page: 1,
          totalPages: 1,
        }}
        actions={{
          toggleSort: () => undefined,
          changePage: () => undefined,
          selectContract: setSelectedId,
        }}
      />
      <SuspiciousContractsDetailSheet
        view={{
          copy,
          locale: "ru",
          isAdmin: false,
          selectedId,
          contract: selectedId ? contract : undefined,
        }}
        actions={{ close: () => setSelectedId(null) }}
      />
    </div>
  );
}

test("opens an accessible flat contract detail and restores focus", async () => {
  const screen = await render(<Harness />);
  const table = screen.getByRole("table");
  await expect.element(table).toBeVisible();
  await expect.element(screen.getByText("Низкая конкуренция")).toBeVisible();
  expect(table.element().textContent).toContain("Низкая конкуренция");
  for (const label of [
    "Сговорная конкуренция",
    "Демпинг и раннее увеличение суммы",
    "Концентрация прямых закупок у поставщика",
    "Точное повторение оплаченной потребности",
    "Краткосрочное дробление потребности",
    "Оплата при отсутствии акта в данных",
    "Совпадающие контакты поставщиков",
    "Выброс высокой предоплаты",
  ]) {
    expect(table.element().textContent).not.toContain(label);
  }

  const trigger = screen.getByRole("button", {
    name: "Детали договора: AQ-42",
  });

  await trigger.click();

  const dialog = screen.getByRole("dialog", { name: "Детали договора" });
  await expect.element(dialog).toBeVisible();
  await expect
    .element(dialog.getByText("Высокий", { exact: true }))
    .toHaveAttribute("data-risk-tone", "high");
  await expect.element(dialog.getByText("Низкая конкуренция")).toBeVisible();
  await expect
    .element(dialog.getByText("Демпинг и раннее увеличение суммы"))
    .not.toBeInTheDocument();
  for (const label of [
    "Концентрация прямых закупок у поставщика",
    "Точное повторение оплаченной потребности",
    "Краткосрочное дробление потребности",
    "Оплата при отсутствии акта в данных",
    "Совпадающие контакты поставщиков",
    "Выброс высокой предоплаты",
    "Сговорная конкуренция",
  ]) {
    await expect.element(dialog.getByText(label)).not.toBeInTheDocument();
  }
  await expect
    .element(dialog.getByText("Оплата без сведений об акте"))
    .toBeVisible();
  await expect
    .element(dialog.getByText("Демпинг 22.5%, рост суммы 28.8% через 14 дн."))
    .toBeVisible();
  await expect
    .element(dialog.getByRole("button", { name: "История изменений договора" }))
    .not.toBeInTheDocument();
  await expect
    .element(dialog.getByText("Отклонение цены"))
    .not.toBeInTheDocument();
  await expect
    .element(dialog.getByText("Данные об участниках отсутствуют"))
    .toBeVisible();
  await expect
    .element(dialog.getByRole("link", { name: /Заказчик/ }))
    .toHaveAttribute("href", "/indicators/company-search?bin=111111111111");
  expect(
    dialog.element().querySelectorAll('[role="progressbar"]'),
  ).toHaveLength(1);
  expect(dialog.element().textContent).not.toContain("Точность");
  expect(dialog.element().textContent).not.toContain("Активных факторов");
  expect(dialog.element().textContent).not.toContain("Участники закупки · 0");

  await userEvent.keyboard("{Escape}");

  await expect.element(dialog).not.toBeInTheDocument();
  await expect.element(trigger).toHaveFocus();
});

test("shows participant count and company link when participant data exists", async () => {
  const participantContract = create(SuspiciousContractSchema, {
    contractId: 43n,
    contractNumber: "AQ-43",
    score: 60,
    riskLevel: "MEDIUM",
    participants: [
      {
        supplierBin: "333333333333",
        supplierName: "Участник",
        supplierPid: 3n,
      },
    ],
  });
  const copy = getSuspiciousContractsCopy();
  const screen = await render(
    <SuspiciousContractsDetailSheet
      view={{
        copy,
        locale: "ru",
        isAdmin: false,
        selectedId: participantContract.contractId,
        contract: participantContract,
      }}
      actions={{ close: () => undefined }}
    />,
  );

  await expect.element(screen.getByText("Участники закупки · 1")).toBeVisible();
  await expect
    .element(screen.getByRole("link", { name: /Участник/ }))
    .toHaveAttribute("href", "/indicators/company-search?bin=333333333333");
  await expect
    .element(screen.getByText("Данные об участниках отсутствуют"))
    .not.toBeInTheDocument();
});
