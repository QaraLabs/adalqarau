import {
  claimLatencySLOSuiteOwner,
  finishReadOnlyLatencySLORun,
  heartbeatLatencySLOSuiteOwner,
  ownsLatencySLOSuiteOwner,
  releaseLatencySLOSuiteOwner,
} from "./support/db";
import { requireLatencySLOEnv } from "./support/env";
import {
  startSuiteOwnerHeartbeat,
  stopSuiteOwnerHeartbeat,
} from "./support/suite-owner";

export default async function latencyGlobalSetup() {
  requireLatencySLOEnv();
  const abandonedRunIDs = await claimLatencySLOSuiteOwner();
  startSuiteOwnerHeartbeat(heartbeatLatencySLOSuiteOwner);
  try {
    for (const runID of abandonedRunIDs) {
      await finishReadOnlyLatencySLORun(runID);
    }
  } catch (error) {
    await stopSuiteOwnerHeartbeat();
    if (await ownsLatencySLOSuiteOwner()) {
      await releaseLatencySLOSuiteOwner();
    }
    throw error;
  }
}
