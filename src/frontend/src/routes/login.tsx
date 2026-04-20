import { zodResolver } from "@hookform/resolvers/zod";
import {
  createFileRoute,
  Link,
  redirect,
  useRouter,
} from "@tanstack/react-router";
import {
  ArrowLeft,
  Eye,
  EyeOff,
  Network,
  ShieldAlert,
  Workflow,
} from "lucide-react";
import { useState } from "react";
import { useForm } from "react-hook-form";
import { toast } from "sonner";
import { z } from "zod";
import ThemeToggle from "@/components/theme-toggle";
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
  FieldContent,
  FieldError,
  FieldGroup,
  FieldLabel,
} from "@/components/ui/field";
import {
  InputGroup,
  InputGroupAddon,
  InputGroupButton,
  InputGroupInput,
} from "@/components/ui/input-group";
import { authSession, useAuth } from "@/lib/auth-context";
import { getErrorMessage } from "@/shared/api/errors";
import { publicAuth } from "@/shared/api/transport";

export const Route = createFileRoute("/login")({
  beforeLoad: () => {
    if (typeof window === "undefined") return;
    if (authSession.accessToken && authSession.user) {
      throw redirect({ to: "/home" });
    }
  },
  component: LoginPage,
});

const schema = z.object({
  username: z.string().min(1, "Введите логин"),
  password: z.string().min(1, "Введите пароль"),
});

type FormValues = z.infer<typeof schema>;

