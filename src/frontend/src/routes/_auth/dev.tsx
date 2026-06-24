import { ConnectError } from "@connectrpc/connect";
import { createFileRoute, redirect } from "@tanstack/react-router";
import { Bug, CheckCircle2, ShieldAlert } from "lucide-react";
import { useState } from "react";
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
import { Separator } from "@/components/ui/separator";
import { useMyTasksProbe } from "@/lib/api/home";
import { useAuth } from "@/lib/auth-context";
import { getLocale } from "@/paraglide/runtime.js";

export const Route = createFileRoute("/_auth/dev")({
  beforeLoad: () => {
    if (!import.meta.env.DEV) {
      throw redirect({ to: "/home" });
    }
  },
  component: DevDashboardPage,
});

const copyByLocale = {
  ru: {
    devOnly: "Только для разработки",
    title: "Dev dashboard",
    description: "Проверка приватного запроса через Authula cookie.",
    privateSuccess: (count: number) =>
      `Приватный запрос прошёл. Задач в ответе: ${count}`,
    unknownError: "Неизвестная ошибка",
    privateError: (message: string) =>
      `Приватный запрос завершился ошибкой: ${message}`,
    flowTitle: "Проверка cookie auth",
    flowDescription:
      "Кнопка ниже отправляет приватный запрос через обычный transport.",
    running: "Выполняется...",
    runPrivate: "Запустить приватный запрос",
    currentUser: "Текущий пользователь",
  },
  en: {
    devOnly: "Development only",
    title: "Dev dashboard",
    description: "Checks a private request through the Authula cookie.",
    privateSuccess: (count: number) =>
      `Private request succeeded. Tasks in response: ${count}`,
    unknownError: "Unknown error",
    privateError: (message: string) => `Private request failed: ${message}`,
    flowTitle: "Cookie auth check",
    flowDescription:
      "The button below sends a private request through the standard transport.",
    running: "Running...",
    runPrivate: "Run private request",
    currentUser: "Current user",
  },
  kk: {
    devOnly: "Тек әзірлеу үшін",
    title: "Dev dashboard",
    description: "Authula cookie арқылы жеке сұрауды тексеру.",
    privateSuccess: (count: number) =>
      `Жеке сұрау сәтті өтті. Жауаптағы тапсырмалар: ${count}`,
    unknownError: "Белгісіз қате",
    privateError: (message: string) =>
      `Жеке сұрау қатемен аяқталды: ${message}`,
    flowTitle: "Cookie auth тексеруі",
    flowDescription:
      "Төмендегі батырма стандартты transport арқылы жеке сұрау жібереді.",
    running: "Орындалуда...",
    runPrivate: "Жеке сұрауды іске қосу",
    currentUser: "Ағымдағы пайдаланушы",
  },
};

function DevDashboardPage() {
  const locale = getLocale();
  const copy = copyByLocale[locale];
  const { user } = useAuth();
  const myTasksProbe = useMyTasksProbe();
  const [lastResult, setLastResult] = useState<string | null>(null);

  async function runPrivateProbe() {
    setLastResult(null);
    try {
      const response = await myTasksProbe.mutateAsync(5);
      const message = copy.privateSuccess(response.tasks.length);
      setLastResult(message);
      toast.success(message);
    } catch (error) {
      const message =
        error instanceof ConnectError
          ? error.message
          : error instanceof Error
            ? error.message
            : copy.unknownError;
      const fullMessage = copy.privateError(message);
      setLastResult(fullMessage);
      toast.error(fullMessage);
    }
  }

  return (
    <div className="mx-auto flex w-full max-w-4xl flex-col gap-4">
      <div className="flex items-center gap-2">
        <Badge variant="secondary" className="gap-1">
          <Bug className="h-3.5 w-3.5" />
          {copy.devOnly}
        </Badge>
      </div>

      <Card>
        <CardHeader>
          <CardTitle className="flex items-center gap-2">
            <ShieldAlert className="h-5 w-5" />
            {copy.title}
          </CardTitle>
          <CardDescription>{copy.description}</CardDescription>
        </CardHeader>
        <CardContent className="space-y-4">
          <div>
            <p className="text-xs text-muted-foreground">{copy.currentUser}</p>
            <p className="text-sm font-medium">
              {user?.name || user?.username || "-"}
            </p>
          </div>

          <Separator />

          <div className="space-y-2">
            <h2 className="text-sm font-medium">{copy.flowTitle}</h2>
            <p className="text-sm text-muted-foreground">
              {copy.flowDescription}
            </p>
            <Button onClick={runPrivateProbe} disabled={myTasksProbe.isPending}>
              {myTasksProbe.isPending ? copy.running : copy.runPrivate}
            </Button>
          </div>

          {lastResult ? (
            <div className="flex items-center gap-2 rounded-md border bg-muted/40 px-3 py-2 text-sm">
              <CheckCircle2 className="h-4 w-4 text-emerald-600" />
              <span>{lastResult}</span>
            </div>
          ) : null}
        </CardContent>
      </Card>
    </div>
  );
}
