import handler from "@tanstack/react-start/server-entry";
import { env } from "@/env";
import { AUTHULA_SESSION_COOKIE } from "@/lib/api/session";
import { paraglideMiddleware } from "@/paraglide/server.js";

const DEV_SESSION_PATH = "/api/dev-session";
const DEV_SESSION_COOKIE_MAX_AGE_SECONDS = 60 * 60 * 24;

export default {
  fetch(request: Request): Promise<Response> {
    const url = new URL(request.url);
    if (
      import.meta.env.DEV &&
      url.pathname === DEV_SESSION_PATH &&
      isLoopbackHostname(url.hostname)
    ) {
      return handleDevSession(request);
    }

    if (url.pathname.startsWith("/api/auth/")) {
      return proxyAuthula(request);
    }

    return paraglideMiddleware(request, () => handler.fetch(request));
  },
};

async function handleDevSession(request: Request) {
  if (request.method === "POST") {
    const payload = (await request.json()) as { value?: string };
    const value = authulaCookieValue(payload.value ?? "");
    if (!value) {
      return Response.json(
        { message: "missing cookie value" },
        { status: 400 },
      );
    }

    const validationResponse = await fetch(
      new URL("/v1/auth/current-user", env.API_BASE_URL),
      {
        headers: {
          Cookie: `${AUTHULA_SESSION_COOKIE}=${value}`,
        },
      },
    );
    if (!validationResponse.ok) {
      return Response.json(
        { message: "invalid or expired session cookie" },
        { status: 401 },
      );
    }

    const session = (await validationResponse.json()) as { user?: unknown };
    if (!session.user) {
      return Response.json(
        { message: "session response has no user" },
        { status: 401 },
      );
    }

    return Response.json(
      { ok: true, user: session.user },
      {
        headers: {
          "Set-Cookie": `${AUTHULA_SESSION_COOKIE}=${value}; Max-Age=${DEV_SESSION_COOKIE_MAX_AGE_SECONDS}; Path=/; HttpOnly; SameSite=Strict`,
        },
      },
    );
  }

  if (request.method === "DELETE") {
    return Response.json(
      { ok: true },
      {
        headers: {
          "Set-Cookie": `${AUTHULA_SESSION_COOKIE}=; Max-Age=0; Path=/; HttpOnly; SameSite=Lax`,
        },
      },
    );
  }

  return Response.json({ message: "method not allowed" }, { status: 405 });
}

function isLoopbackHostname(hostname: string) {
  return (
    hostname === "localhost" || hostname === "127.0.0.1" || hostname === "[::1]"
  );
}

function authulaCookieValue(input: string) {
  const trimmed = input.trim();
  if (!trimmed) {
    return "";
  }

  const cookiePrefix = `${AUTHULA_SESSION_COOKIE}=`;
  const namedCookie = trimmed
    .split(";")
    .map((part) => part.trim())
    .find((part) => part.startsWith(cookiePrefix));

  const value = namedCookie
    ? namedCookie.slice(cookiePrefix.length).trim()
    : trimmed;

  return value.replace(/^"|"$/g, "");
}

async function proxyAuthula(request: Request) {
  const incomingURL = new URL(request.url);
  const targetURL = new URL(
    incomingURL.pathname + incomingURL.search,
    env.API_BASE_URL,
  );
  const headers = new Headers(request.headers);
  headers.delete("host");

  const response = await fetch(targetURL, {
    method: request.method,
    headers,
    body:
      request.method === "GET" || request.method === "HEAD"
        ? undefined
        : await request.arrayBuffer(),
    redirect: "manual",
  });

  if (
    request.method === "GET" &&
    incomingURL.pathname.match(/^\/api\/auth\/oauth2\/authorize\/[^/]+$/) &&
    response.ok &&
    response.headers.get("content-type")?.includes("application/json")
  ) {
    const payload = (await response.clone().json()) as { auth_url?: string };
    if (payload.auth_url) {
      const headers = new Headers(response.headers);
      headers.set("Location", payload.auth_url);
      headers.delete("Content-Type");
      headers.delete("Content-Length");
      return new Response(null, { status: 302, headers });
    }
  }

  return new Response(response.body, {
    status: response.status,
    statusText: response.statusText,
    headers: response.headers,
  });
}
