import type { Interceptor } from "@connectrpc/connect";
import { createClient } from "@connectrpc/connect";
import { createConnectTransport } from "@connectrpc/connect-web";
import { expect, test } from "@playwright/test";
import { CompanyIndicatorsService } from "../src/gen/company_indicators/v1/company_indicators_pb";
import { authenticatePage, loginViaApi } from "./support/auth";
import { readE2EEnv } from "./support/env";

function createAuthenticatedTransport(accessToken: string) {
  const env = readE2EEnv();
  const authInterceptor: Interceptor = (next) => async (req) => {
    req.header.set("Authorization", `Bearer ${accessToken}`);
    return next(req);
  };

  return createConnectTransport({
    baseUrl: env.apiBaseUrl,
    interceptors: [authInterceptor],
  });
}

test("top companies and BIN deep link render company indicators", async ({
  page,
  request,
}) => {
  const session = await loginViaApi(request);
  const companies = createClient(
    CompanyIndicatorsService,
    createAuthenticatedTransport(session.accessToken),
  );
  const topCompanies = await companies.searchCompanies({
    query: "",
    pagination: { page: 1, limit: 20 },
  });
  const company = topCompanies.companies.find((item) => item.company?.bin);

  expect(company?.company?.bin).toBeTruthy();

  await authenticatePage(page, request);
  await page.goto("/indicators/company-search");

  await expect(page.getByRole("tab", { name: "Топ компаний" })).toBeVisible();
  await expect(page.getByText(company!.company!.bin).first()).toBeVisible();
  await expect(page.getByText("По числу индикаторов")).toBeVisible();

  const summary = await companies.getCompanyIndicatorsSummary({
    bin: company!.company!.bin,
  });
  const selectedYear = summary.summary?.indicatorStats
    .flatMap((stat) => stat.yearlyCounts)
    .find((item) => item.count > 0)?.year;

  test.skip(!selectedYear, "No yearly indicator data for company-search seed");

  await page.goto(
    `/indicators/company-search?bin=${company!.company!.bin}&tab=indicators`,
  );

  await expect(
    page.getByRole("tab", { name: "По компании (БИН)" }),
  ).toHaveAttribute("data-state", "active");
  await expect(page.getByText(`БИН: ${company!.company!.bin}`)).toBeVisible();

  await page.getByText("Все годы").click();
  await page.getByRole("option", { name: String(selectedYear) }).click();

  await expect(page.getByText("за выбранный год").first()).toBeVisible();
  await expect(page.getByText(/Всего за все годы:/).first()).toBeVisible();
});
