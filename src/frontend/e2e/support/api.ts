import type { AuthSession } from "./auth";
import { AUTHULA_SESSION_COOKIE } from "./auth";
import { readE2EEnv } from "./env";

export const STATUS = {
  IN_REVIEW: 1,
  IN_PROGRESS: 2,
  DONE: 3,
  CANCELLED: 4,
} as const;

export type IndicatorSpec = {
  itemsKey: string;
  listPath: string;
  name: string;
  route: string;
  updatePath: string;
};

type IndicatorItem = {
  id?: number | string;
};

export type SuspiciousContractItem = {
  contractId: string;
  contractNumber: string;
  contractVerdict: number | string;
  customerBin: string;
  supplierBin: string;
  factorBreakdowns: Array<{
    factor: string;
    precision: number;
    value: number;
    contribution: number;
  }>;
};

export const indicatorSpecs: IndicatorSpec[] = [
  {
    itemsKey: "contractSumIncreases",
    listPath: "/v1/contract_sum_increase",
    name: "contract-sum-increase",
    route: "/indicators/contract-sum-increase",
    updatePath: "/v1/contract_sum_increase/update",
  },
  {
    itemsKey: "pairs",
    listPath: "/v1/partnership_intensity",
    name: "partnership-intensity",
    route: "/indicators/partnership-intensity",
    updatePath: "/v1/partnership_intensity/update",
  },
  {
    itemsKey: "contracts",
    listPath: "/v1/super_dumping",
    name: "super-dumping",
    route: "/indicators/super-dumping",
    updatePath: "/v1/super_dumping/update",
  },
  {
    itemsKey: "contracts",
    listPath: "/v1/minimal_dumping",
    name: "minimal-dumping",
    route: "/indicators/minimal-dumping",
    updatePath: "/v1/minimal_dumping/update",
  },
  {
    itemsKey: "jointBidders",
    listPath: "/v1/joint_bidders",
    name: "joint-bidders",
    route: "/indicators/joint-bidders",
    updatePath: "/v1/joint_bidders/update",
  },
  {
    itemsKey: "payments",
    listPath: "/v1/accelerated_payments",
    name: "accelerated-payments",
    route: "/indicators/accelerated-payments",
    updatePath: "/v1/accelerated_payments/update",
  },
  {
    itemsKey: "anomalousPrices",
    listPath: "/v1/anomalous_prices",
    name: "anomalous-prices",
    route: "/indicators/anomalous-prices",
    updatePath: "/v1/anomalous_prices/update",
  },
  {
    itemsKey: "contractFragmentations",
    listPath: "/v1/contract_fragmentation",
    name: "contract-fragmentation",
    route: "/indicators/contract-fragmentation",
    updatePath: "/v1/contract_fragmentation/update",
  },
];

async function apiRequest<TResponse>(
  path: string,
  session: AuthSession,
  init?: {
    body?: unknown;
    method?: string;
    searchParams?: Record<string, string | number | undefined>;
  },
): Promise<TResponse> {
  const env = readE2EEnv();
  const url = new URL(path, env.apiBaseUrl);

  for (const [key, value] of Object.entries(init?.searchParams ?? {})) {
    if (value != null && value !== "") {
      url.searchParams.set(key, String(value));
    }
  }

  const response = await fetch(url, {
    method: init?.method ?? (init?.body ? "POST" : "GET"),
    headers: {
      Cookie: `${AUTHULA_SESSION_COOKIE}=${session.authulaSessionCookie}`,
      "Content-Type": "application/json",
    },
    body: init?.body == null ? undefined : JSON.stringify(init.body),
  });

  if (!response.ok) {
    const errorBody = await response.text();
    throw new Error(
      `API request failed: ${response.status} ${response.statusText} for ${url}: ${errorBody}`,
    );
  }

  if (response.status === 204) {
    return undefined as TResponse;
  }

  return (await response.json()) as TResponse;
}

export async function findIndicatorCandidateId(
  spec: IndicatorSpec,
  session: AuthSession,
) {
  const response = await apiRequest<Record<string, unknown>>(
    spec.listPath,
    session,
    {
      body: {
        pagination: {
          page: 1,
          limit: 50,
        },
        status: STATUS.IN_REVIEW,
      },
    },
  );
  const items = response[spec.itemsKey] as IndicatorItem[] | undefined;
  const candidate = items?.find((item) => item.id != null);

  if (!candidate?.id) {
    throw new Error(`Failed to find an IN_REVIEW candidate for ${spec.name}`);
  }

  return String(candidate.id);
}

export async function updateIndicatorStatus(
  spec: IndicatorSpec,
  id: string,
  status: number,
  session: AuthSession,
  reason?: string,
) {
  await apiRequest(spec.updatePath, session, {
    body: {
      id,
      status,
      ...(reason ? { reason } : {}),
    },
  });
}

export async function listSuspiciousContracts(
  session: AuthSession,
  page = 1,
  pageSize = 100,
) {
  return apiRequest<{ items: SuspiciousContractItem[] }>(
    "/private/suspicious-contracts",
    session,
    {
      searchParams: {
        page,
        pageSize,
        sortBy: "score",
        sortOrder: "desc",
      },
    },
  );
}

export async function setSuspiciousVerdict(
  contractId: string,
  verdict: number,
  session: AuthSession,
  comment = "",
  indicatorVerdicts: Array<{
    indicatorId: string;
    verdict: number;
    precision: number;
  }> = [],
) {
  await apiRequest(
    `/private/suspicious-contracts/${contractId}/verdict`,
    session,
    {
      body: {
        contractId,
        verdict,
        comment,
        indicatorVerdicts,
      },
    },
  );
}
