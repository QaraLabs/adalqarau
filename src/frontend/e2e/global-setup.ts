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
  requireE2ESuiteEnv();
  const abandonedRunIDs = await claimE2ESuiteOwner();
  startSuiteOwnerHeartbeat(heartbeatE2ESuiteOwner);
  try {
    await recoverUnfinishedE2ERuns(abandonedRunIDs);
  } catch (error) {
    await stopSuiteOwnerHeartbeat();
    if (await ownsE2ESuiteOwner()) await releaseE2ESuiteOwner();
    throw error;
  }
}
