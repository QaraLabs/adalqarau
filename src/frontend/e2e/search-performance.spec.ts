import type { DescService } from "@bufbuild/protobuf";
import type { Interceptor } from "@connectrpc/connect";
import { Code, ConnectError, createClient } from "@connectrpc/connect";
import { createConnectTransport } from "@connectrpc/connect-web";
import { expect, test } from "@playwright/test";
import { createHash } from "node:crypto";
import fs from "node:fs";
import { fileURLToPath } from "node:url";
import type { AuthSession } from "./support/auth";
import type { IndicatorLatencyWorkload } from "./support/env";
import latencyPolicy from "../../../testdata/api-latency-slo-policy.json" with { type: "json" };
import { AcceleratedPaymentsService } from "../proto/accelerated_payments/v1/accelerated_payments_pb";
import { AdminService } from "../proto/admin/v1/admin_pb";
import {
  DeviationType,
  AnomalousPricesService,
} from "../proto/anomalous_prices/v1/anomalous_prices_pb";
import { AuthService } from "../proto/auth/v1/auth_pb";
import {
  CompanyIndicatorsService,
  CompanySearchSort,
} from "../proto/company_indicators/v1/company_indicators_pb";
import { ContractFragmentationService } from "../proto/contract_fragmentation/v1/contract_fragmentation_pb";
import { ContractSumIncreaseService } from "../proto/contract_sum_increase/v1/contract_sum_increase_pb";
import { HomeService } from "../proto/home/v1/home_pb";
import { JointBiddersService } from "../proto/joint_bidders/v1/joint_bidders_pb";
import { MinimalDumpingService } from "../proto/minimal_dumping/v1/minimal_dumping_pb";
import { PartnershipIntensityService } from "../proto/partnership_intensity/v1/partnership_intensity_pb";
import { RiskIndicatorsService } from "../proto/risk_indicators/v1/risk_indicators_pb";
import { SortIndicator, SortOrder } from "../proto/shared/v1/shared_pb";
import { SuperDumpingService } from "../proto/super_dumping/v1/super_dumping_pb";
import { SuspiciousContractsService } from "../proto/suspicious_contracts/v1/suspicious_contracts_pb";
import { TelegramService } from "../proto/telegram/v1/telegram_pb";
import { UnloadExcelService } from "../proto/unload_excel/v1/unload_excel_pb";
import { VisualizationService } from "../proto/visualization/v1/visualization_pb";
import { loginViaApi } from "./support/auth";
import {
  indicatorLatencyWorkloads,
  latencyAcceptanceWorkloads,
  nearestRankPercentile,
  requireLatencySLOEnv,
} from "./support/env";

type LatencyAcceptanceWorkload = (typeof latencyAcceptanceWorkloads)[number];

const serverP95TargetMs = latencyPolicy.p95TargetMs;
const registeredUnaryServiceCount = latencyPolicy.registeredUnaryServiceCount;
const registeredUnaryRpcCount = latencyPolicy.registeredUnaryRpcCount;
const maxApiSetupAttempts = 3;
const latencyTestSetupAllowanceMs = 60_000;

const registeredServices: DescService[] = [
  AcceleratedPaymentsService,
  AdminService,
  AnomalousPricesService,
  AuthService,
  CompanyIndicatorsService,
  ContractFragmentationService,
  ContractSumIncreaseService,
  HomeService,
  JointBiddersService,
  MinimalDumpingService,
  PartnershipIntensityService,
  RiskIndicatorsService,
  SuperDumpingService,
  SuspiciousContractsService,
  TelegramService,
  UnloadExcelService,
  VisualizationService,
];

const jobStartProcedures = new Set(latencyPolicy.jobStartProcedures);

const longCompletionExclusions = new Set(
  Object.keys(latencyPolicy.longCompletionExclusions),
);

const optionalAuthProcedures = new Set<string>(
  latencyPolicy.auth.optionalProcedures,
);

const representativeProcedures = new Set([
  "/accelerated_payments.v1.AcceleratedPaymentsService/GetAcceleratedPayments",
  "/anomalous_prices.v1.AnomalousPricesService/GetAnomalousPrices",
  "/company_indicators.v1.CompanyIndicatorsService/GetCompanyIndicators",
  "/company_indicators.v1.CompanyIndicatorsService/GetCompanyIndicatorsSummary",
  "/company_indicators.v1.CompanyIndicatorsService/SearchCompanies",
  "/contract_fragmentation.v1.ContractFragmentationService/GetFilterOptions",
  "/contract_fragmentation.v1.ContractFragmentationService/GetContractFragmentations",
  "/contract_sum_increase.v1.ContractSumIncreaseService/GetContractSumIncreases",
  "/home.v1.HomeService/GetIndicatorsSummary",
  "/joint_bidders.v1.JointBiddersService/GetJointBidders",
  "/minimal_dumping.v1.MinimalDumpingService/GetMinimalDumpingContracts",
  "/partnership_intensity.v1.PartnershipIntensityService/GetFilterOptions",
  "/partnership_intensity.v1.PartnershipIntensityService/GetPartnershipIntensities",
  "/risk_indicators.v1.RiskIndicatorsService/GetFilterOptions",
  "/risk_indicators.v1.RiskIndicatorsService/ListDuplicatePlanCosts",
  "/risk_indicators.v1.RiskIndicatorsService/ListRoadmapSignals",
  "/risk_indicators.v1.RiskIndicatorsService/ListSeasonalYearEndSpikes",
  "/risk_indicators.v1.RiskIndicatorsService/ListUnitQuantityAnomalies",
  "/super_dumping.v1.SuperDumpingService/GetSuperDumpingContracts",
  "/suspicious_contracts.v1.SuspiciousContractsService/GetIndicatorWeights",
  "/suspicious_contracts.v1.SuspiciousContractsService/GetSuspiciousContracts",
  "/visualization.v1.VisualizationService/GetIndicatorsByRegion",
  "/visualization.v1.VisualizationService/GetIndicatorsByYear",
  "/visualization.v1.VisualizationService/GetMarketStats",
  "/visualization.v1.VisualizationService/GetTenderCompetition",
  "/visualization.v1.VisualizationService/GetTenderDistribution",
]);

type ServerTimingCollector = {
  samples: number[];
};

type IndicatorProbe = {
  filterShape: string;
  indicator: IndicatorLatencyWorkload;
  procedure: string;
  run: () => Promise<{
    identities: string[];
    response: unknown;
    total: number;
  }>;
};

test.beforeEach(() => {
  requireLatencySLOEnv();
});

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

function latencyTestTimeout(sampledProcedureCount: number, oneOffCalls = 0) {
  const sloEnv = requireLatencySLOEnv();
  const sampledCalls =
    (sloEnv.latencySLOWarmupCount + sloEnv.latencySLOSampleCount) *
    sampledProcedureCount;
  return (
    latencyTestSetupAllowanceMs +
    (sampledCalls + oneOffCalls) * serverP95TargetMs
  );
}

