import {
  finishE2ERun,
  ownsE2ESuiteOwner,
  releaseE2ESuiteOwner,
} from "./support/db";
import { requireE2ESuiteEnv } from "./support/env";
import { stopSuiteOwnerHeartbeat } from "./support/suite-owner";

export default async function globalTeardown() {
  requireE2ESuiteEnv();
  if (!(await ownsE2ESuiteOwner())) {
    await stopSuiteOwnerHeartbeat();
    return;
  }
  try {
    await finishE2ERun();
    await stopSuiteOwnerHeartbeat();
    await releaseE2ESuiteOwner();
  } catch (error) {
    await stopSuiteOwnerHeartbeat();
    throw error;
  }
}
