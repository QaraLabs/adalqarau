import { expect, test } from "@playwright/test";
import { authenticatePage, isAdmin } from "./support/auth";

const adminRiskIndicators = [
  {
    key: "seasonalYearEndSpike",
    path: "/indicators/seasonal-year-end-spike",
    title: "Концентрация платежей в конце года",
  },
  {
    key: "duplicatePlanCosts",
    path: "/indicators/duplicate-plan-costs",
    title: "Дублирующиеся позиции плана",
  },
  {
    key: "unitQuantityAnomalies",
    path: "/indicators/unit-quantity-anomalies",
    title: "Статистический выброс цены за единицу ТРУ",
  },
];

const roadmapIndicatorsTabs = [
  {
    label: "Концентрация прямых закупок у поставщика",
    param: "direct_award_concentration",
  },
  { label: "Точное повторение оплаченной потребности", param: "repeated_need" },
  {
    label: "Краткосрочное дробление потребности",
    param: "multi_supplier_fragmentation",
  },
  {
    label: "Оплата при отсутствии акта в данных",
    param: "payment_without_act",
  },
  {
    label: "Совпадающие контакты поставщиков",
    param: "shared_supplier_contacts",
  },
  { label: "Выброс высокой предоплаты", param: "anomalous_prepayment" },
];

async function requireAdmin(
  page: Parameters<typeof authenticatePage>[0],
  request: Parameters<typeof authenticatePage>[1],
) {
  const session = await authenticatePage(page, request);
  expect(isAdmin(session), "Operational checks require admin credentials").toBe(
    true,
  );
}

test("ordinary sign-in remains Google-only", async ({ page }) => {
  await page.goto("/login", { waitUntil: "domcontentloaded" });

  await expect(page.getByRole("button", { name: "Google" })).toBeVisible();
  await expect(page.locator('input[type="password"]')).toHaveCount(0);
});

for (const indicator of adminRiskIndicators) {
  test(`admin navigation opens ${indicator.title}`, async ({
    page,
    request,
  }) => {
    await requireAdmin(page, request);

    await page.getByRole("link", { name: indicator.title }).click();
    await expect(page).toHaveURL(new RegExp(`${indicator.path}$`));
    await expect(
      page.getByRole("heading", { name: indicator.title, level: 2 }),
    ).toBeVisible();
    await expect(page.getByTestId("testing-feature-badge")).toHaveCount(0);
    await expect(page.getByText("Искать по полю").first()).toBeVisible();
    await expect(
      page.locator("tbody tr").first().locator("td").nth(1),
    ).toBeVisible({ timeout: 20_000 });
  });
}

test("scheduler and worker health are visible without recovery mutations", async ({
  page,
  request,
}) => {
  await requireAdmin(page, request);
  await page.goto("/admin", { waitUntil: "domcontentloaded" });
  const operationsTab = page.getByRole("tab", { name: "Операции" });
  await expect(async () => {
    await operationsTab.click();
    await expect(operationsTab).toHaveAttribute("data-state", "active");
  }).toPass();

  await expect(page.getByText("Heartbeat процессов")).toBeVisible();
  await expect(page.getByText("cron_scheduler")).toBeVisible();
  await expect(page.getByText("sync_worker")).toBeVisible();
  await expect(page.getByText("Работает")).toHaveCount(2);
  await expect(page.getByText(/sync_contracts|process_/).first()).toBeVisible();
});

test("unit-price anomaly explains its calculation in Russian", async ({
  page,
  request,
}) => {
  await authenticatePage(page, request);

  await page.goto("/indicators/unit-quantity-anomalies", {
    waitUntil: "domcontentloaded",
  });

  await expect(
    page.getByText(/Цена за единицу сравнивается с позициями того же ТРУ/),
  ).toBeVisible();
  await expect(page.getByText("Средняя цена в группе")).toBeVisible();
  await expect(page.getByText("Отклонение от среднего (σ)")).toBeVisible();
  await expect(page.getByText("Сравнимых позиций")).toBeVisible();
  await expect(page.getByText("Unit price", { exact: true })).toBeHidden();
  await expect(page.getByText("Group average", { exact: true })).toBeHidden();
});