async function expectCompletesWithin<T>(
  label: string,
  operation: () => Promise<T>,
  timings: ServerTimingCollector,
  metadata?: { filterShape: string; indicator: string },
) {
  const sloEnv = requireLatencySLOEnv();
  if (sloEnv.latencySLOMode === "characterization") return operation();

  for (let warmup = 0; warmup < sloEnv.latencySLOWarmupCount; warmup += 1) {
    await operation();
  }
  const firstSample = timings.samples.length;
  let result: T | undefined;
  for (let sample = 0; sample < sloEnv.latencySLOSampleCount; sample += 1) {
    result = await operation();
  }

  const samples = timings.samples.slice(firstSample);
  expect(
    samples,
    `${label} should expose one server timing per call`,
  ).toHaveLength(sloEnv.latencySLOSampleCount);
  const p50 = nearestRankPercentile(samples, 0.5);
  const p95 = nearestRankPercentile(samples, 0.95);
  const p99 = nearestRankPercentile(samples, 0.99);
  test.info().annotations.push({
    type: "server-latency-slo",
    description: `${label} mode=acceptance requestClass=authenticated-bypass cacheState=database-warm env=${sloEnv.latencySLOEnvironment} snapshot=${sloEnv.latencySLOSnapshot} indicator=${metadata?.indicator ?? "n/a"} filterShape=${metadata?.filterShape ?? "n/a"} warmup=${sloEnv.latencySLOWarmupCount} attempts=${sloEnv.latencySLOSampleCount} n=${samples.length} p50=${p50.toFixed(3)}ms p95=${p95.toFixed(3)}ms p99=${p99.toFixed(3)}ms`,
  });

  expect(
    p95,
    `${label} server p95=${p95.toFixed(3)}ms from ${samples.length} samples`,
  ).toBeLessThanOrEqual(serverP95TargetMs);

  return result as T;
}

async function recordBoundedCharacterization<T>(
  label: string,
  operation: (signal: AbortSignal) => Promise<T>,
  timings: ServerTimingCollector,
) {
  const sloEnv = requireLatencySLOEnv();
  const firstSample = timings.samples.length;
  const controller = new AbortController();
  const deadline = setTimeout(() => controller.abort(), 130_000);
  let completed = 0;
  let censored = 0;
  let serverErrors = 0;

  try {
    await operation(controller.signal);
    completed = 1;
  } catch (error) {
    const connectError = ConnectError.from(error);
    if (
      controller.signal.aborted ||
      connectError.code === Code.Canceled ||
      connectError.code === Code.DeadlineExceeded
    ) {
      censored = 1;
    } else if (connectError.code === Code.Internal) {
      serverErrors = 1;
    } else {
      throw error;
    }
  } finally {
    clearTimeout(deadline);
  }

  const samples = timings.samples.slice(firstSample);
  if (completed === 1) {
    expect(samples, `${label} successful characterization timing`).toHaveLength(
      1,
    );
  }
  test.info().annotations.push({
    type: "server-latency-characterization",
    description: `${label} mode=characterization requestClass=authenticated-bypass cacheState=declared-by-snapshot env=${sloEnv.latencySLOEnvironment} snapshot=${sloEnv.latencySLOSnapshot} attempts=1 completed=${completed} censored=${censored} serverErrors=${serverErrors} timed=${samples.length}`,
  });
  await test.info().attach(`${label}.characterization.json`, {
    body: JSON.stringify({
      attempts: 1,
      censored,
      completed,
      label,
      mode: "characterization",
      requestClass: "authenticated-bypass",
      samplesMs: samples,
      serverErrors,
      snapshot: sloEnv.latencySLOSnapshot,
    }),
    contentType: "application/json",
  });
}

function identitySha256(identities: string[]) {
  return createHash("sha256").update(identities.join("\n")).digest("hex");
}

const snapshotAttestationResults: Partial<
  Record<LatencyAcceptanceWorkload, { identitySha256: string; total: number }>
> = {};
const snapshotAttestationArtifact = fileURLToPath(
  new URL("../.latency-snapshot-attestation.json", import.meta.url),
);
let loadedAttestationSnapshot: string | undefined;

function loadSnapshotAttestation(snapshot: string) {
  if (loadedAttestationSnapshot === snapshot) return;
  loadedAttestationSnapshot = snapshot;
  for (const workload of latencyAcceptanceWorkloads) {
    delete snapshotAttestationResults[workload];
  }
  if (!fs.existsSync(snapshotAttestationArtifact)) return;

  const existing = JSON.parse(
    fs.readFileSync(snapshotAttestationArtifact, "utf8"),
  ) as {
    expectedResults?: Record<
      string,
      { identitySha256?: string; total?: number }
    >;
    snapshot?: string;
  };
  if (existing.snapshot !== snapshot) return;
  for (const workload of latencyAcceptanceWorkloads) {
    const result = existing.expectedResults?.[workload];
    const identitySha256 = result?.identitySha256;
    const total = result?.total;
    if (
      typeof total === "number" &&
      Number.isSafeInteger(total) &&
      total > 0 &&
      typeof identitySha256 === "string" &&
      /^[0-9a-f]{64}$/.test(identitySha256)
    ) {
      snapshotAttestationResults[workload] = {
        identitySha256,
        total,
      };
    }
  }
}

function attestSnapshotWorkload(
  workload: LatencyAcceptanceWorkload,
  total: number,
  identities: string[],
) {
  if (process.env.E2E_LATENCY_SLO_GENERATE_ATTESTATION !== "1") return false;
  const snapshot = requireLatencySLOEnv().latencySLOSnapshot;
  loadSnapshotAttestation(snapshot);
  expect(total, `${workload} attestation total`).toBeGreaterThan(0);
  const result = {
    identitySha256: identitySha256(identities),
    total,
  };
  const previous = snapshotAttestationResults[workload];
  if (previous)
    expect(result, `${workload} stable attestation`).toEqual(previous);
  snapshotAttestationResults[workload] = result;
  fs.writeFileSync(
    snapshotAttestationArtifact,
    `${JSON.stringify(
      {
        expectedResults: snapshotAttestationResults,
        snapshot,
      },
      null,
      2,
    )}\n`,
    { mode: 0o600 },
  );
  fs.chmodSync(snapshotAttestationArtifact, 0o600);
  return true;
}

