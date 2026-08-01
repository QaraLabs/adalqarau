import { createFileRoute, redirect } from "@tanstack/react-router";
import * as z from "zod";
import { completeGoogleOAuthFn } from "@/lib/api/auth";

export const Route = createFileRoute("/auth/callback")({
  validateSearch: z.object({
    code: z.string().min(1),
  }),
  beforeLoad: async ({ search }) => {
    await completeGoogleOAuthFn({
      data: { code: search.code },
    });
    throw redirect({
      to: "/visualization",
    });
  },
  component: OAuthCallbackPage,
});

function OAuthCallbackPage() {
  return null;
}
