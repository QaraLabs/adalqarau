import { create } from "@bufbuild/protobuf";
import { UserSchema } from "@proto/auth/v1/auth_pb";
import { describe, expect, it } from "vitest";
import { getUserInitials } from "./user-display";

describe("getUserInitials", () => {
  it.each([
    ["Айгерим Сериккызы Абдрахманова-Жумабекова", "АС"],
    ["Айгерим", "АЙ"],
    ["", ""],
  ])("fits the avatar for %s", (name, initials) => {
    expect(getUserInitials(create(UserSchema, { name }))).toBe(initials);
  });
});
