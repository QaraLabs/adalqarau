import { createFileRoute, Link, redirect } from "@tanstack/react-router";
import { KeyRound, Trash2 } from "lucide-react";
import { useState } from "react";
import { toast } from "sonner";
import { Button } from "@/components/ui/button";
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import {
  Field,
  FieldDescription,
  FieldError,
  FieldGroup,
  FieldLabel,
} from "@/components/ui/field";
import { Input } from "@/components/ui/input";
import { AUTHULA_SESSION_COOKIE } from "@/lib/api/session";
import { m } from "@/paraglide/messages.js";

export const Route = createFileRoute("/login_/dev-session")({
  beforeLoad: () => {
    if (!import.meta.env.DEV) {
      throw redirect({ to: "/login" });
    }
  },
  component: DevSessionPage,
});

function DevSessionPage() {
  const [cookieValue, setCookieValue] = useState("");
  const [error, setError] = useState<string | null>(null);
  const [saving, setSaving] = useState(false);

  async function saveCookie() {
    const value = authulaCookieValue(cookieValue);
    if (!value) {
      setError(m.dev_session_missing_cookie());
      return;
    }

    setSaving(true);
    try {
      const response = await fetch("/api/dev-session", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ value }),
      });
      if (!response.ok) {
        throw new Error(m.dev_session_invalid_cookie());
      }

      setError(null);
      toast.success(m.dev_session_saved());
      window.location.assign("/home");
    } catch (saveError) {
      const message =
        saveError instanceof Error
          ? saveError.message
          : m.dev_session_invalid_cookie();
      setError(message);
      toast.error(message);
    } finally {
      setSaving(false);
    }
  }

  async function clearCookie() {
    setSaving(true);
    try {
      await fetch("/api/dev-session", { method: "DELETE" });
      document.cookie = `${AUTHULA_SESSION_COOKIE}=; Max-Age=0; Path=/; SameSite=Lax`;
      setCookieValue("");
      setError(null);
      toast.success(m.dev_session_cleared());
    } finally {
      setSaving(false);
    }
  }

  return (
    <main className="flex min-h-svh items-center justify-center bg-muted/70 p-4">
      <Card className="w-full max-w-xl">
        <CardHeader>
          <CardTitle
            role="heading"
            aria-level={1}
            className="flex items-center gap-2"
          >
            <KeyRound className="h-5 w-5" />
            {m.dev_session_title()}
          </CardTitle>
          <CardDescription>{m.dev_session_description()}</CardDescription>
        </CardHeader>
        <CardContent>
          <FieldGroup>
            <Field>
              <FieldLabel htmlFor="authula-cookie">
                {m.dev_session_cookie_label()}
              </FieldLabel>
              <Input
                id="authula-cookie"
                type="password"
                autoComplete="off"
                value={cookieValue}
                onChange={(event) => {
                  setCookieValue(event.target.value);
                  setError(null);
                }}
                placeholder={m.dev_session_cookie_placeholder()}
                className="font-mono text-sm"
                aria-invalid={Boolean(error)}
              />
              <FieldDescription>{m.dev_session_cookie_help()}</FieldDescription>
              <FieldError>{error}</FieldError>
            </Field>

            <div className="flex flex-wrap gap-2">
              <Button type="button" onClick={saveCookie} disabled={saving}>
                {saving ? m.common_saving() : m.dev_session_save()}
              </Button>
              <Button
                type="button"
                variant="outline"
                onClick={clearCookie}
                disabled={saving}
              >
                <Trash2 className="h-4 w-4" />
                {m.dev_session_clear()}
              </Button>
              <Button type="button" variant="ghost" asChild>
                <Link to="/login">{m.dev_session_back()}</Link>
              </Button>
            </div>
          </FieldGroup>
        </CardContent>
      </Card>
    </main>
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
