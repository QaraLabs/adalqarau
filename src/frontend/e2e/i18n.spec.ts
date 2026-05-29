import { expect, test } from "@playwright/test";
import { authenticatePage } from "./support/auth";

test("language switcher changes public UI and persists after reload", async ({
  page,
}) => {
  await page.goto("/");

  await page.getByRole("button", { name: "Язык" }).click();
  await page.getByRole("menuitem", { name: "Қазақша" }).click();

  await expect(page.getByText("Сатып алуға әділ көзқарас")).toBeVisible();
  await page.reload();
  await expect(page.getByText("Сатып алуға әділ көзқарас")).toBeVisible();
});

test("profile logout clears the session and keeps selected language", async ({
  page,
  request,
}) => {
  await page.addInitScript(() => {
    window.localStorage.setItem("adalq-locale", "en");
  });
  await authenticatePage(page, request);

  await page.goto("/account");
  await expect(page.getByRole("heading", { name: "Profile" })).toBeVisible();

  await page.getByRole("button", { name: "Log out of account" }).click();

  await expect(page).toHaveURL(/\/login/);
  await expect(page.getByRole("heading", { name: "Sign in" })).toBeVisible();
});
