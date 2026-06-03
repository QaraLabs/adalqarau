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
import { getLocale } from "@/paraglide/runtime.js";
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

type TokenState = "active" | "invalid" | "missing";
type TokenSummary = {
  state: TokenState;
  ttl: number | null;
  subject: string | null;
  preview: string;
};

const copyByLocale = {
  ru: {
    devOnly: "Только для разработки",
    title: "Dev dashboard",
    description:
      "Проверка обработки refresh, logout и 401 на реальной auth-сессии.",
    privateSuccess: (count: number) =>
      `Приватный запрос прошёл. Задач в ответе: ${count}`,
    unknownError: "Неизвестная ошибка",
    privateError: (message: string) =>
      `Приватный запрос завершился ошибкой: ${message}`,
    tokensApplied: "Токены обновлены в текущей dev-сессии",
    baselineRestored: "Исходная сессия восстановлена",
    accessDescription:
      "Используется в Authorization header для приватных запросов.",
    refreshDescription:
      "Используется interceptor-ом для восстановления сессии после 401.",
    tokenControls: "Управление токенами",
    tokenControlsDescription:
      "Можно вручную изменить токены или намеренно их испортить.",
    applyTokens: "Применить токены",
    resetDraft: "Сбросить черновик",
    restoreBaseline: "Восстановить исходную сессию",
    corruptAccess: "Испортить access token",
    corruptRefresh: "Испортить refresh token",
    corruptBoth: "Испортить оба токена",
    flowTitle: "Проверка 401 flow",
    flowDescription:
      "Кнопка ниже отправляет приватный запрос через обычный transport.",
    scenarioAccess:
      "Сценарий 1: испортите только access token и запустите запрос. Interceptor должен сделать refresh и повторить запрос.",
    scenarioBoth:
      "Сценарий 2: испортите оба токена и запустите запрос. Сессия должна очиститься, после чего приложение уйдёт на `/login`.",
    running: "Выполняется...",
    runPrivate: "Запустить приватный запрос",
    subject: "Subject",
    preview: "Preview",
    state: {
      active: "active",
      invalid: "invalid",
      missing: "missing",
    },
  },
  en: {
    devOnly: "Development only",
    title: "Dev dashboard",
    description:
      "Checks refresh, logout, and 401 handling against the real auth session.",
    privateSuccess: (count: number) =>
      `Private request succeeded. Tasks in response: ${count}`,
    unknownError: "Unknown error",
    privateError: (message: string) => `Private request failed: ${message}`,
    tokensApplied: "Tokens updated in the current dev session",
    baselineRestored: "Original session restored",
    accessDescription: "Used in the Authorization header for private requests.",
    refreshDescription:
      "Used by the interceptor to restore the session after a 401.",
    tokenControls: "Token controls",
    tokenControlsDescription:
      "You can manually edit tokens or intentionally corrupt them.",
    applyTokens: "Apply tokens",
    resetDraft: "Reset draft",
    restoreBaseline: "Restore original session",
    corruptAccess: "Corrupt access token",
    corruptRefresh: "Corrupt refresh token",
    corruptBoth: "Corrupt both tokens",
    flowTitle: "401 flow check",
    flowDescription:
      "The button below sends a private request through the standard transport.",
    scenarioAccess:
      "Scenario 1: corrupt only the access token and run the request. The interceptor should refresh and retry the request.",
    scenarioBoth:
      "Scenario 2: corrupt both tokens and run the request. The session should be cleared and the app should navigate to `/login`.",
    running: "Running...",
    runPrivate: "Run private request",
    subject: "Subject",
    preview: "Preview",
    state: {
      active: "active",
      invalid: "invalid",
      missing: "missing",
    },
  },
  kk: {
    devOnly: "Тек әзірлеу үшін",
    title: "Dev dashboard",
    description:
      "Нақты auth-сессияда refresh, logout және 401 өңделуін тексеру.",
    privateSuccess: (count: number) =>
      `Жеке сұрау сәтті өтті. Жауаптағы тапсырмалар: ${count}`,
    unknownError: "Белгісіз қате",
    privateError: (message: string) =>
      `Жеке сұрау қатемен аяқталды: ${message}`,
    tokensApplied: "Токендер ағымдағы dev-сессияда жаңартылды",
    baselineRestored: "Бастапқы сессия қалпына келтірілді",
    accessDescription:
      "Жеке сұраулар үшін Authorization header ішінде қолданылады.",
    refreshDescription:
      "401-ден кейін сессияны қалпына келтіру үшін interceptor қолданады.",
    tokenControls: "Токендерді басқару",
    tokenControlsDescription:
      "Токендерді қолмен өзгертуге немесе әдейі бұзуға болады.",
    applyTokens: "Токендерді қолдану",
    resetDraft: "Черновикті тастау",
    restoreBaseline: "Бастапқы сессияны қалпына келтіру",
    corruptAccess: "Access token бұзу",
    corruptRefresh: "Refresh token бұзу",
    corruptBoth: "Екі токенді де бұзу",
    flowTitle: "401 flow тексеруі",
    flowDescription:
      "Төмендегі батырма стандартты transport арқылы жеке сұрау жібереді.",
    scenarioAccess:
      "Сценарий 1: тек access token бұзып, сұрауды іске қосыңыз. Interceptor refresh жасап, сұрауды қайталауы керек.",
    scenarioBoth:
      "Сценарий 2: екі токенді де бұзып, сұрауды іске қосыңыз. Сессия тазартылып, қолданба `/login` бетіне өтуі керек.",
    running: "Орындалуда...",
    runPrivate: "Жеке сұрауды іске қосу",
    subject: "Subject",
    preview: "Preview",
    state: {
      active: "active",
      invalid: "invalid",
      missing: "missing",
    },
  },
};

