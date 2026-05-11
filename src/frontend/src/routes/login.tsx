import { useForm } from "@tanstack/react-form";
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
import { toast } from "sonner";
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

type FormValues = {
  username: string;
  password: string;
};

function LoginPage() {
  const router = useRouter();
  const { login } = useAuth();
  const [showPassword, setShowPassword] = useState(false);
  const form = useForm({
    defaultValues: {
      username: "",
      password: "",
    } satisfies FormValues,
    onSubmit: async ({ value }) => {
      await onSubmit(value);
    },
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
                onSubmit={(event) => {
                  event.preventDefault();
                  event.stopPropagation();
                  void form.handleSubmit();
                }}
                className="flex flex-col gap-5"
              >
                <FieldGroup>
                  <form.Field
                    name="username"
                    validators={{
                      onSubmit: ({ value }) =>
                        value.trim() ? undefined : "Введите логин",
                    }}
                  >
                    {(field) => {
                      const invalid =
                        field.state.meta.isTouched &&
                        field.state.meta.errors.length > 0;

                      return (
                        <Field data-invalid={invalid ? true : undefined}>
                          <FieldLabel htmlFor={field.name}>Логин</FieldLabel>
                          <FieldContent>
                            <InputGroup>
                              <InputGroupInput
                                id={field.name}
                                name={field.name}
                                value={field.state.value}
                                autoComplete="username"
                                placeholder="Введите логин"
                                autoFocus
                                aria-invalid={invalid ? true : undefined}
                                onBlur={field.handleBlur}
                                onChange={(event) =>
                                  field.handleChange(event.target.value)
                                }
                              />
                            </InputGroup>
                          </FieldContent>
                          <FieldError
                            errors={field.state.meta.errors.map((error) => ({
                              message: String(error),
                            }))}
                          />
                        </Field>
                      );
                    }}
                  </form.Field>

                  <form.Field
                    name="password"
                    validators={{
                      onSubmit: ({ value }) =>
                        value ? undefined : "Введите пароль",
                    }}
                  >
                    {(field) => {
                      const invalid =
                        field.state.meta.isTouched &&
                        field.state.meta.errors.length > 0;

                      return (
                        <Field data-invalid={invalid ? true : undefined}>
                          <FieldLabel htmlFor={field.name}>Пароль</FieldLabel>
                          <FieldContent>
                            <InputGroup>
                              <InputGroupInput
                                id={field.name}
                                name={field.name}
                                value={field.state.value}
                                type={showPassword ? "text" : "password"}
                                autoComplete="current-password"
                                placeholder="••••••••"
                                aria-invalid={invalid ? true : undefined}
                                onBlur={field.handleBlur}
                                onChange={(event) =>
                                  field.handleChange(event.target.value)
                                }
                              />
                              <InputGroupAddon align="inline-end">
                                <InputGroupButton
                                  type="button"
                                  variant="ghost"
                                  size="icon-xs"
                                  aria-label={
                                    showPassword
                                      ? "Скрыть пароль"
                                      : "Показать пароль"
                                  }
                                  onClick={() =>
                                    setShowPassword((value) => !value)
                                  }
                                >
                                  {showPassword ? <EyeOff /> : <Eye />}
                                </InputGroupButton>
                              </InputGroupAddon>
                            </InputGroup>
                          </FieldContent>
                          <FieldError
                            errors={field.state.meta.errors.map((error) => ({
                              message: String(error),
                            }))}
                          />
                        </Field>
                      );
                    }}
                  </form.Field>
                </FieldGroup>

                <div className="flex flex-col gap-3">
                  <form.Subscribe selector={(state) => state.isSubmitting}>
                    {(isSubmitting) => (
                      <Button
                        type="submit"
                        className="w-full"
                        disabled={isSubmitting}
                      >
                        {isSubmitting ? "Вход..." : "Войти"}
                      </Button>
                    )}
                  </form.Subscribe>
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
