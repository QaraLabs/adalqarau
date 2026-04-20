import { createFileRoute, Link } from "@tanstack/react-router";
import {
  ArrowRight,
  CheckCheck,
  Clock3,
  Scale,
  Sparkles,
  TrendingUp,
} from "lucide-react";
import { Badge } from "@/components/ui/badge";
import {
  Card,
  CardAction,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import { Skeleton } from "@/components/ui/skeleton";
import { useAuth } from "@/lib/auth-context";
import { INDICATOR_LABELS } from "@/lib/bindings";
import { formatTimestamp } from "@/lib/formatters";
import {
  useMyActivity,
  useMyTasks,
  useRecentDecisions,
} from "@/shared/api/home";

type IndicatorPath =
  | "/indicators/contract-sum-increase"
  | "/indicators/contract-fragmentation"
  | "/indicators/super-dumping"
  | "/indicators/minimal-dumping"
  | "/indicators/accelerated-payments"
  | "/indicators/anomalous-prices"
  | "/indicators/partnership-intensity"
  | "/indicators/joint-bidders"
  | "/indicators/company-search";

const INDICATOR_PATHS: Record<string, IndicatorPath> = {
  contract_sum_increase: "/indicators/contract-sum-increase",
  contract_fragmentation: "/indicators/contract-fragmentation",
  super_dumping: "/indicators/super-dumping",
  minimal_dumping: "/indicators/minimal-dumping",
  accelerated_payments: "/indicators/accelerated-payments",
  anomalous_prices: "/indicators/anomalous-prices",
  partnership_intensity: "/indicators/partnership-intensity",
  joint_bidders: "/indicators/joint-bidders",
  company_search: "/indicators/company-search",
};

export const Route = createFileRoute("/_auth/home")({
  component: HomePage,
});

function HomePage() {
  const user = useAuth().user;

  const { data: tasksData, isLoading: tasksLoading } = useMyTasks(10);
  const { data: activityData, isLoading: activityLoading } = useMyActivity(20);
  const { data: decisionsData, isLoading: decisionsLoading } =
    useRecentDecisions(10);

  const hour = new Date().getHours();
  const greeting =
    hour < 12 ? "Доброе утро" : hour < 18 ? "Добрый день" : "Добрый вечер";

  const summaryCards = [
    {
      label: "Задачи в работе",
      value: tasksLoading ? "—" : String(tasksData?.tasks.length ?? 0),
      description: "Активные сигналы, закреплённые за вами.",
      icon: Clock3,
    },
    {
      label: "Последние действия",
      value: activityLoading ? "—" : String(activityData?.items.length ?? 0),
      description: "История недавних решений и статусов.",
      icon: TrendingUp,
    },
    {
      label: "Командные решения",
      value: decisionsLoading ? "—" : String(decisionsData?.items.length ?? 0),
      description: "Резолюции по индикаторам за последнее время.",
      icon: CheckCheck,
    },
  ] as const;

  return (
    <div className="flex flex-col gap-4 pb-6">
      <section className="grid gap-4 md:grid-cols-3">
        {summaryCards.map((item) => (
          <Card key={item.label} size="sm">
            <CardContent className="flex items-start justify-between gap-4 pt-1">
              <div className="min-w-0 flex-1 flex-col gap-2">
                <p className="text-sm text-muted-foreground">{item.label}</p>
                <p className="text-3xl font-semibold tracking-tight">
                  {item.value}
                </p>
                <p className="text-sm text-muted-foreground">
                  {item.description}
                </p>
              </div>
              <div className="flex size-10 shrink-0 items-center justify-center rounded-lg bg-secondary text-foreground">
                <item.icon className="size-5 shrink-0" />
              </div>
            </CardContent>
          </Card>
        ))}
      </section>

      <section className="grid gap-4 xl:grid-cols-[minmax(0,1.12fr)_minmax(340px,0.88fr)]">
        <Card className="min-h-[240px]">
          <CardHeader className="gap-3">
            <Badge variant="outline" className="w-fit rounded-full px-3 py-1">
              <Sparkles data-icon="inline-start" />
              Сегодня в работе
            </Badge>
            <div className="flex flex-col gap-2">
              <CardTitle className="text-3xl">
                {greeting}, {user?.name?.split(" ")[0] ?? user?.username}
              </CardTitle>
              <CardDescription>
                Сводка по закреплённым сигналам, недавней активности и командным
                решениям.
              </CardDescription>
            </div>
          </CardHeader>
          <CardContent className="flex flex-col gap-4">
            <div className="flex flex-wrap gap-3">
              <Badge variant="secondary" className="rounded-full px-3 py-1">
                <Scale data-icon="inline-start" />
                Единый аналитический контур
              </Badge>
              <Badge variant="outline" className="rounded-full px-3 py-1">
                Решения и история изменений
              </Badge>
            </div>
            <p className="max-w-2xl text-sm leading-7 text-muted-foreground">
              Следите за индикаторами, быстро возвращайтесь к своим кейсам и не
              теряйте контекст между страницами.
            </p>
          </CardContent>
        </Card>

        <Card>
          <CardHeader className="pb-0">
            <CardTitle className="text-base">Последние решения</CardTitle>
            <CardDescription>Командные решения по индикаторам</CardDescription>
            <CardAction>
              <Badge variant="outline" className="rounded-full px-3 py-1">
                Team feed
              </Badge>
            </CardAction>
          </CardHeader>
          <CardContent>
            {decisionsLoading ? (
              <div className="flex flex-col gap-2">
                {Array.from({ length: 4 }).map((_, index) => (
                  <Skeleton key={index} className="h-10 w-full" />
                ))}
              </div>
            ) : !decisionsData?.items.length ? (
              <p className="py-4 text-center text-sm text-muted-foreground">
                Нет решений
              </p>
            ) : (
              <div className="flex flex-col gap-2">
                {decisionsData.items.slice(0, 6).map((item, index) => (
                  <div
                    key={index}
                    className="flex items-start gap-3 rounded-lg border border-border bg-background/40 px-3 py-3"
                  >
                    <DecisionBadge status={item.status} />
                    <div className="min-w-0 flex-1">
                      <p className="truncate text-sm font-medium">
                        {item.indicatorLabel}
                      </p>
                      <p className="text-xs text-muted-foreground">
                        {item.resolvedBy}
                      </p>
                      {item.comment ? (
                        <p className="truncate text-xs text-muted-foreground italic">
                          {item.comment}
                        </p>
                      ) : null}
                    </div>
                    <span className="shrink-0 pt-0.5 text-xs text-muted-foreground">
                      {formatTimestamp(item.resolvedAt)}
                    </span>
                  </div>
                ))}
              </div>
            )}
          </CardContent>
        </Card>
      </section>

      <div className="grid gap-4 xl:grid-cols-[minmax(0,1.12fr)_minmax(0,0.88fr)]">
        <Card>
          <CardHeader className="pb-0">
            <CardTitle className="flex items-center gap-2 text-base">
              <Clock3 />
              Мои задачи
            </CardTitle>
            <CardDescription>Индикаторы, закреплённые за вами</CardDescription>
          </CardHeader>
          <CardContent>
            {tasksLoading ? (
              <div className="flex flex-col gap-2">
                {Array.from({ length: 3 }).map((_, index) => (
                  <Skeleton key={index} className="h-14 w-full" />
                ))}
              </div>
            ) : !tasksData?.tasks.length ? (
              <p className="py-4 text-center text-sm text-muted-foreground">
                Нет задач в работе
              </p>
            ) : (
              <div className="flex flex-col gap-3">
                {tasksData.tasks.map((task) => (
                  <Link
                    key={`${task.indicator}-${task.entityId}`}
                    to={
                      INDICATOR_PATHS[task.indicator.toLowerCase()] ?? "/home"
                    }
                    className="group flex items-start justify-between gap-4 rounded-lg border border-border bg-background/45 px-4 py-4 transition-colors hover:bg-accent"
                  >
                    <div className="flex min-w-0 flex-col gap-1">
                      <p className="truncate text-sm font-medium">
                        {INDICATOR_LABELS[task.indicator.toLowerCase()] ??
                          task.indicator}
                      </p>
                      <p className="truncate text-sm text-muted-foreground">
                        {task.description}
                      </p>
                      {task.regionName ? (
                        <p className="text-xs text-muted-foreground">
                          {task.regionName}
                        </p>
                      ) : null}
                    </div>
                    <div className="flex shrink-0 flex-col items-end gap-2">
                      <Badge
                        variant="secondary"
                        className="rounded-full px-3 py-1"
                      >
                        {task.mainValue}
                      </Badge>
                      <ArrowRight className="text-muted-foreground transition-colors group-hover:text-foreground" />
                    </div>
                  </Link>
                ))}
              </div>
            )}
          </CardContent>
        </Card>

        <div className="grid gap-4">
          <Card>
            <CardHeader className="pb-0">
              <CardTitle className="flex items-center gap-2 text-base">
                <TrendingUp />
                Моя активность
              </CardTitle>
              <CardDescription>Последние действия</CardDescription>
            </CardHeader>
            <CardContent>
              {activityLoading ? (
                <div className="flex flex-col gap-2">
                  {Array.from({ length: 4 }).map((_, index) => (
                    <Skeleton key={index} className="h-10 w-full" />
                  ))}
                </div>
              ) : !activityData?.items.length ? (
                <p className="py-4 text-center text-sm text-muted-foreground">
                  Нет активности
                </p>
              ) : (
                <div className="flex flex-col gap-2">
                  {activityData.items.map((item) => (
                    <div
                      key={item.id}
                      className="flex items-start gap-3 rounded-lg border border-border bg-background/40 px-3 py-3"
                    >
                      <ActionBadge
                        action={item.action}
                        label={item.actionLabel}
                      />
                      <div className="min-w-0 flex-1">
                        <p className="truncate text-sm font-medium">
                          {item.entityLabel || item.indicator}
                        </p>
                        {item.comment ? (
                          <p className="truncate text-xs text-muted-foreground">
                            {item.comment}
                          </p>
                        ) : null}
                      </div>
                      <span className="shrink-0 pt-0.5 text-xs text-muted-foreground">
                        {formatTimestamp(item.timestamp)}
                      </span>
                    </div>
                  ))}
                </div>
              )}
            </CardContent>
          </Card>
        </div>
      </div>
    </div>
  );
}

function ActionBadge({ action, label }: { action: string; label: string }) {
  const variants: Record<
    string,
    "default" | "destructive" | "secondary" | "outline"
  > = {
    resolved: "default",
    rejected: "destructive",
    took_in_progress: "secondary",
    exported: "outline",
  };

  return (
    <Badge
      variant={variants[action] ?? "outline"}
      className="shrink-0 rounded-full px-2 py-1"
    >
      {label || action}
    </Badge>
  );
}

function DecisionBadge({ status }: { status: string }) {
  const isDone = status === "DONE" || status === "RESOLVED";

  return (
    <Badge
      variant={isDone ? "secondary" : "destructive"}
      className="shrink-0 rounded-full px-2 py-1"
    >
      {isDone ? "Решено" : "Отклонено"}
    </Badge>
  );
}
