import {
  findIndicatorCandidateId,
  indicatorSpecs,
  STATUS,
  updateIndicatorStatus,
} from "./support/api";
import { authenticatePage, authenticatedUsername } from "./support/auth";
import {
  captureIndicatorSnapshot,
  invalidateIndicatorCaches,
  restoreIndicatorSnapshot,
} from "./support/db";
import {
  buildIndicatorUrl,
  expectRowStatus,
  getFirstIndicatorRow,
  openStatusMenu,
} from "./support/indicators";
import { expect, test } from "./support/mutation-test";

for (const spec of indicatorSpecs) {
  test(`${spec.name} supports full status flow with rollback`, async ({
    page,
    request,
    rollback,
  }) => {
    test.setTimeout(300_000);

    const session = await authenticatePage(page, request);
    const username = authenticatedUsername(session);
    const candidate = await findIndicatorCandidateId(spec, session);
    const snapshot = await captureIndicatorSnapshot(
      spec,
      candidate.id,
      username,
    );
    rollback.add(() => restoreIndicatorSnapshot(snapshot));

    await page.goto(buildIndicatorUrl(spec, candidate));
    let row = await getFirstIndicatorRow(page);
    await expectRowStatus(row, "На рассмотрении");

    await openStatusMenu(row);
    await expect(
      page.getByRole("menuitem", { name: "В работу" }),
    ).toBeVisible();
    await page.keyboard.press("Escape");
    await updateIndicatorStatus(
      spec,
      candidate.id,
      STATUS.IN_PROGRESS,
      session,
      `e2e in progress ${spec.name}`,
    );
    await invalidateIndicatorCaches(spec);
    await page.goto(buildIndicatorUrl(spec, candidate, STATUS.IN_PROGRESS));
    row = await getFirstIndicatorRow(page);
    await expectRowStatus(row, "В работе");

    await updateIndicatorStatus(
      spec,
      candidate.id,
      STATUS.DONE,
      session,
      `e2e done ${spec.name}`,
    );
    await invalidateIndicatorCaches(spec);
    await page.goto(buildIndicatorUrl(spec, candidate, STATUS.DONE));
    row = await getFirstIndicatorRow(page);
    await expectRowStatus(row, "Решено");

    await updateIndicatorStatus(
      spec,
      candidate.id,
      STATUS.IN_REVIEW,
      session,
      `e2e review ${spec.name}`,
    );
    await invalidateIndicatorCaches(spec);
    await page.goto(buildIndicatorUrl(spec, candidate));
    row = await getFirstIndicatorRow(page);
    await expectRowStatus(row, "На рассмотрении");

    await updateIndicatorStatus(
      spec,
      candidate.id,
      STATUS.CANCELLED,
      session,
      `e2e cancelled ${spec.name}`,
    );
    await invalidateIndicatorCaches(spec);
    await page.goto(buildIndicatorUrl(spec, candidate, STATUS.CANCELLED));
    row = await getFirstIndicatorRow(page);
    await expectRowStatus(row, "Отклонено");
  });
}

test("indicator coverage list stays complete", () => {
  expect(indicatorSpecs.map((spec) => spec.route)).toEqual([
    "/indicators/contract-sum-increase",
    "/indicators/partnership-intensity",
    "/indicators/super-dumping",
    "/indicators/minimal-dumping",
    "/indicators/joint-bidders",
    "/indicators/accelerated-payments",
    "/indicators/anomalous-prices",
    "/indicators/contract-fragmentation",
  ]);
  expect(indicatorSpecs.map((spec) => spec.eventIndicator)).toEqual([
    1, 2, 5, 6, 7, 3, 8, 9,
  ]);
});
