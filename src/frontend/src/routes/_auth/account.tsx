import { useForm } from "@tanstack/react-form";
import { createFileRoute } from "@tanstack/react-router";
import { KeyRound, RefreshCw, Shield, User } from "lucide-react";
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
import { REGION_LABELS, ROLE_LABELS } from "@/lib/bindings";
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
  const user = useAuth().user;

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

  return (
    <div className="mx-auto flex w-full max-w-3xl flex-col gap-6 pb-6">
      <Card>
        <CardHeader className="pb-4">
          <CardTitle className="flex items-center gap-2 text-base">
            <User className="h-4 w-4" />
            Профиль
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
              <p className="text-xs text-muted-foreground">Роли</p>
              <div className="flex flex-wrap gap-1">
                {user?.roles?.map((r) => (
                  <Badge key={r} variant="secondary" className="text-xs">
                    {ROLE_LABELS[r] ?? String(r)}
                  </Badge>
                )) ?? <span className="text-sm text-muted-foreground">—</span>}
              </div>
            </div>
            <div className="space-y-1">
              <p className="text-xs text-muted-foreground">Регионы</p>
              <div className="flex flex-wrap gap-1">
                {user?.regions?.map((r) => (
                  <Badge key={r} variant="outline" className="text-xs">
                    {REGION_LABELS[r] ?? String(r)}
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
            Смена пароля
          </CardTitle>
          <CardDescription>Минимум 8 символов</CardDescription>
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
                  value ? undefined : "Введите текущий пароль",
              }}
            >
              {(field) => (
                <div className="space-y-2">
                  <Label htmlFor={field.name}>Текущий пароль</Label>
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
                  value.length >= 8 ? undefined : "Минимум 8 символов",
              }}
            >
              {(field) => (
                <div className="space-y-2">
                  <Label htmlFor={field.name}>Новый пароль</Label>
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
                      title="Сгенерировать пароль"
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
                  if (!value) return "Подтвердите пароль";
                  return value === fieldApi.form.getFieldValue("newPassword")
                    ? undefined
                    : "Пароли не совпадают";
                },
              }}
            >
              {(field) => (
                <div className="space-y-2">
                  <Label htmlFor={field.name}>Подтверждение пароля</Label>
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
                    ? "Сохранение..."
                    : "Изменить пароль"}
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
              ? "Telegram подключён. Вы будете получать уведомления о готовых выгрузках."
              : "Подключите Telegram для получения уведомлений. Напишите боту /connect чтобы получить код."}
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
                      : "Код должен быть 6 цифр",
                }}
              >
                {(field) => (
                  <div className="flex-1 space-y-1">
                    <Input
                      id={field.name}
                      name={field.name}
                      value={field.state.value}
                      placeholder="6-значный код"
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
                      ? "Подключение..."
                      : "Подключить"}
                  </Button>
                )}
              </telegramForm.Subscribe>
            </form>
            <p className="mt-2 text-xs text-muted-foreground">
              Бот:{" "}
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
    </div>
  );
}
