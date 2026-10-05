import { createFileRoute, redirect } from "@tanstack/react-router";
import * as z from "zod";
import { completeGoogleOAuthFn } from "@/lib/api/auth";
import { resolveAuthRedirect } from "@/lib/auth-redirect";

export const Route = createFileRoute("/auth/callback")({
  validateSearch: z.object({
    code: z.string().min(1),
    // Carried through the OAuth round trip inside the backend-validated
    // callback URL; untrusted until checked by resolveAuthRedirect.
    redirect: z.string().optional().catch(undefined),
  }),
  beforeLoad: async ({ search }) => {
    await completeGoogleOAuthFn({
      data: { code: search.code },
    });
    throw redirect({ href: resolveAuthRedirect(search.redirect) });
  },
  component: OAuthCallbackPage,
});

function OAuthCallbackPage() {
  return null;
}
