import type { Interceptor } from "@connectrpc/connect";
import { createClient } from "@connectrpc/connect";
import { createConnectTransport } from "@connectrpc/connect-web";
import type { AuthSession } from "./support/auth";
import { AcceleratedPaymentsService } from "../proto/accelerated_payments/v1/accelerated_payments_pb";
import {
  DeviationType,
  AnomalousPricesService,
} from "../proto/anomalous_prices/v1/anomalous_prices_pb";
import { CompanyIndicatorsService } from "../proto/company_indicators/v1/company_indicators_pb";
import { ContractFragmentationService } from "../proto/contract_fragmentation/v1/contract_fragmentation_pb";
import { ContractSumIncreaseService } from "../proto/contract_sum_increase/v1/contract_sum_increase_pb";
import { HomeService } from "../proto/home/v1/home_pb";
import { JointBiddersService } from "../proto/joint_bidders/v1/joint_bidders_pb";
import { MinimalDumpingService } from "../proto/minimal_dumping/v1/minimal_dumping_pb";
import { PartnershipIntensityService } from "../proto/partnership_intensity/v1/partnership_intensity_pb";
import { IndicatorStatus } from "../proto/shared/v1/shared_pb";
import { SuperDumpingService } from "../proto/super_dumping/v1/super_dumping_pb";
import { SuspiciousContractsService } from "../proto/suspicious_contracts/v1/suspicious_contracts_pb";
import { VisualizationService } from "../proto/visualization/v1/visualization_pb";
import { generateCompanyReportRemotely } from "./support/api";
import {
  authenticatedUsername,
  AUTHULA_SESSION_COOKIE,
  loginViaApi,
} from "./support/auth";
import {
  captureCompanyReportsSnapshot,
  expectCompanyReportCreated,
  prepareCompanyReportMutation,
  restoreCompanyReportsSnapshot,
} from "./support/db";
import { readE2EEnv } from "./support/env";
import { expect, test } from "./support/mutation-test";

const maxSearchDurationMs = 3_500;
const maxApiSetupAttempts = 3;

type ServiceProbe = {
  name: string;
  run: () => Promise<unknown>;
};

function findFirstCollection(response: Record<string, unknown>) {
  const seen = new Set<unknown>();
  const stack: unknown[] = [response];

  while (stack.length > 0) {
    const value = stack.pop();
    if (Array.isArray(value)) return value;

    if (!value || typeof value !== "object" || seen.has(value)) continue;
    seen.add(value);
    stack.push(...Object.values(value as Record<string, unknown>));
  }

  return undefined;
}

