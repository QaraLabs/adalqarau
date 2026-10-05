import type { ComponentProps } from "react";
import { Button } from "@/components/ui/button";
import { Field, FieldDescription, FieldGroup } from "@/components/ui/field";
import { env } from "@/env";
import { cn } from "@/lib/utils";
import { m } from "@/paraglide/messages.js";

export function LoginForm({
  className,
  redirectTo,
  ...props
}: ComponentProps<"div"> & {
  /** Validated same-origin path to open after the OAuth round trip. */
  redirectTo?: string;
}) {
  return (
    <div
      className={cn(
        "flex flex-col gap-6 rounded-xl border border-border bg-card p-6 text-card-foreground sm:p-8",
        className,
      )}
      {...props}
    >
      <div className="flex flex-col items-center gap-2 text-center">
        <h1 className="text-xl font-semibold tracking-tight">
          {m.login_card_title()}
        </h1>
        <p className="text-sm text-muted-foreground">
          {m.login_card_description()}
        </p>
      </div>
      <FieldGroup>
        <Field>
          <Button
            type="button"
            variant="google"
            size="google"
            className="w-full"
            onClick={() => {
              const callback = new URL(
                "/auth/callback",
                window.location.origin,
              );
              // The backend keeps the callback query when it appends the
              // exchange code, so the target survives the round trip.
              if (redirectTo) {
                callback.searchParams.set("redirect", redirectTo);
              }
              const start = new URL(
                "/api/auth/oauth2/start/google",
                env.VITE_API_BASE_URL,
              );
              start.searchParams.set("redirect_to", callback.toString());
              window.location.assign(start);
            }}
          >
            <svg
              aria-hidden="true"
              data-icon="inline-start"
              xmlns="http://www.w3.org/2000/svg"
              viewBox="0 0 24 24"
            >
              <path
                d="M22.56 12.25c0-.78-.07-1.53-.2-2.25H12v4.26h5.92a5.07 5.07 0 0 1-2.21 3.31v2.77h3.57c2.08-1.92 3.28-4.74 3.28-8.09Z"
                fill="#4285f4"
              />
              <path
                d="M12 23c2.97 0 5.46-.98 7.28-2.66l-3.57-2.77c-.98.66-2.23 1.06-3.71 1.06-2.86 0-5.29-1.93-6.16-4.53H2.18v2.84A11 11 0 0 0 12 23Z"
                fill="#34a853"
              />
              <path
                d="M5.84 14.09A6.6 6.6 0 0 1 5.49 12c0-.73.13-1.43.35-2.09V7.07H2.18A11 11 0 0 0 1 12c0 1.78.43 3.45 1.18 4.93l2.85-2.22.81-.62Z"
                fill="#fbbc05"
              />
              <path
                d="M12 5.38c1.62 0 3.06.56 4.21 1.64l3.15-3.15A10.6 10.6 0 0 0 12 1a11 11 0 0 0-9.82 6.07l3.66 2.84A6.54 6.54 0 0 1 12 5.38Z"
                fill="#ea4335"
              />
            </svg>
            {m.login_google_continue()}
          </Button>
        </Field>
      </FieldGroup>
      <FieldDescription className="text-center">
        {m.login_access_help()}
      </FieldDescription>
    </div>
  );
}