function parseServerDuration(header: string | null) {
  const match = header?.match(/(?:^|,)\s*http;dur=([0-9]+(?:\.[0-9]+)?)/);
  if (!match) return undefined;
  const duration = Number(match[1]);
  return Number.isFinite(duration) ? duration : undefined;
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

function createAuthenticatedTransport(
  session: AuthSession,
  timings: ServerTimingCollector,
) {
  const env = requireLatencySLOEnv();
  const authInterceptor: Interceptor = (next) => async (req) => {
    req.header.set("Authorization", `Bearer ${session.accessToken}`);
    return next(req);
  };
  const timingInterceptor: Interceptor = (next) => async (req) => {
    const response = await next(req);
    const duration = parseServerDuration(response.header.get("Server-Timing"));
    if (duration != null) timings.samples.push(duration);
    return response;
  };

  return createConnectTransport({
    baseUrl: env.apiBaseUrl,
    interceptors: [timingInterceptor, authInterceptor],
  });
}

type AuthenticatedApiFixtures = {
  session: AuthSession;
  timings: ServerTimingCollector;
  transport: ReturnType<typeof createAuthenticatedTransport>;
};

const authenticatedTest = test.extend<AuthenticatedApiFixtures>({
  session: async ({ request }, provide) => {
    await provide(await loginViaApi(request, false));
  },
  timings: async ({ request: _request }, provide) => {
    await provide({ samples: [] });
  },
  transport: async ({ session, timings }, provide) => {
    await provide(createAuthenticatedTransport(session, timings));
  },
});

authenticatedTest.afterAll(() => {
  if (process.env.E2E_LATENCY_SLO_GENERATE_ATTESTATION !== "1") return;
  loadSnapshotAttestation(requireLatencySLOEnv().latencySLOSnapshot);
  expect(Object.keys(snapshotAttestationResults)).toHaveLength(
    latencyAcceptanceWorkloads.length,
  );
  fs.chmodSync(snapshotAttestationArtifact, 0o600);
});

test("coverage-only RPC inventory is complete and emits server timings", async ({
  request,
}) => {
  test.setTimeout(
    latencyTestTimeout(0, latencyPolicy.auth.protectedProcedureCount),
  );
  expect(latencyPolicy.version).toBe(1);
  expect(serverP95TargetMs).toBe(1_000);
  expect(registeredServices).toHaveLength(registeredUnaryServiceCount);
  const procedures = registeredServices.flatMap((service) =>
    service.methods.map((method) => ({
      class: longCompletionExclusions.has(`/${service.typeName}/${method.name}`)
        ? "long_completion_excluded"
        : jobStartProcedures.has(`/${service.typeName}/${method.name}`)
          ? "job_start"
          : "interactive",
      method,
      procedure: `/${service.typeName}/${method.name}`,
    })),
  );
  expect(procedures).toHaveLength(registeredUnaryRpcCount);
  expect(procedures.every(({ method }) => method.methodKind === "unary")).toBe(
    true,
  );
  expect(
    procedures.filter(({ class: policyClass }) => policyClass === "job_start"),
  ).toHaveLength(latencyPolicy.classes.jobStart);
  expect(
    procedures.filter(
      ({ class: policyClass }) => policyClass === "interactive",
    ),
  ).toHaveLength(latencyPolicy.classes.interactive);
  expect(
    procedures.filter(
      ({ class: policyClass }) => policyClass === "long_completion_excluded",
    ),
  ).toHaveLength(latencyPolicy.classes.longCompletionExcluded);
  const procedureNames = new Set(procedures.map(({ procedure }) => procedure));
  expect(optionalAuthProcedures.size).toBe(
    latencyPolicy.auth.optionalProcedureCount,
  );
  expect(
    [...optionalAuthProcedures].every((procedure) =>
      procedureNames.has(procedure),
    ),
  ).toBe(true);
  expect(
    procedures.filter(
      ({ procedure }) => !optionalAuthProcedures.has(procedure),
    ),
  ).toHaveLength(latencyPolicy.auth.protectedProcedureCount);
  expect(
    [...representativeProcedures].every((procedure) =>
      procedureNames.has(procedure),
    ),
  ).toBe(true);

  const sloEnv = requireLatencySLOEnv();
  const baseUrl = sloEnv.apiBaseUrl.replace(/\/$/, "");
  const inventory: Array<Record<string, unknown>> = [];
  for (const { class: policyClass, procedure } of procedures) {
    const commonEvidence = {
      authMode: optionalAuthProcedures.has(procedure)
        ? "optional"
        : "protected",
      class: policyClass,
      evidenceState:
        policyClass === "long_completion_excluded"
          ? "excluded_unmeasured"
          : "coverage_only_unproven",
      exclusionReason:
        latencyPolicy.longCompletionExclusions[
          procedure as keyof typeof latencyPolicy.longCompletionExclusions
        ] ?? null,
      fixture: "none",
      kind: "rpc",
      latencyEvidence: false,
      procedure,
      representativeFixture: representativeProcedures.has(procedure),
      rollback: "none; read-only authorization probe or inventory-only row",
      sampleCount: 0,
      snapshot: sloEnv.latencySLOSnapshot,
      targetMs:
        policyClass === "long_completion_excluded" ? null : serverP95TargetMs,
    };

    if (optionalAuthProcedures.has(procedure)) {
      inventory.push({
        ...commonEvidence,
        expectedStatus: null,
        observedClass: null,
        probe: "inventory_only",
        status: null,
        timingMs: null,
      });
      continue;
    }

    const response = await request.post(`${baseUrl}${procedure}`, {
      data: {},
      headers: {
        "Connect-Protocol-Version": "1",
      },
    });
    const timingHeader = response.headers()["server-timing"];
    const duration = parseServerDuration(timingHeader);
    expect(
      duration,
      `${procedure} coverage probe must expose numeric server timing`,
    ).toBeDefined();
    expect(response.headers()["x-adalqarau-slo-class"]).toBe(policyClass);
    expect(
      response.status(),
      `${procedure} must reject a missing session`,
    ).toBe(401);
    inventory.push({
      ...commonEvidence,
      expectedStatus: 401,
      observedClass: response.headers()["x-adalqarau-slo-class"],
      probe: "missing_session",
      status: response.status(),
      timingMs: duration,
    });
  }
  for (const surface of latencyPolicy.infrastructure) {
    inventory.push({
      ...surface,
      evidenceState:
        surface.class === "long_completion_excluded"
          ? "excluded_unmeasured"
          : "missing_representative_fixture",
      expectedStatus: null,
      fixture: "none",
      kind: "infrastructure",
      latencyEvidence: false,
      observedClass: null,
      probe: "inventory_only",
      requiredAuth: "surface-specific",
      requiredRole: "infrastructure",
      rollback: "none",
      sampleCount: 0,
      snapshot: sloEnv.latencySLOSnapshot,
      status: null,
      timingMs: null,
    });
  }

  expect(inventory.filter(({ kind }) => kind === "rpc")).toHaveLength(
    registeredUnaryRpcCount,
  );
  expect(
    inventory.filter(({ kind }) => kind === "infrastructure"),
  ).toHaveLength(latencyPolicy.infrastructure.length);
  expect(inventory).toHaveLength(
    registeredUnaryRpcCount + latencyPolicy.infrastructure.length,
  );

  await test.info().attach("rpc-latency-inventory.json", {
    body: JSON.stringify(inventory, null, 2),
    contentType: "application/json",
  });
});

async function findSearchSeed(
  companies: ReturnType<typeof createClient<typeof CompanyIndicatorsService>>,
) {
  for (let page = 1; page <= 5; page += 1) {
    const searchResult = await withApiSetupRetry(() =>
      companies.searchCompanies(companySearchRequest("", page)),
    );

    const bin = searchResult.companies?.[0]?.company?.bin;
    if (typeof bin === "string" && bin.length === 12) return bin;
  }

  throw new Error("Failed to find a BIN in company search for e2e bootstrap");
}

function companySearchRequest(
  query: string,
  page = 1,
  sortBy = CompanySearchSort.TOTAL_INDICATORS,
  indicators: SortIndicator[] = [],
) {
  return {
    pagination: { page, limit: 20 },
    commonFilters: {
      search: query ? { customer: query } : undefined,
    },
    indicators,
    sort: {
      sortField:
        sortBy === CompanySearchSort.RISK_SCORE
          ? "RISK_SCORE"
          : "TOTAL_INDICATORS",
      indicator: SortIndicator.ALL,
      sortOrder: SortOrder.DESC,
    },
  };
}

function buildIndicatorServiceMatrix(
  transport: ReturnType<typeof createAuthenticatedTransport>,
): IndicatorProbe[] {
  const env = requireLatencySLOEnv();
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
  const riskIndicators = createClient(RiskIndicatorsService, transport);
  const superDumping = createClient(SuperDumpingService, transport);

  const pagination = { page: 1, limit: 10 };
  const unfiltered = {};
  const year = { years: [2025] };
  const region = { regions: [env.latencySLOSuspiciousRegionID] };
  const yearRegion = { ...year, ...region };
  const sort = (indicator: SortIndicator) => ({
    sortField: "ID",
    indicator,
    sortOrder: SortOrder.DESC,
  });
  const result = async <T extends { page?: { totalCount: number } }>(
    indicator: IndicatorLatencyWorkload,
    operation: () => Promise<T>,
    items: (response: T) => Array<{ id: bigint }>,
  ) => {
    const response = await operation();
    const identities = items(response).map(({ id }) => id.toString());
    const total = response.page?.totalCount ?? 0;
    const expected = env.latencySLOExpectedResults[indicator];
    if (!attestSnapshotWorkload(indicator, total, identities)) {
      expect(total, `${indicator} frozen total`).toBe(expected.total);
      expect(identitySha256(identities), `${indicator} frozen identities`).toBe(
        expected.identitySha256,
      );
    }
    return { identities, response, total };
  };
  const roadmap = (
    indicator: IndicatorLatencyWorkload,
    roadmapIndicator: string,
    commonFilters: { regions?: number[]; years?: number[] },
    filterShape: string,
  ): IndicatorProbe => ({
    filterShape,
    indicator,
    procedure: "/risk_indicators.v1.RiskIndicatorsService/ListRoadmapSignals",
    run: () =>
      result(
        indicator,
        () =>
          riskIndicators.listRoadmapSignals({
            indicator: roadmapIndicator,
            pagination,
            commonFilters,
            sortField: "ID",
            sortOrder: SortOrder.DESC,
          }),
        (response) => response.signals,
      ),
  });

  return [
    {
      filterShape: "unfiltered.sort_id_desc",
      indicator: "indicator.accelerated_payments",
      procedure:
        "/accelerated_payments.v1.AcceleratedPaymentsService/GetAcceleratedPayments",
      run: () =>
        result(
          "indicator.accelerated_payments",
          () =>
            accelerated.getAcceleratedPayments({
              pagination,
              commonFilters: unfiltered,
              sort: sort(SortIndicator.ACCELERATED_PAYMENTS),
            }),
          (response) => response.payments,
        ),
    },
    {
      filterShape: "year.sort_id_desc",
      indicator: "indicator.anomalous_prices",
      procedure:
        "/anomalous_prices.v1.AnomalousPricesService/GetAnomalousPrices",
      run: () =>
        result(
          "indicator.anomalous_prices",
          () =>
            anomalous.getAnomalousPrices({
              pagination,
              commonFilters: year,
              deviationType: DeviationType.UNSPECIFIED,
              sort: sort(SortIndicator.ANOMALOUS_PRICES),
            }),
          (response) => response.anomalousPrices,
        ),
    },
    {
      filterShape: "region.sort_id_desc",
      indicator: "indicator.contract_fragmentation",
      procedure:
        "/contract_fragmentation.v1.ContractFragmentationService/GetContractFragmentations",
      run: () =>
        result(
          "indicator.contract_fragmentation",
          () =>
            contractFragmentation.getContractFragmentations({
              pagination,
              commonFilters: region,
              sort: sort(SortIndicator.CONTRACT_FRAGMENTATION),
            }),
          (response) => response.contractFragmentations,
        ),
    },
    {
      filterShape: "year_region.sort_id_desc",
      indicator: "indicator.contract_sum_increase",
      procedure:
        "/contract_sum_increase.v1.ContractSumIncreaseService/GetContractSumIncreases",
      run: () =>
        result(
          "indicator.contract_sum_increase",
          () =>
            contractSumIncrease.getContractSumIncreases({
              pagination,
              commonFilters: yearRegion,
              sort: sort(SortIndicator.CONTRACT_SUM_INCREASE),
            }),
          (response) => response.contractSumIncreases,
        ),
    },
    {
      filterShape: "unfiltered.sort_id_desc",
      indicator: "indicator.joint_bidders",
      procedure: "/joint_bidders.v1.JointBiddersService/GetJointBidders",
      run: () =>
        result(
          "indicator.joint_bidders",
          () =>
            jointBidders.getJointBidders({
              pagination,
              commonFilters: unfiltered,
              participantCount: 2,
              sort: sort(SortIndicator.JOINT_BIDDERS),
            }),
          (response) => response.jointBidders,
        ),
    },
    {
      filterShape: "year.sort_id_desc",
      indicator: "indicator.minimal_dumping",
      procedure:
        "/minimal_dumping.v1.MinimalDumpingService/GetMinimalDumpingContracts",
      run: () =>
        result(
          "indicator.minimal_dumping",
          () =>
            minimalDumping.getMinimalDumpingContracts({
              pagination,
              commonFilters: year,
              sort: sort(SortIndicator.MINIMAL_DUMPING),
            }),
          (response) => response.contracts,
        ),
    },
    {
      filterShape: "region.sort_id_desc",
      indicator: "indicator.partnership_intensity",
      procedure:
        "/partnership_intensity.v1.PartnershipIntensityService/GetPartnershipIntensities",
      run: () =>
        result(
          "indicator.partnership_intensity",
          () =>
            partnershipIntensity.getPartnershipIntensities({
              pagination,
              commonFilters: region,
              sort: sort(SortIndicator.PARTNERSHIP_INTENSITY),
            }),
          (response) => response.pairs,
        ),
    },
    {
      filterShape: "year_region.sort_id_desc",
      indicator: "indicator.super_dumping",
      procedure:
        "/super_dumping.v1.SuperDumpingService/GetSuperDumpingContracts",
      run: () =>
        result(
          "indicator.super_dumping",
          () =>
            superDumping.getSuperDumpingContracts({
              pagination,
              commonFilters: yearRegion,
              sort: sort(SortIndicator.SUPER_DUMPING),
            }),
          (response) => response.contracts,
        ),
    },
    {
      filterShape: "year_region.sort_id_desc",
      indicator: "indicator.seasonal_year_end_spike",
      procedure:
        "/risk_indicators.v1.RiskIndicatorsService/ListSeasonalYearEndSpikes",
      run: () =>
        result(
          "indicator.seasonal_year_end_spike",
          () =>
            riskIndicators.listSeasonalYearEndSpikes({
              pagination,
              commonFilters: yearRegion,
              sort: sort(SortIndicator.SEASONAL_YEAR_END_SPIKE),
            }),
          (response) => response.seasonalYearEndSpikes,
        ),
    },
    {
      filterShape: "year_region.sort_id_desc",
      indicator: "indicator.duplicate_plan_costs",
      procedure:
        "/risk_indicators.v1.RiskIndicatorsService/ListDuplicatePlanCosts",
      run: () =>
        result(
          "indicator.duplicate_plan_costs",
          () =>
            riskIndicators.listDuplicatePlanCosts({
              pagination,
              commonFilters: yearRegion,
              sort: sort(SortIndicator.DUPLICATE_PLAN_COSTS),
            }),
          (response) => response.duplicatePlanCosts,
        ),
    },
    {
      filterShape: "year_region.sort_id_desc",
      indicator: "indicator.unit_quantity_anomalies",
      procedure:
        "/risk_indicators.v1.RiskIndicatorsService/ListUnitQuantityAnomalies",
      run: () =>
        result(
          "indicator.unit_quantity_anomalies",
          () =>
            riskIndicators.listUnitQuantityAnomalies({
              pagination,
              commonFilters: yearRegion,
              sort: sort(SortIndicator.UNIT_QUANTITY_ANOMALIES),
            }),
          (response) => response.unitQuantityAnomalies,
        ),
    },
    roadmap(
      "indicator.direct_award_concentration",
      "direct_award_concentration",
      yearRegion,
      "year_region.sort_id_desc",
    ),
    roadmap(
      "indicator.repeated_need",
      "repeated_need",
      yearRegion,
      "year_region.sort_id_desc",
    ),
    roadmap(
      "indicator.multi_supplier_fragmentation",
      "multi_supplier_fragmentation",
      yearRegion,
      "year_region.sort_id_desc",
    ),
    roadmap(
      "indicator.payment_without_act",
      "payment_without_act",
      yearRegion,
      "year_region.sort_id_desc",
    ),
    roadmap(
      "indicator.shared_supplier_contacts",
      "shared_supplier_contacts",
      region,
      "region.sort_id_desc",
    ),
    roadmap(
      "indicator.anomalous_prepayment",
      "anomalous_prepayment",
      yearRegion,
      "year_region.sort_id_desc",
    ),
  ];
}

function suspiciousListRequest() {
  return {
    pagination: { page: 1, limit: 20 },
    sort: {
      sortField: "score",
      indicator: SortIndicator.ALL,
      sortOrder: SortOrder.DESC,
    },
  };
}

type ProtoTimestamp = {
  nanos: number;
  seconds: bigint;
};

function timestampMillis(timestamp: ProtoTimestamp | undefined) {
  if (!timestamp) throw new Error("expected timestamp");
  return Number(timestamp.seconds) * 1_000 + timestamp.nanos / 1_000_000;
}

authenticatedTest(
  "contract fragmentation uses its latest published year within the duration bound",
  async ({ timings, transport }) => {
    authenticatedTest.setTimeout(latencyTestTimeout(2));
    const fragmentation = createClient(ContractFragmentationService, transport);

    const options = await expectCompletesWithin(
      "contract_fragmentation.getFilterOptions",
      () => fragmentation.getFilterOptions({}),
      timings,
    );
    expect(options.options?.years.length).toBeGreaterThan(0);
    const latestYear = Math.max(...(options.options?.years ?? []));

    const result = await expectCompletesWithin(
      "contract_fragmentation.getContractFragmentations.latestYear",
      () =>
        fragmentation.getContractFragmentations({
          pagination: { page: 1, limit: 20 },
          commonFilters: { years: [latestYear] },
        }),
      timings,
    );
    expect(result.page?.totalCount).toBeGreaterThan(0);
    expect(result.contractFragmentations.length).toBeGreaterThan(0);
  },
);

authenticatedTest(
  "home APIs return structured payloads within the duration bound",
  async ({ timings, transport }) => {
    authenticatedTest.setTimeout(latencyTestTimeout(1));
    const home = createClient(HomeService, transport);

    const homeSummary = await expectCompletesWithin(
      "home.getIndicatorsSummary",
      () => home.getIndicatorsSummary({ year: new Date().getFullYear() }),
      timings,
    );
    assertResponsePayload(homeSummary, "HomeService.getIndicatorsSummary");
  },
);

authenticatedTest(
  "visualization APIs return structured payloads within the duration bound",
  async ({ timings, transport }) => {
    authenticatedTest.setTimeout(latencyTestTimeout(5));
    const visualization = createClient(VisualizationService, transport);

    const vizMarket = await expectCompletesWithin(
      "visualization.getMarketStats",
      () => visualization.getMarketStats({ fromYear: 2016, toYear: 2026 }),
      timings,
    );
    assertResponsePayload(vizMarket, "VisualizationService.getMarketStats");

    const vizCompetition = await expectCompletesWithin(
      "visualization.getTenderCompetition",
      () =>
        visualization.getTenderCompetition({ fromYear: 2016, toYear: 2026 }),
      timings,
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
      timings,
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
      timings,
    );
    assertResponsePayload(
      vizByRegion,
      "VisualizationService.getIndicatorsByRegion",
    );

    const vizByYear = await expectCompletesWithin(
      "visualization.getIndicatorsByYear",
      () => visualization.getIndicatorsByYear({ fromYear: 2016, toYear: 2026 }),
      timings,
    );
    assertResponsePayload(
      vizByYear,
      "VisualizationService.getIndicatorsByYear",
    );
  },
);

authenticatedTest(
  "suspicious contracts APIs return structured payloads within the duration bound",
  async ({ timings, transport }) => {
    authenticatedTest.setTimeout(latencyTestTimeout(2));
    const suspicious = createClient(SuspiciousContractsService, transport);

    const suspiciousList = await expectCompletesWithin(
      "suspicious_contracts.getSuspiciousContracts",
      () => suspicious.getSuspiciousContracts(suspiciousListRequest()),
      timings,
    );
    assertResponsePayload(
      suspiciousList,
      "SuspiciousContractsService.getSuspiciousContracts",
    );

    const suspiciousWeights = await expectCompletesWithin(
      "suspicious_contracts.getIndicatorWeights",
      () => suspicious.getIndicatorWeights({}),
      timings,
    );
    assertResponsePayload(
      suspiciousWeights,
      "SuspiciousContractsService.getIndicatorWeights",
    );
  },
);

authenticatedTest(
  "suspicious pagination, filters, and sorts preserve exact totals",
  async ({ transport }) => {
    authenticatedTest.setTimeout(latencyTestTimeout(0, 16));
    const sloEnv = requireLatencySLOEnv();
    const suspicious = createClient(SuspiciousContractsService, transport);
    const firstPage = await suspicious.getSuspiciousContracts(
      suspiciousListRequest(),
    );
    expect(firstPage.items).toHaveLength(20);
    const total = firstPage.meta?.total;
    expect(total).toBeGreaterThan(2_020n);
    if (total == null) throw new Error("missing suspicious-contract total");
    const basePageIDs = firstPage.items.map(({ contractId }) => contractId);

    const page101 = await suspicious.getSuspiciousContracts({
      ...suspiciousListRequest(),
      pagination: { page: 101, limit: 20 },
    });
    const page101Again = await suspicious.getSuspiciousContracts({
      ...suspiciousListRequest(),
      pagination: { page: 101, limit: 20 },
    });
    const emptyLaterPage = await suspicious.getSuspiciousContracts({
      ...suspiciousListRequest(),
      pagination: { page: 2_000_000_000, limit: 20 },
    });
    expect(page101.meta?.total).toBe(total);
    expect(page101Again.meta?.total).toBe(total);
    expect(page101.items).toHaveLength(20);
    expect(page101Again.items.map(({ contractId }) => contractId)).toEqual(
      page101.items.map(({ contractId }) => contractId),
    );
    const firstPageIDs = new Set(
      firstPage.items.map(({ contractId }) => contractId),
    );
    expect(
      page101.items.every(({ contractId }) => !firstPageIDs.has(contractId)),
    ).toBe(true);
    expect(emptyLaterPage.meta?.total).toBe(total);
    expect(emptyLaterPage.items).toHaveLength(0);

    const assertSnapshotNarrowing = async (
      label: string,
      commonFilters: { tradeMethods?: string[]; regions?: number[] },
    ) => {
      const filtered = await suspicious.getSuspiciousContracts({
        ...suspiciousListRequest(),
        commonFilters,
      });
      const repeated = await suspicious.getSuspiciousContracts({
        ...suspiciousListRequest(),
        commonFilters,
      });
      const filteredTotal = filtered.meta?.total;
      expect(
        filtered.items.length,
        `${label} should return rows`,
      ).toBeGreaterThan(0);
      expect(
        filteredTotal,
        `${label} should have a positive total`,
      ).toBeGreaterThan(0n);
      if (filteredTotal == null) throw new Error(`${label} returned no total`);
      expect(
        filteredTotal,
        `${label} must strictly narrow the unfiltered snapshot`,
      ).toBeLessThan(total);
      expect(repeated.meta?.total).toBe(filteredTotal);
      const filteredIDs = filtered.items.map(({ contractId }) => contractId);
      expect(repeated.items.map(({ contractId }) => contractId)).toEqual(
        filteredIDs,
      );
      expect(
        filteredIDs,
        `${label} fixture must not reproduce the unfiltered first page`,
      ).not.toEqual(basePageIDs);
    };

    await assertSnapshotNarrowing("region filter", {
      regions: [sloEnv.latencySLOSuspiciousRegionID],
    });
    await assertSnapshotNarrowing("trade-method filter", {
      tradeMethods: [sloEnv.latencySLOSuspiciousTradeMethod],
    });

    const seed = firstPage.items.find(
      (item) => item.customerBin.length > 0 && item.supplierBin.length > 0,
    );
    expect(seed).toBeDefined();
    if (!seed) throw new Error("missing suspicious-contract filter seed");

    const filteredRequests = [
      {
        assertItem: (item: typeof seed) => item.score >= seed.score,
        request: { minRiskScore: seed.score },
      },
      {
        assertItem: (item: typeof seed) =>
          item.customerBin === seed.customerBin,
        request: {
          commonFilters: { search: { customerBin: seed.customerBin } },
        },
      },
      {
        assertItem: (item: typeof seed) =>
          item.supplierBin === seed.supplierBin,
        request: {
          commonFilters: { search: { supplierBin: seed.supplierBin } },
        },
      },
    ];
    for (const { assertItem, request } of filteredRequests) {
      const response = await suspicious.getSuspiciousContracts({
        ...suspiciousListRequest(),
        ...request,
      });
      expect(response.meta?.total).toBeGreaterThan(0n);
      expect(response.items.length).toBeGreaterThan(0);
      expect(response.items.every(assertItem)).toBe(true);
    }

    const byContractSum = await suspicious.getSuspiciousContracts({
      ...suspiciousListRequest(),
      sort: {
        sortField: "contractSum",
        indicator: SortIndicator.ALL,
        sortOrder: SortOrder.ASC,
      },
    });
    const byContractSumAgain = await suspicious.getSuspiciousContracts({
      ...suspiciousListRequest(),
      sort: {
        sortField: "contractSum",
        indicator: SortIndicator.ALL,
        sortOrder: SortOrder.ASC,
      },
    });
    expect(
      byContractSumAgain.items.map(({ contractId }) => contractId),
    ).toEqual(byContractSum.items.map(({ contractId }) => contractId));
    for (let index = 1; index < byContractSum.items.length; index += 1) {
      const previous = byContractSum.items[index - 1];
      const current = byContractSum.items[index];
      if (!previous || !current) throw new Error("missing sorted contract");
      expect(previous.contractSum).toBeLessThanOrEqual(current.contractSum);
      if (previous.contractSum !== current.contractSum) continue;
      const previousUpdated = timestampMillis(previous.lastUpdateDate);
      const currentUpdated = timestampMillis(current.lastUpdateDate);
      expect(previousUpdated).toBeGreaterThanOrEqual(currentUpdated);
      if (previousUpdated === currentUpdated) {
        expect(previous.contractId).toBeLessThanOrEqual(current.contractId);
      }
    }
  },
);

authenticatedTest(
  "company indicator APIs return structured payloads within the duration bound",
  async ({ timings, transport }) => {
    authenticatedTest.setTimeout(latencyTestTimeout(2, 5));
    const companies = createClient(CompanyIndicatorsService, transport);
    const topBin = await findSearchSeed(companies);

    const companySummary = await expectCompletesWithin(
      "company_indicators.getCompanyIndicatorsSummary",
      () =>
        companies.getCompanyIndicatorsSummary({
          bin: topBin,
          year: new Date().getFullYear(),
        }),
      timings,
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
          pagination: { page: 1, limit: 20 },
          commonFilters: { years: [new Date().getFullYear()] },
        }),
      timings,
    );
    assertResponsePayload(
      companyIndicators,
      "CompanyIndicatorsService.getCompanyIndicators",
    );
  },
);

