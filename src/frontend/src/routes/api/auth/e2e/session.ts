import { createFileRoute } from "@tanstack/react-router";
import { getAuthSession } from "@/lib/api/session";

export const Route = createFileRoute("/api/auth/e2e/session")({
  server: {
    handlers: {
      POST: handleE2ESession,
    },
  },
});

async function handleE2ESession({ request }: { request: Request }) {
  if (process.env.E2E_FRONTEND_AUTH_BRIDGE !== "1") {
    return new Response(null, { status: 404 });
  }
  const payload = (await request.json()) as { accessToken?: string };
  if (!payload.accessToken || payload.accessToken.split(".").length !== 3) {
    return Response.json({ message: "invalid access token" }, { status: 400 });
  }
  const session = await getAuthSession();
  await session.update({ accessToken: payload.accessToken });
  return Response.json({ ok: true });
}
