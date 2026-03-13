import { zodResolver } from "@hookform/resolvers/zod";
import { createFileRoute, useRouter } from "@tanstack/react-router";
import { Eye, EyeOff, ShieldAlert } from "lucide-react";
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
      login(res.accessToken, res.refreshToken, res.user!);
      router.navigate({ to: "/home" });
    } catch (error) {
      toast.error(getErrorMessage(error, "Ошибка входа"));
    }
  }

  return (
    <div className="flex min-h-dvh">
      {/* Left branding */}
      <div className="hidden flex-col justify-between border-r bg-sidebar p-10 lg:flex lg:w-1/2">
        <div className="flex items-center gap-2">
          <ShieldAlert className="h-6 w-6 text-primary" />
          <span className="text-lg font-semibold">Адал Қарау</span>
        </div>
        <div>
          <blockquote className="text-2xl leading-relaxed font-light text-foreground/80">
            «Честный взгляд» на государственные закупки Казахстана
          </blockquote>
          <p className="mt-4 text-sm text-muted-foreground">
            Система анализа и выявления коррупционных рисков в сфере госзакупок
            РК
          </p>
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
      <div className="flex flex-1 items-center justify-center p-8">
        <div className="w-full max-w-sm space-y-8">
          <div className="space-y-2">
            <div className="mb-6 flex items-center gap-2 lg:hidden">
              <ShieldAlert className="h-5 w-5 text-primary" />
              <span className="font-semibold">Адал Қарау</span>
            </div>
            <h1 className="text-2xl font-semibold tracking-tight">
              Вход в систему
            </h1>
            <p className="text-sm text-muted-foreground">
              Введите ваши учётные данные для входа
            </p>
          </div>

          <form onSubmit={handleSubmit(onSubmit)} className="space-y-4">
            <div className="space-y-2">
              <Label htmlFor="username">Логин</Label>
              <Input
                id="username"
                autoComplete="username"
                placeholder="your.username"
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
          </form>
        </div>
      </div>
    </div>
  );
}
