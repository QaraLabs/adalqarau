import {
  claimE2ESuiteOwner,
  heartbeatE2ESuiteOwner,
  ownsE2ESuiteOwner,
  recoverUnfinishedE2ERuns,
  releaseE2ESuiteOwner,
} from "./support/db";
import { requireE2ESuiteEnv } from "./support/env";
import {
  startSuiteOwnerHeartbeat,
  stopSuiteOwnerHeartbeat,
} from "./support/suite-owner";

export default async function globalSetup() {
  const env = requireE2ESuiteEnv();
  const principalID = env.expectedPrincipalId;
  if (!principalID) {
    throw new Error("E2E_EXPECTED_PRINCIPAL_ID is required.");
  }
  try {
    const abandonedRunIDs = await claimE2ESuiteOwner();
    startSuiteOwnerHeartbeat(heartbeatE2ESuiteOwner);
    try {
      await recoverUnfinishedE2ERuns(abandonedRunIDs);
      return;
    } catch (error) {
      await stopSuiteOwnerHeartbeat();
      if (await ownsE2ESuiteOwner()) await releaseE2ESuiteOwner();
      throw error;
    }
  } catch (error) {
    const message = String(error);
    if (message.includes("e2e suite owner principal is unavailable")) {
      throw new Error(
        `${message}\n\nRun principal repair, then retry:\n` +
          `  ./bin/adalqarau-e2e-principal status --principal-id ${principalID}\n` +
          `  read -rs E2E_PASSWORD\n` +
          `  printf '%s' "$E2E_PASSWORD" | ./bin/adalqarau-e2e-principal rotate --principal-id ${principalID} --password-stdin`,
      );
    }
    throw error;
  }
}
