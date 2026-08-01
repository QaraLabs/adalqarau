import { createFileRoute, redirect } from "@tanstack/react-router";
import * as z from "zod";
import { completeGoogleOAuthFn, isViewerOnlyUser } from "@/lib/api/auth";

export const Route = createFileRoute("/auth/callback")({
  validateSearch: z.object({
    code: z.string().min(1),
  }),
  beforeLoad: async ({ search }) => {
    const session = await completeGoogleOAuthFn({
      data: { code: search.code },
    });
    throw redirect({
      to: isViewerOnlyUser(session.user) ? "/visualization" : "/home",
    });
  },
  component: OAuthCallbackPage,
});

function OAuthCallbackPage() {
  return null;
}
