import { useForm } from "@tanstack/react-form";
import { createFileRoute, useRouter } from "@tanstack/react-router";
import { Languages, LogOut, Shield, User } from "lucide-react";
import { useEffect, useMemo, useState } from "react";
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
import { Checkbox } from "@/components/ui/checkbox";
import { FieldError } from "@/components/ui/field";
import { Input } from "@/components/ui/input";
import { Separator } from "@/components/ui/separator";
import { useUpdateUserRegions } from "@/lib/api/auth";
import { useConnectTelegram } from "@/lib/api/telegram";
import { useAuth } from "@/lib/auth-context";
import {
  CONCRETE_REGIONS,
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
  const { user, logout } = useAuth();
  const router = useRouter();
  const roleLabels = useRoleLabels();
  const regionLabels = useRegionLabels();

  const displayName = getUserDisplayName(user);
  const initials = getUserInitials(user);
  const concreteRegions = CONCRETE_REGIONS;
  const effectiveUserRegions = useMemo(
    () => getEffectiveUserRegions(user?.regions),
    [user?.regions],
  );
  const [selectedRegions, setSelectedRegions] =
    useState<number[]>(effectiveUserRegions);

  useEffect(() => {
    setSelectedRegions(effectiveUserRegions);
  }, [effectiveUserRegions]);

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
  const regionsMutation = useUpdateUserRegions();

  const savedRegions = useMemo(
    () => [...effectiveUserRegions].sort((a, b) => a - b),
    [effectiveUserRegions],
  );
  const sortedSelectedRegions = useMemo(
    () => [...selectedRegions].sort((a, b) => a - b),
    [selectedRegions],
  );
  const selectedRegionSet = useMemo(
    () => new Set(selectedRegions),
    [selectedRegions],
  );
  const hasRegionChanges =
    JSON.stringify(savedRegions) !== JSON.stringify(sortedSelectedRegions);
  const allRegionsSelected = concreteRegions.every((region) =>
    selectedRegionSet.has(region),
  );

  function toggleRegion(region: number, checked: boolean) {
    setSelectedRegions((current) => {
      if (checked) return Array.from(new Set([...current, region]));
      return current.filter((item) => item !== region);
    });
  }

  function handleSaveRegions() {
    if (!user?.username) return;
    regionsMutation.mutate({
      username: user.username,
      regions: sortedSelectedRegions,
    });
  }

  function handleLogout() {
    logout();
    void router.invalidate().then(() => router.navigate({ to: "/login" }));
  }

  return (
    <div className="mx-auto flex w-full max-w-3xl flex-col gap-6 pb-6">
      <Card>
        <CardHeader className="pb-4">
          <CardTitle className="flex items-center gap-2 text-base">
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
                    <Badge key={r} variant="secondary" className="text-xs">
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
                    <Badge key={r} variant="outline" className="text-xs">
                      {regionLabels[r] ?? String(r)}
                    </Badge>
                  ))
                ) : (
                  <span className="text-sm text-muted-foreground">—</span>
                )}
              </div>
            </div>
          </div>
        </CardContent>
      </Card>

      <Card>
        <CardHeader className="pb-4">
          <CardTitle className="flex items-center gap-2 text-base">
            <Shield data-icon="inline-start" />
            {m.account_regions()}
          </CardTitle>
          <CardDescription>{m.account_regions_description()}</CardDescription>
        </CardHeader>
        <CardContent className="space-y-4">
          <label className="flex cursor-pointer items-center gap-2 text-sm">
            <Checkbox
              checked={allRegionsSelected}
              onCheckedChange={(checked) =>
                setSelectedRegions(checked ? [...concreteRegions] : [])
              }
            />
            <span>{m.account_regions_all()}</span>
          </label>
          <div className="grid max-h-64 grid-cols-1 gap-2 overflow-y-auto rounded-lg border p-3 sm:grid-cols-2">
            {concreteRegions.map((region) => (
              <label
                key={region}
                className="flex cursor-pointer items-center gap-2 text-sm"
              >
                <Checkbox
                  checked={selectedRegions.includes(region)}
                  onCheckedChange={(checked) =>
                    toggleRegion(region, checked === true)
                  }
                />
                <span>{regionLabels[region] ?? String(region)}</span>
              </label>
            ))}
          </div>
          <Button
            type="button"
            disabled={!hasRegionChanges || regionsMutation.isPending}
            onClick={handleSaveRegions}
          >
            {regionsMutation.isPending ? m.common_saving() : m.common_save()}
          </Button>
        </CardContent>
      </Card>

      <Card>
        <CardHeader className="pb-4">
          <CardTitle className="flex items-center gap-2 text-base">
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
          <CardTitle className="flex items-center gap-2 text-base">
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
    </div>
  );
}
