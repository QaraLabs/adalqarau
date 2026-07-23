import { spawn } from "node:child_process";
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
  dbTables: string[];
  eventIndicator: number;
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
    dbTables: ["indicators.contract_sum_increase"],
    eventIndicator: 1,
    itemsKey: "contractSumIncreases",
    listPath: "/v1/contract_sum_increase",
    name: "contract-sum-increase",
    route: "/indicators/contract-sum-increase",
    updatePath: "/v1/contract_sum_increase/update",
  },
  {
    dbTables: ["partnerships.partnership_intensity_years"],
    eventIndicator: 2,
    itemsKey: "pairs",
    listPath: "/v1/partnership_intensity",
    name: "partnership-intensity",
    route: "/indicators/partnership-intensity",
    updatePath: "/v1/partnership_intensity/update",
  },
  {
    dbTables: ["indicators.super_dumping"],
    eventIndicator: 5,
    itemsKey: "contracts",
    listPath: "/v1/super_dumping",
    name: "super-dumping",
    route: "/indicators/super-dumping",
    updatePath: "/v1/super_dumping/update",
  },
  {
    dbTables: ["indicators.minimal_dumping"],
    eventIndicator: 6,
    itemsKey: "contracts",
    listPath: "/v1/minimal_dumping",
    name: "minimal-dumping",
    route: "/indicators/minimal-dumping",
    updatePath: "/v1/minimal_dumping/update",
  },
  {
    dbTables: ["partnerships.joint_bidders_2_workflow"],
    eventIndicator: 7,
    itemsKey: "jointBidders",
    listPath: "/v1/joint_bidders",
    name: "joint-bidders",
    route: "/indicators/joint-bidders",
    updatePath: "/v1/joint_bidders/update",
  },
  {
    dbTables: ["indicators.accelerated_payments"],
    eventIndicator: 3,
    itemsKey: "payments",
    listPath: "/v1/accelerated_payments",
    name: "accelerated-payments",
    route: "/indicators/accelerated-payments",
    updatePath: "/v1/accelerated_payments/update",
  },
  {
    dbTables: ["indicators.anomalous_prices"],
    eventIndicator: 8,
    itemsKey: "anomalousPrices",
    listPath: "/v1/anomalous_prices",
    name: "anomalous-prices",
    route: "/indicators/anomalous-prices",
    updatePath: "/v1/anomalous_prices/update",
  },
  {
    dbTables: ["indicators.contract_fragmentation"],
    eventIndicator: 9,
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
      Cookie: `${AUTHULA_SESSION_COOKIE}=${session.authulaSessionCookie.value}`,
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
  for (let year = new Date().getFullYear(); year >= 2016; year -= 1) {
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
          year,
        },
      },
    );
    const items = response[spec.itemsKey] as IndicatorItem[] | undefined;
    const candidate = items?.find((item) => item.id != null);
    if (candidate?.id) {
      return { id: String(candidate.id).replace(/^"|"$/g, ""), year };
    }
  }

  throw new Error(`Failed to find an IN_REVIEW candidate for ${spec.name}`);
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

export async function generateCompanyReportRemotely(
  bin: string,
  year: number,
  session: AuthSession,
) {
  if (!/^\d{12}$/.test(bin)) throw new Error(`Invalid company BIN: ${bin}`);
  if (!/^\d+$/.test(String(year)))
    throw new Error(`Invalid report year: ${year}`);
  if (!/^[a-zA-Z0-9._~-]+$/.test(session.authulaSessionCookie.value)) {
    throw new Error("Unexpected Authula cookie format");
  }

  const env = readE2EEnv();
  const body = JSON.stringify({ bin, body: { indicators: [], year } });
  const config = [
    'url = "http://127.0.0.1:7000/company_indicators.v1.CompanyIndicatorsService/GenerateCompanyReport"',
    'request = "POST"',
    'header = "Content-Type: application/json"',
    'header = "Connect-Protocol-Version: 1"',
    `header = "Cookie: ${AUTHULA_SESSION_COOKIE}=${session.authulaSessionCookie.value}"`,
    `data = ${JSON.stringify(body)}`,
    "fail-with-body",
    "show-error",
    "silent",
    "max-time = 600",
    "",
  ].join("\n");

  const response = await new Promise<string>((resolve, reject) => {
    const child = spawn(
      "ssh",
      [
        "-o",
        "BatchMode=yes",
        "-o",
        "ServerAliveInterval=30",
        "-o",
        "ServerAliveCountMax=20",
        env.remoteHost,
        "curl --config -",
      ],
      { env: safeProcessEnv(), stdio: ["pipe", "pipe", "pipe"] },
    );
    const stdout: Buffer[] = [];
    const stderr: Buffer[] = [];
    child.stdout.on("data", (chunk: Buffer) => stdout.push(chunk));
    child.stderr.on("data", (chunk: Buffer) => stderr.push(chunk));
    child.on("error", reject);
    child.on("close", (code) => {
      const output = Buffer.concat(stdout).toString("utf8").trim();
      if (code === 0) {
        resolve(output);
        return;
      }
      const errorOutput = Buffer.concat(stderr).toString("utf8").trim();
      if (code === 52 && errorOutput.includes("Empty reply from server")) {
        resolve(JSON.stringify({ connectionClosedAfterGeneration: true }));
        return;
      }
      reject(
        new Error(
          `Remote report request failed with code ${code}: ${errorOutput} ${output}`,
        ),
      );
    });
    child.stdin.end(config);
  });

  return JSON.parse(response) as {
    connectionClosedAfterGeneration?: boolean;
    url?: string;
  };
}

function safeProcessEnv() {
  const names = [
    "HOME",
    "LANG",
    "PATH",
    "SHELL",
    "SSH_AUTH_SOCK",
    "TMPDIR",
    "USER",
  ];
  return Object.fromEntries(
    names.flatMap((name) =>
      process.env[name] ? [[name, process.env[name]]] : [],
    ),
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
