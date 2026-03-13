import { zodResolver } from "@hookform/resolvers/zod";
import { createFileRoute, Link, useRouter } from "@tanstack/react-router";
import { BarChart3, Eye, EyeOff, Network, ShieldAlert } from "lucide-react";
import { useEffect, useState } from "react";
import { useForm } from "react-hook-form";
import { toast } from "sonner";
import { z } from "zod";
import { Button } from "@/components/ui/button";
import { Checkbox } from "@/components/ui/checkbox";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { useAuth } from "@/lib/auth-context";
import { cn } from "@/lib/utils";
import { getErrorMessage } from "@/shared/api/errors";
import { publicAuth } from "@/shared/api/transport";

export const Route = createFileRoute("/login")({
  component: LoginPage,
});

const schema = z.object({
  username: z.string().min(1, "Введите логин"),
  password: z.string().min(1, "Введите пароль"),
  rememberMe: z.boolean(),
});
type FormValues = z.infer<typeof schema>;

function LoginPage() {
  const router = useRouter();
  const { login, isAuthenticated, isReady } = useAuth();
  const [showPassword, setShowPassword] = useState(false);
  const {
    register,
    handleSubmit,
    setValue,
    watch,
    formState: { errors, isSubmitting },
  } = useForm<FormValues>({
    resolver: zodResolver(schema),
    defaultValues: { rememberMe: false },
  });

  const rememberMe = watch("rememberMe");

  useEffect(() => {
    if (isReady && isAuthenticated) {
      void router.navigate({ to: "/home" });
    }
  }, [isAuthenticated, isReady, router]);

  if (!isReady || isAuthenticated) {
    return null;
  }

  async function onSubmit(data: FormValues) {
    try {
      const res = await publicAuth.login({
        username: data.username,
        password: data.password,
        rememberMe: data.rememberMe,
      });
      if (res.user) {
        login(res.accessToken, res.refreshToken, res.user);
      }
      router.navigate({ to: "/home" });
    } catch (error) {
      toast.error(getErrorMessage(error, "Ошибка входа"));
    }
  }

  return (
    <div className="grid min-h-dvh bg-[radial-gradient(circle_at_top_left,rgba(14,165,233,0.18),transparent_26%),radial-gradient(circle_at_bottom_right,rgba(16,185,129,0.12),transparent_20%)] lg:grid-cols-[minmax(0,1.1fr)_minmax(420px,0.9fr)]">
      {/* Left branding */}
      <div className="hidden flex-col justify-between border-r bg-background/80 p-10 backdrop-blur lg:flex">
        <Link to="/" className="flex items-center gap-3">
          <div className="flex h-11 w-11 items-center justify-center rounded-2xl bg-primary/10 text-primary">
            <ShieldAlert className="h-5 w-5" />
          </div>
          <div>
            <span className="text-lg font-semibold">AdalQarau</span>
            <p className="text-sm text-muted-foreground">
              Анализ госзакупок Казахстана
            </p>
          </div>
        </Link>
        <div className="space-y-8">
          <div>
            <blockquote className="max-w-xl text-3xl leading-relaxed font-medium tracking-tight text-foreground/85">
              «Честный взгляд» на государственные закупки Казахстана
            </blockquote>
            <p className="mt-4 max-w-lg text-sm leading-7 text-muted-foreground">
              Платформа для визуализации, поиска компаний и выявления
              коррупционных рисков по данным закупок.
            </p>
          </div>
          <div className="grid gap-4">
            <div className="flex items-start gap-3 rounded-2xl border bg-card/70 p-4">
              <BarChart3 className="mt-0.5 h-5 w-5 text-primary" />
              <div>
                <p className="font-medium">Визуализация и аналитика</p>
                <p className="text-sm text-muted-foreground">
                  Графики, тренды и обзор структуры рынка.
                </p>
              </div>
            </div>
            <div className="flex items-start gap-3 rounded-2xl border bg-card/70 p-4">
              <Network className="mt-0.5 h-5 w-5 text-primary" />
              <div>
                <p className="font-medium">Связи компаний</p>
                <p className="text-sm text-muted-foreground">
                  Анализ устойчивых связей между заказчиками и поставщиками.
                </p>
              </div>
            </div>
          </div>
        </div>
        <div className="flex gap-4 text-xs text-muted-foreground">
          <a
            href="https://t.me/daca_news"
            target="_blank"
            rel="noopener noreferrer"
            className="transition-colors hover:text-foreground"
          >
            Telegram
          </a>
          <a
            href="https://t.me/daca_info_bot"
            target="_blank"
            rel="noopener noreferrer"
            className="transition-colors hover:text-foreground"
          >
            Бот
          </a>
        </div>
      </div>

      {/* Right login form */}
      <div className="flex items-center justify-center p-8">
        <div className="w-full max-w-md space-y-8 rounded-[2rem] border bg-card/90 p-8 shadow-xl shadow-sky-950/5 backdrop-blur">
          <div className="space-y-2">
            <Link to="/" className="mb-6 flex items-center gap-2 lg:hidden">
              <ShieldAlert className="h-5 w-5 text-primary" />
              <span className="font-semibold">AdalQarau</span>
            </Link>
            <h1 className="text-2xl font-semibold tracking-tight">
              Вход в систему
            </h1>
            <p className="text-sm leading-6 text-muted-foreground">
              Введите учётные данные, чтобы перейти в рабочую часть системы.
            </p>
          </div>

          <form onSubmit={handleSubmit(onSubmit)} className="space-y-4">
            <div className="space-y-2">
              <Label htmlFor="username">Логин</Label>
              <Input
                id="username"
                autoComplete="username"
                placeholder="Введите логин"
                autoFocus
                {...register("username")}
                className={cn(errors.username && "border-destructive")}
              />
              {errors.username && (
                <p className="text-xs text-destructive">
                  {errors.username.message}
                </p>
              )}
            </div>

            <div className="space-y-2">
              <Label htmlFor="password">Пароль</Label>
              <div className="relative">
                <Input
                  id="password"
                  type={showPassword ? "text" : "password"}
                  autoComplete="current-password"
                  placeholder="••••••••"
                  {...register("password")}
                  className={cn(
                    "pr-10",
                    errors.password && "border-destructive",
                  )}
                />
                <button
                  type="button"
                  onClick={() => setShowPassword((v) => !v)}
                  className="absolute top-1/2 right-3 -translate-y-1/2 text-muted-foreground transition-colors hover:text-foreground"
                >
                  {showPassword ? (
                    <EyeOff className="h-4 w-4" />
                  ) : (
                    <Eye className="h-4 w-4" />
                  )}
                </button>
              </div>
              {errors.password && (
                <p className="text-xs text-destructive">
                  {errors.password.message}
                </p>
              )}
            </div>

            <div className="flex items-center gap-2">
              <Checkbox
                id="remember"
                checked={rememberMe}
                onCheckedChange={(v) => setValue("rememberMe", !!v)}
              />
              <Label
                htmlFor="remember"
                className="cursor-pointer text-sm font-normal"
              >
                Запомнить меня на неделю
              </Label>
            </div>

            <Button type="submit" className="w-full" disabled={isSubmitting}>
              {isSubmitting ? "Вход..." : "Войти"}
            </Button>
            <Button asChild variant="ghost" className="w-full">
              <Link to="/">На главную</Link>
            </Button>
          </form>

          <p className="text-center text-xs leading-5 text-muted-foreground">
            Если доступ не работает, обратитесь к администратору системы.
          </p>
        </div>
      </div>
    </div>
  );
}
