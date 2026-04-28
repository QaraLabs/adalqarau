import { Client } from "pg";
import { readE2EEnv } from "./env";

type Row = Record<string, unknown>;

type SuspiciousTablesSnapshot = {
  contractId: string;
  indicatorFeedback: Row[];
  indicatorWeightHistory: Row[];
  indicatorWeights: Row[];
  suspiciousContractVerdicts: Row[];
  suspiciousContractVerdictHistory: Row[];
};

async function withClient<T>(callback: (client: Client) => Promise<T>) {
  const env = readE2EEnv();
  if (!env.dbUrl) {
    throw new Error(
      "E2E_DATABASE_URL is required for suspicious-contracts final verdict rollback",
    );
  }

  const client = new Client({ connectionString: env.dbUrl });
  await client.connect();

  try {
    return await callback(client);
  } finally {
    await client.end();
  }
}

async function snapshotQuery(
  client: Client,
  query: string,
  values: unknown[] = [],
) {
  const result = await client.query<Row>(query, values);
  return result.rows;
}

async function restoreRows(
  client: Client,
  tableName: string,
  rows: Row[],
  deleteQuery: string,
  deleteValues: unknown[] = [],
) {
  await client.query(deleteQuery, deleteValues);

  if (rows.length === 0) return;

  const columns = Object.keys(rows[0]);
  const columnList = columns.map((column) => `"${column}"`).join(", ");

  for (const row of rows) {
    const placeholders = columns.map((_, index) => `$${index + 1}`).join(", ");
    const values = columns.map((column) => row[column]);
    await client.query(
      `INSERT INTO ${tableName} (${columnList}) VALUES (${placeholders})`,
      values,
    );
  }
}

export async function captureSuspiciousSnapshot(
  contractId: string,
): Promise<SuspiciousTablesSnapshot> {
  return withClient(async (client) => ({
    contractId,
    suspiciousContractVerdicts: await snapshotQuery(
      client,
      "SELECT * FROM suspicious_contract_verdicts WHERE contract_id = $1",
      [contractId],
    ),
    suspiciousContractVerdictHistory: await snapshotQuery(
      client,
      "SELECT * FROM suspicious_contract_verdict_history WHERE contract_id = $1 ORDER BY created_at, contract_verdict",
      [contractId],
    ),
    indicatorFeedback: await snapshotQuery(
      client,
      "SELECT * FROM indicator_feedback WHERE contract_id = $1 ORDER BY indicator_id, created_at",
      [contractId],
    ),
    indicatorWeights: await snapshotQuery(
      client,
      "SELECT * FROM indicator_weights ORDER BY indicator_id",
    ),
    indicatorWeightHistory: await snapshotQuery(
      client,
      "SELECT * FROM indicator_weight_history ORDER BY created_at, indicator_id",
    ),
  }));
}

export async function restoreSuspiciousSnapshot(
  snapshot: SuspiciousTablesSnapshot,
) {
  await withClient(async (client) => {
    await client.query("BEGIN");

    try {
      await restoreRows(
        client,
        "indicator_feedback",
        snapshot.indicatorFeedback,
        "DELETE FROM indicator_feedback WHERE contract_id = $1",
        [snapshot.contractId],
      );
      await restoreRows(
        client,
        "suspicious_contract_verdict_history",
        snapshot.suspiciousContractVerdictHistory,
        "DELETE FROM suspicious_contract_verdict_history WHERE contract_id = $1",
        [snapshot.contractId],
      );
      await restoreRows(
        client,
        "suspicious_contract_verdicts",
        snapshot.suspiciousContractVerdicts,
        "DELETE FROM suspicious_contract_verdicts WHERE contract_id = $1",
        [snapshot.contractId],
      );
      await restoreRows(
        client,
        "indicator_weight_history",
        snapshot.indicatorWeightHistory,
        "DELETE FROM indicator_weight_history",
      );
      await restoreRows(
        client,
        "indicator_weights",
        snapshot.indicatorWeights,
        "DELETE FROM indicator_weights",
      );

      await client.query("COMMIT");
    } catch (error) {
      await client.query("ROLLBACK");
      throw error;
    }
  });
}
