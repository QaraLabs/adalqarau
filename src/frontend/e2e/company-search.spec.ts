import { expect, test } from "@playwright/test";
import { authenticatePage } from "./support/auth";

const TOP_COMPANY_BIN = "941240000193";
const YEARLY_COMPANY_BIN = "060140014281";
const YEAR_WITH_DATA = "2023";

test("top companies and BIN deep link render company indicators", async ({
  page,
  request,
}) => {
  await authenticatePage(page, request);
  await page.goto("/indicators/company-search");

  await expect(page.getByRole("tab", { name: "Топ компаний" })).toBeVisible();
  await expect(page.getByText(TOP_COMPANY_BIN).first()).toBeVisible({
    timeout: 15_000,
  });
  await expect(page.getByText("По числу индикаторов")).toBeVisible();

  await page.goto(
    `/indicators/company-search?bin=${TOP_COMPANY_BIN}&tab=indicators`,
  );

  await expect(
    page.getByRole("tab", { name: "По компании (БИН)" }),
  ).toHaveAttribute("data-state", "active");
  await expect(page.getByText(`БИН: ${TOP_COMPANY_BIN}`)).toBeVisible();

  await page.goto(
    `/indicators/company-search?bin=${YEARLY_COMPANY_BIN}&tab=indicators`,
  );
  await expect(page.getByText(`БИН: ${YEARLY_COMPANY_BIN}`)).toBeVisible();

  await page.getByRole("combobox").filter({ hasText: "Все годы" }).click();
  await page.getByRole("option", { name: YEAR_WITH_DATA }).click();

  await expect(page.getByText("за выбранный год").first()).toBeVisible();
  await expect(page.getByText(/Всего за все годы:/).first()).toBeVisible();
});
