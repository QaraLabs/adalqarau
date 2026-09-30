# Continuation: production recalculation and thesis evidence

This handoff is for an agent on another machine. It is a dated checkpoint,
not a statement that the work is complete. Verify live state before acting.

Subsequent results are recorded in the
[30 September verification record](2026-09-30-verification.md). The observations
below remain the original handoff checkpoint.

## Scope and authorization

Continue the user's existing task to improve AdalQarau and its companion
Master-Paper thesis, including production verification and refreshed evidence.
Work only in the AdalQarau and Master-Paper repositories and the AdalQarau
deployment reached through `ssh aq`. Do not modify dotfiles, Bereke, or shared
memory. Locate the checkouts on the new machine; do not assume the previous
machine's home directory or `/tmp` files exist.

The user authorized implementation, tests, commits, pushes, and deployment,
including SSH deployment when GitHub Actions is unavailable. Do not request
the same approval again. Ask only for genuinely missing access or restricted
source material. Preserve unrelated changes, released migrations, and original
judicial documents. Read each repository's `AGENTS.md`, relevant skills, and
AdalQarau's `README.md` and `CONTEXT.md` before changing behavior.

## Committed and deployed state

- AdalQarau `trunk`: backend commit `4be5638e96c6c837670794a88969e4b37c189c79`
  and frontend commit `590e90c62c143697add7a1e39bec204fb09b665f` were pushed.
  Later documentation commits do not imply a different deployed binary.
- Both production components were independently verified at revision
  `590e90c62c143697add7a1e39bec204fb09b665f`. Backend `/health` returned `OK`;
  `https://api.adalqarau.kz/short_hash` returned the full revision. The site
  footer showed `6.17.4.590e90c6` after a successful Cloudflare build.
- The backend operator build is `2.16.5-quality`, not an official release tag.
  GitHub Actions was blocked by billing; backend deployment used SSH and the
  frontend used the Cloudflare integration with `frontend-production`.
- Master-Paper `main`: `1e1523a` (judicial corrections and version separation)
  and `885ee2c` (bibliography and evidence denominators) were committed and
  pushed to its existing `forgejo` remote. Both working trees were clean at
  handoff. The 81-page thesis PDF compiled without warnings and received visual
  checks, but its new quantitative results are still pending.
- Original judicial sources and local PDFs are not supplied by a clean Git
  checkout. Verify their availability on this machine before judicial work.
  Do not publish them or substitute old analytical CSVs for missing originals.

The old machine's automatic wake-up watcher was deliberately stopped for this
handoff. Production jobs were left running. The new agent must own monitoring;
there is no promise that the old session will resume itself.

## Last live observation

At **2026-09-29 15:36 UTC / 20:36 Asia/Almaty**:

| Run ID | Job | Observed state |
| --- | --- | --- |
| 40939 | `process_minimal_dumping` | Completed, attempt 1, 388 seconds |
| 40940 | `process_super_dumping` | Completed, attempt 1, 463 seconds |
| 40941 | `process_anomalous_prices` | Running since 15:23:24 UTC |
| 40942 | `process_accelerated_payments` | Pending |
| 40943 | `process_payment_without_act` | Pending |
| 40944 | `process_anomalous_prepayment` | Pending |
| 40945 | `process_suspicious_contracts` | Pending |

The score generation was requested `1`, processed `0`. The pre-deployment
eligible cohort contained approximately 2,740,840 canonical, non-deleted roots
in preventive statuses; this is a dated count, not a fixed acceptance target.
Recompute the denominator from the current source snapshot.

The server has 8 GB RAM, a 5 GB PostgreSQL container limit, a 1.25 GB backend
limit, and one cron worker. About 128 GB disk space was free. Preserve serial
execution of heavy work and account for normal nightly jobs. Previous runs
took about 44 minutes for prices, 61 minutes for anomalous prepayment, and
94 minutes for the old score pipeline. These are not timings of the new full
v2 backfill. A preliminary 100-row candidate query used the new partial index
and took 393 ms; it cannot reliably predict a 10,000-row batch or the full run.

