import { spawn } from "node:child_process";
import type { IndicatorSpec } from "./api";
import { requireLatencySLOEnv, requireRemoteMutationEnv } from "./env";

type IndicatorRollback = {
  cacheName: string;
  eventIndicator: number;
  indicatorId: string;
  relation: string;
};

type SuspiciousRollback = {
  contractId: string;
};

type ObjectReference = {
  actorId: number;
  bucket: string;
  objectKey: string;
  resourceKind: "company_report" | "unload";
  state: "reserved" | "uploaded" | "delete_pending";
};

export type CompanyReportsSnapshot = {
  actorId: number;
  bin: string;
  objectKeyPrefix: string;
  reportDate: string;
  runId: string;
};

const lifecycleLockKey = "4995147045613917516";
const suiteOwnerTTL = "90 seconds";
const allowedTables = new Set([
  "indicators.accelerated_payments",
  "indicators.anomalous_prices",
  "indicators.contract_fragmentation",
  "indicators.contract_sum_increase",
  "indicators.minimal_dumping",
  "indicators.super_dumping",
  "partnerships.joint_bidders_2_workflow",
  "partnerships.partnership_intensity_years",
]);

let activeSafetyCheck: Promise<void> | undefined;

function assertIdentifier(value: string, label: string) {
  if (!/^[a-zA-Z0-9_.-]+$/.test(value)) {
    throw new Error(`Invalid ${label}: ${value}`);
  }
  return value;
}

function assertInteger(value: string, label: string) {
  if (!/^\d+$/.test(value)) {
    throw new Error(`Invalid ${label}: ${value}`);
  }
  return value;
}

function assertUUID(value: string, label: string) {
  if (
    !/^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/i.test(
      value,
    )
  ) {
    throw new Error(`Invalid ${label}: ${value}`);
  }
  return value.toLowerCase();
}

