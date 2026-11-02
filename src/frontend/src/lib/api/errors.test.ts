import { create, toBinary } from "@bufbuild/protobuf";
import { base64Encode } from "@bufbuild/protobuf/wire";
import { Code, ConnectError } from "@connectrpc/connect";
import { errorFromJson } from "@connectrpc/connect/protocol-connect";
import { ErrorDetailSchema } from "@proto/shared/v1/shared_pb";
import { describe, expect, it } from "vitest";
import { m } from "@/paraglide/messages.js";
import { ApiError, toApiError } from "./api-error";
import { connectErrorAdapter } from "./connect-error-adapter";
import { getErrorMessage } from "./errors";

function connectError(code: Code, message: string, reason?: string) {
  return new ConnectError(
    message,
    code,
    undefined,
    reason === undefined
      ? undefined
      : [{ desc: ErrorDetailSchema, value: { reason } }],
  );
}

function crossServerFunction(error: ConnectError) {
  const serialized = connectErrorAdapter.toSerializable(error);
  return toApiError(
    connectErrorAdapter.fromSerializable(
      JSON.parse(JSON.stringify(serialized)) as typeof serialized,
    ),
  );
}

describe("getErrorMessage", () => {
  it("localizes a known reason", () => {
    const error = connectError(
      Code.NotFound,
      "report not found",
      "report_not_found",
    );

    expect(getErrorMessage(error)).toBe(m.error_reason_report_not_found());
  });

  it("shows a generic message for the code on an unknown reason", () => {
    const error = connectError(Code.NotFound, "new thing", "new_thing");

    expect(getErrorMessage(error)).toBe(m.error_code_not_found());
  });

  it("does not treat object members as reasons", () => {
    const error = connectError(Code.Internal, "odd", "constructor");

    expect(getErrorMessage(error)).toBe(m.error_code_internal());
  });

  it("uses the fallback for an unknown reason on an unmapped code", () => {
    const error = connectError(Code.DataLoss, "new thing", "new_thing");

    const fallback = m.toast_report_create_error();

    expect(getErrorMessage(error, fallback)).toBe(fallback);
  });

  it("shows the server message when an older backend sends no reason", () => {
    const error = connectError(Code.NotFound, "Отчет не найден");

    expect(getErrorMessage(error)).toBe("Отчет не найден");
    expect(getErrorMessage(crossServerFunction(error))).toBe("Отчет не найден");
  });

  it("treats an empty reason as no reason", () => {
    const error = connectError(Code.NotFound, "Отчет не найден", "");

    expect(getErrorMessage(error)).toBe("Отчет не найден");
  });

  it("shows the message of an error that is not from the API", () => {
    expect(getErrorMessage(new Error("network down"))).toBe("network down");
  });

  it("uses the fallback when there is no message", () => {
    const fallback = m.toast_report_create_error();

    expect(getErrorMessage(new Error(""), fallback)).toBe(fallback);
  });
});

describe("connectErrorAdapter", () => {
  it("only claims Connect errors", () => {
    expect(connectErrorAdapter.test(connectError(Code.Internal, "x"))).toBe(
      true,
    );
    expect(connectErrorAdapter.test(new Error("x"))).toBe(false);
    expect(connectErrorAdapter.test("x")).toBe(false);
  });

  it("carries the code and reason across a server function", () => {
    const error = crossServerFunction(
      connectError(Code.PermissionDenied, "admin required", "admin_required"),
    );

    expect(error).toBeInstanceOf(ApiError);
    expect(error.code).toBe(Code.PermissionDenied);
    expect(error.reason).toBe("admin_required");
    expect(getErrorMessage(error)).toBe(m.error_reason_admin_required());
  });

  // root-provider retries and refreshes sessions from ConnectError.from(error).
  it("keeps ConnectError.from reading browser errors as unknown", () => {
    const error = crossServerFunction(
      connectError(Code.Unauthenticated, "token missing", "token_missing"),
    );

    expect(ConnectError.from(error).code).toBe(Code.Unknown);
  });
});

describe("toApiError", () => {
  it("reads the reason from a Connect error response", () => {
    const value = toBinary(
      ErrorDetailSchema,
      create(ErrorDetailSchema, { reason: "user_not_found" }),
    );
    const wire = errorFromJson(
      {
        code: "not_found",
        message: "user not found",
        details: [
          {
            type: ErrorDetailSchema.typeName,
            value: base64Encode(value, "std_raw"),
          },
        ],
      },
      undefined,
      new ConnectError("unexpected", Code.Internal),
    );

    expect(toApiError(wire)).toMatchObject({
      code: Code.NotFound,
      message: "user not found",
      reason: "user_not_found",
    });
  });
});