authenticatedTest(
  "Береке pagination and company-search semantics remain deterministic",
  async ({ transport }) => {
    const sloEnv = requireLatencySLOEnv();
    authenticatedTest.skip(
      sloEnv.latencySLOMode !== "acceptance",
      "Deep company-search correctness runs only in acceptance mode",
    );
    authenticatedTest.setTimeout(latencyTestTimeout(0, 9));
    const companies = createClient(CompanyIndicatorsService, transport);
    const search = (query: string, page: number) =>
      companies.searchCompanies(companySearchRequest(query, page));

    const firstPage = await search("Береке", 1);
    const page10 = await search("Береке", 10);
    const page10Again = await search("Береке", 10);
    const total = firstPage.page?.totalCount ?? 0;
    const lastPageNumber = Math.ceil(total / 20);
    const lastPage = await search("Береке", lastPageNumber);
    const pageAfterLast = await search("Береке", lastPageNumber + 1);
    expect(total).toBeGreaterThan(0);
    expect(page10.page?.totalCount).toBe(total);
    expect(lastPage.page?.totalCount).toBe(total);
    expect(pageAfterLast.page?.totalCount).toBe(total);
    expect(firstPage.companies).toHaveLength(20);
    expect(page10.companies).toHaveLength(20);
    expect(
      page10Again.companies.map(({ company }) => [
        company?.bin,
        company?.pid.toString(),
      ]),
    ).toEqual(
      page10.companies.map(({ company }) => [
        company?.bin,
        company?.pid.toString(),
      ]),
    );
    const firstPagePIDs = new Set(
      firstPage.companies.map(({ company }) => company?.pid),
    );
    expect(
      page10.companies.every(({ company }) => !firstPagePIDs.has(company?.pid)),
    ).toBe(true);
    expect(lastPage.companies).toHaveLength(((total - 1) % 20) + 1);
    expect(pageAfterLast.companies).toHaveLength(0);

    const firstPageAgain = await search("Береке", 1);
    expect(
      firstPageAgain.companies.map(({ company }) => [
        company?.bin,
        company?.pid.toString(),
      ]),
    ).toEqual(
      firstPage.companies.map(({ company }) => [
        company?.bin,
        company?.pid.toString(),
      ]),
    );
  },
);

