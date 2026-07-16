import {
  finishReadOnlyLatencySLORun,
  ownsLatencySLOSuiteOwner,
  releaseLatencySLOSuiteOwner,
} from "./support/db";
import { requireLatencySLOEnv } from "./support/env";
import { stopSuiteOwnerHeartbeat } from "./support/suite-owner";

export default async function latencyGlobalTeardown() {
  requireLatencySLOEnv();
  if (!(await ownsLatencySLOSuiteOwner())) {
    await stopSuiteOwnerHeartbeat();
    throw new Error(
      "The latency SLO suite owner lease was lost before cleanup",
    );
  }
  try {
    await finishReadOnlyLatencySLORun();
    await stopSuiteOwnerHeartbeat();
    await releaseLatencySLOSuiteOwner();
  } catch (error) {
    await stopSuiteOwnerHeartbeat();
    throw error;
  }
}
