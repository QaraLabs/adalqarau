import { ConnectError, createClient } from "@connectrpc/connect";
import { useMutation } from "@tanstack/react-query";
import { createFileRoute, redirect } from "@tanstack/react-router";
import {
  AlertTriangle,
  Bug,
  CheckCircle2,
  KeyRound,
  RefreshCw,
  ShieldAlert,
} from "lucide-react";
import { useRef, useState } from "react";
import { toast } from "sonner";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import { Label } from "@/components/ui/label";
import { Separator } from "@/components/ui/separator";
import { Textarea } from "@/components/ui/textarea";
import { HomeService } from "@/gen/home/v1/home_pb";
import { decodeJwt, getJwtTtl } from "@/lib/auth";
import {
  authSession,
  setAuthSession,
  updateAuthSession,
  useAuth,
} from "@/lib/auth-context";
import { cn } from "@/lib/utils";
import { transport } from "@/shared/api/transport";

export const Route = createFileRoute("/_auth/dev")({
  beforeLoad: () => {
    if (!import.meta.env.DEV) {
      throw redirect({ to: "/home" });
    }
  },
  component: DevDashboardPage,
});

const homeClient = createClient(HomeService, transport);

function corruptToken(token: string | null) {
  if (!token) return null;
  return `${token}.dev-corrupt`;
}

function summarizeToken(token: string | null) {
  if (!token) {
    return {
      state: "missing",
      ttl: null,
      subject: null,
      preview: "—",
    };
  }

  const ttl = getJwtTtl(token);
  const { sub } = decodeJwt(token);

  return {
    state: ttl > 0 ? "active" : "invalid",
    ttl,
    subject: sub ?? null,
    preview:
      token.length > 24 ? `${token.slice(0, 12)}...${token.slice(-12)}` : token,
  };
}