authenticatedTest(
  "company-search acceptance workloads remain deterministic",
  async ({ timings, transport }) => {
    const sloEnv = requireLatencySLOEnv();
    authenticatedTest.skip(
      sloEnv.latencySLOMode !== "acceptance",
      "The fixed-attempt workload matrix runs only in acceptance mode",
    );
    authenticatedTest.setTimeout(latencyTestTimeout(7, 2));
    const companies = createClient(CompanyIndicatorsService, transport);
    const prefix = sloEnv.latencySLOCompanyBin.slice(0, 6);

    const stableSearch = (
      label: LatencyAcceptanceWorkload,
      request: Parameters<typeof companies.searchCompanies>[0],
    ) => {
      const expected = sloEnv.latencySLOExpectedResults[label];
      return async () => {
        const response = await companies.searchCompanies(request);
        const identities = response.companies.map(
          ({ company }) =>
            `${company?.bin ?? ""}:${company?.pid.toString() ?? ""}`,
        );
        const total = response.page?.totalCount ?? 0;
        if (!attestSnapshotWorkload(label, total, identities)) {
          expect(total, `${label} frozen total`).toBe(expected.total);
          expect(
            identitySha256(identities),
            `${label} frozen ordered identities`,
          ).toBe(expected.identitySha256);
        }
        return response;
      };
    };
    const workload = (
      label: LatencyAcceptanceWorkload,
      request: Parameters<typeof companies.searchCompanies>[0],
    ) => expectCompletesWithin(label, stableSearch(label, request), timings);
    const indicatorsWithoutContractSumIncrease = [
      SortIndicator.PARTNERSHIP_INTENSITY,
      SortIndicator.ACCELERATED_PAYMENTS,
      SortIndicator.SUPER_DUMPING,
      SortIndicator.MINIMAL_DUMPING,
      SortIndicator.JOINT_BIDDERS,
      SortIndicator.ANOMALOUS_PRICES,
      SortIndicator.CONTRACT_FRAGMENTATION,
      SortIndicator.SEASONAL_YEAR_END_SPIKE,
      SortIndicator.DUPLICATE_PLAN_COSTS,
      SortIndicator.UNIT_QUANTITY_ANOMALIES,
    ];

    const exact = await workload(
      "company_search.exact_bin",
      companySearchRequest(sloEnv.latencySLOCompanyBin),
    );
    expect(
      exact.companies.every(
        ({ company }) => company?.bin === sloEnv.latencySLOCompanyBin,
      ),
    ).toBe(true);

    const byPrefix = await workload(
      "company_search.numeric_prefix",
      companySearchRequest(prefix),
    );
    expect(
      byPrefix.companies.every(({ company }) =>
        company?.bin.startsWith(prefix),
      ),
    ).toBe(true);

    await workload(
      "company_search.name",
      companySearchRequest(sloEnv.latencySLOCompanyName),
    );
    await workload(
      "company_search.empty.count.no_exclusions",
      companySearchRequest(""),
    );
    await workload(
      "company_search.empty.risk.no_exclusions",
      companySearchRequest("", 1, CompanySearchSort.RISK_SCORE),
    );
    await workload(
      "company_search.empty.count.with_exclusions",
      companySearchRequest(
        "",
        1,
        CompanySearchSort.TOTAL_INDICATORS,
        indicatorsWithoutContractSumIncrease,
      ),
    );
    await workload(
      "company_search.empty.risk.with_exclusions",
      companySearchRequest(
        "",
        1,
        CompanySearchSort.RISK_SCORE,
        indicatorsWithoutContractSumIncrease,
      ),
    );

    const wildcardLiteral = await companies.searchCompanies(
      companySearchRequest("%_"),
    );
    expect(wildcardLiteral.page?.totalCount).toBe(0);
  },
);

