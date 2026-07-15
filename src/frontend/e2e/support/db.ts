import assert from "node:assert/strict";
import { spawn } from "node:child_process";
import type { IndicatorSpec } from "./api";
import { requireRemoteMutationEnv } from "./env";

type Row = Record<string, unknown>;
type RowsSnapshot = {
  raw: string;
  rows: Row[];
};

type IndicatorSnapshot = {
  eventMaxId: string;
  indicatorId: string;
  rows: Array<{ snapshot: RowsSnapshot; table: string }>;
  username: string;
  cacheName: string;
};

type SuspiciousTablesSnapshot = {
  contractId: string;
  indicatorFeedback: RowsSnapshot;
  indicatorWeightHistory: RowsSnapshot;
  indicatorWeights: RowsSnapshot;
  suspiciousContractVerdicts: RowsSnapshot;
  suspiciousContractVerdictHistory: RowsSnapshot;
};

type ObjectReference = {
  bucket: string;
  objectKey: string;
};

export type CompanyReportsSnapshot = {
  bin: string;
  objects: ObjectReference[];
  reportDate: string;
  reports: RowsSnapshot;
  username: string;
};

const allowedTables = new Set([
  "app_kv_store",
  "company_reports",
  "indicator_feedback",
  "indicator_weight_history",
  "indicator_weights",
  "indicators.accelerated_payments",
  "indicators.anomalous_prices",
  "indicators.contract_fragmentation",
  "indicators.contract_sum_increase",
  "indicators.minimal_dumping",
  "indicators.super_dumping",
  "partnerships.joint_bidders_2_years",
  "partnerships.joint_bidders_3_years",
  "partnerships.joint_bidders_4_years",
  "partnerships.partnership_intensity_years",
  "suspicious_contract_verdict_history",
  "suspicious_contract_verdicts",
]);

let safetyCheck: Promise<void> | undefined;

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

function sqlLiteral(value: string) {
  return `'${value.replaceAll("'", "''")}'`;
}

function snapshotTag(raw: string) {
  let suffix = 0;
  while (raw.includes(`$e2e_snapshot_${suffix}$`)) suffix += 1;
  return `$e2e_snapshot_${suffix}$`;
}

