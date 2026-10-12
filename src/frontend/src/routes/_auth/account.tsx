import { useForm } from "@tanstack/react-form";
import { createFileRoute, useRouter } from "@tanstack/react-router";
import { Languages, LogOut, Shield, User, UserPen } from "lucide-react";
import { useMemo, useState } from "react";
import { LanguageSwitcher } from "@/components/language-switcher";
import { Page } from "@/components/page-shell";
import { Avatar, AvatarFallback } from "@/components/ui/avatar";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import { FieldError } from "@/components/ui/field";
import { Input } from "@/components/ui/input";
import { Separator } from "@/components/ui/separator";
import { EditUserDialog } from "@/components/users/edit-user-dialog";
import { useConnectTelegram } from "@/lib/api/telegram";
import { useAuth } from "@/lib/auth-context";
import {
  getEffectiveUserRegions,
  useRegionLabels,
  useRoleLabels,
} from "@/lib/bindings";
import { getUserDisplayName, getUserInitials } from "@/lib/user-display";
import { cn } from "@/lib/utils";
import { m } from "@/paraglide/messages.js";

export const Route = createFileRoute("/_auth/account")({
  component: AccountPage,
});

function fieldErrors(errors: unknown[]) {
  return errors.map((error) => ({ message: String(error) }));
}

function AccountPage() {
  const { user, logout, canManageSelf, isParticipantOnly } = useAuth();
  const router = useRouter();
  const roleLabels = useRoleLabels();
  const regionLabels = useRegionLabels();

  const displayName = getUserDisplayName(user);
  const initials = getUserInitials(user);
  const effectiveUserRegions = useMemo(
    () => getEffectiveUserRegions(user?.regions),
    [user?.regions],
  );
  const [isEditing, setIsEditing] = useState(false);

  const telegramForm = useForm({
    defaultValues: {
      code: "",
    },
    onSubmit: async ({ value }) => {
      await connectTgMutation.mutateAsync(value.code);
    },
  });

  const connectTgMutation = useConnectTelegram({
    onSuccess: () => telegramForm.reset(),
  });
  function handleLogout() {
    logout();
    void router.invalidate().then(() => router.navigate({ to: "/login" }));
  }

  return (
    <Page className="mx-auto w-full max-w-3xl">
      <Page.Header>
        <Page.Heading>{m.common_account()}</Page.Heading>
      </Page.Header>
      <Card>
        <CardHeader className="pb-4">
          <CardTitle className="flex items-center gap-2">
            <User data-icon="inline-start" />
            {m.common_profile()}
          </CardTitle>
        </CardHeader>
        <CardContent className="space-y-4">
          <div className="flex items-center gap-4">
            <Avatar>
              <AvatarFallback>{initials || "U"}</AvatarFallback>
            </Avatar>
            <div>
              <p className="text-lg font-semibold">{displayName}</p>
              <p className="text-sm text-muted-foreground">@{user?.username}</p>
            </div>
          </div>
          <Separator />
          <div className="grid grid-cols-2 gap-4">
            <div className="space-y-1">
              <p className="text-xs text-muted-foreground">
                {m.account_roles()}
              </p>
              <div className="flex flex-wrap gap-1">
                {user?.roles?.length ? (
                  user.roles.map((r) => (
                    <Badge key={r} variant="secondary">
                      {roleLabels[r] ?? String(r)}
                    </Badge>
                  ))
                ) : (
                  <span className="text-sm text-muted-foreground">—</span>
                )}
              </div>
            </div>
            <div className="space-y-1">
              <p className="text-xs text-muted-foreground">
                {m.account_regions()}
              </p>
              <div className="flex flex-wrap gap-1">
                {effectiveUserRegions.length ? (
                  effectiveUserRegions.map((r) => (
                    <Badge key={r} variant="outline">
                      {regionLabels[r] ?? String(r)}
                    </Badge>
                  ))
                ) : (
                  <span className="text-sm text-muted-foreground">—</span>
                )}
              </div>
            </div>
          </div>
          {canManageSelf && !isParticipantOnly && (
            <Button
              type="button"
              variant="outline"
              onClick={() => setIsEditing(true)}
            >
              <UserPen data-icon="inline-start" />
              {m.account_edit_profile()}
            </Button>
          )}
        </CardContent>
      </Card>

      {isEditing && user && (
        <EditUserDialog
          user={{
            username: user.username,
            name: user.name,
            roles: [...user.roles],
            regions: [...user.regions],
          }}
          onClose={() => setIsEditing(false)}
        />
      )}

      {!isParticipantOnly ? (
        <Card>
          <CardHeader className="pb-4">
            <CardTitle className="flex items-center gap-2">
              <Shield data-icon="inline-start" />
              Telegram
            </CardTitle>
            <CardDescription>
              {user?.telegramConnected
                ? m.account_telegram_connected()
                : m.account_telegram_disconnected()}
            </CardDescription>
          </CardHeader>
          {!user?.telegramConnected && (
            <CardContent>
              <form
                onSubmit={(event) => {
                  event.preventDefault();
                  event.stopPropagation();
                  void telegramForm.handleSubmit();
                }}
                className="flex items-start gap-2"
              >
                <telegramForm.Field
                  name="code"
                  validators={{
                    onSubmit: ({ value }) =>
                      /^\d{6}$/.test(value)
                        ? undefined
                        : m.account_telegram_code_invalid(),
                  }}
                >
                  {(field) => (
                    <div className="flex-1 space-y-1">
                      <Input
                        id={field.name}
                        name={field.name}
                        value={field.state.value}
                        placeholder={m.account_telegram_code_placeholder()}
                        maxLength={6}
                        className={cn(
                          "w-40",
                          field.state.meta.errors.length &&
                            "border-destructive",
                        )}
                        onBlur={field.handleBlur}
                        onChange={(event) =>
                          field.handleChange(event.target.value)
                        }
                      />
                      <FieldError
                        errors={fieldErrors(field.state.meta.errors)}
                      />
                    </div>
                  )}
                </telegramForm.Field>
                <telegramForm.Subscribe
                  selector={(state) => state.isSubmitting}
                >
                  {(isSubmitting) => (
                    <Button
                      type="submit"
                      disabled={isSubmitting || connectTgMutation.isPending}
                    >
                      {connectTgMutation.isPending
                        ? m.common_connecting()
                        : m.account_connect_telegram()}
                    </Button>
                  )}
                </telegramForm.Subscribe>
              </form>
              <p className="mt-2 text-xs text-muted-foreground">
                {m.common_bot()}:{" "}
                <a
                  href="https://t.me/daca_info_bot"
                  target="_blank"
                  rel="noopener noreferrer"
                  className="text-primary hover:underline"
                >
                  @daca_info_bot
                </a>
              </p>
            </CardContent>
          )}
        </Card>
      ) : null}

      <Card>
        <CardHeader className="pb-4">
          <CardTitle className="flex items-center gap-2">
            <Languages data-icon="inline-start" />
            {m.language_label()}
          </CardTitle>
        </CardHeader>
        <CardContent>
          <LanguageSwitcher />
        </CardContent>
      </Card>

      <Card>
        <CardHeader className="pb-4">
          <CardTitle className="flex items-center gap-2">
            <LogOut data-icon="inline-start" />
            {m.account_session_title()}
          </CardTitle>
          <CardDescription>{m.account_session_description()}</CardDescription>
        </CardHeader>
        <CardContent>
          <Button type="button" variant="destructive" onClick={handleLogout}>
            <LogOut data-icon="inline-start" />
            {m.account_logout_button()}
          </Button>
        </CardContent>
      </Card>
    </Page>
  );
}
