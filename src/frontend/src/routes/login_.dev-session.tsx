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
import { Textarea } from "@/components/ui/textarea";
import { AUTHULA_SESSION_COOKIE } from "@/lib/api/session";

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
      setError("Paste the adalqarau.authula cookie value or cookie header.");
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
        const payload = (await response.json().catch(() => null)) as {
          message?: string;
        } | null;
        throw new Error(payload?.message ?? "Could not save auth cookie.");
      }

      setError(null);
      toast.success("Auth cookie saved for this local origin.");
      window.location.assign("/home");
    } catch (saveError) {
      const message =
        saveError instanceof Error
          ? saveError.message
          : "Could not save auth cookie.";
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
      toast.success("Auth cookie cleared for this local origin.");
    } finally {
      setSaving(false);
    }
  }

  return (
    <main className="flex min-h-svh items-center justify-center bg-muted/70 p-4">
      <Card className="w-full max-w-xl">
        <CardHeader>
          <CardTitle className="flex items-center gap-2">
            <KeyRound className="h-5 w-5" />
            Local production session
          </CardTitle>
          <CardDescription>
            Paste a production {AUTHULA_SESSION_COOKIE} cookie value to use the
            production API from the local frontend.
          </CardDescription>
        </CardHeader>
        <CardContent>
          <FieldGroup>
            <Field>
              <FieldLabel htmlFor="authula-cookie">
                {AUTHULA_SESSION_COOKIE}
              </FieldLabel>
              <Textarea
                id="authula-cookie"
                value={cookieValue}
                onChange={(event) => {
                  setCookieValue(event.target.value);
                  setError(null);
                }}
                placeholder="Paste cookie value"
                className="min-h-28 font-mono text-sm"
                aria-invalid={Boolean(error)}
              />
              <FieldDescription>
                Paste either the raw value or the full cookie line. Use a fresh
                value from an active production login.
              </FieldDescription>
              <FieldError>{error}</FieldError>
            </Field>

            <div className="flex flex-wrap gap-2">
              <Button type="button" onClick={saveCookie} disabled={saving}>
                {saving ? "Saving..." : "Save cookie"}
              </Button>
              <Button
                type="button"
                variant="outline"
                onClick={clearCookie}
                disabled={saving}
              >
                <Trash2 className="h-4 w-4" />
                Clear cookie
              </Button>
              <Button type="button" variant="ghost" asChild>
                <Link to="/login">Back to login</Link>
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