## Monitoring and continuation

Prefer a long-lived log stream, process-completion watcher, or supported
completion notification. Do not repeatedly poll unchanged state every few
seconds or restart a healthy job merely because it is slow. If status polling
is necessary, use a sparse interval such as 10 minutes in a watcher. Keep
interactive tool waits interruptible so user messages can still be handled.
Report meaningful state changes, failures, or completed stages.

Read-only status checks can reuse the existing collector from the Master-Paper
repository root without copying credentials into commands or logs:

```sh
python3 - <<'PY'
import runpy

run_sql = runpy.run_path(
    '.agents/skills/update-thesis-data/scripts/run_sql_snapshot.py'
)['run_sql']
print(run_sql('''
BEGIN READ ONLY;
SET LOCAL statement_timeout = '10s';
SELECT NOW();
SELECT id, job_name, status, attempts, started_at, finished_at,
       LEFT(last_error, 300) AS last_error
FROM scheduled_runs
WHERE id BETWEEN 40939 AND 40945
ORDER BY id;
SELECT * FROM suspicious_recalculation_state;
SELECT entity_type, last_processed_id
FROM cron_info WHERE entity_type = 'suspicious_contracts';
COMMIT;
'''))
PY
```

Use `ssh aq` and the existing Docker logs for `daca-prod-adalqarau` to watch
progress. A log message is a signal to verify durable database state, not proof
that all projections or all contracts have been processed.

### Finish the score backfill

The score processor commits batches of 10,000 with an atomic durable cursor.
With the two-hour cron timeout, it reserves 30 minutes for finalization and
projection refresh. A 90-minute partial pass intentionally returns a successful
cron result while leaving its generation pending. Therefore **a completed
scheduled run is not sufficient evidence that backfill is complete**.

After each pass, inspect:

- Log fields `updated_contracts`, `algorithm_version`, `complete`, `checkpoint`
  on `Suspicious score recalculation pass finished`.
- `cron_info.last_processed_id` for `suspicious_contracts`.
- Requested and processed generations in `suspicious_recalculation_state`.
- The actual scheduled-run result, including projection-refresh failures.

If the pass is partial, enqueue another `process_suspicious_contracts` through
the existing `scheduled_runs` mechanism after checking for an already pending
or running instance. Use `cron_jobs.max_attempts`, a fresh `scheduled_at`, and
the existing uniqueness constraint. Do not duplicate jobs, reset the cursor,
manually declare the generation complete, or blindly retry a permanent error.
Keep continuations serial and inspect failures before acting.

Completion requires a finished successful pass, cursor zero, processed
generation equal to requested generation, current eligible v2 coverage, and
successful company projection refresh. `unknown` is a legitimate explicit
result when evidence is unavailable; do not force it to low risk.

### Verify product behavior

Check the live `/suspicious-contracts` section, filters, detail factors, history
version labels, company summaries, and exports against the database. Review
representative contracts and explain changed scores from their source fields.
The backfill warning should disappear only when the underlying state permits
it. Obtain access if protected live UI verification requires credentials;
do not claim an authenticated check from an unauthenticated landing-page visit.

Already completed validation includes source generation and formatting, Go and
frontend tests, race checks for affected concurrency code, PostgreSQL 18
integration tests, SQL/migration/API compatibility checks, linting, and builds.
Do not rerun all passing checks without a new change or unresolved concern.
If a production issue requires code changes, fix the owning layer, add a
proportionate regression check, follow the deploy skill, and verify the actual
running revision after deployment.

The existing server checkout contains unrelated untracked archival-sync work.
Do not reset or clean it. The previous deployment used an isolated source
worktree and retained a compose/image backup on the server.

## Refresh thesis evidence after materialization