function sqlLiteral(value: string) {
  return `'${value.replaceAll("'", "''")}'`;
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

async function runProcess(command: string, args: string[], input = "") {
  return new Promise<string>((resolve, reject) => {
    const child = spawn(command, args, {
      env: safeProcessEnv(),
      stdio: ["pipe", "pipe", "pipe"],
    });
    const stdout: Buffer[] = [];
    const stderr: Buffer[] = [];
    child.stdout.on("data", (chunk: Buffer) => stdout.push(chunk));
    child.stderr.on("data", (chunk: Buffer) => stderr.push(chunk));
    child.on("error", reject);
    child.on("close", (code) => {
      const output = Buffer.concat(stdout).toString("utf8").trim();
      const errorOutput = Buffer.concat(stderr).toString("utf8").trim();
      if (code === 0) {
        resolve(output);
        return;
      }
      reject(
        new Error(
          `${command} exited with ${code}${errorOutput ? `: ${errorOutput}` : ""}`,
        ),
      );
    });
    child.stdin.end(input);
  });
}

async function runRemoteCommandAt(
  remoteHost: string,
  command: string,
  input = "",
) {
  return runProcess(
    "ssh",
    ["-o", "BatchMode=yes", "-o", "ConnectTimeout=15", remoteHost, command],
    input,
  );
}

async function runRemoteCommand(command: string, input = "") {
  const env = requireRemoteMutationEnv();
  return runRemoteCommandAt(env.remoteHost, command, input);
}

async function runPsqlAt(
  remoteHost: string,
  remoteDbContainer: string,
  sql: string,
) {
  const container = assertIdentifier(remoteDbContainer, "DB container");
  return runRemoteCommandAt(
    remoteHost,
    `docker exec -i ${container} sh -lc 'exec psql -X --no-psqlrc -v ON_ERROR_STOP=1 -qAt -U "$POSTGRES_USER" -d "$POSTGRES_DB"'`,
    `${sql.trim()}\n`,
  );
}

async function runPsql(sql: string) {
  const env = requireRemoteMutationEnv();
  return runPsqlAt(env.remoteHost, env.remoteDbContainer, sql);
}

async function runLatencyLifecycleSQL(sql: string) {
  const env = requireLatencySLOEnv();
  return runPsqlAt(env.remoteHost, env.remoteDbContainer, sql);
}

export async function assertRemoteMutationSafety(requireActiveRun = true) {
  if (!activeSafetyCheck || !requireActiveRun) {
    const check = (async () => {
      const env = requireRemoteMutationEnv();
      const runId = assertUUID(env.runId, "E2E run ID");
      const result = await runPsql(`
        SELECT count(*)
        FROM users u
        JOIN e2e_test_credentials c ON c.app_user_id = u.id
        JOIN e2e_test_runs r ON r.app_user_id = u.id
        WHERE u.id = ${env.expectedPrincipalId}
          AND u.username = ${sqlLiteral(env.expectedUsername)}
          AND u.provider = 'e2e'
          AND c.enabled
          AND r.run_id = ${sqlLiteral(runId)}::uuid
          ${requireActiveRun ? "AND r.state = 'active' AND r.expires_at > NOW()" : ""};
      `);
      if (result !== "1") {
        throw new Error(
          `The E2E run is not bound to the expected dedicated principal${requireActiveRun ? " or is no longer active" : ""}`,
        );
      }
    })();
    if (!requireActiveRun) return check;
    activeSafetyCheck = check.catch((error) => {
      activeSafetyCheck = undefined;
      throw error;
    });
  }
  return activeSafetyCheck;
}

function cacheInvalidationSQL(indicatorName?: string) {
  const patterns = [
    "daca:visualization:%",
    "daca:home:%",
    ...(indicatorName ? [`daca:${indicatorName}:%`] : []),
  ];
  return `
    DELETE FROM indicator_response_cache
    ${indicatorName ? `WHERE indicator = ${sqlLiteral(indicatorName)}` : ""};
    DELETE FROM app_kv_store
    WHERE ${patterns
      .map((pattern) => `kv_key LIKE ${sqlLiteral(pattern)}`)
      .join(" OR ")};
  `;
}

export async function invalidateIndicatorCaches(spec: IndicatorSpec) {
  await runPsql(cacheInvalidationSQL(spec.name.replaceAll("-", "_")));
}

export async function captureIndicatorSnapshot(
  spec: IndicatorSpec,
  indicatorId: string,
  username: string,
): Promise<IndicatorRollback> {
  await assertRemoteMutationSafety();
  const env = requireRemoteMutationEnv();
  if (username !== env.expectedUsername) {
    throw new Error("Indicator mutation user is not the E2E principal");
  }
  const id = assertInteger(indicatorId, "indicator ID");
  const relations = spec.dbTables.filter((table) => allowedTables.has(table));
  if (relations.length !== spec.dbTables.length) {
    throw new Error("Indicator relation is not allowlisted");
  }
  const counts = await Promise.all(
    relations.map((table) =>
      runPsql(`SELECT count(*) FROM ${table} WHERE id = ${id};`),
    ),
  );
  const matching = relations.filter((_, index) => counts[index] === "1");
  if (
    matching.length !== 1 ||
    counts.some((count) => count !== "0" && count !== "1")
  ) {
    throw new Error("Indicator rollback target is ambiguous");
  }
  const existingJournal = await runPsql(`
    SELECT count(*)
    FROM e2e_indicator_rollback_journal
    WHERE run_id = ${sqlLiteral(env.runId)}::uuid
      AND relation_name = ${sqlLiteral(matching[0])}::regclass
      AND entity_id = ${id};
  `);
  if (existingJournal !== "0") {
    throw new Error("Indicator target already has an E2E rollback journal");
  }
  return {
    cacheName: spec.name.replaceAll("-", "_"),
    eventIndicator: spec.eventIndicator,
    indicatorId: id,
    relation: matching[0],
  };
}

export async function restoreIndicatorSnapshot(snapshot: IndicatorRollback) {
  const env = requireRemoteMutationEnv();
  const runId = assertUUID(env.runId, "E2E run ID");
  if (!allowedTables.has(snapshot.relation)) {
    throw new Error("Indicator relation is not allowlisted");
  }
  const indicator = assertInteger(String(snapshot.eventIndicator), "indicator");
  await runPsql(`
    BEGIN;
    SELECT pg_advisory_xact_lock(${lifecycleLockKey});
    SELECT rollback_e2e_indicator_entity(
      ${sqlLiteral(runId)}::uuid,
      ${sqlLiteral(snapshot.relation)}::regclass,
      ${snapshot.indicatorId}
    );
    ${cacheInvalidationSQL(snapshot.cacheName)}
    COMMIT;
  `);
  const residue = await runPsql(`
    SELECT
      (SELECT count(*) FROM e2e_indicator_rollback_journal
       WHERE run_id = ${sqlLiteral(runId)}::uuid
         AND relation_name = ${sqlLiteral(snapshot.relation)}::regclass
         AND entity_id = ${snapshot.indicatorId}),
      (SELECT count(*) FROM indicator_events
       WHERE e2e_run_id = ${sqlLiteral(runId)}::uuid
         AND indicator = ${indicator}
         AND indicator_id = ${snapshot.indicatorId});
  `);
  if (residue !== "0|0") {
    throw new Error("Indicator rollback left run-owned state");
  }
}

export async function captureSuspiciousSnapshot(
  contractId: string,
): Promise<SuspiciousRollback> {
  await assertRemoteMutationSafety();
  const env = requireRemoteMutationEnv();
  const id = assertInteger(contractId, "contract ID");
  const state = await runPsql(`
    SELECT
      (SELECT count(*) FROM e2e_suspicious_rollback_journal
       WHERE run_id = ${sqlLiteral(env.runId)}::uuid AND contract_id = ${id}),
      (SELECT count(*) FROM suspicious_contract_verdicts
       WHERE contract_id = ${id} AND e2e_run_id IS NOT NULL);
  `);
  if (state !== "0|0") {
    throw new Error("Suspicious-contract target is already E2E-owned");
  }
  return { contractId: id };
}

export async function restoreSuspiciousSnapshot(snapshot: SuspiciousRollback) {
  const env = requireRemoteMutationEnv();
  const runId = assertUUID(env.runId, "E2E run ID");
  await runPsql(`
    BEGIN;
    SELECT pg_advisory_xact_lock(${lifecycleLockKey});
    SELECT rollback_e2e_suspicious_contract(
      ${sqlLiteral(runId)}::uuid,
      ${snapshot.contractId}
    );
    ${cacheInvalidationSQL("suspicious_contracts")}
    COMMIT;
  `);
  const residue = await runPsql(`
    SELECT
      (SELECT count(*) FROM e2e_suspicious_rollback_journal
       WHERE run_id = ${sqlLiteral(runId)}::uuid AND contract_id = ${snapshot.contractId}),
      (SELECT count(*) FROM suspicious_contract_verdicts
       WHERE e2e_run_id = ${sqlLiteral(runId)}::uuid AND contract_id = ${snapshot.contractId}),
      (SELECT count(*) FROM suspicious_contract_verdict_history
       WHERE e2e_run_id = ${sqlLiteral(runId)}::uuid AND contract_id = ${snapshot.contractId}),
      (SELECT count(*) FROM indicator_feedback
       WHERE e2e_run_id = ${sqlLiteral(runId)}::uuid AND contract_id = ${snapshot.contractId});
  `);
  if (residue !== "0|0|0|0") {
    throw new Error("Suspicious-contract rollback left run-owned state");
  }
}

function parseObjects(raw: string): ObjectReference[] {
  if (!raw) return [];
  return raw.split("\n").map((line) => {
    const [actorID, bucket, objectKey, resourceKind, state] = line.split("|");
    const actorId = Number(actorID);
    if (
      !Number.isSafeInteger(actorId) ||
      actorId <= 0 ||
      !bucket ||
      !objectKey ||
      (resourceKind !== "company_report" && resourceKind !== "unload") ||
      (state !== "reserved" &&
        state !== "uploaded" &&
        state !== "delete_pending")
    ) {
      throw new Error("E2E object registry contains an invalid row");
    }
    return { actorId, bucket, objectKey, resourceKind, state };
  });
}

async function trackedObjects(
  runId: string,
  options: {
    keyPrefix?: string;
    resourceKind?: ObjectReference["resourceKind"];
  } = {},
) {
  const predicates = [
    `run_id = ${sqlLiteral(runId)}::uuid`,
    "state <> 'deleted'",
  ];
  if (options.resourceKind) {
    predicates.push(`resource_kind = ${sqlLiteral(options.resourceKind)}`);
  }
  if (options.keyPrefix) {
    predicates.push(`object_key LIKE ${sqlLiteral(`${options.keyPrefix}%`)}`);
  }
  return parseObjects(
    await runPsql(`
      SELECT e2e_actor_id, bucket, object_key, resource_kind, state
      FROM e2e_test_objects
      WHERE ${predicates.join(" AND ")}
      ORDER BY bucket, object_key;
    `),
  );
}

function validatedObjectTarget(reference: ObjectReference, runId: string) {
  const bucket = assertIdentifier(reference.bucket, "MinIO bucket");
  const expectedPrefix =
    reference.resourceKind === "company_report"
      ? `e2e/${runId}/reports/company/`
      : `e2e/${runId}/unloads/`;
  if (
    !reference.objectKey.startsWith(expectedPrefix) ||
    !/^[a-zA-Z0-9/_.-]+$/.test(reference.objectKey)
  ) {
    throw new Error("Refusing to access an unexpected E2E MinIO object");
  }
  return { bucket, objectKey: reference.objectKey };
}

export function minioStatCommand(
  container: string,
  alias: string,
  bucket: string,
  objectKey: string,
) {
  const target = `${alias}/${bucket}/${objectKey}`;
  return `docker exec ${container} sh -lc 'if mc stat ${target} >/dev/null 2>&1; then printf present; else printf missing; fi'`;
}

export function minioCleanupCommand(
  container: string,
  alias: string,
  bucket: string,
  objectKey: string,
) {
  const target = `${alias}/${bucket}/${objectKey}`;
  return `docker exec ${container} sh -lc 'mc rm --incomplete --force ${target} >/dev/null 2>&1 || true; mc rm --versions --force ${target} >/dev/null 2>&1 || true; test -z "$(mc ls --incomplete --json ${target} 2>/dev/null)"; test -z "$(mc ls --versions --json ${target} 2>/dev/null)"; ! mc stat ${target} >/dev/null 2>&1'`;
}

async function minioObjectExists(reference: ObjectReference, runId: string) {
  const { bucket, objectKey } = validatedObjectTarget(reference, runId);
  const env = requireRemoteMutationEnv();
  const container = assertIdentifier(
    env.remoteMinioContainer,
    "MinIO container",
  );
  const alias = assertIdentifier(env.remoteMinioAlias, "MinIO alias");
  const result = await runRemoteCommand(
    minioStatCommand(container, alias, bucket, objectKey),
  );
  return result === "present";
}

async function deleteMinioObject(reference: ObjectReference, runId: string) {
  const { bucket, objectKey } = validatedObjectTarget(reference, runId);
  const env = requireRemoteMutationEnv();
  const container = assertIdentifier(
    env.remoteMinioContainer,
    "MinIO container",
  );
  const alias = assertIdentifier(env.remoteMinioAlias, "MinIO alias");
  await runRemoteCommand(
    minioCleanupCommand(container, alias, bucket, objectKey),
  );
  if (await minioObjectExists(reference, runId)) {
    throw new Error("Exact E2E MinIO object still exists after cleanup");
  }
}

async function cleanupTrackedObjects(
  runId: string,
  actorId: number,
  options: {
    keyPrefix?: string;
    resourceKind?: ObjectReference["resourceKind"];
  } = {},
) {
  for (const reference of await trackedObjects(runId, options)) {
    if (reference.actorId !== actorId) {
      throw new Error("E2E object actor does not match the run principal");
    }
    await runPsql(`
      UPDATE e2e_test_objects
      SET state = 'delete_pending', last_error = NULL
      WHERE run_id = ${sqlLiteral(runId)}::uuid
        AND e2e_actor_id = ${actorId}
        AND bucket = ${sqlLiteral(reference.bucket)}
        AND object_key = ${sqlLiteral(reference.objectKey)}
        AND state <> 'deleted';
    `);
    await deleteMinioObject(reference, runId);
    const marked = await runPsql(`
      WITH changed AS (
        UPDATE e2e_test_objects
        SET state = 'deleted', deleted_at = NOW(), last_error = NULL
        WHERE run_id = ${sqlLiteral(runId)}::uuid
          AND e2e_actor_id = ${actorId}
          AND bucket = ${sqlLiteral(reference.bucket)}
          AND object_key = ${sqlLiteral(reference.objectKey)}
          AND state = 'delete_pending'
        RETURNING 1
      )
      SELECT count(*) FROM changed;
    `);
    if (marked !== "1") {
      throw new Error("Failed to mark an exact E2E object deleted");
    }
  }
}

export async function captureCompanyReportsSnapshot(
  username: string,
  bin: string,
): Promise<CompanyReportsSnapshot> {
  await assertRemoteMutationSafety();
  const env = requireRemoteMutationEnv();
  if (username !== env.expectedUsername || !/^\d{12}$/.test(bin)) {
    throw new Error("Invalid E2E company-report target");
  }
  const runId = assertUUID(env.runId, "E2E run ID");
  const reportDate = await runPsql("SELECT CURRENT_DATE::text;");
  if (!/^\d{4}-\d{2}-\d{2}$/.test(reportDate)) {
    throw new Error("Remote database returned an invalid report date");
  }
  return {
    actorId: env.expectedPrincipalId,
    bin,
    objectKeyPrefix: `e2e/${runId}/reports/company/${bin}/${reportDate.replaceAll("-", "")}/`,
    reportDate,
    runId,
  };
}

export async function prepareCompanyReportMutation(
  snapshot: CompanyReportsSnapshot,
) {
  const state = await runPsql(`
    SELECT
      (SELECT count(*) FROM e2e_company_reports
       WHERE run_id = ${sqlLiteral(snapshot.runId)}::uuid
         AND bin = ${sqlLiteral(snapshot.bin)}
         AND report_date = ${sqlLiteral(snapshot.reportDate)}::date),
      (SELECT count(*) FROM e2e_test_objects
       WHERE run_id = ${sqlLiteral(snapshot.runId)}::uuid
         AND resource_kind = 'company_report'
         AND object_key LIKE ${sqlLiteral(`${snapshot.objectKeyPrefix}%`)}
         AND state <> 'deleted');
  `);
  if (state !== "0|0") {
    throw new Error("The E2E run already owns a company report for this scope");
  }
}

export async function expectCompanyReportCreated(
  snapshot: CompanyReportsSnapshot,
) {
  for (let attempt = 0; attempt < 12; attempt += 1) {
    const rowCount = await runPsql(`
      SELECT count(*) FROM e2e_company_reports
      WHERE run_id = ${sqlLiteral(snapshot.runId)}::uuid
        AND bin = ${sqlLiteral(snapshot.bin)}
        AND report_date = ${sqlLiteral(snapshot.reportDate)}::date;
    `);
    const objects = await trackedObjects(snapshot.runId, {
      keyPrefix: snapshot.objectKeyPrefix,
      resourceKind: "company_report",
    });
    if (
      rowCount === "1" &&
      objects.length === 1 &&
      objects[0].state === "uploaded" &&
      (await minioObjectExists(objects[0], snapshot.runId))
    ) {
      return;
    }
    await new Promise((resolve) => setTimeout(resolve, 5_000));
  }
  throw new Error(
    "Company report created no exact run-owned DB row and object",
  );
}

export async function restoreCompanyReportsSnapshot(
  snapshot: CompanyReportsSnapshot,
) {
  await cleanupTrackedObjects(snapshot.runId, snapshot.actorId, {
    keyPrefix: snapshot.objectKeyPrefix,
    resourceKind: "company_report",
  });
  await runPsql(`
    BEGIN;
    SELECT pg_advisory_xact_lock(${lifecycleLockKey});
    DELETE FROM e2e_company_reports
    WHERE run_id = ${sqlLiteral(snapshot.runId)}::uuid
      AND e2e_actor_id = ${snapshot.actorId}
      AND bin = ${sqlLiteral(snapshot.bin)}
      AND report_date = ${sqlLiteral(snapshot.reportDate)}::date;
    COMMIT;
  `);
}

async function recoverRun(runId: string, actorId: number) {
  await runPsql(`
    BEGIN;
    SELECT start_e2e_run_recovery(${sqlLiteral(runId)}::uuid, ${actorId});
    COMMIT;
  `);
  await runPsql(`
    BEGIN;
    SELECT rollback_e2e_run_business_state(${sqlLiteral(runId)}::uuid, ${actorId});
    COMMIT;
  `);
  await cleanupTrackedObjects(runId, actorId);
  await runPsql(`
    BEGIN;
    SELECT complete_e2e_run_recovery(${sqlLiteral(runId)}::uuid, ${actorId});
    COMMIT;
  `);
  const state = await runPsql(`
    SELECT state FROM e2e_test_runs
    WHERE run_id = ${sqlLiteral(runId)}::uuid AND app_user_id = ${actorId};
  `);
  if (state !== "finished") {
    throw new Error("E2E recovery did not reach the finished state");
  }
}

export async function claimLatencySLOSuiteOwner() {
  const env = requireLatencySLOEnv();
  const runId = assertUUID(env.runId, "latency SLO run ID");
  const rows = await runLatencyLifecycleSQL(`
    SELECT abandoned_run_id::text
    FROM unnest(claim_e2e_test_suite_owner(
      ${sqlLiteral(runId)}::uuid,
      ${env.expectedPrincipalId},
      ${sqlLiteral(suiteOwnerTTL)}::interval
    )) abandoned_run_id;
  `);
  return rows
    ? rows
        .split("\n")
        .map((value) => assertUUID(value, "abandoned latency SLO run ID"))
    : [];
}

export async function heartbeatLatencySLOSuiteOwner() {
  const env = requireLatencySLOEnv();
  const runId = assertUUID(env.runId, "latency SLO run ID");
  const result = await runLatencyLifecycleSQL(`
    SELECT heartbeat_e2e_test_suite_owner(
      ${sqlLiteral(runId)}::uuid,
      ${env.expectedPrincipalId},
      ${sqlLiteral(suiteOwnerTTL)}::interval
    );
  `);
  if (result !== "t") {
    throw new Error("The latency SLO suite owner lease was lost");
  }
}

export async function ownsLatencySLOSuiteOwner() {
  const env = requireLatencySLOEnv();
  const runId = assertUUID(env.runId, "latency SLO run ID");
  const result = await runLatencyLifecycleSQL(`
    SELECT count(*)
    FROM e2e_test_suite_owner
    WHERE singleton
      AND owner_run_id = ${sqlLiteral(runId)}::uuid
      AND app_user_id = ${env.expectedPrincipalId};
  `);
  return result === "1";
}

export async function releaseLatencySLOSuiteOwner() {
  const env = requireLatencySLOEnv();
  const runId = assertUUID(env.runId, "latency SLO run ID");
  const result = await runLatencyLifecycleSQL(`
    SELECT release_e2e_test_suite_owner(
      ${sqlLiteral(runId)}::uuid,
      ${env.expectedPrincipalId}
    );
  `);
  if (result !== "t") {
    throw new Error("The latency SLO suite owner lease was not held");
  }
}

export function readOnlyLatencyCleanupSQL(runId: string, actorId: number) {
  const safeRunId = assertUUID(runId, "latency SLO run ID");
  if (!Number.isSafeInteger(actorId) || actorId <= 0) {
    throw new Error("Invalid latency SLO actor ID");
  }
  return `
    DO $$
    BEGIN
      PERFORM pg_advisory_xact_lock(${lifecycleLockKey});
      IF NOT EXISTS (
        SELECT 1 FROM e2e_test_runs
        WHERE run_id = ${sqlLiteral(safeRunId)}::uuid
          AND app_user_id = ${actorId}
      ) THEN
        RETURN;
      END IF;
      IF EXISTS (SELECT 1 FROM e2e_indicator_rollback_journal WHERE run_id = ${sqlLiteral(safeRunId)}::uuid)
        OR EXISTS (SELECT 1 FROM e2e_suspicious_rollback_journal WHERE run_id = ${sqlLiteral(safeRunId)}::uuid)
        OR EXISTS (SELECT 1 FROM indicator_events WHERE e2e_run_id = ${sqlLiteral(safeRunId)}::uuid)
        OR EXISTS (SELECT 1 FROM suspicious_contract_verdicts WHERE e2e_run_id = ${sqlLiteral(safeRunId)}::uuid)
        OR EXISTS (SELECT 1 FROM suspicious_contract_verdict_history WHERE e2e_run_id = ${sqlLiteral(safeRunId)}::uuid)
        OR EXISTS (SELECT 1 FROM indicator_feedback WHERE e2e_run_id = ${sqlLiteral(safeRunId)}::uuid)
        OR EXISTS (SELECT 1 FROM unload_requests WHERE e2e_run_id = ${sqlLiteral(safeRunId)}::uuid)
        OR EXISTS (SELECT 1 FROM e2e_company_reports WHERE run_id = ${sqlLiteral(safeRunId)}::uuid)
        OR EXISTS (SELECT 1 FROM e2e_test_objects WHERE run_id = ${sqlLiteral(safeRunId)}::uuid)
      THEN
        RAISE EXCEPTION 'latency SLO run contains forbidden business or object mutations';
      END IF;
      PERFORM start_e2e_run_recovery(${sqlLiteral(safeRunId)}::uuid, ${actorId});
      PERFORM complete_e2e_run_recovery(${sqlLiteral(safeRunId)}::uuid, ${actorId});
    END
    $$;
  `;
}

export async function finishReadOnlyLatencySLORun(rawRunId?: string) {
  const env = requireLatencySLOEnv();
  const runId = assertUUID(rawRunId ?? env.runId, "latency SLO run ID");
  await runLatencyLifecycleSQL(
    readOnlyLatencyCleanupSQL(runId, env.expectedPrincipalId),
  );
  const state = await runLatencyLifecycleSQL(`
    SELECT state FROM e2e_test_runs
    WHERE run_id = ${sqlLiteral(runId)}::uuid
      AND app_user_id = ${env.expectedPrincipalId};
  `);
  if (state && state !== "finished") {
    throw new Error("The read-only latency SLO run did not finish cleanly");
  }
}

export async function claimE2ESuiteOwner() {
  const env = requireRemoteMutationEnv();
  const runId = assertUUID(env.runId, "E2E run ID");
  const rows = await runPsql(`
    SELECT abandoned_run_id::text
    FROM unnest(claim_e2e_test_suite_owner(
      ${sqlLiteral(runId)}::uuid,
      ${env.expectedPrincipalId},
      ${sqlLiteral(suiteOwnerTTL)}::interval
    )) abandoned_run_id;
  `);
  return rows
    ? rows.split("\n").map((value) => assertUUID(value, "abandoned E2E run ID"))
    : [];
}

export async function heartbeatE2ESuiteOwner() {
  const env = requireRemoteMutationEnv();
  const runId = assertUUID(env.runId, "E2E run ID");
  const result = await runPsql(`
    SELECT heartbeat_e2e_test_suite_owner(
      ${sqlLiteral(runId)}::uuid,
      ${env.expectedPrincipalId},
      ${sqlLiteral(suiteOwnerTTL)}::interval
    );
  `);
  if (result !== "t") {
    throw new Error("The E2E suite owner lease was lost");
  }
}

export async function releaseE2ESuiteOwner() {
  const env = requireRemoteMutationEnv();
  const runId = assertUUID(env.runId, "E2E run ID");
  const result = await runPsql(`
    SELECT release_e2e_test_suite_owner(
      ${sqlLiteral(runId)}::uuid,
      ${env.expectedPrincipalId}
    );
  `);
  if (result !== "t") {
    throw new Error("The E2E suite owner lease was not held");
  }
}

export async function ownsE2ESuiteOwner() {
  const env = requireRemoteMutationEnv();
  const runId = assertUUID(env.runId, "E2E run ID");
  const result = await runPsql(`
    SELECT count(*)
    FROM e2e_test_suite_owner
    WHERE singleton
      AND owner_run_id = ${sqlLiteral(runId)}::uuid
      AND app_user_id = ${env.expectedPrincipalId};
  `);
  return result === "1";
}

export async function recoverUnfinishedE2ERuns(runIDs: string[]) {
  const env = requireRemoteMutationEnv();
  for (const rawRunID of runIDs) {
    await recoverRun(
      assertUUID(rawRunID, "unfinished E2E run ID"),
      env.expectedPrincipalId,
    );
  }
}

export async function finishE2ERun() {
  const env = requireRemoteMutationEnv();
  const runId = assertUUID(env.runId, "E2E run ID");
  const state = await runPsql(`
    SELECT state FROM e2e_test_runs
    WHERE run_id = ${sqlLiteral(runId)}::uuid
      AND app_user_id = ${env.expectedPrincipalId};
  `);
  if (!state || state === "finished") return;
  await recoverRun(runId, env.expectedPrincipalId);
}
