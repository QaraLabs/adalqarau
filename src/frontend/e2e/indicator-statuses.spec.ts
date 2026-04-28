import { test, expect } from "@playwright/test";
import {
  findIndicatorCandidateId,
  indicatorSpecs,
  STATUS,
  updateIndicatorStatus,
} from "./support/api";
import { authenticatePage } from "./support/auth";
import { readE2EEnv } from "./support/env";
import {
  buildIndicatorUrl,
  changeStatusFromRow,
  expectRowStatus,
  getFirstIndicatorRow,
} from "./support/indicators";

for (const spec of indicatorSpecs) {
  test(`${spec.name} supports full status flow with rollback`, async ({
    page,
    request,
  }) => {
    const env = readE2EEnv();
    test.skip(
      !env.allowProductionMutations,
      "Status mutation tests are opt-in in production mode",
    );

    const session = await authenticatePage(page, request);
    let id: string | null = null;

    try {
      id = await findIndicatorCandidateId(spec, session.accessToken);

      await page.goto(buildIndicatorUrl(spec, id));
      let row = await getFirstIndicatorRow(page);
      await expectRowStatus(row, "На рассмотрении");

      await changeStatusFromRow(row, "В работу");
      await page.goto(buildIndicatorUrl(spec, id, STATUS.IN_PROGRESS));
      row = await getFirstIndicatorRow(page);
      await expectRowStatus(row, "В работе");

      await updateIndicatorStatus(
        spec,
        id,
        STATUS.DONE,
        session.accessToken,
        `e2e done ${spec.name}`,
      );
      await page.goto(buildIndicatorUrl(spec, id, STATUS.DONE));
      row = await getFirstIndicatorRow(page);
      await expectRowStatus(row, "Решено");

      await updateIndicatorStatus(
        spec,
        id,
        STATUS.IN_REVIEW,
        session.accessToken,
        `e2e review ${spec.name}`,
      );
      await page.goto(buildIndicatorUrl(spec, id));
      row = await getFirstIndicatorRow(page);
      await expectRowStatus(row, "На рассмотрении");

      await updateIndicatorStatus(
        spec,
        id,
        STATUS.CANCELLED,
        session.accessToken,
        `e2e cancelled ${spec.name}`,
      );
      await page.goto(buildIndicatorUrl(spec, id, STATUS.CANCELLED));
      row = await getFirstIndicatorRow(page);
      await expectRowStatus(row, "Отклонено");
    } finally {
      if (id) {
        await updateIndicatorStatus(
          spec,
          id,
          STATUS.IN_REVIEW,
          session.accessToken,
          `e2e rollback ${spec.name}`,
        );

        await page.goto(buildIndicatorUrl(spec, id));
        await expectRowStatus(
          await getFirstIndicatorRow(page),
          "На рассмотрении",
        );
      }
    }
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
});
