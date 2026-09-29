import { create } from "@bufbuild/protobuf";
import { SuspiciousContractsMetaSchema } from "@proto/suspicious_contracts/v1/suspicious_contracts_pb";
import { renderToStaticMarkup } from "react-dom/server";
import { describe, expect, it } from "vitest";
import { overwriteGetLocale } from "@/paraglide/runtime.js";
import { SuspiciousContractsMetaStatus } from "./-suspicious-contracts-meta-status";

describe("SuspiciousContractsMetaStatus", () => {
  it("shows the partial-list notice only during score backfill", () => {
    overwriteGetLocale(() => "en");

    const inProgress = renderToStaticMarkup(
      <SuspiciousContractsMetaStatus
        meta={create(SuspiciousContractsMetaSchema, {
          backfillInProgress: true,
        })}
      />,
    );
    const complete = renderToStaticMarkup(
      <SuspiciousContractsMetaStatus
        meta={create(SuspiciousContractsMetaSchema, {
          backfillInProgress: false,
        })}
      />,
    );

    expect(inProgress).toContain("this list may be incomplete");
    expect(complete).not.toContain("this list may be incomplete");
  });
});
