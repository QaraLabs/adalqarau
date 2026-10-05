// Provenance record Π = (d, v, θ, q) for the M6 concept page and the export
// manifest derived from it. Field ideas follow plans/018-export-provenance.md:
// unknown history stays "not_recorded", the contract sync checkpoint is not a
// universal watermark, and configuration is labeled as observed at query time.

export const NOT_RECORDED = "not_recorded";
export type NotRecorded = typeof NOT_RECORDED;

export type LabProvenance = {
  /** d: source freshness. Latest contract sync checkpoint, not completeness. */
  sourceCoverage: {
    source: string;
    kind: "contract_sync_checkpoint";
    observedThrough: string;
  }[];
  /** d: observed min/max calculation time of the rows behind the number. */
  calculatedAt: { min: string; max: string } | NotRecorded;
  /** q: when the client received the response. */
  fetchedAt: string;
  /** v: rule and scoring versions plus the build that served the query. */
  versions: {
    indicator: string;
    ruleVersion: string;
    scoringVersion: number;
    buildCommit: string;
  };
  /** θ: effective filters after authorization and allowlisted thresholds. */
  filters: {
    years: number[];
    effectiveRegions: string[];
    tradeMethods: string[];
  };
  thresholds: { key: string; value: number; observedAt: string }[];
  /** q: stable query identity and snapshot reference. */
  queryId: string;
  snapshotId: string | NotRecorded;
  expectedRefreshHours: number;
};

export type Freshness =
  | { state: "fresh"; calculationAgeHours: number }
  | { state: "stale"; calculationAgeHours: number }
  | { state: "unknown" };

/**
 * Staleness is judged from the calculation time, never from the source
 * checkpoint or the fetch time. A missing calculation time stays unknown.
 */
export function freshness(provenance: LabProvenance): Freshness {
  if (provenance.calculatedAt === NOT_RECORDED) return { state: "unknown" };
  const ageMs =
    Date.parse(provenance.fetchedAt) - Date.parse(provenance.calculatedAt.min);
  const calculationAgeHours = ageMs / 3_600_000;
  return calculationAgeHours > provenance.expectedRefreshHours
    ? { state: "stale", calculationAgeHours }
    : { state: "fresh", calculationAgeHours };
}

/** Hours from `from` to `to`, rounded down. */
export function hoursBetween(from: string, to: string): number {
  return Math.floor((Date.parse(to) - Date.parse(from)) / 3_600_000);
}

/** Export manifest, schema version 1, as it would be written to the export. */
export function buildExportManifest(
  provenance: LabProvenance,
  metric: { key: string; value: number; grain: string },
) {
  return {
    schema_version: 1,
    synthetic: true,
    metric: { key: metric.key, value: metric.value, grain: metric.grain },
    source_coverage: provenance.sourceCoverage.map((source) => ({
      source: source.source,
      kind: source.kind,
      observed_through: source.observedThrough,
    })),
    calculation:
      provenance.calculatedAt === NOT_RECORDED
        ? { calculated_at: NOT_RECORDED }
        : {
            calculated_at_min: provenance.calculatedAt.min,
            calculated_at_max: provenance.calculatedAt.max,
          },
    fetched_at: provenance.fetchedAt,
    versions: {
      indicator: provenance.versions.indicator,
      rule_version: provenance.versions.ruleVersion,
      scoring_version: provenance.versions.scoringVersion,
      build_commit: provenance.versions.buildCommit,
    },
    effective_filters: {
      years: provenance.filters.years,
      regions: provenance.filters.effectiveRegions,
      trade_methods: provenance.filters.tradeMethods,
    },
    configuration: provenance.thresholds.map((threshold) => ({
      key: threshold.key,
      value: threshold.value,
      origin: "observed_at_export",
      observed_at: threshold.observedAt,
    })),
    input: {
      input_mode: "live_snapshot",
      query_id: provenance.queryId,
      fixed_input_id: provenance.snapshotId,
    },
    limits: [
      "Risk indicators are signals for human review, not legal findings.",
      "A later live query may return different values; exact reproduction needs the fixed input.",
    ],
  };
}

const BASE: LabProvenance = {
  sourceCoverage: [
    {
      source: "goszakup_contracts",
      kind: "contract_sync_checkpoint",
      observedThrough: "2026-09-29T02:00:00Z",
    },
  ],
  calculatedAt: { min: "2026-09-29T04:05:00Z", max: "2026-09-29T04:12:00Z" },
  fetchedAt: "2026-09-29T09:15:00Z",
  versions: {
    indicator: "contract_sum_increase",
    ruleVersion: "contract_sum_increase@3",
    scoringVersion: 2,
    buildCommit: "0000000 (synthetic)",
  },
  filters: {
    years: [2025],
    effectiveRegions: ["abai", "almaty_region"],
    tradeMethods: ["open_tender"],
  },
  thresholds: [
    {
      key: "contract_diff_percentage_threshold",
      value: 10,
      observedAt: "2026-09-29T09:15:00Z",
    },
  ],
  queryId: "sha256:3f5c…synthetic",
  snapshotId: NOT_RECORDED,
  expectedRefreshHours: 24,
};

export const PROVENANCE_SCENARIOS = {
  fresh: BASE,
  stale: {
    ...BASE,
    calculatedAt: { min: "2026-09-25T04:05:00Z", max: "2026-09-25T04:12:00Z" },
  },
  unknown: { ...BASE, calculatedAt: NOT_RECORDED },
} satisfies Record<string, LabProvenance>;

export type ProvenanceScenario = keyof typeof PROVENANCE_SCENARIOS;

export const PROVENANCE_METRIC = {
  key: "flagged_contracts",
  value: 1284,
  grain: "root contract",
};
