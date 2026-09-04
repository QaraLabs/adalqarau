import { UserRole } from "@proto/shared/v1/shared_pb";
import { describe, expect, it } from "vitest";
import { isParticipantOnlyUser } from "./auth";

describe("isParticipantOnlyUser", () => {
  it("does not restrict mixed analyst roles", () => {
    expect(isParticipantOnlyUser({ roles: [UserRole.PARTICIPANT] })).toBe(true);
    expect(
      isParticipantOnlyUser({ roles: [UserRole.PARTICIPANT, UserRole.USER] }),
    ).toBe(false);
    expect(
      isParticipantOnlyUser({ roles: [UserRole.PARTICIPANT, UserRole.VIEWER] }),
    ).toBe(false);
    expect(
      isParticipantOnlyUser({ roles: [UserRole.PARTICIPANT, UserRole.ADMIN] }),
    ).toBe(false);
  });
});