async function runProcess(
  command: string,
  args: string[],
  input = "",
): Promise<string> {
  return new Promise((resolve, reject) => {
    const child = spawn(command, args, {
      env: process.env,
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

async function runRemoteCommand(command: string, input = "") {
  const env = requireRemoteMutationEnv();
  return runProcess(
    "ssh",
    ["-o", "BatchMode=yes", "-o", "ConnectTimeout=15", env.remoteHost, command],
    input,
  );
}

async function runPsql(sql: string) {
  const env = requireRemoteMutationEnv();
  const container = assertIdentifier(env.remoteDbContainer, "DB container");
  return runRemoteCommand(
    `docker exec -i ${container} sh -lc 'exec psql -X --no-psqlrc -v ON_ERROR_STOP=1 -qAt -U "$POSTGRES_USER" -d "$POSTGRES_DB"'`,
    `${sql.trim()}\n`,
  );
}

export async function assertRemoteMutationSafety() {
  if (!safetyCheck) {
    safetyCheck = (async () => {
      const env = requireRemoteMutationEnv();
      const apiContainer = assertIdentifier(
        env.remoteApiContainer,
        "API container",
      );
      await runRemoteCommand(
        `if docker inspect ${apiContainer} --format '{{range .Config.Env}}{{println .}}{{end}}' | grep -qx 'SUSPICIOUS_CONTRACTS_SYNC_SCORE_RECALC_AFTER_VERDICT=1'; then echo 'synchronous suspicious score recalculation must be disabled for E2E rollback' >&2; exit 42; fi`,
      );
      const result = await runPsql(
        `SELECT count(*) FROM users WHERE username = ${sqlLiteral(env.expectedUsername)};`,
      );
      if (result !== "1") {
        throw new Error(
          `Expected exactly one rollback-scoped user named ${env.expectedUsername}; found ${result || "0"}`,
        );
      }
    })().catch((error) => {
      safetyCheck = undefined;
      throw error;
    });
  }
  return safetyCheck;
}

async function snapshotRows(query: string): Promise<RowsSnapshot> {
  const raw =
    (await runPsql(`
      SELECT COALESCE(
        jsonb_agg(to_jsonb(snapshot_row) ORDER BY to_jsonb(snapshot_row)::text),
        '[]'::jsonb
      )::text
      FROM (${query}) AS snapshot_row;
    `)) || "[]";
  return { raw, rows: JSON.parse(raw) as Row[] };
}

function replaceRowsSql(
  table: string,
  snapshot: RowsSnapshot,
  deletePredicate?: string,
) {
  if (!allowedTables.has(table))
    throw new Error(`Table is not allowed: ${table}`);
  const tag = snapshotTag(snapshot.raw);
  return `
    DELETE FROM ${table}${deletePredicate ? ` WHERE ${deletePredicate}` : ""};
    INSERT INTO ${table}
    SELECT * FROM json_populate_recordset(
      NULL::${table},
      ${tag}${snapshot.raw}${tag}::json
    );
  `;
}

async function assertSnapshotEquals(query: string, expected: RowsSnapshot) {
  const actual = await snapshotRows(query);
  assert.deepStrictEqual(actual.rows, expected.rows);
}

function cacheInvalidationSql(indicatorName?: string) {
  const patterns = [
    "daca:visualization:%",
    "daca:home:%",
    ...(indicatorName ? [`daca:${indicatorName}:%`] : []),
  ];
  return `DELETE FROM app_kv_store WHERE ${patterns
    .map((pattern) => `kv_key LIKE ${sqlLiteral(pattern)}`)
    .join(" OR ")};`;
}

export async function invalidateIndicatorCaches(spec: IndicatorSpec) {
  const indicatorName = spec.name.replaceAll("-", "_");
  await runPsql(`
    DELETE FROM indicator_response_cache
    WHERE indicator = ${sqlLiteral(indicatorName)};
    ${cacheInvalidationSql(indicatorName)}
  `);
}

export async function captureIndicatorSnapshot(
  spec: IndicatorSpec,
  indicatorId: string,
  username: string,
): Promise<IndicatorSnapshot> {
  await assertRemoteMutationSafety();
  const id = assertInteger(indicatorId, "indicator ID");
  const rows = await Promise.all(
    spec.dbTables.map(async (table) => {
      if (!allowedTables.has(table)) {
        throw new Error(`Table is not allowed: ${table}`);
      }
      return {
        table,
        snapshot: await snapshotRows(`SELECT * FROM ${table} WHERE id = ${id}`),
      };
    }),
  );
  if (rows.reduce((count, row) => count + row.snapshot.rows.length, 0) !== 1) {
    throw new Error(
      `Expected one ${spec.name} row with id ${id} across ${spec.dbTables.join(", ")}`,
    );
  }
  const eventMaxId =
    (await runPsql(
      "SELECT COALESCE(max(id), 0)::text FROM indicator_events;",
    )) || "0";

  return {
    eventMaxId: assertInteger(eventMaxId, "event max ID"),
    indicatorId: id,
    rows,
    username,
    cacheName: spec.name.replaceAll("-", "_"),
  };
}

export async function restoreIndicatorSnapshot(snapshot: IndicatorSnapshot) {
  const rowSql = snapshot.rows
    .map(({ table, snapshot: row }) =>
      replaceRowsSql(table, row, `id = ${snapshot.indicatorId}`),
    )
    .join("\n");
  await runPsql(`
    BEGIN;
    DELETE FROM indicator_events
    WHERE id > ${snapshot.eventMaxId}
      AND login = ${sqlLiteral(snapshot.username)};
    ${rowSql}
    ${cacheInvalidationSql(snapshot.cacheName)}
    COMMIT;
  `);

  for (const row of snapshot.rows) {
    await assertSnapshotEquals(
      `SELECT * FROM ${row.table} WHERE id = ${snapshot.indicatorId}`,
      row.snapshot,
    );
  }
}

export async function captureSuspiciousSnapshot(
  contractId: string,
): Promise<SuspiciousTablesSnapshot> {
  await assertRemoteMutationSafety();
  const id = assertInteger(contractId, "contract ID");
  return {
    contractId: id,
    suspiciousContractVerdicts: await snapshotRows(
      `SELECT * FROM suspicious_contract_verdicts WHERE contract_id = ${id}`,
    ),
    suspiciousContractVerdictHistory: await snapshotRows(
      `SELECT * FROM suspicious_contract_verdict_history WHERE contract_id = ${id}`,
    ),
    indicatorFeedback: await snapshotRows(
      `SELECT * FROM indicator_feedback WHERE contract_id = ${id}`,
    ),
    indicatorWeights: await snapshotRows("SELECT * FROM indicator_weights"),
    indicatorWeightHistory: await snapshotRows(
      "SELECT * FROM indicator_weight_history",
    ),
  };
}

export async function restoreSuspiciousSnapshot(
  snapshot: SuspiciousTablesSnapshot,
) {
  const id = snapshot.contractId;
  await runPsql(`
    BEGIN;
    ${replaceRowsSql("indicator_feedback", snapshot.indicatorFeedback, `contract_id = ${id}`)}
    ${replaceRowsSql("suspicious_contract_verdict_history", snapshot.suspiciousContractVerdictHistory, `contract_id = ${id}`)}
    ${replaceRowsSql("suspicious_contract_verdicts", snapshot.suspiciousContractVerdicts, `contract_id = ${id}`)}
    ${replaceRowsSql("indicator_weight_history", snapshot.indicatorWeightHistory)}
    ${replaceRowsSql("indicator_weights", snapshot.indicatorWeights)}
    ${cacheInvalidationSql("suspicious_contracts")}
    COMMIT;
  `);

  await Promise.all([
    assertSnapshotEquals(
      `SELECT * FROM suspicious_contract_verdicts WHERE contract_id = ${id}`,
      snapshot.suspiciousContractVerdicts,
    ),
    assertSnapshotEquals(
      `SELECT * FROM suspicious_contract_verdict_history WHERE contract_id = ${id}`,
      snapshot.suspiciousContractVerdictHistory,
    ),
    assertSnapshotEquals(
      `SELECT * FROM indicator_feedback WHERE contract_id = ${id}`,
      snapshot.indicatorFeedback,
    ),
    assertSnapshotEquals(
      "SELECT * FROM indicator_weights",
      snapshot.indicatorWeights,
    ),
    assertSnapshotEquals(
      "SELECT * FROM indicator_weight_history",
      snapshot.indicatorWeightHistory,
    ),
  ]);
}

export async function captureCompanyReportsSnapshot(
  username: string,
  bin: string,
): Promise<CompanyReportsSnapshot> {
  await assertRemoteMutationSafety();
  const reportDate = new Date().toISOString().slice(0, 10);
  return {
    bin,
    objects: await listCompanyReportObjects(bin, reportDate),
    reportDate,
    username,
    reports: await snapshotRows(
      `SELECT * FROM company_reports WHERE bin = ${sqlLiteral(bin)} AND report_date = ${sqlLiteral(reportDate)}::date`,
    ),
  };
}

export async function prepareCompanyReportMutation(
  snapshot: CompanyReportsSnapshot,
) {
  await runPsql(`
    DELETE FROM company_reports
    WHERE bin = ${sqlLiteral(snapshot.bin)}
      AND report_date = ${sqlLiteral(snapshot.reportDate)}::date;
  `);
  await new Promise((resolve) => setTimeout(resolve, 1_100));
}

function objectReferences(snapshot: RowsSnapshot): ObjectReference[] {
  return snapshot.rows.flatMap((row) => {
    if (typeof row.bucket !== "string" || typeof row.object_key !== "string") {
      return [];
    }
    return [{ bucket: row.bucket, objectKey: row.object_key }];
  });
}

async function minioBucket() {
  const env = requireRemoteMutationEnv();
  const apiContainer = assertIdentifier(
    env.remoteApiContainer,
    "API container",
  );
  const bucket = await runRemoteCommand(
    `docker exec ${apiContainer} sh -lc 'printf %s "$MINIO_BUCKET"'`,
  );
  if (!/^[a-zA-Z0-9.-]+$/.test(bucket)) {
    throw new Error("The remote API has no valid MINIO_BUCKET");
  }
  return bucket;
}

async function listCompanyReportObjects(
  bin: string,
  reportDate: string,
): Promise<ObjectReference[]> {
  if (!/^\d{12}$/.test(bin)) {
    throw new Error(`Invalid company BIN for MinIO cleanup: ${bin}`);
  }
  const env = requireRemoteMutationEnv();
  const container = assertIdentifier(
    env.remoteMinioContainer,
    "MinIO container",
  );
  const bucket = await minioBucket();
  const dateKey = reportDate.replaceAll("-", "");
  const prefix = `reports/company/${bin}/${dateKey}/`;
  const output = await runRemoteCommand(
    `docker exec ${container} sh -lc 'mc alias set e2e-cleanup http://127.0.0.1:9000 "$MINIO_ROOT_USER" "$MINIO_ROOT_PASSWORD" >/dev/null && mc ls --recursive --json e2e-cleanup/${bucket}/${prefix}'`,
  );

  return output
    .split("\n")
    .filter(Boolean)
    .flatMap((line): ObjectReference[] => {
      const entry = JSON.parse(line) as { key?: string; status?: string };
      if (entry.status !== "success" || typeof entry.key !== "string")
        return [];
      const normalizedKey = entry.key.startsWith(`${bucket}/`)
        ? entry.key.slice(bucket.length + 1)
        : entry.key;
      const objectKey = normalizedKey.startsWith(prefix)
        ? normalizedKey
        : `${prefix}${normalizedKey.split("/").at(-1)}`;
      if (
        !/^reports\/company\/\d{12}\/\d{8}\/[a-zA-Z0-9_.-]+\.docx$/.test(
          objectKey,
        )
      ) {
        return [];
      }
      return [{ bucket, objectKey }];
    });
}

async function deleteMinioObject(bucket: string, objectKey: string) {
  if (!/^[a-zA-Z0-9.-]+$/.test(bucket)) {
    throw new Error(`Invalid MinIO bucket: ${bucket}`);
  }
  if (
    !objectKey.startsWith("reports/company/") ||
    !/^[a-zA-Z0-9/_.-]+$/.test(objectKey)
  ) {
    throw new Error(`Refusing to delete unexpected MinIO object: ${objectKey}`);
  }

  const env = requireRemoteMutationEnv();
  const container = assertIdentifier(
    env.remoteMinioContainer,
    "MinIO container",
  );
  const target = `e2e-cleanup/${bucket}/${objectKey}`;
  await runRemoteCommand(
    `docker exec ${container} sh -lc 'mc alias set e2e-cleanup http://127.0.0.1:9000 "$MINIO_ROOT_USER" "$MINIO_ROOT_PASSWORD" >/dev/null && mc rm --force ${target}'`,
  );
}

export async function expectCompanyReportCreated(
  snapshot: CompanyReportsSnapshot,
) {
  const rowPredicate = `bin = ${sqlLiteral(snapshot.bin)} AND report_date = ${sqlLiteral(snapshot.reportDate)}::date`;
  const originalObjects = new Set(
    [...objectReferences(snapshot.reports), ...snapshot.objects].map(
      ({ bucket, objectKey }) => `${bucket}\u0000${objectKey}`,
    ),
  );

  for (let attempt = 0; attempt < 12; attempt += 1) {
    const currentRows = await snapshotRows(
      `SELECT * FROM company_reports WHERE ${rowPredicate}`,
    );
    const currentObjects = [
      ...objectReferences(currentRows),
      ...(await listCompanyReportObjects(snapshot.bin, snapshot.reportDate)),
    ];
    if (
      currentObjects.some(
        ({ bucket, objectKey }) =>
          !originalObjects.has(`${bucket}\u0000${objectKey}`),
      )
    ) {
      return;
    }
    await new Promise((resolve) => setTimeout(resolve, 5_000));
  }

  throw new Error(
    "Company report generation created no DB row or MinIO object",
  );
}

export async function restoreCompanyReportsSnapshot(
  snapshot: CompanyReportsSnapshot,
) {
  const rowPredicate = `bin = ${sqlLiteral(snapshot.bin)} AND report_date = ${sqlLiteral(snapshot.reportDate)}::date`;
  const current = await snapshotRows(
    `SELECT * FROM company_reports WHERE ${rowPredicate}`,
  );
  const currentObjects = [
    ...objectReferences(current),
    ...(await listCompanyReportObjects(snapshot.bin, snapshot.reportDate)),
  ];
  const originalObjects = new Set(
    [...objectReferences(snapshot.reports), ...snapshot.objects].map(
      ({ bucket, objectKey }) => `${bucket}\u0000${objectKey}`,
    ),
  );
  const createdObjects = currentObjects.filter(
    ({ bucket, objectKey }, index, objects) =>
      !originalObjects.has(`${bucket}\u0000${objectKey}`) &&
      objects.findIndex(
        (candidate) =>
          candidate.bucket === bucket && candidate.objectKey === objectKey,
      ) === index,
  );

  const cleanupResults = await Promise.allSettled(
    createdObjects.map(({ bucket, objectKey }) =>
      deleteMinioObject(bucket, objectKey),
    ),
  );

  await runPsql(`
    BEGIN;
    ${replaceRowsSql("company_reports", snapshot.reports, rowPredicate)}
    COMMIT;
  `);
  await assertSnapshotEquals(
    `SELECT * FROM company_reports WHERE ${rowPredicate}`,
    snapshot.reports,
  );

  const cleanupErrors = cleanupResults.flatMap((result) =>
    result.status === "rejected" ? [result.reason] : [],
  );
  if (cleanupErrors.length > 0) {
    throw new AggregateError(
      cleanupErrors,
      "Failed to clean generated MinIO reports",
    );
  }
}
