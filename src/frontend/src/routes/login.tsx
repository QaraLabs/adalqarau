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
import { LanguageSwitcher } from "@/components/language-switcher";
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
import { m } from "@/paraglide/messages.js";
import { useLogin } from "@/shared/api/auth";
import { getErrorMessage } from "@/shared/api/errors";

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
  const loginMutation = useLogin();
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
      const res = await loginMutation.mutateAsync({
        username: data.username,
        password: data.password,
      });
      if (res.user) {
        login(res.accessToken, res.refreshToken, res.user);
      }
      await router.invalidate();
      void router.navigate({ to: "/home" });
    } catch (error) {
      toast.error(getErrorMessage(error, m.login_error()));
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
                  {m.app_short_description()}
                </p>
              </div>
            </Link>
            <div className="flex items-center gap-2">
              <ThemeToggle />
              <LanguageSwitcher />
            </div>
          </div>

          <div className="flex max-w-2xl flex-col gap-6">
            <div className="flex flex-col gap-4">
              <p className="text-xs font-medium tracking-[0.18em] text-muted-foreground uppercase">
                {m.login_eyebrow()}
              </p>
              <h1 className="font-display text-4xl font-semibold tracking-tight text-balance sm:text-5xl">
                {m.login_hero_title()}
              </h1>
              <p className="max-w-xl text-base leading-8 text-muted-foreground">
                {m.login_hero_description()}
              </p>
            </div>

            <div className="grid gap-4 sm:grid-cols-2">
              <Card size="sm">
                <CardContent className="flex flex-col gap-3 pt-1">
                  <div className="flex size-10 items-center justify-center rounded-2xl bg-secondary text-foreground">
                    <Workflow />
                  </div>
                  <div className="flex flex-col gap-1">
                    <p className="font-medium">{m.login_flow_title()}</p>
                    <p className="text-sm leading-6 text-muted-foreground">
                      {m.login_flow_description()}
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
                    <p className="font-medium">{m.login_network_title()}</p>
                    <p className="text-sm leading-6 text-muted-foreground">
                      {m.login_network_description()}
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
              {m.common_bot()}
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
                  {m.common_back_home()}
                </Link>
              </div>
              <div className="flex flex-col gap-2">
                <CardTitle className="text-2xl">
                  {m.login_card_title()}
                </CardTitle>
                <CardDescription>{m.login_card_description()}</CardDescription>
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
                        value.trim() ? undefined : m.login_username_required(),
                    }}
                  >
                    {(field) => {
                      const invalid =
                        field.state.meta.isTouched &&
                        field.state.meta.errors.length > 0;

                      return (
                        <Field data-invalid={invalid ? true : undefined}>
                          <FieldLabel htmlFor={field.name}>
                            {m.login_username()}
                          </FieldLabel>
                          <FieldContent>
                            <InputGroup>
                              <InputGroupInput
                                id={field.name}
                                name={field.name}
                                value={field.state.value}
                                autoComplete="username"
                                placeholder={m.login_username_placeholder()}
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
                        value ? undefined : m.login_password_required(),
                    }}
                  >
                    {(field) => {
                      const invalid =
                        field.state.meta.isTouched &&
                        field.state.meta.errors.length > 0;

                      return (
                        <Field data-invalid={invalid ? true : undefined}>
                          <FieldLabel htmlFor={field.name}>
                            {m.login_password()}
                          </FieldLabel>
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
                                      ? m.login_hide_password()
                                      : m.login_show_password()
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
                        {isSubmitting ? m.login_submitting() : m.login_submit()}
                      </Button>
                    )}
                  </form.Subscribe>
                  <Button asChild variant="outline" className="w-full">
                    <Link to="/">{m.login_back_home_button()}</Link>
                  </Button>
                </div>
              </form>

              <p className="text-center text-xs leading-6 text-muted-foreground">
                {m.login_access_help()}
              </p>
            </CardContent>
          </Card>
        </div>
      </div>
    </main>
  );
}
