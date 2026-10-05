import { describe, expect, it } from "vitest";
import {
  buildExportManifest,
  freshness,
  NOT_RECORDED,
  PROVENANCE_METRIC,
  PROVENANCE_SCENARIOS,
} from "./provenance";

describe("freshness", () => {
  it("judges staleness from the calculation time", () => {
    expect(freshness(PROVENANCE_SCENARIOS.fresh)).toMatchObject({
      state: "fresh",
    });
    const stale = freshness(PROVENANCE_SCENARIOS.stale);
    expect(stale.state).toBe("stale");
    expect(stale.state === "stale" ? stale.calculationAgeHours : 0).toBeCloseTo(
      101 + 1 / 6,
      9,
    );
  });

  it("keeps a missing calculation time unknown instead of guessing", () => {
    expect(freshness(PROVENANCE_SCENARIOS.unknown)).toEqual({
      state: "unknown",
    });
  });
});

describe("buildExportManifest", () => {
  it("keeps the three times separate and unknown values visible", () => {
    const manifest = buildExportManifest(
      PROVENANCE_SCENARIOS.unknown,
      PROVENANCE_METRIC,
    );
    expect(manifest.schema_version).toBe(1);
    expect(manifest.calculation).toEqual({ calculated_at: NOT_RECORDED });
    expect(manifest.fetched_at).toBe(PROVENANCE_SCENARIOS.unknown.fetchedAt);
    expect(manifest.source_coverage[0]?.kind).toBe("contract_sync_checkpoint");
    expect(manifest.input.fixed_input_id).toBe(NOT_RECORDED);
    expect(manifest.configuration[0]?.origin).toBe("observed_at_export");
  });
});
