const heartbeatIntervalMs = 15_000;
const heartbeatStateKey = "__adalQarauE2ESuiteOwnerHeartbeat" as const;

type HeartbeatState = {
  inFlight?: Promise<void>;
  timer: NodeJS.Timeout;
};

type HeartbeatGlobal = typeof globalThis & {
  __adalQarauE2ESuiteOwnerHeartbeat?: HeartbeatState;
};

export function startSuiteOwnerHeartbeat(
  heartbeat: () => Promise<void>,
  onFailure: (error: unknown) => void = (error) => {
    process.nextTick(() => {
      throw new Error("E2E suite owner heartbeat failed", { cause: error });
    });
  },
  intervalMs = heartbeatIntervalMs,
) {
  const state = globalThis as HeartbeatGlobal;
  if (state[heartbeatStateKey]) {
    throw new Error("E2E suite owner heartbeat is already running");
  }
  const timer = setInterval(() => {
    const current = state[heartbeatStateKey];
    if (!current || current.inFlight) return;
    current.inFlight = heartbeat()
      .catch(onFailure)
      .finally(() => {
        if (state[heartbeatStateKey] === current) current.inFlight = undefined;
      });
  }, intervalMs);
  timer.unref();
  state[heartbeatStateKey] = { timer };
}

export async function stopSuiteOwnerHeartbeat() {
  const state = globalThis as HeartbeatGlobal;
  const current = state[heartbeatStateKey];
  if (!current) return;
  clearInterval(current.timer);
  await current.inFlight;
  delete state[heartbeatStateKey];
}
