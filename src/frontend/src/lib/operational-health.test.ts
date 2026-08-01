import { describe, expect, test } from "vitest";
import {
  canRetryScheduledRun,
  isOperationalHeartbeatFresh,
} from "./operational-health";

test("only terminal failed runs can be retried", () => {
  expect(canRetryScheduledRun("failed")).toBe(true);
  expect(canRetryScheduledRun("FAILED")).toBe(true);
  expect(canRetryScheduledRun("pending")).toBe(false);
  expect(canRetryScheduledRun("running")).toBe(false);
  expect(canRetryScheduledRun("succeeded")).toBe(false);
});

describe("isOperationalHeartbeatFresh", () => {
  const now = Date.parse("2026-08-01T12:00:00Z");

  test("accepts heartbeats up to the backend health threshold", () => {
    expect(isOperationalHeartbeatFresh("2026-08-01T11:58:00Z", now)).toBe(true);
  });

  test("rejects stale, future, and invalid heartbeats", () => {
    expect(isOperationalHeartbeatFresh("2026-08-01T11:57:59Z", now)).toBe(
      false,
    );
    expect(isOperationalHeartbeatFresh("2026-08-01T12:00:01Z", now)).toBe(
      false,
    );
    expect(isOperationalHeartbeatFresh("invalid", now)).toBe(false);
  });
});
