import { zodResolver } from "@hookform/resolvers/zod";
import { createFileRoute } from "@tanstack/react-router";
import { KeyRound, RefreshCw, Shield, User } from "lucide-react";
import { useForm } from "react-hook-form";
import { z } from "zod";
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

const passwordSchema = z
  .object({
    currentPassword: z.string().min(1, "Введите текущий пароль"),
    newPassword: z.string().min(8, "Минимум 8 символов"),
    confirmPassword: z.string().min(1, "Подтвердите пароль"),
  })
  .refine((data) => data.newPassword === data.confirmPassword, {
    message: "Пароли не совпадают",
    path: ["confirmPassword"],
  });

const telegramSchema = z.object({
  code: z.string().length(6, "Код должен быть 6 цифр"),
});

function AccountPage() {
  const user = useAuth().user;

  const initials =
    user?.name
      ?.split(" ")
      .map((n) => n[0])
      .join("")
      .toUpperCase()
      .slice(0, 2) ?? "?";

  const {
    register: registerPwd,
    handleSubmit: handlePwdSubmit,
    reset: resetPwd,
    setValue: setPwdValue,
    formState: { errors: pwdErrors, isSubmitting: pwdSubmitting },
  } = useForm({ resolver: zodResolver(passwordSchema) });

  const {
    register: registerTg,
    handleSubmit: handleTgSubmit,
    reset: resetTg,
    formState: { errors: tgErrors, isSubmitting: tgSubmitting },
  } = useForm({ resolver: zodResolver(telegramSchema) });

  const changePwdMutation = useChangePassword({ onSuccess: resetPwd });

  const generatePassword = () => {
    const chars =
      "ABCDEFGHJKLMNPQRSTUVWXYZabcdefghjkmnpqrstuvwxyz23456789!@#$%";
    const arr = new Uint8Array(12);
    crypto.getRandomValues(arr);
    const pwd = Array.from(arr, (b) => chars[b % chars.length]).join("");
    setPwdValue("newPassword", pwd);
    setPwdValue("confirmPassword", pwd);
  };
  const connectTgMutation = useConnectTelegram({ onSuccess: resetTg });

  return (
    <div className="max-w-2xl space-y-6 p-6">
      <div>
        <h2 className="text-xl font-semibold">Аккаунт</h2>
        <p className="mt-0.5 text-sm text-muted-foreground">
          Управление профилем и настройками
        </p>
      </div>

      {/* Profile info */}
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

      {/* Change password */}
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
            onSubmit={handlePwdSubmit(({ currentPassword, newPassword }) =>
              changePwdMutation.mutate({ currentPassword, newPassword }),
            )}
            className="space-y-4"
          >
            <div className="space-y-2">
              <Label>Текущий пароль</Label>
              <Input
                type="password"
                {...registerPwd("currentPassword")}
                className={cn(
                  pwdErrors.currentPassword && "border-destructive",
                )}
              />
              {pwdErrors.currentPassword && (
                <p className="text-xs text-destructive">
                  {String(pwdErrors.currentPassword.message)}
                </p>
              )}
            </div>
            <div className="space-y-2">
              <Label>Новый пароль</Label>
              <div className="flex gap-2">
                <Input
                  type="password"
                  {...registerPwd("newPassword")}
                  className={cn(
                    "flex-1",
                    pwdErrors.newPassword && "border-destructive",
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
              {pwdErrors.newPassword && (
                <p className="text-xs text-destructive">
                  {String(pwdErrors.newPassword.message)}
                </p>
              )}
            </div>
            <div className="space-y-2">
              <Label>Подтверждение пароля</Label>
              <Input
                type="password"
                {...registerPwd("confirmPassword")}
                className={cn(
                  pwdErrors.confirmPassword && "border-destructive",
                )}
              />
              {pwdErrors.confirmPassword && (
                <p className="text-xs text-destructive">
                  {String(pwdErrors.confirmPassword.message)}
                </p>
              )}
            </div>
            <Button
              type="submit"
              disabled={pwdSubmitting || changePwdMutation.isPending}
            >
              {changePwdMutation.isPending
                ? "Сохранение..."
                : "Изменить пароль"}
            </Button>
          </form>
        </CardContent>
      </Card>

      {/* Telegram */}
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
              onSubmit={handleTgSubmit((d) => connectTgMutation.mutate(d.code))}
              className="flex items-start gap-2"
            >
              <div className="flex-1 space-y-1">
                <Input
                  placeholder="6-значный код"
                  maxLength={6}
                  className={cn("w-40", tgErrors.code && "border-destructive")}
                  {...registerTg("code")}
                />
                {tgErrors.code && (
                  <p className="text-xs text-destructive">
                    {String(tgErrors.code.message)}
                  </p>
                )}
              </div>
              <Button
                type="submit"
                disabled={tgSubmitting || connectTgMutation.isPending}
              >
                {connectTgMutation.isPending ? "Подключение..." : "Подключить"}
              </Button>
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