authenticatedTest(
  "unit-price comparison acceptance fixture returns a high-cardinality page",
  async ({ timings, transport }) => {
    const sloEnv = requireLatencySLOEnv();
    authenticatedTest.skip(
      sloEnv.latencySLOMode !== "acceptance",
      "The fixed-attempt comparison cell runs only in acceptance mode",
    );
    authenticatedTest.setTimeout(latencyTestTimeout(1, 1));
    const indicators = createClient(RiskIndicatorsService, transport);
    const expected =
      sloEnv.latencySLOExpectedResults[
        "unit_quantity.comparison.unrestricted.page1"
      ];
    await expectCompletesWithin(
      "unit_quantity.comparison.unrestricted.page1",
      async () => {
        const comparison = await indicators.getUnitQuantityAnomalyComparison({
          anomalyId: sloEnv.latencySLOUnitAnomalyID,
          pagination: { page: 1, limit: 100 },
        });
        expect(comparison.anomaly?.id).toBe(sloEnv.latencySLOUnitAnomalyID);
        expect(comparison.anomaly?.groupSize).toBeGreaterThanOrEqual(
          sloEnv.latencySLOUnitAnomalyMinGroupSize,
        );
        expect(comparison.positions.length).toBeGreaterThan(0);
        const total = comparison.page?.totalCount ?? 0;
        const identities = comparison.positions.map(
          ({ contractId, contractPlanId }) =>
            `${contractId.toString()}:${contractPlanId.toString()}`,
        );
        if (
          !attestSnapshotWorkload(
            "unit_quantity.comparison.unrestricted.page1",
            total,
            identities,
          )
        ) {
          expect(total).toBe(expected.total);
          expect(identitySha256(identities)).toBe(expected.identitySha256);
        }
        return comparison;
      },
      timings,
    );
  },
);

