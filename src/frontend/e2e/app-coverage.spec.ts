import type { Page } from "@playwright/test";
import { expect, test } from "@playwright/test";
import { authenticatePage } from "./support/auth";

type RouteCoverage = {
  path: string;
  expectedText: string[];
};

const publicRoutes: RouteCoverage[] = [
  {
    path: "/",
    expectedText: ["AdalQarau", "Аналитика рисков", "Рабочие разделы"],
  },
  {
    path: "/login",
    expectedText: ["Вход в систему", "Логин", "Пароль"],
  },
];

const authenticatedRoutes: RouteCoverage[] = [
  {
    path: "/home",
    expectedText: ["Сегодня в работе", "Мои задачи"],
  },
  {
    path: "/visualization",
    expectedText: ["Аналитика", "Количество индикаторов по годам"],
  },
  {
    path: "/suspicious-contracts",
    expectedText: ["Подозрительные договоры", "Раздел превентивного контроля"],
  },
  {
    path: "/unloads",
    expectedText: ["Выгрузки и отчёты", "Создать выгрузку"],
  },
  {
    path: "/indicators/company-search",
    expectedText: ["Поиск компаний", "Топ компаний", "По компании (БИН)"],
  },
  {
    path: "/faq",
    expectedText: ["Справка", "Что такое AdalQarau?", "Поддержка"],
  },
  {
    path: "/account",
    expectedText: ["Профиль", "Смена пароля", "Telegram"],
  },
];

const indicatorRoutes: RouteCoverage[] = [
  {
    path: "/indicators/contract-sum-increase",
    expectedText: ["Риск-индикатор", "Увеличение суммы договора"],
  },
  {
    path: "/indicators/contract-fragmentation",
    expectedText: ["Риск-индикатор", "Фрагментация договора"],
  },
  {
    path: "/indicators/super-dumping",
    expectedText: ["Риск-индикатор", "Сверхдемпинговые договоры"],
  },
  {
    path: "/indicators/minimal-dumping",
    expectedText: ["Риск-индикатор", "Договоры с минимальным демпингом"],
  },
  {
    path: "/indicators/accelerated-payments",
    expectedText: ["Риск-индикатор", "Ускоренное согласование оплаты"],
  },
  {
    path: "/indicators/anomalous-prices",
    expectedText: ["Риск-индикатор", "Аномальные цены"],
  },
  {
    path: "/indicators/partnership-intensity",
    expectedText: ["Риск-индикатор", "Анализ интенсивности партнёрства"],
  },
  {
    path: "/indicators/joint-bidders",
    expectedText: ["Риск-индикатор", "Частые совместные участия в тендерах"],
  },
];

async function expectNoAppError(page: Page) {
  await expect(page.getByText("Something went wrong!")).toBeHidden();
  await expect(page.getByRole("button", { name: "Show Error" })).toBeHidden();
}

async function expectRoute(page: Page, route: RouteCoverage) {
  await page.goto(route.path);
  await expect(page).toHaveURL(
    new RegExp(`${route.path.replaceAll("/", "\\/")}`),
  );
  await expectNoAppError(page);

  for (const text of route.expectedText) {
    await expect(page.getByText(text).first()).toBeVisible();
  }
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
    await authenticatePage(page, request);
    await expectRoute(page, route);
  });
}

for (const route of indicatorRoutes) {
  test(`indicator route ${route.path} renders shared workflow`, async ({
    page,
    request,
  }) => {
    await authenticatePage(page, request);
    await expectRoute(page, route);
    await expect(
      page.getByPlaceholder("Поиск по текущей выборке"),
    ).toBeVisible();
  });
}

test("admin route renders for admin users", async ({ page, request }) => {
  const session = await authenticatePage(page, request);
  const roles = Array.isArray(session.user.roles) ? session.user.roles : [];

  test.skip(!roles.includes(2), "Admin route requires admin credentials");

  await expectRoute(page, {
    path: "/admin",
    expectedText: ["Администрация", "Пользователи", "Активность"],
  });
});

test("route coverage list includes every primary app section", () => {
  expect(authenticatedRoutes.map((route) => route.path)).toEqual([
    "/home",
    "/visualization",
    "/suspicious-contracts",
    "/unloads",
    "/indicators/company-search",
    "/faq",
    "/account",
  ]);
  expect(indicatorRoutes.map((route) => route.path)).toEqual([
    "/indicators/contract-sum-increase",
    "/indicators/contract-fragmentation",
    "/indicators/super-dumping",
    "/indicators/minimal-dumping",
    "/indicators/accelerated-payments",
    "/indicators/anomalous-prices",
    "/indicators/partnership-intensity",
    "/indicators/joint-bidders",
  ]);
});
