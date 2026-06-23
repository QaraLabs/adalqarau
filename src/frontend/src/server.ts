import handler from "@tanstack/react-start/server-entry";
import { paraglideMiddleware } from "@/paraglide/server.js";
import { API_BASE_URL } from "@/shared/config";

export default {
  fetch(request: Request): Promise<Response> {
    const url = new URL(request.url);
    if (url.pathname.startsWith("/api/auth/")) {
      return proxyAuthula(request);
    }

    return paraglideMiddleware(request, () => handler.fetch(request));
  },
};

async function proxyAuthula(request: Request) {
  const incomingURL = new URL(request.url);
  const targetURL = new URL(
    incomingURL.pathname + incomingURL.search,
    API_BASE_URL,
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
