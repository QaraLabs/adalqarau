import { expect, test } from "@playwright/test";
import { authenticatePage, isAdmin } from "./support/auth";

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

async function requireAdmin(
  page: Parameters<typeof authenticatePage>[0],
  request: Parameters<typeof authenticatePage>[1],
) {
  const session = await authenticatePage(page, request);
  expect(isAdmin(session), "Testing indicators require admin credentials").toBe(
    true,
  );
}

test("ordinary sign-in remains Google-only", async ({ page }) => {
  await page.goto("/login", { waitUntil: "domcontentloaded" });

  await expect(page.getByRole("button", { name: "Google" })).toBeVisible();
  await expect(page.locator('input[type="password"]')).toHaveCount(0);
});

for (const indicator of adminIndicators) {
  test(`${indicator.title} renders in Russian for admins`, async ({
    page,
    request,
  }) => {
    await requireAdmin(page, request);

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
  await requireAdmin(page, request);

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
    await requireAdmin(page, request);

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
