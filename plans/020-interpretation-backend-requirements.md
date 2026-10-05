# Plan 020: Backend requirements for interpretation views

> Requirements record only. It lists what the frontend on
> `feat/frontend-interpretation` could not do with the trunk API, and what the
> dev-only concept pages under `/lab` assume. It does not authorize backend
> changes. Partial backend work exists on `feat/interpretation-trust`
> (commit `7755c195`, unreviewed) and must be rechecked against this list.
> The coordinating task owns the index; do not edit `plans/README.md`.

## Status

- Status: PROPOSED.
- Planned at: trunk `f72173e1`, 2026-09-29.
- Frontend evidence: `feat/frontend-interpretation` (uncommitted when written).
- Design notes: `daca-research/research/artifacts/frontend-2026-09/`
  (`analyst-queue.md`, `dashboard-rates.md`, `concept-lab.md`).

## Method and hazard key

M1 rate contract, M2 funnel and shrinkage, M3 aligned small multiples,
M4 indicator combinations, M5 checkable explanation, M6 provenance.
H1 base-rate blindness, H2 denominator mismatch, H3 mixed-base aggregation,
H4 unit inflation, H5 small-number instability, H6 incomplete explanation,
H7 inconsistent labels, H8 lost context.

## P1: correctness of what is already shown

These change values that the product already displays. The frontend cannot
fix them.

| # | Requirement | Owner | Unblocks |
|---|---|---|---|
| 1 | Fix the concentration factor scale: fractions 0..1 are compared with 80/60/40 (`repository/suspicious_contracts/repository.go` ~906-917). | repository | H6, M5 |
| 2 | Treat missing participants and missing price data as unavailable, not as a signal or zero. | repository | H6, M5 |
| 3 | Do not emit reasons with zero contribution. | repository | H6 |
| 4 | Count contract bases on root contracts only; amendments are included now (`queries/analytics.sql` 40-58, 163-185; `queries/suspicious_contracts.sql` sibling counts). | queries | H2, M1 |
| 5 | Remove double counting in analytics aggregates (`queries/analytics.sql` ~572, 728, 888, 931). | queries | H3 |
| 6 | Return explicit zero rows for years without findings in regional trends. | queries | M3 |
| 7 | Freshness from the table actually served, not `max(updated_at)` of `analytics_company_indicator_counts`. | queries/service | H8, M6 |

## P2: fields the frontend needs to stop guessing

The frontend currently works around these with documented client constants
or by hiding a control.

| # | Requirement | Contract | Current frontend workaround |
|---|---|---|---|
| 8 | `RiskLevel` enum on contracts and score history, plus a risk-level filter on `GetSuspiciousContractsRequest`. | suspicious_contracts v1, additive | Band shown from the `risk_level` string; the band filter is sent as a score range using one constant in `src/lib/risk-band.ts`. |
| 9 | `restricted_contribution` and `raw_score` on `SuspiciousContract`. | additive | "Not itemized" line mixes restricted factors and rounding. |
| 10 | Per-factor state: signal, no signal, no data, no weight. | additive enum | "Not counted" names both no data and no weight. |
| 11 | Typed reason codes with parameters, for all roles, replacing free Russian `top_reasons`. | additive | Reasons hidden from non-admins. |
| 12 | `from_date`, `to_date`, `status_ids` on the list request and in exports. | additive (old field numbers 1-13 are reserved; use new ones) | Controls removed. |
| 13 | `calculated_at` per contract. | additive | Page-level "latest recalculation" only. |
| 14 | `GetSuspiciousContract(contract_id)`. | new RPC | Shared link to a contract not on the loaded page shows a notice. |
| 15 | `unit_price` and `deviation_percent` on `ActiveTenderItem`. | additive | Not shown. |

## P3: rates for counts-only indicators (M1, M3)

Ten of 17 indicators are counts-only in `src/frontend/src/lib/indicator-rates.ts`.
Each needs a base in the same unit, time basis and region scope as its
findings. Specific blockers:

- Contract fragmentation: findings are groups; numerator uses creation year,
  exposure uses financial year.
- Joint bidders: one row per pair per month; the unique-pairs base counts a
  different entity. Needs one row per pair per year.
- Direct award concentration and shared supplier contacts: one year and one
  region per finding, so drill-down can apply the same filters.
- A distinct count of flagged contracts, if a cross-indicator total is wanted.

## P4: research methods now shown only in `/lab`

| Method | Required data |
|---|---|
| M2 funnel and shrinkage | Per unit `eligible_contract_count`, deduplicated `flagged_contract_count`; declared rate contract; server-fitted prior `{alpha, beta, estimator, unit_population, fitted_at}`; overdispersion estimate; `snapshot_id`, `calculated_at`. |
| M4 combinations | `contract_indicator_membership {contract_id, indicator_ids[]}` over one eligible population including unflagged contracts; evidence links for non-contract units; paginated contract IDs per combination under the same filters. |
| M5 explanation | Handler-populated `factor_breakdowns[]`, server-computed `restricted_contribution` from the authenticated role, `scoring_version`, and a server test that `sum + restricted = score ± tolerance` for every role. The tolerance must account for per-factor rounding. |
| M6 provenance | `source_coverage[]`, calculation time range, rule and scoring version, build commit, effective filters and thresholds, `query_id`, snapshot id or `not_recorded`, `expected_refresh_period`. Align with plan 018. |

## Verification expectations

- Each P1 item needs a repository test with a fixture that fails before the fix.
- P2 fields are additive; frontend workarounds are removed in the same change
  that consumes them.
- M2 must not ship until overdispersion is checked on real data. On the paper's
  synthetic fixture, 5 of 20 units lie outside the 99.8% limits, which already
  suggests the unadjusted binomial limits are too narrow.
