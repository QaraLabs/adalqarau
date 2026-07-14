import type { APIRequestContext, Page } from "@playwright/test";
import { expect, test as playwrightTest } from "@playwright/test";
import { UserRole } from "@proto/shared/v1/shared_pb";
import { readE2EEnv } from "./env";

export const AUTHULA_SESSION_COOKIE = "adalqarau.authula";

export type AuthSession = {
  authulaSessionCookie: string;
  user: Record<string, unknown>;
};

function hasRole(
  roles: readonly (number | string)[] | undefined,
  numericRole: UserRole,
  stringRole: string,
) {
  return (
    roles?.some((role) => role === numericRole || role === stringRole) ?? false
  );
}

function isViewerOnlyRole(roles: readonly (number | string)[] | undefined) {
  return (
    hasRole(roles, UserRole.VIEWER, "USER_ROLE_VIEWER") &&
    !hasRole(roles, UserRole.ADMIN, "USER_ROLE_ADMIN")
  );
}

function decodeCookieValue(raw: string) {
  return raw.trim().replace(/^"|"$/g, "");
}

export async function loginViaApi(
  request: APIRequestContext,
): Promise<AuthSession> {
  const env = readE2EEnv();
  const isProductionMode =
    env.mode === "production" || process.env.E2E_MODE === "production";

  if (isProductionMode && !env.authulaSessionCookie) {
    playwrightTest.skip(
      true,
      "Production e2e requires E2E_AUTHULA_SESSION_COOKIE",
    );
  }

  if (!env.authulaSessionCookie) {
    throw new Error(
      "No authentication source available. Provide E2E_AUTHULA_SESSION_COOKIE.",
    );
  }

  const authulaSessionCookie = decodeCookieValue(env.authulaSessionCookie);
  const response = await request.get(
    new URL("/v1/auth/current-user", env.apiBaseUrl).toString(),
    {
      headers: {
        Cookie: `${AUTHULA_SESSION_COOKIE}=${authulaSessionCookie}`,
      },
    },
  );

  expect(response.ok()).toBeTruthy();

  const payload = (await response.json()) as Record<string, unknown>;
  const user = payload.user as Record<string, unknown> | undefined;
  if (!user) {
    throw new Error("Missing user in current-user response");
  }
  const authenticatedIdentifiers = [user.username, user.googleEmail]
    .filter((value): value is string => typeof value === "string")
    .map((value) => value.toLowerCase());
  if (
    env.expectedUsername &&
    !authenticatedIdentifiers.includes(env.expectedUsername.toLowerCase())
  ) {
    throw new Error(
      `Authenticated as ${authenticatedIdentifiers.join(" / ") || "unknown"}, expected ${env.expectedUsername}`,
    );
  }

  return {
    authulaSessionCookie,
    user,
  };
}

export function isViewerOnly(session: AuthSession) {
  const roles = session.user.roles as readonly (number | string)[] | undefined;
  return isViewerOnlyRole(Array.isArray(roles) ? roles : []);
}

export function isAdmin(session: AuthSession) {
  const roles = session.user.roles as readonly (number | string)[] | undefined;
  return hasRole(
    Array.isArray(roles) ? roles : [],
    UserRole.ADMIN,
    "USER_ROLE_ADMIN",
  );
}

export async function authenticatePage(
  page: Page,
  request: APIRequestContext,
): Promise<AuthSession> {
  const env = readE2EEnv();
  const session = await loginViaApi(request);
  const baseUrl = new URL(env.baseUrl);

  await page.context().addCookies([
    {
      name: AUTHULA_SESSION_COOKIE,
      value: session.authulaSessionCookie,
      domain: baseUrl.hostname,
      path: "/",
      httpOnly: true,
      secure: baseUrl.protocol === "https:",
    },
  ]);

  const target = isViewerOnly(session) ? "/visualization" : "/home";
  await page.goto(target, { waitUntil: "domcontentloaded" });
  await expect(page).toHaveURL(new RegExp(target));

  return session;
}
