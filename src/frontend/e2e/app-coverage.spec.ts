import type { Page } from "@playwright/test";
import { expect, test } from "@playwright/test";
import { UserRole } from "@proto/shared/v1/shared_pb";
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
    expectedText: ["Увеличение суммы договора"],
  },
  {
    path: "/indicators/contract-fragmentation",
    expectedText: ["Фрагментация договора"],
  },
  {
    path: "/indicators/super-dumping",
    expectedText: ["Сверхдемпинговые договоры"],
  },
  {
    path: "/indicators/minimal-dumping",
    expectedText: ["Договоры с минимальным демпингом"],
  },
  {
    path: "/indicators/accelerated-payments",
    expectedText: ["Ускоренное согласование оплаты"],
  },
  {
    path: "/indicators/anomalous-prices",
    expectedText: ["Аномальные цены"],
  },
  {
    path: "/indicators/partnership-intensity",
    expectedText: ["Интенсивность партнерства"],
  },
  {
    path: "/indicators/joint-bidders",
    expectedText: ["Частые совместные участия в тендерах"],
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
    await expect(page.getByText("Искать по полю").first()).toBeVisible();
    await expect(page.getByText("Значение для поиска").first()).toBeVisible();
  });
}

test("viewer users are redirected from home to visualization", async ({
  page,
  request,
}) => {
  const session = await authenticatePage(page, request);
  const roles = session.user.roles as readonly (number | string)[] | undefined;

  const isViewerOnly = hasRole(roles, UserRole.VIEWER, "USER_ROLE_VIEWER");
  const isAdmin = hasRole(roles, UserRole.ADMIN, "USER_ROLE_ADMIN");

  if (isViewerOnly && !isAdmin) {
    await page.goto("/home", { waitUntil: "domcontentloaded" });
    await expect(page).toHaveURL(/\/visualization/);
    return;
  }

  await expectRoute(page, { path: "/home", expectedText: ["Мои задачи"] });
});

test("admin route renders when role available", async ({ page, request }) => {
  const session = await authenticatePage(page, request);
  const roles = session.user.roles as readonly (number | string)[] | undefined;

  test.skip(
    !Array.isArray(roles) || !hasRole(roles, UserRole.ADMIN, "USER_ROLE_ADMIN"),
    "Admin route requires admin credentials",
  );

  await expectRoute(page, {
    path: "/admin",
    expectedText: ["Администрирование", "Пользователи", "Активность"],
  });
});