authenticatedTest(
  "published risk lists and filter options meet the acceptance latency bound",
  async ({ timings, transport }) => {
    const sloEnv = requireLatencySLOEnv();
    authenticatedTest.skip(
      sloEnv.latencySLOMode !== "acceptance",
      "Published risk-list latency runs only in acceptance mode",
    );
    authenticatedTest.setTimeout(latencyTestTimeout(7));
    const indicators = createClient(RiskIndicatorsService, transport);
    const partnership = createClient(PartnershipIntensityService, transport);
    const listRequest = { pagination: { page: 1, limit: 20 } };

    const filterOptions = [
      SortIndicator.SEASONAL_YEAR_END_SPIKE,
      SortIndicator.DUPLICATE_PLAN_COSTS,
      SortIndicator.UNIT_QUANTITY_ANOMALIES,
    ] as const;
    for (const indicator of filterOptions) {
      const response = await expectCompletesWithin(
        `risk_indicators.getFilterOptions.${SortIndicator[indicator]}`,
        () => indicators.getFilterOptions({ indicator }),
        timings,
      );
      expect(response.options?.years.length).toBeGreaterThan(0);
    }

    const seasonal = await expectCompletesWithin(
      "risk_indicators.listSeasonalYearEndSpikes",
      () => indicators.listSeasonalYearEndSpikes(listRequest),
      timings,
    );
    expect(seasonal.seasonalYearEndSpikes.length).toBeGreaterThan(0);

    const duplicate = await expectCompletesWithin(
      "risk_indicators.listDuplicatePlanCosts",
      () => indicators.listDuplicatePlanCosts(listRequest),
      timings,
    );
    expect(duplicate.duplicatePlanCosts.length).toBeGreaterThan(0);

    const unit = await expectCompletesWithin(
      "risk_indicators.listUnitQuantityAnomalies",
      () => indicators.listUnitQuantityAnomalies(listRequest),
      timings,
    );
    expect(unit.unitQuantityAnomalies.length).toBeGreaterThan(0);

    const partnershipOptions = await expectCompletesWithin(
      "partnership_intensity.getFilterOptions",
      () => partnership.getFilterOptions({}),
      timings,
    );
    expect(partnershipOptions.options?.years.length).toBeGreaterThan(0);
  },
);

