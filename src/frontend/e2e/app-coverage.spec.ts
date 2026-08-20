import type { Page } from "@playwright/test";
import { expect, test } from "@playwright/test";
import { UserRole } from "@proto/shared/v1/shared_pb";
import { authenticatePage } from "./support/auth";
import { readE2EEnv } from "./support/env";

type RouteCoverage = {
  path: string;
  expectedText: string[];
  nonEmptyTable?: boolean;
};

const publicRoutes: RouteCoverage[] = [
  {
    path: "/",
    expectedText: [
      "Независимая оценка рисков в госзакупках Казахстана",
      "Находите компании, договоры и связи, которые требуют проверки",
    ],
  },
  {
    path: "/login",
    expectedText: ["Google"],
  },
];

const authenticatedRoutes: RouteCoverage[] = [
  {
    path: "/visualization",
    expectedText: ["Аналитика", "Динамика рынка по годам"],
  },
  {
    path: "/suspicious-contracts",
    expectedText: ["Подозрительные договоры"],
    nonEmptyTable: true,
  },
  {
    path: "/unloads",
    expectedText: ["Выгрузки и отчёты"],
  },
  {
    path: "/indicators/company-search",
    expectedText: ["Поиск компаний", "Топ компаний"],
    nonEmptyTable: true,
  },
  {
    path: "/faq",
    expectedText: ["Справка", "Визуализация закупок"],
  },
  {
    path: "/account",
    expectedText: ["Профиль", "Роли"],
  },
];

const indicatorRoutes: RouteCoverage[] = [
  {
    path: "/indicators/contract-sum-increase",
    expectedText: ["Рост суммы договора после заключения"],
  },
  {
    path: "/indicators/contract-fragmentation",
    expectedText: ["Дробление договоров у одного поставщика"],
  },
  {
    path: "/indicators/super-dumping",
    expectedText: ["Значительная скидка от плановой суммы"],
  },
  {
    path: "/indicators/minimal-dumping",
    expectedText: ["Цена почти без снижения"],
  },
  {
    path: "/indicators/accelerated-payments",
    expectedText: ["Первый платёж вскоре после заключения"],
  },
  {
    path: "/indicators/anomalous-prices",
    expectedText: ["Отклонение от медианной цены"],
  },
  {
    path: "/indicators/partnership-intensity",
    expectedText: ["Концентрация договоров заказчик–поставщик"],
  },
  {
    path: "/indicators/joint-bidders",
    expectedText: ["Повторное совместное участие поставщиков"],
  },
];

async function expectNoAppError(page: Page) {
  await expect(page.getByText("Something went wrong!")).toBeHidden();
  await expect(page.getByRole("button", { name: "Show Error" })).toBeHidden();
}

async function expectNonEmptyTable(page: Page) {
  await expect(
    page.locator("tbody tr").first().locator("td").nth(1),
  ).toBeVisible({
    timeout: 20_000,
  });
}

async function expectRoute(page: Page, route: RouteCoverage) {
  await page.goto(route.path, { waitUntil: "domcontentloaded" });
  const env = readE2EEnv();
  const expected = new URL(route.path, env.baseUrl);
  const escapedPath = expected.pathname.replace(/[.*+?^${}()|[\]\\]/g, "\\$&");
  const escapedOrigin = expected.origin.replace(/[.*+?^${}()|[\]\\]/g, "\\$&");
  const exactPathPattern = new RegExp(
    `^${escapedOrigin}${escapedPath}($|[/?#])`,
  );

  await expect(page).toHaveURL(exactPathPattern);
  await expectNoAppError(page);

  for (const text of route.expectedText) {
    await expect(page.getByText(new RegExp(text)).last()).toBeVisible();
  }
  if (route.nonEmptyTable) await expectNonEmptyTable(page);
}

function hasRole(
  roles: readonly (number | string)[] | undefined,
  numericRole: UserRole,
  stringRole: string,
) {
  return (
    roles?.some((role) => role === numericRole || role === stringRole) ?? false
  );
}

for (const route of publicRoutes) {
  test(`public route ${route.path} renders`, async ({ page }) => {
    await expectRoute(page, route);
  });
}

