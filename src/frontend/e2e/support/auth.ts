import type { APIRequestContext, Page } from "@playwright/test";
import { expect } from "@playwright/test";
import { readE2EEnv } from "./env";

export type AuthSession = {
  accessToken: string;
  refreshToken: string;
  user: Record<string, unknown>;
};

function readJsonField<T>(
  payload: Record<string, unknown>,
  camelCase: string,
  snakeCase: string,
): T {
  const value = payload[camelCase] ?? payload[snakeCase];
  if (value == null) {
    throw new Error(`Missing field ${camelCase}/${snakeCase} in auth response`);
  }
  return value as T;
}

export async function loginViaApi(
  request: APIRequestContext,
): Promise<AuthSession> {
  const env = readE2EEnv();
  const response = await request.post(
    new URL("/v1/auth/login", env.apiBaseUrl).toString(),
    {
      data: {
        username: env.username,
        password: env.password,
      },
    },
  );

  expect(response.ok()).toBeTruthy();

  const payload = (await response.json()) as Record<string, unknown>;

  return {
    accessToken: readJsonField<string>(payload, "accessToken", "access_token"),
    refreshToken: readJsonField<string>(
      payload,
      "refreshToken",
      "refresh_token",
    ),
    user: readJsonField<Record<string, unknown>>(payload, "user", "user"),
  };
}

export async function authenticatePage(
  page: Page,
  request: APIRequestContext,
): Promise<AuthSession> {
  const session = await loginViaApi(request);

  await page.addInitScript((persisted) => {
    window.localStorage.setItem("adalq-auth", JSON.stringify(persisted));
  }, session);

  return session;
}