Read Master-Paper's `AGENTS.md`, `.agents/skills/update-thesis-data/SKILL.md`,
and `.agents/skills/thesis-writing/SKILL.md`. Heavy analytical queries must run
serially with production materializations. Recheck free space, memory, and
active jobs before launching them. Preserve the 2026-09-22 archive and use
the actual execution date; a new directory or edited date is not a refresh.

Run from the Master-Paper root, replacing `YYYY-MM-DD` with the chosen actual
collection date:

```sh
python3 .agents/skills/update-thesis-data/scripts/run_sql_snapshot.py --date YYYY-MM-DD
python3 .agents/skills/update-thesis-data/scripts/judicial_validation.py --date YYYY-MM-DD
python3 .agents/skills/update-thesis-data/scripts/judicial_direct_coverage.py --date YYYY-MM-DD
python3 .agents/skills/update-thesis-data/scripts/judicial_screening_efficiency.py --date YYYY-MM-DD
python3 .agents/skills/update-thesis-data/scripts/a24_server_snapshot.py --server --date YYYY-MM-DD
```

Execute these sequentially and inspect each result before proceeding. The
generic collector skips the expensive A.15 and archived v1 score queries by
default. Do not describe this as an unrestricted full A.1–A.27 refresh.
Keep any retained historical experiment explicitly dated.

- New v2 queries are A.4-v2, A.5-v2, A.9-v2, A.10-v2, A.14-v2, A.17-v2,
  A.18-v2, and A.25-v2. Their SQL and manifest entries are committed and were
  tested against PostgreSQL fixtures. Verify eligible versus version-2 root
  counts, zero score-replay mismatches, and complete factor breakdowns before
  treating the snapshot as complete. Replay uses effective stored weights;
  nominal policy weights are reported separately.
- Run A.23 with its default duplicate execution/determinism check, not
  `--single-run`. Its auxiliary five-factor replay remains historical v1;
  do not describe it as predictive validation of v2.
- Run A.26 before A.27 with the same date. A.27 must use the newly resolved
  A.26 roots, not a fixed historical cohort size.
- A.24 launches detached on the server. Record its printed job JSON and use
  the printed `--collect` command after a completion signal. Verify successful
  exit, CSV, compressed aggregate report, metadata, source transaction time,
  and checksums. Launch success is not completion. The previous A.24 took
  approximately two hours; the SQL has bounded settings and a six-hour limit.
  Do not launch another instance while the first is running.

The targeted audit of 11 judicial originals corrected three source cards,
including a mixed convicted/acquitted outcome, an appeal misclassified as a
first-instance verdict, and the procurement mechanism described by a card.
The confirmed-ID parser now rejects negative, uncertain, and inherited context.
The source audit is in Master-Paper at
`data/reviews/2026-09-29-judicial-source-audit.md`.
Earlier A.23/A.26/A.27 estimates are marked superseded pending corrected
collection. Do not restore them as current results or infer predictive accuracy,
lawfulness of controls, causal effects, or corruption prevalence.

## Finish the deliverables

1. Update every dependent thesis value, table, chart, caption, abstract,
   conclusion, README, and EXPLAIN from verified new outputs. Separate current
   v2 findings from deliberately retained historical v1 experiments.
2. Build the thesis, check references and warnings, and visually inspect the
   rendered changed pages and page breaks. Keep PDFs local and ignored.
3. Commit and push all authorized source, pseudonymous analytical outputs,
   aggregate snapshots, and documentation. Do not commit original restricted
   judicial documents, secrets, or transient production logs.
4. Report exact commits, deployed revision, backfill coverage, query results,
   PDF verification, and remaining limitations. Do not call the overall task
   complete while the score pass, required experiments, or thesis integration
   remains pending.

See [the methodology review](2026-09-review.md),
[priority score](priority-score.md), and [data provenance](data-provenance.md)
for implementation decisions and limits. Anonymous zakup.gov.kz routes were
verified, but their 10,000-row pagination window and unverified full historical
payment/participation coverage prevented replacing OWS. Do not add a speculative
scraper as a prerequisite for finishing this handoff.