authenticatedTest(
  "critical pre-fix characterization is bounded and records censored calls",
  async ({ timings, transport }) => {
    const sloEnv = requireLatencySLOEnv();
    authenticatedTest.skip(
      sloEnv.latencySLOMode !== "characterization",
      "Bounded characterization runs only before an accepted fix",
    );
    authenticatedTest.setTimeout(450_000);
    const companies = createClient(CompanyIndicatorsService, transport);
    const indicators = createClient(RiskIndicatorsService, transport);

    await recordBoundedCharacterization(
      "company_search.empty.count.no_exclusions",
      (signal) =>
        companies.searchCompanies(companySearchRequest(""), { signal }),
      timings,
    );
    await recordBoundedCharacterization(
      "unit_quantity.comparison.unrestricted.page1",
      (signal) =>
        indicators.getUnitQuantityAnomalyComparison(
          {
            anomalyId: sloEnv.latencySLOUnitAnomalyID,
            pagination: { page: 1, limit: 100 },
          },
          { signal },
        ),
      timings,
    );
    await recordBoundedCharacterization(
      "indicator.shared_supplier_contacts.region.sort_id_desc",
      (signal) =>
        indicators.listRoadmapSignals(
          {
            indicator: "shared_supplier_contacts",
            pagination: { page: 1, limit: 10 },
            commonFilters: {
              regions: [sloEnv.latencySLOSuspiciousRegionID],
            },
            sortField: "ID",
            sortOrder: SortOrder.DESC,
          },
          { signal },
        ),
      timings,
    );
  },
);

authenticatedTest(
  "all 17 indicator workloads meet the acceptance latency bound",
  async ({ timings, transport }) => {
    const sloEnv = requireLatencySLOEnv();
    authenticatedTest.skip(
      sloEnv.latencySLOMode !== "acceptance",
      "The fixed-attempt indicator matrix runs only in acceptance mode",
    );
    authenticatedTest.setTimeout(latencyTestTimeout(17));
    const matrix = buildIndicatorServiceMatrix(transport);
    expect(matrix).toHaveLength(17);
    expect(new Set(matrix.map(({ indicator }) => indicator)).size).toBe(17);
    expect(matrix.map(({ indicator }) => indicator)).toEqual(
      indicatorLatencyWorkloads,
    );
    expect(
      matrix.every(({ procedure }) => representativeProcedures.has(procedure)),
    ).toBe(true);
    expect(
      matrix.filter(({ procedure }) =>
        procedure.endsWith("ListRoadmapSignals"),
      ),
    ).toHaveLength(6);

    for (const probe of matrix) {
      const result = await expectCompletesWithin(
        `${probe.indicator}.${probe.filterShape}`,
        probe.run,
        timings,
        probe,
      );
      expect(result.total, `${probe.indicator} total`).toBeGreaterThan(0);
      expect(
        result.identities,
        `${probe.indicator} page identities`,
      ).not.toEqual([]);
      assertResponsePayload(result.response, probe.indicator);
    }
  },
);