for (const route of authenticatedRoutes) {
  test(`authenticated route ${route.path} renders`, async ({
    page,
    request,
  }) => {
    if (route.path === "/suspicious-contracts") {
      await page.setViewportSize({ width: 390, height: 844 });
    }
    await authenticatePage(page, request);
    await expectRoute(page, route);

    if (route.path === "/suspicious-contracts") {
      const trigger = page
        .getByRole("button", { name: /Детали договора:/ })
        .first();
      await trigger.click();

      const drawer = page.getByRole("dialog");
      await expect(drawer).toBeVisible();
      await expect(
        drawer.getByText("Оценка риска", { exact: true }),
      ).toBeVisible();
      await expect(drawer.getByRole("progressbar")).toHaveCount(1);
      await expect(
        drawer.getByText("Номер договора", { exact: true }),
      ).toBeVisible();
      await expect(drawer.getByText("Заказчик", { exact: true })).toBeVisible();
      await expect(
        drawer.getByText("Поставщик", { exact: true }),
      ).toBeVisible();
      await expect(
        drawer.getByText("Разбивка факторов риска", { exact: true }),
      ).toBeVisible();
      await expect(drawer.getByText(/вклад: \+\d/i).first()).toBeVisible();
      await expect(drawer.getByText(/Участники закупки/)).toBeVisible();
      await expect(drawer.getByText(/Точность\s+0%/)).toHaveCount(0);
      await expect(
        drawer.getByRole("button", {
          name: /решено|отменить решение|назначить/i,
        }),
      ).toHaveCount(0);
      expect(
        await drawer.evaluate(
          (element) => element.scrollWidth <= element.clientWidth,
        ),
      ).toBe(true);

      const companyLink = drawer
        .locator('a[href*="/indicators/company-search"]')
        .first();
      const companyHref = await companyLink.getAttribute("href");
      const companyBinParameter = companyHref
        ? new URL(companyHref, page.url()).searchParams.get("bin")
        : null;
      const companyBin = companyBinParameter
        ? String(JSON.parse(companyBinParameter))
        : null;
      expect(companyBin).toMatch(/^\d{12}$/);

      await page.keyboard.press("Escape");
      await expect(drawer).toBeHidden();
      await expect(trigger).toBeFocused();

      await trigger.click();
      await drawer
        .locator('a[href*="/indicators/company-search"]')
        .first()
        .click();
      await expect(page).toHaveURL(/\/indicators\/company-search\?/);
      await expect
        .poll(() => {
          const parameter = new URL(page.url()).searchParams.get("bin");
          return parameter ? String(JSON.parse(parameter)) : null;
        })
        .toBe(companyBin);
    }
  });
}

for (const route of indicatorRoutes) {
  test(`indicator route ${route.path} renders read-only filters`, async ({
    page,
    request,
  }) => {
    await authenticatePage(page, request);
    await expectRoute(page, route);
    await expect(page.getByText("Искать по полю").first()).toBeVisible();
    await expect(page.getByText("Значение для поиска").first()).toBeVisible();
    await expectNonEmptyTable(page);
    await expect(
      page.getByRole("button", { name: /решено|отменить решение|назначить/i }),
    ).toHaveCount(0);
  });
}

test("indicator filters round-trip in the URL and keep export context", async ({
  page,
  request,
}) => {
  await authenticatePage(page, request);
  await page.goto("/indicators/accelerated-payments", {
    waitUntil: "domcontentloaded",
  });
  await expectNonEmptyTable(page);
  const indicatorID = (
    await page.locator("tbody tr").first().locator("td").first().innerText()
  ).trim();
  expect(indicatorID).toMatch(/^\d+$/);

  await page.goto("/indicators/accelerated-payments?page=2&searchVariant=id", {
    waitUntil: "domcontentloaded",
  });
  const searchInput = page.getByPlaceholder("Введите ID записи");
  await expect(async () => {
    await searchInput.fill(indicatorID);
    expect(new URL(page.url()).searchParams.get("searchText")).toBe(
      JSON.stringify(indicatorID),
    );
  }).toPass();
  expect(new URL(page.url()).searchParams.get("page")).toBe("1");

  const activeFilters = page.getByLabel("Применённые фильтры");
  await expect(activeFilters).toContainText(indicatorID);
  await page.reload({ waitUntil: "domcontentloaded" });
  await expect(page.getByPlaceholder("Введите ID записи")).toHaveValue(
    indicatorID,
  );
  await expectNonEmptyTable(page);

  await page.getByRole("button", { name: "Выгрузка" }).click();
  await expect(page.getByRole("dialog")).toContainText(`id:${indicatorID}`);
  await expect(page.getByRole("dialog")).toContainText("Текущая страница (1)");
  await page.getByRole("button", { name: "Отмена" }).click();

  await page.getByRole("button", { name: "Сбросить все" }).click();
  await expect
    .poll(() => new URL(page.url()).searchParams.get("searchText"))
    .toBeNull();
  await expect(activeFilters).toHaveCount(0);
});

test("anonymous users cannot open read-only analytics", async ({ page }) => {
  await page.goto("/indicators/accelerated-payments", {
    waitUntil: "domcontentloaded",
  });
  await expect(page).toHaveURL(/\/login/);
});

test("home redirects to the read-only overview", async ({ page, request }) => {
  await authenticatePage(page, request);
  await page.goto("/home", { waitUntil: "domcontentloaded" });
  await expect(page).toHaveURL(/\/visualization/);
});

test("admin route renders when role available", async ({ page, request }) => {
  const session = await authenticatePage(page, request);
  const roles = session.user.roles as readonly (number | string)[] | undefined;

  expect(
    Array.isArray(roles) && hasRole(roles, UserRole.ADMIN, "USER_ROLE_ADMIN"),
    "Admin route requires admin credentials",
  ).toBe(true);

  await expectRoute(page, {
    path: "/admin",
    expectedText: ["Администрирование", "Пользователи", "Выгрузки"],
  });
});