function DevDashboardPage() {
  const { user, accessToken, refreshToken } = useAuth();
  const baselineRef = useRef({
    accessToken,
    refreshToken,
    user,
  });

  const [draftAccessToken, setDraftAccessToken] = useState(accessToken ?? "");
  const [draftRefreshToken, setDraftRefreshToken] = useState(
    refreshToken ?? "",
  );

  const privateProbe = useMutation({
    mutationFn: async () => {
      const response = await homeClient.getMyTasks({ limit: 1 });
      return response;
    },
    onSuccess: (response) => {
      syncDraftsFromSession();
      toast.success(
        `Приватный запрос прошёл. Задач в ответе: ${response.tasks?.length ?? 0}`,
      );
    },
    onError: (error) => {
      const message =
        error instanceof ConnectError
          ? `${error.code}: ${error.rawMessage || error.message}`
          : error instanceof Error
            ? error.message
            : "Неизвестная ошибка";
      toast.error(`Приватный запрос завершился ошибкой: ${message}`);
    },
  });

  const currentAccess = summarizeToken(accessToken);
  const currentRefresh = summarizeToken(refreshToken);

  function syncDraftsFromSession() {
    setDraftAccessToken(authSession.accessToken ?? "");
    setDraftRefreshToken(authSession.refreshToken ?? "");
  }

  function applyDrafts() {
    setAuthSession({
      accessToken: draftAccessToken.trim() || null,
      refreshToken: draftRefreshToken.trim() || null,
      user,
    });
    toast.success("Токены обновлены в текущей dev-сессии");
  }

  function resetDrafts() {
    syncDraftsFromSession();
  }

  function restoreBaseline() {
    setAuthSession(baselineRef.current);
    syncDraftsFromSession();
    toast.success("Исходная сессия восстановлена");
  }

  function mutateTokens(mode: "access" | "refresh" | "both") {
    updateAuthSession((session) => ({
      ...session,
      accessToken:
        mode === "access" || mode === "both"
          ? corruptToken(session.accessToken)
          : session.accessToken,
      refreshToken:
        mode === "refresh" || mode === "both"
          ? corruptToken(session.refreshToken)
          : session.refreshToken,
    }));
    syncDraftsFromSession();
  }

  return (
    <div className="space-y-6 p-6">
      <div className="space-y-2">
        <Badge variant="outline" className="gap-1.5">
          <Bug className="size-3.5" />
          Development only
        </Badge>
        <div>
          <h1 className="text-2xl font-semibold">Dev dashboard</h1>
          <p className="text-sm text-muted-foreground">
            Проверка обработки refresh, logout и 401 на реальной auth-сессии.
          </p>
        </div>
      </div>

      <div className="grid gap-4 lg:grid-cols-2">
        <TokenCard
          title="Access token"
          description="Используется в Authorization header для приватных запросов."
          summary={currentAccess}
        />
        <TokenCard
          title="Refresh token"
          description="Используется interceptor-ом для восстановления сессии после 401."
          summary={currentRefresh}
        />
      </div>

      <Card>
        <CardHeader>
          <CardTitle className="flex items-center gap-2 text-base">
            <KeyRound className="size-4" />
            Управление токенами
          </CardTitle>
          <CardDescription>
            Можно вручную изменить токены или намеренно их испортить.
          </CardDescription>
        </CardHeader>
        <CardContent className="space-y-4">
          <div className="grid gap-4 lg:grid-cols-2">
            <div className="space-y-2">
              <Label htmlFor="dev-access-token">Access token</Label>
              <Textarea
                id="dev-access-token"
                value={draftAccessToken}
                onChange={(event) => setDraftAccessToken(event.target.value)}
                className="min-h-40 font-mono text-xs"
              />
            </div>
            <div className="space-y-2">
              <Label htmlFor="dev-refresh-token">Refresh token</Label>
              <Textarea
                id="dev-refresh-token"
                value={draftRefreshToken}
                onChange={(event) => setDraftRefreshToken(event.target.value)}
                className="min-h-40 font-mono text-xs"
              />
            </div>
          </div>

          <div className="flex flex-wrap gap-2">
            <Button onClick={applyDrafts}>Применить токены</Button>
            <Button variant="outline" onClick={resetDrafts}>
              Сбросить черновик
            </Button>
            <Button variant="secondary" onClick={restoreBaseline}>
              Восстановить исходную сессию
            </Button>
          </div>

          <Separator />

          <div className="flex flex-wrap gap-2">
            <Button variant="outline" onClick={() => mutateTokens("access")}>
              Испортить access token
            </Button>
            <Button variant="outline" onClick={() => mutateTokens("refresh")}>
              Испортить refresh token
            </Button>
            <Button variant="destructive" onClick={() => mutateTokens("both")}>
              Испортить оба токена
            </Button>
          </div>
        </CardContent>
      </Card>

      <Card>
        <CardHeader>
          <CardTitle className="flex items-center gap-2 text-base">
            <ShieldAlert className="size-4" />
            Проверка 401 flow
          </CardTitle>
          <CardDescription>
            Кнопка ниже отправляет приватный запрос через обычный transport.
          </CardDescription>
        </CardHeader>
        <CardContent className="space-y-4">
          <div className="rounded-lg border bg-muted/30 p-4 text-sm text-muted-foreground">
            <p>
              Сценарий 1: испортите только access token и запустите запрос.
              Interceptor должен сделать refresh и повторить запрос.
            </p>
            <p className="mt-2">
              Сценарий 2: испортите оба токена и запустите запрос. Сессия должна
              очиститься, после чего приложение уйдёт на `/login`.
            </p>
          </div>

          <div className="flex flex-wrap items-center gap-2">
            <Button
              onClick={() => privateProbe.mutate()}
              disabled={privateProbe.isPending}
            >
              {privateProbe.isPending ? (
                <>
                  <RefreshCw className="mr-2 size-4 animate-spin" />
                  Выполняется...
                </>
              ) : (
                "Запустить приватный запрос"
              )}
            </Button>
            <Badge variant="secondary">
              endpoint: `HomeService.GetMyTasks(limit: 1)`
            </Badge>
          </div>
        </CardContent>
      </Card>
    </div>
  );
}

function TokenCard({
  title,
  description,
  summary,
}: {
  title: string;
  description: string;
  summary: ReturnType<typeof summarizeToken>;
}) {
  return (
    <Card>
      <CardHeader>
        <CardTitle className="text-base">{title}</CardTitle>
        <CardDescription>{description}</CardDescription>
      </CardHeader>
      <CardContent className="space-y-3 text-sm">
        <div className="flex items-center gap-2">
          <Badge
            variant="outline"
            className={cn(
              summary.state === "active" &&
                "border-emerald-500/40 bg-emerald-500/10 text-emerald-700 dark:text-emerald-300",
              summary.state === "invalid" &&
                "border-amber-500/40 bg-amber-500/10 text-amber-700 dark:text-amber-300",
              summary.state === "missing" &&
                "border-muted-foreground/30 text-muted-foreground",
            )}
          >
            {summary.state === "active" ? (
              <CheckCircle2 className="mr-1 size-3.5" />
            ) : (
              <AlertTriangle className="mr-1 size-3.5" />
            )}
            {summary.state}
          </Badge>
          {summary.ttl !== null ? (
            <span className="text-muted-foreground">TTL: {summary.ttl}s</span>
          ) : null}
        </div>

        <div className="space-y-1">
          <p className="text-xs text-muted-foreground uppercase">Subject</p>
          <p className="font-mono text-xs">{summary.subject ?? "—"}</p>
        </div>

        <div className="space-y-1">
          <p className="text-xs text-muted-foreground uppercase">Preview</p>
          <p className="font-mono text-xs break-all">{summary.preview}</p>
        </div>
      </CardContent>
    </Card>
  );
}