function corruptToken(token: string | null) {
  if (!token) return null;
  return `${token}.dev-corrupt`;
}

function summarizeToken(token: string | null): TokenSummary {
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
  const locale = getLocale();
  const copy = copyByLocale[locale];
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
      toast.success(copy.privateSuccess(response.tasks?.length ?? 0));
    },
    onError: (error) => {
      const message =
        error instanceof ConnectError
          ? `${error.code}: ${error.rawMessage || error.message}`
          : error instanceof Error
            ? error.message
            : copy.unknownError;
      toast.error(copy.privateError(message));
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
    toast.success(copy.tokensApplied);
  }

  function resetDrafts() {
    syncDraftsFromSession();
  }

  function restoreBaseline() {
    setAuthSession(baselineRef.current);
    syncDraftsFromSession();
    toast.success(copy.baselineRestored);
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
    <div className="space-y-6">
      <div className="space-y-2">
        <Badge variant="outline" className="gap-1.5">
          <Bug className="size-3.5" />
          {copy.devOnly}
        </Badge>
        <div>
          <h1 className="text-2xl font-semibold">{copy.title}</h1>
          <p className="text-sm text-muted-foreground">{copy.description}</p>
        </div>
      </div>

      <div className="grid gap-4 lg:grid-cols-2">
        <TokenCard
          title="Access token"
          description={copy.accessDescription}
          summary={currentAccess}
          copy={copy}
        />
        <TokenCard
          title="Refresh token"
          description={copy.refreshDescription}
          summary={currentRefresh}
          copy={copy}
        />
      </div>

      <Card>
        <CardHeader>
          <CardTitle className="flex items-center gap-2 text-base">
            <KeyRound className="size-4" />
            {copy.tokenControls}
          </CardTitle>
          <CardDescription>{copy.tokenControlsDescription}</CardDescription>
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
            <Button onClick={applyDrafts}>{copy.applyTokens}</Button>
            <Button variant="outline" onClick={resetDrafts}>
              {copy.resetDraft}
            </Button>
            <Button variant="secondary" onClick={restoreBaseline}>
              {copy.restoreBaseline}
            </Button>
          </div>

          <Separator />

          <div className="flex flex-wrap gap-2">
            <Button variant="outline" onClick={() => mutateTokens("access")}>
              {copy.corruptAccess}
            </Button>
            <Button variant="outline" onClick={() => mutateTokens("refresh")}>
              {copy.corruptRefresh}
            </Button>
            <Button variant="destructive" onClick={() => mutateTokens("both")}>
              {copy.corruptBoth}
            </Button>
          </div>
        </CardContent>
      </Card>

      <Card>
        <CardHeader>
          <CardTitle className="flex items-center gap-2 text-base">
            <ShieldAlert className="size-4" />
            {copy.flowTitle}
          </CardTitle>
          <CardDescription>{copy.flowDescription}</CardDescription>
        </CardHeader>
        <CardContent className="space-y-4">
          <div className="rounded-lg border bg-muted/30 p-4 text-sm text-muted-foreground">
            <p>{copy.scenarioAccess}</p>
            <p className="mt-2">{copy.scenarioBoth}</p>
          </div>

          <div className="flex flex-wrap items-center gap-2">
            <Button
              onClick={() => privateProbe.mutate()}
              disabled={privateProbe.isPending}
            >
              {privateProbe.isPending ? (
                <>
                  <RefreshCw className="mr-2 size-4 animate-spin" />
                  {copy.running}
                </>
              ) : (
                copy.runPrivate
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
  copy,
}: {
  title: string;
  description: string;
  summary: ReturnType<typeof summarizeToken>;
  copy: (typeof copyByLocale)["ru"];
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
            {copy.state[summary.state]}
          </Badge>
          {summary.ttl !== null ? (
            <span className="text-muted-foreground">TTL: {summary.ttl}s</span>
          ) : null}
        </div>

        <div className="space-y-1">
          <p className="text-xs text-muted-foreground uppercase">
            {copy.subject}
          </p>
          <p className="font-mono text-xs">{summary.subject ?? "—"}</p>
        </div>

        <div className="space-y-1">
          <p className="text-xs text-muted-foreground uppercase">
            {copy.preview}
          </p>
          <p className="font-mono text-xs break-all">{summary.preview}</p>
        </div>
      </CardContent>
    </Card>
  );
}
