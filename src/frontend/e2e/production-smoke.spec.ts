import { expect, test } from "@playwright/test";
import { authenticatePage } from "./support/auth";
import { readE2EEnv } from "./support/env";

test("production site opens authenticated home dashboard", async ({
  page,
  request,
}) => {
  const env = readE2EEnv();
  test.skip(
    env.mode !== "production",
    "Production smoke runs only in production mode",
  );

  await authenticatePage(page, request);

  await page.goto("/home");
  await expect(page.getByText("Сегодня в работе")).toBeVisible();
  await expect(page.getByText("Мои задачи")).toBeVisible();
});
