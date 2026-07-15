import type { Locator, Page } from "@playwright/test";
import { expect } from "@playwright/test";
import type { IndicatorSpec, SuspiciousContractItem } from "./api";
import { STATUS } from "./api";

export function buildIndicatorUrl(
  spec: IndicatorSpec,
  candidate: { id: string; year: number },
  status?: number,
) {
  const url = new URL(spec.route, "http://127.0.0.1");
  url.searchParams.set("searchVariant", "id");
  url.searchParams.set("searchText", candidate.id);
  url.searchParams.set("year", String(candidate.year));
  if (status != null && status !== STATUS.IN_REVIEW) {
    url.searchParams.set("status", String(status));
  }
  return `${url.pathname}${url.search}`;
}

export async function getFirstIndicatorRow(page: Page) {
  const row = page.locator("tbody tr").first();
  await expect(row).toBeVisible();
  return row;
}

export async function openStatusMenu(row: Locator) {
  const details = suspiciousDetails(row.page());
  if (await details.isVisible().catch(() => false)) {
    await details.getByRole("button", { name: "Действия" }).click();
    return;
  }

  await row.getByRole("button", { name: "Действия" }).click();
}

async function waitForStatusUpdate(page: Page) {
  const response = await page.waitForResponse((candidate) => {
    const url = candidate.url();
    if (candidate.request().method() !== "POST") return false;

    return (
      url.includes("/_serverFn/") ||
      url.includes("/update") ||
      url.includes("/verdict") ||
      /\/(Set|Update)[A-Za-z]+$/.test(url)
    );
  });

  expect(response.ok()).toBeTruthy();
}

export async function changeStatusFromRow(
  row: Locator,
  actionLabel: "В работу" | "Решено" | "Отменить" | "На рассмотрение",
  reason?: string,
) {
  const page = row.page();
  const fromSuspiciousDetails = await suspiciousDetails(page)
    .isVisible()
    .catch(() => false);

  await openStatusMenu(row);

  if (!reason) {
    const statusUpdated = waitForStatusUpdate(page);
    await page.getByRole("menuitem", { name: actionLabel }).click();
    await statusUpdated;
    return;
  }

  await page.getByRole("menuitem", { name: actionLabel }).click();
  const genericReason = page.getByPlaceholder("Укажите причину...");
  const genericDialog = await genericReason.isVisible().catch(() => false);

  if (genericDialog) {
    await genericReason.fill(reason);
    if (fromSuspiciousDetails) {
      await page.getByRole("button", { name: "Сохранить" }).click();
      await page
        .getByPlaceholder("Коротко зафиксируйте изменение статуса")
        .fill(reason);

      const statusUpdated = waitForStatusUpdate(page);
      await page.getByRole("button", { name: /Сохранить как/ }).click();
      await statusUpdated;
      return;
    }
  } else {
    await page
      .getByPlaceholder("Коротко зафиксируйте изменение статуса")
      .fill(reason);
  }

  const statusUpdated = waitForStatusUpdate(page);
  await page
    .getByRole("button", {
      name: genericDialog ? "Сохранить" : /Сохранить как/,
    })
    .click();
  await statusUpdated;
}

export async function expectRowStatus(row: Locator, statusLabel: string) {
  await expect(row.getByText(statusLabel, { exact: true })).toBeVisible();
}

export async function findSuspiciousRow(
  page: Page,
  contract: SuspiciousContractItem,
) {
  const rowText = contract.contractNumber || contract.contractId;
  const row = page.locator("tbody tr").filter({ hasText: rowText }).first();
  await expect(row).toBeVisible();
  return row;
}

export function buildSuspiciousUrl(contract: SuspiciousContractItem) {
  const url = new URL("/suspicious-contracts", "http://127.0.0.1");
  url.searchParams.set("pageSize", "100");
  if (contract.customerBin) {
    url.searchParams.set("customerBin", contract.customerBin);
  }
  if (contract.supplierBin) {
    url.searchParams.set("supplierBin", contract.supplierBin);
  }
  return `${url.pathname}${url.search}`;
}

export async function openSuspiciousDetails(page: Page, row: Locator) {
  await row.locator("td").nth(3).click();
  await expect(suspiciousDetails(page)).toBeVisible();
}

export function suspiciousDetails(page: Page) {
  return page.getByRole("dialog").filter({ hasText: "Детали договора" });
}

export async function expectSuspiciousDetailStatus(
  page: Page,
  statusLabel: string,
) {
  await expect(
    suspiciousDetails(page).getByText(statusLabel, { exact: true }).first(),
  ).toBeVisible();
}
