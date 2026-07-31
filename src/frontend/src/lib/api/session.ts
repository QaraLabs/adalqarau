import { useSession as getServerSession } from "@tanstack/react-start/server";
import { env } from "@/env";

export type AuthSessionData = {
  accessToken?: string;
  refreshToken?: string;
};

export function getAuthSession() {
  return getServerSession<AuthSessionData>({
    name: "adalqarau-session",
    password: sessionSecret(),
    cookie: {
      secure: process.env.NODE_ENV === "production",
      sameSite: "lax",
      httpOnly: true,
      maxAge: 7 * 24 * 60 * 60,
    },
  });
}

function sessionSecret() {
  if (env.SESSION_SECRET) {
    return env.SESSION_SECRET;
  }
  if (process.env.NODE_ENV !== "production") {
    return "adalqarau-local-session-secret-change-me";
  }
  throw new Error("SESSION_SECRET must be configured in production");
}

export async function getValidAccessToken() {
  const session = await getAuthSession();
  const accessToken = session.data.accessToken;
  if (!accessToken || tokenExpiresSoon(accessToken)) {
    return refreshAuthSession();
  }
  return accessToken;
}

export async function refreshAuthSession() {
  const session = await getAuthSession();
  if (!session.data.refreshToken) {
    await session.clear();
    return null;
  }

  const response = await fetch(
    new URL("/api/auth/token/refresh", env.API_BASE_URL),
    {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ refresh_token: session.data.refreshToken }),
    },
  );
  if (!response.ok) {
    await session.clear();
    return null;
  }
  const tokens = (await response.json()) as {
    access_token?: string;
    refresh_token?: string;
  };
  if (!tokens.access_token || !tokens.refresh_token) {
    await session.clear();
    return null;
  }
  await session.update({
    accessToken: tokens.access_token,
    refreshToken: tokens.refresh_token,
  });
  return tokens.access_token;
}

function tokenExpiresSoon(token: string) {
  try {
    const payload = token.split(".")[1];
    if (!payload) {
      return true;
    }
    const normalized = payload.replaceAll("-", "+").replaceAll("_", "/");
    const padded = normalized.padEnd(
      normalized.length + ((4 - (normalized.length % 4)) % 4),
      "=",
    );
    const claims = JSON.parse(atob(padded)) as { exp?: number };
    return !claims.exp || claims.exp <= Math.floor(Date.now() / 1000) + 30;
  } catch {
    return true;
  }
}
