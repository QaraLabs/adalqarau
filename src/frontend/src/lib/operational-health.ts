const PROCESS_HEARTBEAT_MAX_AGE_MS = 2 * 60 * 1000;

export function canRetryScheduledRun(status: string) {
  return status.toLowerCase() === "failed";
}

export function isOperationalHeartbeatFresh(
  heartbeatAt: string,
  now = Date.now(),
) {
  const heartbeatTime = Date.parse(heartbeatAt);
  const age = now - heartbeatTime;
  return (
    Number.isFinite(heartbeatTime) &&
    age >= 0 &&
    age <= PROCESS_HEARTBEAT_MAX_AGE_MS
  );
}