function assertResponsePayload(response: unknown, label: string) {
  expect(typeof response).toBe("object");
  expect(response).toBeTruthy();

  const collection = findFirstCollection(response as Record<string, unknown>);
  expect(collection, `${label} should return structured payload`).toBeTruthy();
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

function createAuthenticatedTransport(session: AuthSession) {
  const env = readE2EEnv();
  const authInterceptor: Interceptor = (next) => async (req) => {
    req.header.set(
      "Cookie",
      `${AUTHULA_SESSION_COOKIE}=${session.authulaSessionCookie.value}`,
    );
    return next(req);
  };

  return createConnectTransport({
    baseUrl: env.apiBaseUrl,
    interceptors: [authInterceptor],
  });
}

type AuthenticatedApiFixtures = {
  session: AuthSession;
  transport: ReturnType<typeof createAuthenticatedTransport>;
};

const authenticatedTest = test.extend<AuthenticatedApiFixtures>({
  session: async ({ request }, provide) => {
    await provide(await loginViaApi(request));
  },
  transport: async ({ session }, provide) => {
    await provide(createAuthenticatedTransport(session));
  },
});

async function findSearchSeed(
  companies: ReturnType<typeof createClient<typeof CompanyIndicatorsService>>,
) {
  for (let page = 1; page <= 5; page += 1) {
    const searchResult = await withApiSetupRetry(() =>
      companies.searchCompanies({
        query: "",
        pagination: { page, limit: 20 },
      }),
    );

    const bin = searchResult.companies?.[0]?.company?.bin;
    if (typeof bin === "string" && bin.length === 12) return bin;
  }

  throw new Error("Failed to find a BIN in company search for e2e bootstrap");
}

function buildIndicatorServiceMatrix(
  transport: ReturnType<typeof createAuthenticatedTransport>,
): ServiceProbe[] {
  const accelerated = createClient(AcceleratedPaymentsService, transport);
  const anomalous = createClient(AnomalousPricesService, transport);
  const contractFragmentation = createClient(
    ContractFragmentationService,
    transport,
  );
  const contractSumIncrease = createClient(
    ContractSumIncreaseService,
    transport,
  );
  const jointBidders = createClient(JointBiddersService, transport);
  const minimalDumping = createClient(MinimalDumpingService, transport);
  const partnershipIntensity = createClient(
    PartnershipIntensityService,
    transport,
  );
  const superDumping = createClient(SuperDumpingService, transport);

  const baseIndicatorRequest = {
    pagination: { page: 1, limit: 10 },
    year: 2016,
    sortCriteria: [],
    faktTradeMethod: "",
    status: IndicatorStatus.IN_REVIEW,
  };

  const anomalousIndicatorRequest = {
    ...baseIndicatorRequest,
    deviationType: DeviationType.UNSPECIFIED,
    truCode: "",
    regions: [],
  };

  const jointBiddersRequest = {
    pagination: { page: 1, limit: 10 },
    year: 2016,
    sortCriteria: [],
    regions: [],
    status: IndicatorStatus.IN_REVIEW,
    filterBins: [],
    participantCount: 2,
  };

  return [
    {
      name: "accelerated_payments.list",
      run: () =>
        accelerated.getAcceleratedPayments({
          ...baseIndicatorRequest,
        }),
    },
    {
      name: "anomalous_prices.list",
      run: () =>
        anomalous.getAnomalousPrices({
          ...anomalousIndicatorRequest,
        }),
    },
    {
      name: "contract_fragmentation.list",
      run: () =>
        contractFragmentation.getContractFragmentations({
          ...baseIndicatorRequest,
          truCode: "",
        }),
    },
    {
      name: "contract_sum_increase.list",
      run: () =>
        contractSumIncrease.getContractSumIncreases({
          ...baseIndicatorRequest,
        }),
    },
    {
      name: "joint_bidders.list",
      run: () =>
        jointBidders.getJointBidders({
          ...jointBiddersRequest,
        }),
    },
    {
      name: "minimal_dumping.list",
      run: () =>
        minimalDumping.getMinimalDumpingContracts({
          ...baseIndicatorRequest,
        }),
    },
    {
      name: "partnership_intensity.list",
      run: () =>
        partnershipIntensity.getPartnershipIntensities({
          ...baseIndicatorRequest,
        }),
    },
    {
      name: "super_dumping.list",
      run: () =>
        superDumping.getSuperDumpingContracts({
          ...baseIndicatorRequest,
        }),
    },
  ];
}

function suspiciousListRequest() {
  return {
    page: 1,
    pageSize: 20,
    fromDate: "2016-01-01",
    toDate: new Date().toISOString().slice(0, 10),
    riskLevel: "",
    sortBy: "score",
    sortOrder: "desc",
    statusIds: [],
    customerBin: "",
    supplierBin: "",
    faktTradeMethod: "",
  };
}

authenticatedTest(
  "home APIs return structured payloads within the duration bound",
  async ({ transport }) => {
    const home = createClient(HomeService, transport);

    const homeSummary = await expectCompletesWithin(
      "home.getIndicatorsSummary",
      () => home.getIndicatorsSummary({ year: new Date().getFullYear() }),
    );
    assertResponsePayload(homeSummary, "HomeService.getIndicatorsSummary");

    const myTasks = await expectCompletesWithin("home.getMyTasks", () =>
      home.getMyTasks({ limit: 10 }),
    );
    assertResponsePayload(myTasks, "HomeService.getMyTasks");

    const recentDecisions = await expectCompletesWithin(
      "home.getRecentDecisions",
      () => home.getRecentDecisions({ limit: 10 }),
    );
    assertResponsePayload(recentDecisions, "HomeService.getRecentDecisions");
  },
);

authenticatedTest(
  "visualization APIs return structured payloads within the duration bound",
  async ({ transport }) => {
    const visualization = createClient(VisualizationService, transport);

    const vizMarket = await expectCompletesWithin(
      "visualization.getMarketStats",
      () => visualization.getMarketStats({ fromYear: 2016, toYear: 2026 }),
    );
    assertResponsePayload(vizMarket, "VisualizationService.getMarketStats");

    const vizCompetition = await expectCompletesWithin(
      "visualization.getTenderCompetition",
      () =>
        visualization.getTenderCompetition({ fromYear: 2016, toYear: 2026 }),
    );
    assertResponsePayload(
      vizCompetition,
      "VisualizationService.getTenderCompetition",
    );

    const vizDistribution = await expectCompletesWithin(
      "visualization.getTenderDistribution",
      () =>
        visualization.getTenderDistribution({
          year: new Date().getFullYear(),
          maxParticipants: 10,
          excludeDirectProcurement: false,
        }),
    );
    assertResponsePayload(
      vizDistribution,
      "VisualizationService.getTenderDistribution",
    );

    const vizByRegion = await expectCompletesWithin(
      "visualization.getIndicatorsByRegion",
      () =>
        visualization.getIndicatorsByRegion({
          year: new Date().getFullYear(),
        }),
    );
    assertResponsePayload(
      vizByRegion,
      "VisualizationService.getIndicatorsByRegion",
    );

    const vizByYear = await expectCompletesWithin(
      "visualization.getIndicatorsByYear",
      () => visualization.getIndicatorsByYear({ fromYear: 2016, toYear: 2026 }),
    );
    assertResponsePayload(
      vizByYear,
      "VisualizationService.getIndicatorsByYear",
    );
  },
);

authenticatedTest(
  "suspicious contracts APIs return structured payloads within the duration bound",
  async ({ transport }) => {
    const suspicious = createClient(SuspiciousContractsService, transport);

    const suspiciousList = await expectCompletesWithin(
      "suspicious_contracts.getSuspiciousContracts",
      () => suspicious.getSuspiciousContracts(suspiciousListRequest()),
    );
    assertResponsePayload(
      suspiciousList,
      "SuspiciousContractsService.getSuspiciousContracts",
    );

    const suspiciousWeights = await expectCompletesWithin(
      "suspicious_contracts.getIndicatorWeights",
      () => suspicious.getIndicatorWeights({}),
    );
    assertResponsePayload(
      suspiciousWeights,
      "SuspiciousContractsService.getIndicatorWeights",
    );
  },
);

authenticatedTest(
  "company indicator APIs return structured payloads within the duration bound",
  async ({ transport }) => {
    const companies = createClient(CompanyIndicatorsService, transport);
    const topBin = await findSearchSeed(companies);

    const companySummary = await expectCompletesWithin(
      "company_indicators.getCompanyIndicatorsSummary",
      () =>
        companies.getCompanyIndicatorsSummary({
          bin: topBin,
          year: new Date().getFullYear(),
        }),
    );
    assertResponsePayload(
      companySummary,
      "CompanyIndicatorsService.getCompanyIndicatorsSummary",
    );

    const companyIndicators = await expectCompletesWithin(
      "company_indicators.getCompanyIndicators",
      () =>
        companies.getCompanyIndicators({
          bin: topBin,
          year: new Date().getFullYear(),
          pagination: { page: 1, limit: 20 },
        }),
    );
    assertResponsePayload(
      companyIndicators,
      "CompanyIndicatorsService.getCompanyIndicators",
    );
  },
);

authenticatedTest(
  "company report generation rolls back database and object storage",
  async ({ session, transport, rollback }) => {
    authenticatedTest.setTimeout(600_000);

    const companies = createClient(CompanyIndicatorsService, transport);
    const topBin = await findSearchSeed(companies);
    const username = authenticatedUsername(session);
    const snapshot = await captureCompanyReportsSnapshot(username, topBin);
    rollback.add(() => restoreCompanyReportsSnapshot(snapshot));

    await prepareCompanyReportMutation(snapshot);
    const companyReport = await generateCompanyReportRemotely(
      topBin,
      new Date().getFullYear(),
      session,
    );
    await expectCompanyReportCreated(snapshot);
    expect(
      typeof companyReport.url === "string" ||
        companyReport.connectionClosedAfterGeneration === true,
    ).toBe(true);
  },
);

authenticatedTest(
  "indicator service matrix returns structured payloads within the duration bound",
  async ({ transport }) => {
    for (const probe of buildIndicatorServiceMatrix(transport)) {
      const response = await expectCompletesWithin(
        `indicators.${probe.name}`,
        probe.run,
      );
      assertResponsePayload(response, `Indicator service ${probe.name}`);
    }
  },
);