function LoginPage() {
  const router = useRouter();
  const { login } = useAuth();
  const [showPassword, setShowPassword] = useState(false);
  const {
    register,
    handleSubmit,
    formState: { errors, isSubmitting },
  } = useForm<FormValues>({
    resolver: zodResolver(schema),
  });

  async function onSubmit(data: FormValues) {
    try {
      const res = await publicAuth.login({
        username: data.username,
        password: data.password,
      });
      if (res.user) {
        login(res.accessToken, res.refreshToken, res.user);
      }
      await router.invalidate();
      void router.navigate({ to: "/home" });
    } catch (error) {
      toast.error(getErrorMessage(error, "Ошибка входа"));
    }
  }

  return (
    <main className="min-h-dvh bg-background">
      <div className="mx-auto grid min-h-dvh max-w-[92rem] gap-6 px-5 py-5 sm:px-8 lg:grid-cols-[minmax(0,1fr)_440px]">
        <section className="surface-glass flex flex-col justify-between rounded-[2rem] p-6 sm:p-8 lg:p-10">
          <div className="flex items-center justify-between gap-4">
            <Link to="/" className="flex items-center gap-3">
              <div className="flex size-11 items-center justify-center rounded-2xl bg-primary text-primary-foreground">
                <ShieldAlert />
              </div>
              <div>
                <span className="text-lg font-semibold tracking-tight">
                  AdalQarau
                </span>
                <p className="text-sm text-muted-foreground">
                  Аналитика госзакупок Казахстана
                </p>
              </div>
            </Link>
            <ThemeToggle />
          </div>

          <div className="flex max-w-2xl flex-col gap-6">
            <div className="flex flex-col gap-4">
              <p className="text-xs font-medium tracking-[0.18em] text-muted-foreground uppercase">
                Analyst access
              </p>
              <h1 className="font-display text-4xl font-semibold tracking-tight text-balance sm:text-5xl">
                Спокойный вход в единое рабочее пространство аналитика.
              </h1>
              <p className="max-w-xl text-base leading-8 text-muted-foreground">
                После авторизации доступны свежие годы данных, расследование
                контрактов, графы связей, выгрузки и совместная работа по
                индикаторам риска.
              </p>
            </div>

            <div className="grid gap-4 sm:grid-cols-2">
              <Card size="sm">
                <CardContent className="flex flex-col gap-3 pt-1">
                  <div className="flex size-10 items-center justify-center rounded-2xl bg-secondary text-foreground">
                    <Workflow />
                  </div>
                  <div className="flex flex-col gap-1">
                    <p className="font-medium">Сквозной рабочий поток</p>
                    <p className="text-sm leading-6 text-muted-foreground">
                      От сигнала риска до принятого решения без переключения
                      между разными модулями.
                    </p>
                  </div>
                </CardContent>
              </Card>
              <Card size="sm">
                <CardContent className="flex flex-col gap-3 pt-1">
                  <div className="flex size-10 items-center justify-center rounded-2xl bg-secondary text-foreground">
                    <Network />
                  </div>
                  <div className="flex flex-col gap-1">
                    <p className="font-medium">Компании и связи</p>
                    <p className="text-sm leading-6 text-muted-foreground">
                      Профили поставщиков, история участия и сетевые связи в
                      одном поисковом контуре.
                    </p>
                  </div>
                </CardContent>
              </Card>
            </div>
          </div>

          <div className="flex flex-wrap items-center gap-4 text-xs text-muted-foreground">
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
        </section>

        <div className="flex items-center justify-center">
          <Card className="w-full max-w-md">
            <CardHeader className="gap-4">
              <div className="flex items-center justify-between gap-3">
                <Link
                  to="/"
                  className="inline-flex items-center gap-2 text-sm text-muted-foreground transition-colors hover:text-foreground"
                >
                  <ArrowLeft />
                  На главную
                </Link>
              </div>
              <div className="flex flex-col gap-2">
                <CardTitle className="text-2xl">Вход в систему</CardTitle>
                <CardDescription>
                  Введите учётные данные, чтобы перейти в рабочую часть
                  платформы.
                </CardDescription>
              </div>
            </CardHeader>
            <CardContent className="flex flex-col gap-6">
              <form
                onSubmit={handleSubmit(onSubmit)}
                className="flex flex-col gap-5"
              >
                <FieldGroup>
                  <Field data-invalid={errors.username ? true : undefined}>
                    <FieldLabel htmlFor="username">Логин</FieldLabel>
                    <FieldContent>
                      <InputGroup>
                        <InputGroupInput
                          id="username"
                          autoComplete="username"
                          placeholder="Введите логин"
                          autoFocus
                          aria-invalid={errors.username ? true : undefined}
                          {...register("username")}
                        />
                      </InputGroup>
                    </FieldContent>
                    <FieldError errors={[errors.username]} />
                  </Field>

                  <Field data-invalid={errors.password ? true : undefined}>
                    <FieldLabel htmlFor="password">Пароль</FieldLabel>
                    <FieldContent>
                      <InputGroup>
                        <InputGroupInput
                          id="password"
                          type={showPassword ? "text" : "password"}
                          autoComplete="current-password"
                          placeholder="••••••••"
                          aria-invalid={errors.password ? true : undefined}
                          {...register("password")}
                        />
                        <InputGroupAddon align="inline-end">
                          <InputGroupButton
                            type="button"
                            variant="ghost"
                            size="icon-xs"
                            aria-label={
                              showPassword ? "Скрыть пароль" : "Показать пароль"
                            }
                            onClick={() => setShowPassword((value) => !value)}
                          >
                            {showPassword ? <EyeOff /> : <Eye />}
                          </InputGroupButton>
                        </InputGroupAddon>
                      </InputGroup>
                    </FieldContent>
                    <FieldError errors={[errors.password]} />
                  </Field>
                </FieldGroup>

                <div className="flex flex-col gap-3">
                  <Button
                    type="submit"
                    className="w-full"
                    disabled={isSubmitting}
                  >
                    {isSubmitting ? "Вход..." : "Войти"}
                  </Button>
                  <Button asChild variant="outline" className="w-full">
                    <Link to="/">Вернуться на главную</Link>
                  </Button>
                </div>
              </form>

              <p className="text-center text-xs leading-6 text-muted-foreground">
                Если доступ не работает, обратитесь к администратору системы.
              </p>
            </CardContent>
          </Card>
        </div>
      </div>
    </main>
  );
}
