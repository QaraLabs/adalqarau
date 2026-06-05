import { useForm } from "@tanstack/react-form";
import { createFileRoute, useRouter } from "@tanstack/react-router";
import {
  KeyRound,
  Languages,
  LogOut,
  RefreshCw,
  Shield,
  User,
} from "lucide-react";
import { LanguageSwitcher } from "@/components/language-switcher";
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
import { Label } from "@/components/ui/label";
import { Separator } from "@/components/ui/separator";
import { useAuth } from "@/lib/auth-context";
import { useRegionLabels, useRoleLabels } from "@/lib/bindings";
import { getUserDisplayName, getUserInitials } from "@/lib/user-display";
import { cn } from "@/lib/utils";
import { m } from "@/paraglide/messages.js";
import { useChangePassword } from "@/shared/api/auth";
import { useConnectTelegram } from "@/shared/api/telegram";

export const Route = createFileRoute("/_auth/account")({
  component: AccountPage,
});

function fieldErrors(errors: unknown[]) {
  return errors.map((error) => ({ message: String(error) }));
}

function AccountPage() {
  const { user, logout } = useAuth();
  const router = useRouter();
  const roleLabels = useRoleLabels();
  const regionLabels = useRegionLabels();

  const displayName = getUserDisplayName(user);
  const initials = getUserInitials(user);

  const passwordForm = useForm({
    defaultValues: {
      currentPassword: "",
      newPassword: "",
      confirmPassword: "",
    },
    onSubmit: async ({ value }) => {
      await changePwdMutation.mutateAsync({
        currentPassword: value.currentPassword,
        newPassword: value.newPassword,
      });
    },
  });

  const telegramForm = useForm({
    defaultValues: {
      code: "",
    },
    onSubmit: async ({ value }) => {
      await connectTgMutation.mutateAsync(value.code);
    },
  });

  const changePwdMutation = useChangePassword({
    onSuccess: () => passwordForm.reset(),
  });

  const generatePassword = () => {
    const chars =
      "ABCDEFGHJKLMNPQRSTUVWXYZabcdefghjkmnpqrstuvwxyz23456789!@#$%";
    const arr = new Uint8Array(12);
    crypto.getRandomValues(arr);
    const pwd = Array.from(arr, (b) => chars[b % chars.length]).join("");
    passwordForm.setFieldValue("newPassword", pwd);
    passwordForm.setFieldValue("confirmPassword", pwd);
  };
  const connectTgMutation = useConnectTelegram({
    onSuccess: () => telegramForm.reset(),
  });

  function handleLogout() {
    logout();
    void router.invalidate().then(() => router.navigate({ to: "/login" }));
  }

  return (
    <div className="mx-auto flex w-full max-w-3xl flex-col gap-6 pb-6">
      <Card>
        <CardHeader className="pb-4">
          <CardTitle className="flex items-center gap-2 text-base">
            <User className="h-4 w-4" />
            {m.common_profile()}
          </CardTitle>
        </CardHeader>
        <CardContent className="space-y-4">
          <div className="flex items-center gap-4">
            <Avatar className="h-16 w-16">
              <AvatarFallback className="text-lg">
                {initials || "U"}
              </AvatarFallback>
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
                {user?.roles?.map((r) => (
                  <Badge key={r} variant="secondary" className="text-xs">
                    {roleLabels[r] ?? String(r)}
                  </Badge>
                )) ?? <span className="text-sm text-muted-foreground">—</span>}
              </div>
            </div>
            <div className="space-y-1">
              <p className="text-xs text-muted-foreground">
                {m.account_regions()}
              </p>
              <div className="flex flex-wrap gap-1">
                {user?.regions?.map((r) => (
                  <Badge key={r} variant="outline" className="text-xs">
                    {regionLabels[r] ?? String(r)}
                  </Badge>
                )) ?? <span className="text-sm text-muted-foreground">—</span>}
              </div>
            </div>
          </div>
        </CardContent>
      </Card>

      <Card>
        <CardHeader className="pb-4">
          <CardTitle className="flex items-center gap-2 text-base">
            <KeyRound className="h-4 w-4" />
            {m.account_password_title()}
          </CardTitle>
          <CardDescription>{m.account_password_description()}</CardDescription>
        </CardHeader>
        <CardContent>
          <form
            onSubmit={(event) => {
              event.preventDefault();
              event.stopPropagation();
              void passwordForm.handleSubmit();
            }}
            className="space-y-4"
          >
            <passwordForm.Field
              name="currentPassword"
              validators={{
                onSubmit: ({ value }) =>
                  value ? undefined : m.account_current_password_required(),
              }}
            >
              {(field) => (
                <div className="space-y-2">
                  <Label htmlFor={field.name}>
                    {m.account_current_password()}
                  </Label>
                  <Input
                    id={field.name}
                    name={field.name}
                    type="password"
                    value={field.state.value}
                    onBlur={field.handleBlur}
                    onChange={(event) => field.handleChange(event.target.value)}
                    className={cn(
                      field.state.meta.errors.length && "border-destructive",
                    )}
                  />
                  <FieldError errors={fieldErrors(field.state.meta.errors)} />
                </div>
              )}
            </passwordForm.Field>
            <passwordForm.Field
              name="newPassword"
              validators={{
                onSubmit: ({ value }) =>
                  value.length >= 8 ? undefined : m.account_new_password_min(),
              }}
            >
              {(field) => (
                <div className="space-y-2">
                  <Label htmlFor={field.name}>{m.account_new_password()}</Label>
                  <div className="flex gap-2">
                    <Input
                      id={field.name}
                      name={field.name}
                      type="password"
                      value={field.state.value}
                      onBlur={field.handleBlur}
                      onChange={(event) =>
                        field.handleChange(event.target.value)
                      }
                      className={cn(
                        "flex-1",
                        field.state.meta.errors.length && "border-destructive",
                      )}
                    />
                    <Button
                      type="button"
                      variant="outline"
                      size="icon"
                      onClick={generatePassword}
                      title={m.account_generate_password()}
                    >
                      <RefreshCw className="h-4 w-4" />
                    </Button>
                  </div>
                  <FieldError errors={fieldErrors(field.state.meta.errors)} />
                </div>
              )}
            </passwordForm.Field>
            <passwordForm.Field
              name="confirmPassword"
              validators={{
                onSubmit: ({ value, fieldApi }) => {
                  if (!value) return m.account_confirm_password_required();
                  return value === fieldApi.form.getFieldValue("newPassword")
                    ? undefined
                    : m.account_passwords_mismatch();
                },
              }}
            >
              {(field) => (
                <div className="space-y-2">
                  <Label htmlFor={field.name}>
                    {m.account_confirm_password()}
                  </Label>
                  <Input
                    id={field.name}
                    name={field.name}
                    type="password"
                    value={field.state.value}
                    onBlur={field.handleBlur}
                    onChange={(event) => field.handleChange(event.target.value)}
                    className={cn(
                      field.state.meta.errors.length && "border-destructive",
                    )}
                  />
                  <FieldError errors={fieldErrors(field.state.meta.errors)} />
                </div>
              )}
            </passwordForm.Field>
            <passwordForm.Subscribe selector={(state) => state.isSubmitting}>
              {(isSubmitting) => (
                <Button
                  type="submit"
                  disabled={isSubmitting || changePwdMutation.isPending}
                >
                  {changePwdMutation.isPending
                    ? m.common_saving()
                    : m.account_change_password()}
                </Button>
              )}
            </passwordForm.Subscribe>
          </form>
        </CardContent>
      </Card>

      <Card>
        <CardHeader className="pb-4">
          <CardTitle className="flex items-center gap-2 text-base">
            <Shield className="h-4 w-4" />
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
                        field.state.meta.errors.length && "border-destructive",
                      )}
                      onBlur={field.handleBlur}
                      onChange={(event) =>
                        field.handleChange(event.target.value)
                      }
                    />
                    <FieldError errors={fieldErrors(field.state.meta.errors)} />
                  </div>
                )}
              </telegramForm.Field>
              <telegramForm.Subscribe selector={(state) => state.isSubmitting}>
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

      <Card>
        <CardHeader className="pb-4">
          <CardTitle className="flex items-center gap-2 text-base">
            <Languages className="h-4 w-4" />
            {m.language_label()}
          </CardTitle>
        </CardHeader>
        <CardContent>
          <LanguageSwitcher />
        </CardContent>
      </Card>

      <Card>
        <CardHeader className="pb-4">
          <CardTitle className="flex items-center gap-2 text-base">
            <LogOut className="h-4 w-4" />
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
    </div>
  );
}
