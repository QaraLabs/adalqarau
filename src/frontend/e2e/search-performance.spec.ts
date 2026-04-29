import type { Interceptor } from "@connectrpc/connect";
import { createClient } from "@connectrpc/connect";
import { createConnectTransport } from "@connectrpc/connect-web";
import { expect, test } from "@playwright/test";
import { CompanyIndicatorsService } from "../src/gen/company_indicators/v1/company_indicators_pb";
import { SuperDumpingService } from "../src/gen/super_dumping/v1/super_dumping_pb";
import { loginViaApi } from "./support/auth";
import { readE2EEnv } from "./support/env";

const maxSearchDurationMs = 1_000;
const maxApiSetupAttempts = 3;

async function withApiSetupRetry<T>(operation: () => Promise<T>) {
  let lastError: unknown;

  for (let attempt = 1; attempt <= maxApiSetupAttempts; attempt += 1) {
    try {
      return await operation();
    } catch (error) {
      lastError = error;

      if (attempt === maxApiSetupAttempts) break;

      await new Promise((resolve) => setTimeout(resolve, attempt * 500));
    }
  }

  throw lastError;
}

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

async function expectCompletesWithin<T>(
  label: string,
  operation: () => Promise<T>,
) {
  const startedAt = performance.now();
  const result = await operation();
  const durationMs = performance.now() - startedAt;

  expect(
    durationMs,
    `${label} took ${Math.round(durationMs)}ms`,
  ).toBeLessThanOrEqual(maxSearchDurationMs);

  return result;
}

async function findSearchSeed(
  superDumping: ReturnType<typeof createClient<typeof SuperDumpingService>>,
) {
  for (let page = 1; page <= 5; page += 1) {
    const contractsPage = await withApiSetupRetry(() =>
      superDumping.getSuperDumpingContracts({
        pagination: { page, limit: 20 },
      }),
    );
    const contract = contractsPage.contracts.find(
      (item) =>
        item.id &&
        item.customer?.bin?.length === 12 &&
        item.supplier?.bin &&
        (item.customer.name || item.supplier.name),
    );

    if (!contract) continue;

    const companyName = (contract.customer!.name || contract.supplier!.name)
      .split(/\s+/)
      .find((part) => part.length >= 2);

    if (companyName) {
      return {
        bin: contract.customer!.bin,
        companyName,
        contractId: contract.id,
      };
    }
  }

  throw new Error(
    "Failed to find a contract suitable for search performance e2e",
  );
}

test("company and contract searches complete within one second", async ({
  request,
}) => {
  const session = await loginViaApi(request);
  const transport = createAuthenticatedTransport(session.accessToken);
  const companies = createClient(CompanyIndicatorsService, transport);
  const superDumping = createClient(SuperDumpingService, transport);
  const { bin, companyName, contractId } = await findSearchSeed(superDumping);

  await companies.searchCompanies({
    query: bin,
    pagination: { page: 1, limit: 10 },
  });
  await superDumping.getSuperDumpingContracts({
    pagination: { page: 1, limit: 20 },
    searchText: { id: String(contractId) },
  });
  await companies.searchCompanies({
    query: companyName,
    pagination: { page: 1, limit: 10 },
  });
  await companies.searchCompanies({
    query: "",
    pagination: { page: 1, limit: 20 },
  });
  await companies.getCompanyIndicatorsSummary({ bin });
  await companies.getCompanyIndicators({
    bin,
    pagination: { page: 1, limit: 20 },
  });

  const topCompaniesSearch = await expectCompletesWithin(
    "top companies search",
    () =>
      companies.searchCompanies({
        query: "",
        pagination: { page: 1, limit: 20 },
      }),
  );

  expect(topCompaniesSearch.companies.length).toBeGreaterThan(0);

  const binSearch = await expectCompletesWithin("BIN search", () =>
    companies.searchCompanies({
      query: bin,
      pagination: { page: 1, limit: 10 },
    }),
  );

  expect(
    binSearch.companies.some((item) => item.company?.bin === bin),
  ).toBeTruthy();

  const nameSearch = await expectCompletesWithin("company name search", () =>
    companies.searchCompanies({
      query: companyName,
      pagination: { page: 1, limit: 10 },
    }),
  );

  expect(nameSearch.companies.length).toBeGreaterThan(0);

  const idSearch = await expectCompletesWithin("contract ID search", () =>
    superDumping.getSuperDumpingContracts({
      pagination: { page: 1, limit: 20 },
      searchText: { id: String(contractId) },
    }),
  );

  expect(
    idSearch.contracts.some((item) => item.id === contractId),
  ).toBeTruthy();

  const companySummary = await expectCompletesWithin(
    "company indicators summary",
    () => companies.getCompanyIndicatorsSummary({ bin }),
  );

  expect(companySummary.company?.bin).toBe(bin);
  expect(companySummary.summary?.indicatorStats.length ?? 0).toBeGreaterThan(0);

  const companyIndicators = await expectCompletesWithin(
    "company indicators page",
    () =>
      companies.getCompanyIndicators({
        bin,
        pagination: { page: 1, limit: 20 },
      }),
  );

  expect(companyIndicators.company?.bin).toBe(bin);
});
