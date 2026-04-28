import type { Page } from "@playwright/test";
import { test, expect } from "@playwright/test";
import type { SuspiciousContractItem } from "./support/api";
import {
  listSuspiciousContracts,
  setSuspiciousVerdict,
  STATUS,
} from "./support/api";
import { authenticatePage } from "./support/auth";
import {
  captureSuspiciousSnapshot,
  restoreSuspiciousSnapshot,
} from "./support/db";
import { readE2EEnv } from "./support/env";
import {
  buildSuspiciousUrl,
  changeStatusFromRow,
  expectRowStatus,
  expectSuspiciousDetailStatus,
  findSuspiciousRow,
  openSuspiciousDetails,
  suspiciousDetails,
} from "./support/indicators";

async function getSuspiciousCandidate(
  accessToken: string,
  requireFactors = false,
) {
  const candidates: SuspiciousContractItem[] = [];

  for (let page = 1; page <= 5; page += 1) {
    const response = await listSuspiciousContracts(accessToken, page);
    candidates.push(...response.items);
    if (response.items.length === 0) break;
  }

  const candidate = candidates.find((item) => {
    const status = normalizeSuspiciousStatus(item.contractVerdict);
    if (status !== STATUS.IN_REVIEW && status !== STATUS.IN_PROGRESS)
      return false;
    if (!requireFactors) return true;
    return item.factorBreakdowns.some(
      (factor) => factor.value > 0 || factor.contribution > 0,
    );
  });

  if (!candidate) {
    throw new Error("Failed to find a suspicious contract suitable for e2e");
  }

  return candidate;
}

function normalizeSuspiciousStatus(status: number | string) {
  if (typeof status === "number") return status;

  const numericStatus = Number(status);
  if (Number.isFinite(numericStatus)) return numericStatus;

  return (
    {
      CANCELLED: STATUS.CANCELLED,
      CONTRACT_VERDICT_CANCELLED: STATUS.CANCELLED,
      CONTRACT_VERDICT_DISMISSED: STATUS.CANCELLED,
      CONTRACT_VERDICT_DONE: STATUS.DONE,
      CONTRACT_VERDICT_IN_PROGRESS: STATUS.IN_PROGRESS,
      CONTRACT_VERDICT_IN_REVIEW: STATUS.IN_REVIEW,
      CONTRACT_VERDICT_PENDING: STATUS.IN_REVIEW,
      CONTRACT_VERDICT_RESOLVED: STATUS.DONE,
      DISMISSED: STATUS.CANCELLED,
      DONE: STATUS.DONE,
      IN_PROGRESS: STATUS.IN_PROGRESS,
      IN_REVIEW: STATUS.IN_REVIEW,
      PENDING: STATUS.IN_REVIEW,
      RESOLVED: STATUS.DONE,
    } satisfies Record<string, number>
  )[status];
}

function readSuspiciousStatus(contract: SuspiciousContractItem) {
  const status = normalizeSuspiciousStatus(contract.contractVerdict);
  if (status == null) {
    throw new Error(
      `Unknown suspicious contract status: ${contract.contractVerdict}`,
    );
  }
  return status;
}

async function openCandidate(page: Page, contract: SuspiciousContractItem) {
  await page.goto(buildSuspiciousUrl(contract));
  const row = await findSuspiciousRow(page, contract);
  await openSuspiciousDetails(page, row);
  return row;
}

test("suspicious contracts use shared in-progress and review workflow", async ({
  page,
  request,
}) => {
  const env = readE2EEnv();
  test.skip(
    !env.allowProductionMutations,
    "Status mutation tests are opt-in in production mode",
  );

  const session = await authenticatePage(page, request);
  const contract = await getSuspiciousCandidate(session.accessToken);
  const originalStatus = readSuspiciousStatus(contract);

  try {
    if (originalStatus !== STATUS.IN_REVIEW) {
      await setSuspiciousVerdict(
        contract.contractId,
        STATUS.IN_REVIEW,
        session.accessToken,
        "e2e prepare review",
      );
    }

    let row = await openCandidate(page, contract);
    await expectRowStatus(row, "На рассмотрении");
    await expectSuspiciousDetailStatus(page, "На рассмотрении");

    await changeStatusFromRow(row, "В работу");
    row = await findSuspiciousRow(page, contract);
    await expectRowStatus(row, "В работе");
    await expectSuspiciousDetailStatus(page, "В работе");

    await changeStatusFromRow(row, "На рассмотрение");
    row = await findSuspiciousRow(page, contract);
    await expectRowStatus(row, "На рассмотрении");
    await expectSuspiciousDetailStatus(page, "На рассмотрении");
  } finally {
    await setSuspiciousVerdict(
      contract.contractId,
      STATUS.IN_REVIEW,
      session.accessToken,
      "e2e rollback",
    );
    if (originalStatus !== STATUS.IN_REVIEW) {
      await setSuspiciousVerdict(
        contract.contractId,
        originalStatus,
        session.accessToken,
        "e2e restore original status",
      );
    }
  }
});

test("suspicious final verdict flow restores learned state on isolated database", async ({
  page,
  request,
}) => {
  test.setTimeout(300_000);

  const env = readE2EEnv();
  test.skip(
    !env.allowProductionMutations ||
      !env.allowSuspiciousFinalVerdicts ||
      !env.dbUrl,
    "Requires mutation opt-in and isolated database access for exact suspicious-contract rollback",
  );

  const session = await authenticatePage(page, request);
  const contract = await getSuspiciousCandidate(session.accessToken, true);
  const originalStatus = readSuspiciousStatus(contract);

  if (originalStatus !== STATUS.IN_REVIEW) {
    await setSuspiciousVerdict(
      contract.contractId,
      STATUS.IN_REVIEW,
      session.accessToken,
      "e2e prepare final review",
    );
  }

  const snapshot = await captureSuspiciousSnapshot(contract.contractId);

  try {
    let row = await openCandidate(page, contract);

    await changeStatusFromRow(row, "Решено", "e2e suspicious done");
    row = await findSuspiciousRow(page, contract);
    await expectRowStatus(row, "Решено");
    await expectSuspiciousDetailStatus(page, "Решено");
    await expect(
      suspiciousDetails(page).getByText("e2e suspicious done").first(),
    ).toBeVisible();

    await changeStatusFromRow(row, "Отменить", "e2e suspicious cancelled");
    row = await findSuspiciousRow(page, contract);
    await expectRowStatus(row, "Отклонено");
    await expectSuspiciousDetailStatus(page, "Отклонено");
    await expect(
      suspiciousDetails(page).getByText("e2e suspicious cancelled").first(),
    ).toBeVisible();
  } finally {
    await restoreSuspiciousSnapshot(snapshot);
    await page.goto(buildSuspiciousUrl(contract));
    await expectRowStatus(
      await findSuspiciousRow(page, contract),
      "На рассмотрении",
    );
    if (originalStatus !== STATUS.IN_REVIEW) {
      await setSuspiciousVerdict(
        contract.contractId,
        originalStatus,
        session.accessToken,
        "e2e restore original status",
      );
    }
  }
});
