import type { APIRequestContext, Page } from "@playwright/test";
import { expect, test as playwrightTest } from "@playwright/test";
import { UserRole } from "@/gen/shared/v1/shared_pb";
import { readE2EEnv } from "./env";

const AUTHULA_BRIDGE_COOKIE = "adalq_app_session";

export type AuthSession = {
  accessToken: string;
  refreshToken: string;
  user: Record<string, unknown>;
};

type BridgeSessionPayload = {
  accessToken: string;
  refreshToken: string;
  user: Record<string, unknown>;
};

function isViewerOnlyRole(roles: readonly number[] | undefined) {
  return (
    (roles?.includes(UserRole.VIEWER) ?? false) &&
    !(roles?.includes(UserRole.ADMIN) ?? false)
  );
}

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

function parseBridgePayload(raw: string): BridgeSessionPayload {
  const candidates = [raw, decodeURIComponent(raw), raw.replace(/\+/g, "%20")];
  for (const value of candidates) {
    try {
      const parsed = JSON.parse(value) as BridgeSessionPayload;
      if (!parsed.accessToken || !parsed.refreshToken || !parsed.user) {
        continue;
      }
      return {
        accessToken: String(parsed.accessToken),
        refreshToken: String(parsed.refreshToken),
        user: parsed.user,
      };
    } catch {
      // continue
    }
  }

  throw new Error("Invalid bridge session payload in E2E_*_COOKIE");
}

function decodeBridgeCookieValue(raw: string) {
  return raw.trim().replace(/^"|"$/g, "");
}

export async function loginViaApi(
  request: APIRequestContext,
): Promise<AuthSession> {
  const env = readE2EEnv();
  const isProductionMode =
    env.mode === "production" || process.env.E2E_MODE === "production";

  if (isProductionMode && !env.appSessionCookie) {
    playwrightTest.skip(
      true,
      "Production e2e requires E2E_APP_SESSION_COOKIE or E2E_BRIDGE_COOKIE",
    );
  }

  if (!env.appSessionCookie && (!env.username || !env.password)) {
    throw new Error(
      "No authentication source available. Provide E2E_APP_SESSION_COOKIE or DACA_USERNAME/DACA_PASSWORD.",
    );
  }

  if (env.appSessionCookie) {
    return parseBridgePayload(decodeBridgeCookieValue(env.appSessionCookie));
  }

  if (!env.username || !env.password) {
    throw new Error(
      "Legacy credentials unavailable. Set E2E_APP_SESSION_COOKIE with serialized app session payload.",
    );
  }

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

function isViewerOnly(session: AuthSession) {
  const roles = session.user.roles as unknown as readonly number[] | undefined;
  return isViewerOnlyRole(Array.isArray(roles) ? roles : []);
}

export async function authenticatePage(
  page: Page,
  request: APIRequestContext,
): Promise<AuthSession> {
  const env = readE2EEnv();
  const session = await loginViaApi(request);

  if (env.appSessionCookie) {
    const baseUrl = new URL(env.baseUrl);
    const url = baseUrl.origin;

    await page.context().addCookies([
      {
        name: AUTHULA_BRIDGE_COOKIE,
        value: decodeBridgeCookieValue(env.appSessionCookie),
        url,
        path: "/",
        httpOnly: true,
        secure: baseUrl.protocol === "https:",
      },
    ]);

    await page.goto("/login?auth=callback", { waitUntil: "domcontentloaded" });
    await expect(page).toHaveURL(/\/(visualization|home|admin)/);
    return session;
  }

  await page.addInitScript((persisted) => {
    window.localStorage.setItem("adalq-auth", JSON.stringify(persisted));
  }, session);

  const target = isViewerOnly(session) ? "/visualization" : "/home";
  await page.goto(target, { waitUntil: "domcontentloaded" });

  return session;
}