for (const indicator of adminRiskIndicators) {
  test(`${indicator.title} ID sorting controls update the request`, async ({
    page,
    request,
  }) => {
    await authenticatePage(page, request);

    await page.goto(indicator.path, { waitUntil: "domcontentloaded" });
    const idSort = page.locator("thead").getByRole("button", { name: /^ID/ });
    await expect(idSort).toBeVisible();

    await idSort.click();
    await expect
      .poll(() => new URL(page.url()).searchParams.get("sort"))
      .toBe("ID::DESC");

    await idSort.click();
    await expect
      .poll(() => new URL(page.url()).searchParams.get("sort"))
      .toBe("ID::ASC");

    await idSort.click();
    await expect
      .poll(() => new URL(page.url()).searchParams.get("sort"))
      .toBeNull();
  });
}

test("admin company search filters include protected indicators", async ({
  page,
  request,
}) => {
  await requireAdmin(page, request);
  await page.goto("/indicators/company-search", {
    waitUntil: "domcontentloaded",
  });

  for (const { label } of roadmapIndicatorsTabs) {
    await expect(page.getByRole("button", { name: label })).toBeVisible();
  }

  await expect(async () => {
    await page.getByRole("button", { name: "Снять все" }).click();
    expect(new URL(page.url()).searchParams.get("indicators")).toBe("none");
  }).toPass();
  await expect(async () => {
    await page
      .getByRole("button", { name: roadmapIndicatorsTabs[0].label })
      .click();
    expect(new URL(page.url()).searchParams.get("indicators")).toBe(
      "directAwardConcentration",
    );
  }).toPass();
  await expect(page.getByLabel("Применённые фильтры")).toContainText("1");
});

test("help documents every new admin indicator", async ({ page }) => {
  await page.goto("/faq", { waitUntil: "domcontentloaded" });

  for (const indicator of adminRiskIndicators) {
    await expect(
      page.getByRole("heading", { name: indicator.title }),
    ).toBeVisible();
  }
  for (const { label } of roadmapIndicatorsTabs) {
    await expect(page.getByRole("heading", { name: label })).toBeVisible();
  }
});

test("help deep-links to indicator evidence", async ({ page }) => {
  await page.goto("/faq#shared-supplier-contacts", {
    waitUntil: "domcontentloaded",
  });

  const evidence = page.locator("#shared-supplier-contacts");
  await expect(
    evidence.getByRole("heading", { name: "Совпадающие контакты поставщиков" }),
  ).toBeVisible();
  await expect(evidence.getByRole("link")).toHaveCount(3);
});

test("admin roadmap signals page renders and switches localized tabs", async ({
  page,
  request,
}) => {
  await requireAdmin(page, request);
  await page.goto("/indicators/roadmap-signals", {
    waitUntil: "domcontentloaded",
  });

  await expect(
    page.getByRole("heading", {
      name: "Новые индикаторы риска",
      level: 2,
    }),
  ).toBeVisible();

  await expect(page.getByText(/нужны права администратора/)).toHaveCount(0);

  await expect(page.locator("[role='tab']")).toHaveCount(6);

  await expect(
    page.locator("tbody tr").first().locator("td").nth(1),
  ).toBeVisible({
    timeout: 20_000,
  });
  for (const { label, param } of roadmapIndicatorsTabs.slice(1)) {
    await page.getByRole("tab", { name: label }).click();
    await expect(page).toHaveURL(new RegExp(`indicator=${param}`));
    await expect(
      page.locator("tbody tr").first().locator("td").nth(1),
    ).toBeVisible({
      timeout: 20_000,
    });
  }

  await expect(page.getByText("Префикс кода ТРУ")).toBeVisible();
  await expect(page.getByPlaceholder("Код ТРУ")).toBeVisible();
  await expect(page.getByRole("button", { name: "Выгрузка" })).toBeVisible();
});

test("protected indicator filter is preserved in its export dialog", async ({
  page,
  request,
}) => {
  await requireAdmin(page, request);
  await page.goto(`${adminRiskIndicators[0].path}?searchVariant=id`, {
    waitUntil: "domcontentloaded",
  });
  const id = (
    await page.locator("tbody tr").first().locator("td").first().innerText()
  ).trim();

  await page.getByPlaceholder("Введите ID записи").fill(id);
  await page.getByRole("button", { name: "Выгрузка" }).click();

  await expect(page.getByRole("dialog")).toContainText(`id:${id}`);
});
