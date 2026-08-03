import type { APIRequestContext, Page } from "@playwright/test";
import { expect } from "@playwright/test";
import { Region, UserRole } from "@proto/shared/v1/shared_pb";
import { requireE2EAuthEnv } from "./env";

export const APP_SESSION_COOKIE = "adalqarau-session";

type AuthCookie = Awaited<
  ReturnType<APIRequestContext["storageState"]>
>["cookies"][number];

export type AuthSession = {
  accessToken: string;
  appSessionCookie?: AuthCookie;
  principalId: number;
  user: Record<string, unknown>;
};

export function enumNumber(
  value: unknown,
  values: Record<string, string | number>,
) {
  if (typeof value === "number" && Number.isInteger(value)) return value;
  if (typeof value !== "string") return undefined;
  if (/^\d+$/.test(value)) return Number(value);
  const mapped =
    values[value] ?? values[value.replace(/^(?:REGION|USER_ROLE)_/, "")];
  return typeof mapped === "number" ? mapped : undefined;
}

function assertDedicatedIdentity(
  user: Record<string, unknown>,
  expectedUsername: string,
) {
  if (
    user.username !== expectedUsername ||
    user.name !== "E2E test principal" ||
    user.provider !== "e2e" ||
    user.telegramConnected === true ||
    (user.googleEmail !== undefined && user.googleEmail !== "")
  ) {
    throw new Error("E2E sign-in returned an invalid dedicated identity");
  }

  const roles = Array.isArray(user.roles)
    ? user.roles.map((role) => enumNumber(role, UserRole))
    : [];
  if (roles.length !== 1 || roles[0] !== UserRole.ADMIN) {
    throw new Error("E2E principal must have only the admin role");
  }

  const regions = Array.isArray(user.regions)
    ? user.regions.map((region) => enumNumber(region, Region))
    : [];
  const expectedRegions = Array.from({ length: 20 }, (_, index) => index + 1);
  if (
    regions.length !== expectedRegions.length ||
    regions.some((region) => region === undefined) ||
    [...regions]
      .sort((left, right) => (left ?? 0) - (right ?? 0))
      .some((region, index) => region !== expectedRegions[index])
  ) {
    throw new Error(
      "E2E principal must have every concrete region exactly once",
    );
  }
}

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

export async function loginViaApi(
  request: APIRequestContext,
  createFrontendSession = true,
): Promise<AuthSession> {
  const env = requireE2EAuthEnv();

  const response = await request.post(
    new URL("/api/auth/e2e/sign-in", env.apiBaseUrl).toString(),
    {
      data: {
        username: env.username,
        password: env.password,
        runId: env.runId,
      },
      headers: {
        "Content-Type": "application/json",
        Origin: new URL(env.baseUrl).origin,
      },
    },
  );
  if (!response.ok()) {
    throw new Error(
      `E2E password sign-in failed with HTTP ${response.status()}`,
    );
  }

  const signIn = (await response.json()) as {
    access_token?: string;
    principalId?: number;
    user?: Record<string, unknown>;
  };
  if (
    signIn.principalId !== env.expectedPrincipalId ||
    !signIn.user ||
    !signIn.access_token
  ) {
    throw new Error("E2E password sign-in returned an unexpected principal");
  }
  assertDedicatedIdentity(signIn.user, env.username);

  const currentUserResponse = await request.get(
    new URL("/v1/auth/current-user", env.apiBaseUrl).toString(),
    { headers: { Authorization: `Bearer ${signIn.access_token}` } },
  );
  if (!currentUserResponse.ok()) {
    throw new Error(
      `Authula session validation failed with HTTP ${currentUserResponse.status()}`,
    );
  }
  const currentUserPayload = (await currentUserResponse.json()) as {
    user?: Record<string, unknown>;
  };
  if (!currentUserPayload.user) {
    throw new Error("Authula session validation returned no user");
  }
  assertDedicatedIdentity(currentUserPayload.user, env.username);

  let appSessionCookie: AuthCookie | undefined;
  if (createFrontendSession) {
    const frontendSessionResponse = await request.post(
      new URL("/api/auth/e2e/session", env.baseUrl).toString(),
      { data: { accessToken: signIn.access_token } },
    );
    if (!frontendSessionResponse.ok()) {
      throw new Error(
        `Frontend E2E session failed with HTTP ${frontendSessionResponse.status()}`,
      );
    }
    const frontendStorage = await request.storageState();
    appSessionCookie = frontendStorage.cookies.find(
      (candidate) => candidate.name === APP_SESSION_COOKIE,
    );
    if (!appSessionCookie || !appSessionCookie.httpOnly) {
      throw new Error("Frontend E2E session returned no encrypted app session");
    }
  }

  return {
    accessToken: signIn.access_token,
    appSessionCookie,
    principalId: signIn.principalId,
    user: currentUserPayload.user,
  };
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
  const session = await loginViaApi(request);
  if (!session.appSessionCookie) {
    throw new Error("Frontend authentication returned no app session cookie");
  }
  await page.context().addCookies([session.appSessionCookie]);

  const target = "/visualization";
  await page.goto(target, { waitUntil: "domcontentloaded" });
  await expect(page).toHaveURL(new RegExp(target));

  return session;
}
