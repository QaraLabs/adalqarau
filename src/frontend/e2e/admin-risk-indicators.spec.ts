import { expect, test } from "@playwright/test";
import { authenticatePage, isAdmin } from "./support/auth";
import { readE2EEnv } from "./support/env";

const adminIndicators = [
  {
    path: "/indicators/seasonal-year-end-spike",
    title: "Сезонный всплеск в конце года",
  },
  {
    path: "/indicators/duplicate-plan-costs",
    title: "Дублирование затрат в планах",
  },
  {
    path: "/indicators/unit-quantity-anomalies",
    title: "Аномалии цены за единицу ТРУ",
  },
];

test("local session helper is Russian and rejects invalid cookies", async ({
  page,
}) => {
  const env = readE2EEnv();
  const hostname = new URL(env.baseUrl).hostname;
  test.skip(
    env.mode !== "local" ||
      !["localhost", "127.0.0.1", "[::1]"].includes(hostname),
    "The dev-session helper only exists on a local loopback frontend",
  );

  await page.goto("/login/dev-session", { waitUntil: "domcontentloaded" });

  await expect(
    page.getByRole("heading", { name: "Локальная тестовая сессия" }),
  ).toBeVisible();
  await expect(page.getByLabel("Сессионный cookie")).toHaveAttribute(
    "type",
    "password",
  );

  const response = await page.request.post("/api/dev-session", {
    data: { value: "invalid-test-session" },
  });
  expect(response.status()).toBe(401);
});

for (const indicator of adminIndicators) {
  test(`${indicator.title} renders in Russian for admins`, async ({
    page,
    request,
  }) => {
    test.skip(
      !readE2EEnv().authulaSessionCookie,
      "Admin browser coverage requires E2E_AUTHULA_SESSION_COOKIE",
    );
    const session = await authenticatePage(page, request);
    test.skip(
      !isAdmin(session),
      "Testing indicators require admin credentials",
    );

    await page.goto(indicator.path, { waitUntil: "domcontentloaded" });
    await expect(
      page.getByRole("heading", { name: indicator.title }),
    ).toBeVisible();
    await expect(page.getByText("Тестирование").first()).toBeVisible();
    await expect(page.getByText("Искать по полю").first()).toBeVisible();
  });
}

test("unit-price anomaly explains its calculation in Russian", async ({
  page,
  request,
}) => {
  test.skip(
    !readE2EEnv().authulaSessionCookie,
    "Admin browser coverage requires E2E_AUTHULA_SESSION_COOKIE",
  );
  const session = await authenticatePage(page, request);
  test.skip(!isAdmin(session), "Testing indicators require admin credentials");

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

for (const indicator of adminIndicators) {
  test(`${indicator.title} ID sorting controls update the request`, async ({
    page,
    request,
  }) => {
    test.skip(
      !readE2EEnv().authulaSessionCookie,
      "Admin browser coverage requires E2E_AUTHULA_SESSION_COOKIE",
    );
    const session = await authenticatePage(page, request);
    test.skip(
      !isAdmin(session),
      "Testing indicators require admin credentials",
    );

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
