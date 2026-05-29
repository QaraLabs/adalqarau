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
import { useT } from "@/lib/i18n";
import { cn } from "@/lib/utils";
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
  const t = useT();
  const roleLabels = useRoleLabels();
  const regionLabels = useRegionLabels();

  const initials =
    user?.name
      ?.split(" ")
      .map((n) => n[0])
      .join("")
      .toUpperCase()
      .slice(0, 2) ?? "?";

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
            {t("common.profile")}
          </CardTitle>
        </CardHeader>
        <CardContent className="space-y-4">
          <div className="flex items-center gap-4">
            <Avatar className="h-16 w-16">
              <AvatarFallback className="text-lg">{initials}</AvatarFallback>
            </Avatar>
            <div>
              <p className="text-lg font-semibold">{user?.name}</p>
              <p className="text-sm text-muted-foreground">@{user?.username}</p>
            </div>
          </div>
          <Separator />
          <div className="grid grid-cols-2 gap-4">
            <div className="space-y-1">
              <p className="text-xs text-muted-foreground">
                {t("account.roles")}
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
                {t("account.regions")}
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
            {t("account.passwordTitle")}
          </CardTitle>
          <CardDescription>{t("account.passwordDescription")}</CardDescription>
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
                  value ? undefined : t("account.currentPasswordRequired"),
              }}
            >
              {(field) => (
                <div className="space-y-2">
                  <Label htmlFor={field.name}>
                    {t("account.currentPassword")}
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
                  value.length >= 8 ? undefined : t("account.newPasswordMin"),
              }}
            >
              {(field) => (
                <div className="space-y-2">
                  <Label htmlFor={field.name}>{t("account.newPassword")}</Label>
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
                      title={t("account.generatePassword")}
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
                  if (!value) return t("account.confirmPasswordRequired");
                  return value === fieldApi.form.getFieldValue("newPassword")
                    ? undefined
                    : t("account.passwordsMismatch");
                },
              }}
            >
              {(field) => (
                <div className="space-y-2">
                  <Label htmlFor={field.name}>
                    {t("account.confirmPassword")}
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
                    ? t("common.saving")
                    : t("account.changePassword")}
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
              ? t("account.telegramConnected")
              : t("account.telegramDisconnected")}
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
                      : t("account.telegramCodeInvalid"),
                }}
              >
                {(field) => (
                  <div className="flex-1 space-y-1">
                    <Input
                      id={field.name}
                      name={field.name}
                      value={field.state.value}
                      placeholder={t("account.telegramCodePlaceholder")}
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
                      ? t("common.connecting")
                      : t("account.connectTelegram")}
                  </Button>
                )}
              </telegramForm.Subscribe>
            </form>
            <p className="mt-2 text-xs text-muted-foreground">
              {t("common.bot")}:{" "}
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
            {t("language.label")}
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
            {t("account.sessionTitle")}
          </CardTitle>
          <CardDescription>{t("account.sessionDescription")}</CardDescription>
        </CardHeader>
        <CardContent>
          <Button type="button" variant="destructive" onClick={handleLogout}>
            <LogOut data-icon="inline-start" />
            {t("account.logoutButton")}
          </Button>
        </CardContent>
      </Card>
    </div>
  );
}
