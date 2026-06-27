import type { Page } from "@playwright/test";
import { expect, test } from "@playwright/test";
import { authenticatePage } from "./support/auth";

const TOP_COMPANY_BIN = "941240000193";
const YEARLY_COMPANY_BIN = "060140014281";
const YEAR_WITH_DATA = "2023";

async function gotoPath(page: Page, path: string) {
  try {
    await page.goto(path, { waitUntil: "domcontentloaded" });
  } catch (error) {
    if (
      !(error instanceof Error) ||
      !error.message.includes("net::ERR_ABORTED")
    ) {
      throw error;
    }
  }
  await expect(page).toHaveURL(
    new RegExp(path.split("?")[0].replace(/[.*+?^${}()|[\]\\]/g, "\\$&")),
  );
}

test("top companies and BIN deep link render company indicators", async ({
  page,
  request,
}) => {
  await authenticatePage(page, request);
  await page
    .getByRole("listitem")
    .filter({ hasText: "Поиск компаний" })
    .getByRole("link")
    .click();
  await expect(page).toHaveURL(/\/indicators\/company-search/);

  await expect(page.getByRole("tab", { name: "Топ компаний" })).toBeVisible();
  await expect(page.getByText(TOP_COMPANY_BIN).first()).toBeVisible({
    timeout: 15_000,
  });
  await expect(page.getByText("По числу индикаторов")).toBeVisible();

  await gotoPath(
    page,
    `/indicators/company-search?bin=${TOP_COMPANY_BIN}&tab=indicators`,
  );

  await expect(
    page.getByRole("tab", { name: "По компании (БИН)" }),
  ).toHaveAttribute("data-state", "active");
  await expect(page.getByText(`БИН: ${TOP_COMPANY_BIN}`)).toBeVisible();

  await gotoPath(
    page,
    `/indicators/company-search?bin=${YEARLY_COMPANY_BIN}&tab=indicators`,
  );
  await expect(page.getByText(`БИН: ${YEARLY_COMPANY_BIN}`)).toBeVisible();

  await page.getByRole("combobox").click();
  await page.getByRole("option", { name: YEAR_WITH_DATA }).first().click();

  await expect(
    page.getByRole("combobox").filter({ hasText: YEAR_WITH_DATA }),
  ).toBeVisible();
  await expect(page.getByText(/Всего за все годы:/)).toHaveCount(0);
});
