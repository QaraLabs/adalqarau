import type { APIRequestContext, Page } from "@playwright/test";
import { expect } from "@playwright/test";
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

async function exchangeLocalAuthKey(request: APIRequestContext, key: string) {
  const env = readE2EEnv();
  const response = await request.post(
    new URL("/api/dev-session", env.baseUrl).toString(),
    { data: { key } },
  );
  if (!response.ok()) {
    throw new Error(
      `Local E2E key exchange failed with HTTP ${response.status()}: ${await response.text()}`,
    );
  }

  const payload = (await response.json()) as { user?: Record<string, unknown> };
  const storage = await request.storageState();
  const cookie = storage.cookies.find(
    (candidate) => candidate.name === AUTHULA_SESSION_COOKIE,
  );
  if (!cookie || !payload.user) {
    throw new Error("Local E2E key exchange returned no authenticated session");
  }

  return {
    authulaSessionCookie: cookie.value,
    user: payload.user,
  } satisfies AuthSession;
}

async function loginWithCookie(
  request: APIRequestContext,
  rawCookie: string,
): Promise<AuthSession> {
  const env = readE2EEnv();
  const authulaSessionCookie = decodeCookieValue(rawCookie);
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

  return { authulaSessionCookie, user };
}

function assertExpectedIdentity(session: AuthSession) {
  const env = readE2EEnv();
  const authenticatedIdentifiers = [
    session.user.username,
    session.user.googleEmail,
  ]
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
}

export async function loginViaApi(
  request: APIRequestContext,
): Promise<AuthSession> {
  const env = readE2EEnv();
  const session = env.authKey
    ? await exchangeLocalAuthKey(request, env.authKey)
    : env.authulaSessionCookie
      ? await loginWithCookie(request, env.authulaSessionCookie)
      : undefined;

  if (!session) {
    throw new Error(
      "No E2E authentication source. Set E2E_AUTH_KEY and E2E_AUTHULA_SESSION_COOKIE in src/frontend/.env.e2e.local.",
    );
  }

  assertExpectedIdentity(session);
  return session;
}

export function authenticatedUsername(session: AuthSession) {
  if (typeof session.user.username !== "string" || !session.user.username) {
    throw new Error("Authenticated session has no username");
  }
  return session.user.username;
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
