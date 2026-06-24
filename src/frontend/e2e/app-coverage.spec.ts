import type { Page } from "@playwright/test";
import { expect, test } from "@playwright/test";
import { UserRole } from "@/gen/shared/v1/shared_pb";
import { authenticatePage } from "./support/auth";
import { readE2EEnv } from "./support/env";

type RouteCoverage = {
  path: string;
  expectedText: string[];
};

const publicRoutes: RouteCoverage[] = [
  {
    path: "/",
    expectedText: [
      "Аналитика госзакупок Казахстана",
      "Смотрите, где в закупках Казахстана есть риск.",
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
    expectedText: ["Подозрительные договоры", "Поиск"],
  },
  {
    path: "/unloads",
    expectedText: ["Выгрузки и отчёты"],
  },
  {
    path: "/indicators/company-search",
    expectedText: ["Поиск компаний", "Топ компаний"],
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
    expectedText: ["Риск-индикатор", "Минимальный демпинг"],
  },
  {
    path: "/indicators/accelerated-payments",
    expectedText: ["Риск-индикатор"],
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
    expectedText: ["Риск-индикатор", "Совместные участники"],
  },
];

async function expectNoAppError(page: Page) {
  await expect(page.getByText("Something went wrong!")).toBeHidden();
  await expect(page.getByRole("button", { name: "Show Error" })).toBeHidden();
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
    await expect(page.getByText(new RegExp(text)).first()).toBeVisible();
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

test("viewer users are redirected from home to visualization", async ({
  page,
  request,
}) => {
  const session = await authenticatePage(page, request);
  const roles = session.user.roles as unknown as UserRole[] | undefined;

  const isViewerOnly = (roles ?? []).includes(UserRole.VIEWER);
  const isAdmin = (roles ?? []).includes(UserRole.ADMIN);

  if (isViewerOnly && !isAdmin) {
    await page.goto("/home", { waitUntil: "domcontentloaded" });
    await expect(page).toHaveURL(/\/visualization/);
    return;
  }

  await expectRoute(page, { path: "/home", expectedText: ["Мои задачи"] });
});

test("admin route renders when role available", async ({ page, request }) => {
  const session = await authenticatePage(page, request);
  const roles = session.user.roles as unknown as UserRole[] | undefined;

  test.skip(
    !Array.isArray(roles) || !roles.includes(UserRole.ADMIN),
    "Admin route requires admin credentials",
  );

  await expectRoute(page, {
    path: "/admin",
    expectedText: ["Администрация", "Пользователи", "Активность"],
  });
});
