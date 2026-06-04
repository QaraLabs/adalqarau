import { beforeEach, expect, test } from "vitest";
import { render } from "vitest-browser-react";
import ThemeToggle from "@/components/theme-toggle";

function setThemeCookie(value: string) {
  document.cookie = `theme=${value}; Path=/; SameSite=Lax`;
}

function clearThemeCookie() {
  document.cookie = "theme=; Max-Age=0; Path=/; SameSite=Lax";
}

function mockPrefersDark(matches: boolean) {
  window.matchMedia = (query) => ({
    matches,
    media: query,
    onchange: null,
    addEventListener: () => undefined,
    removeEventListener: () => undefined,
    addListener: () => undefined,
    removeListener: () => undefined,
    dispatchEvent: () => false,
  });
}

beforeEach(() => {
  clearThemeCookie();
  document.documentElement.classList.remove("light", "dark");
  document.documentElement.removeAttribute("data-theme");
  document.documentElement.style.colorScheme = "";
  mockPrefersDark(false);
});

test("applies automatic light mode when no stored theme exists", async () => {
  await render(<ThemeToggle />);

  await expect.element(document.documentElement).toHaveClass("light");
  expect(document.documentElement).not.toHaveAttribute("data-theme");
  expect(document.documentElement.style.colorScheme).toBe("light");
});

test("applies a stored dark theme on mount", async () => {
  setThemeCookie("dark");

  await render(<ThemeToggle />);

  await expect.element(document.documentElement).toHaveClass("dark");
  expect(document.documentElement).toHaveAttribute("data-theme", "dark");
  expect(document.documentElement.style.colorScheme).toBe("dark");
});

test("cycles theme modes and persists each selected mode", async () => {
  const screen = await render(<ThemeToggle />);
  const button = screen.getByRole("button", { name: "Switch theme" });

  await button.click();
  await expect.element(document.documentElement).toHaveClass("light");
  expect(document.cookie).toContain("theme=light");

  await button.click();
  await expect.element(document.documentElement).toHaveClass("dark");
  expect(document.cookie).toContain("theme=dark");

  await button.click();
  await expect.element(document.documentElement).toHaveClass("light");
  expect(document.cookie).toContain("theme=auto");
  expect(document.documentElement).not.toHaveAttribute("data-theme");
});
