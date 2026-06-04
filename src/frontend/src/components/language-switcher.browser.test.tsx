import { expect, test } from "vitest";
import { render } from "vitest-browser-react";
import { LanguageSwitcher } from "@/components/language-switcher";
import { setLocale } from "@/paraglide/runtime.js";

test("renders the English language trigger and menu options", async () => {
  setLocale("en", { reload: false });

  const screen = await render(<LanguageSwitcher />);

  await expect
    .element(screen.getByRole("button", { name: "Language" }))
    .toBeVisible();
  await expect.element(screen.getByText("EN")).toBeVisible();

  await screen.getByRole("button", { name: "Language" }).click();

  await expect.element(screen.getByText("Language")).toBeVisible();
  await expect.element(screen.getByText("Русский")).toBeVisible();
  await expect.element(screen.getByText("English")).toBeVisible();
  await expect.element(screen.getByText("Қазақша")).toBeVisible();
});

test("uses localized trigger labels for the current locale", async () => {
  setLocale("kk", { reload: false });

  const screen = await render(<LanguageSwitcher />);

  await expect
    .element(screen.getByRole("button", { name: "Тіл" }))
    .toBeVisible();
  await expect.element(screen.getByText("KK")).toBeVisible();
});
