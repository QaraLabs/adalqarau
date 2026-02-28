import { createFileRoute, Link } from "@tanstack/react-router";
import { ArrowRight, Clock, TrendingUp } from "lucide-react";
import {
  Card,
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
  useMyTasks,
  useMyActivity,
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

  return (
    <div className="space-y-6 p-6">
      <div>
        <h2 className="text-2xl font-semibold tracking-tight">
          {greeting}, {user?.name?.split(" ")[0] ?? user?.username}
        </h2>
        <p className="mt-1 text-sm text-muted-foreground">
          Вот что происходит сегодня
        </p>
      </div>

      <div className="grid gap-6 md:grid-cols-2 xl:grid-cols-3">
        {/* My Tasks */}
        <Card className="md:col-span-1">
          <CardHeader className="pb-3">
            <CardTitle className="flex items-center gap-2 text-base">
              <Clock className="h-4 w-4 text-primary" />
              Мои задачи
            </CardTitle>
            <CardDescription>Индикаторы в работе</CardDescription>
          </CardHeader>
          <CardContent>
            {tasksLoading ? (
              <div className="space-y-2">
                {Array.from({ length: 3 }).map((_, i) => (
                  <Skeleton key={i} className="h-14 w-full" />
                ))}
              </div>
            ) : !tasksData?.tasks.length ? (
              <p className="py-4 text-center text-sm text-muted-foreground">
                Нет задач в работе
              </p>
            ) : (
              <div className="space-y-2">
                {tasksData.tasks.map((task) => (
                  <Link
                    key={`${task.indicator}-${task.entityId}`}
                    to={
                      INDICATOR_PATHS[task.indicator.toLowerCase()] ?? "/home"
                    }
                    className="group flex items-start justify-between rounded-lg border p-3 transition-colors hover:bg-muted/50"
                  >
                    <div className="min-w-0 space-y-0.5">
                      <p className="truncate text-xs font-medium">
                        {INDICATOR_LABELS[task.indicator.toLowerCase()] ??
                          task.indicator}
                      </p>
                      <p className="truncate text-xs text-muted-foreground">
                        {task.description}
                      </p>
                      {task.regionName && (
                        <p className="text-[10px] text-muted-foreground">
                          {task.regionName}
                        </p>
                      )}
                    </div>
                    <div className="ml-2 flex shrink-0 flex-col items-end gap-1">
                      <span className="text-xs font-medium text-primary">
                        {task.mainValue}
                      </span>
                      <ArrowRight className="h-3 w-3 text-muted-foreground transition-colors group-hover:text-foreground" />
                    </div>
                  </Link>
                ))}
              </div>
            )}
          </CardContent>
        </Card>

        {/* My Activity */}
        <Card className="md:col-span-1">
          <CardHeader className="pb-3">
            <CardTitle className="flex items-center gap-2 text-base">
              <TrendingUp className="h-4 w-4 text-primary" />
              Моя активность
            </CardTitle>
            <CardDescription>Последние действия</CardDescription>
          </CardHeader>
          <CardContent>
            {activityLoading ? (
              <div className="space-y-2">
                {Array.from({ length: 4 }).map((_, i) => (
                  <Skeleton key={i} className="h-10 w-full" />
                ))}
              </div>
            ) : !activityData?.items.length ? (
              <p className="py-4 text-center text-sm text-muted-foreground">
                Нет активности
              </p>
            ) : (
              <div className="space-y-1.5">
                {activityData.items.map((item) => (
                  <div key={item.id} className="flex items-start gap-2 py-1.5">
                    <ActionBadge
                      action={item.action}
                      label={item.actionLabel}
                    />
                    <div className="min-w-0 flex-1">
                      <p className="truncate text-xs font-medium">
                        {item.entityLabel || item.indicator}
                      </p>
                      {item.comment && (
                        <p className="truncate text-[10px] text-muted-foreground">
                          {item.comment}
                        </p>
                      )}
                    </div>
                    <span className="shrink-0 pt-0.5 text-[10px] text-muted-foreground">
                      {formatTimestamp(item.timestamp)}
                    </span>
                  </div>
                ))}
              </div>
            )}
          </CardContent>
        </Card>

        {/* Recent Decisions */}
        <Card className="md:col-span-2 xl:col-span-1">
          <CardHeader className="pb-3">
            <CardTitle className="text-base">Последние решения</CardTitle>
            <CardDescription>Командные решения по индикаторам</CardDescription>
          </CardHeader>
          <CardContent>
            {decisionsLoading ? (
              <div className="space-y-2">
                {Array.from({ length: 4 }).map((_, i) => (
                  <Skeleton key={i} className="h-10 w-full" />
                ))}
              </div>
            ) : !decisionsData?.items.length ? (
              <p className="py-4 text-center text-sm text-muted-foreground">
                Нет решений
              </p>
            ) : (
              <div className="space-y-1.5">
                {decisionsData.items.map((item, i) => (
                  <div
                    key={i}
                    className="flex items-start gap-2 border-b py-1.5 last:border-0"
                  >
                    <StatusBadge status={item.status} />
                    <div className="min-w-0 flex-1">
                      <p className="truncate text-xs font-medium">
                        {item.indicatorLabel}
                      </p>
                      <p className="text-[10px] text-muted-foreground">
                        {item.resolvedBy}
                      </p>
                      {item.comment && (
                        <p className="truncate text-[10px] text-muted-foreground italic">
                          {item.comment}
                        </p>
                      )}
                    </div>
                    <span className="shrink-0 pt-0.5 text-[10px] text-muted-foreground">
                      {formatTimestamp(item.resolvedAt)}
                    </span>
                  </div>
                ))}
              </div>
            )}
          </CardContent>
        </Card>
      </div>
    </div>
  );
}

function ActionBadge({ action, label }: { action: string; label: string }) {
  const variants: Record<string, string> = {
    resolved:
      "bg-green-100 text-green-700 dark:bg-green-900/30 dark:text-green-400",
    rejected: "bg-red-100 text-red-700 dark:bg-red-900/30 dark:text-red-400",
    took_in_progress:
      "bg-blue-100 text-blue-700 dark:bg-blue-900/30 dark:text-blue-400",
    exported:
      "bg-purple-100 text-purple-700 dark:bg-purple-900/30 dark:text-purple-400",
  };
  return (
    <span
      className={`inline-flex shrink-0 items-center rounded px-1.5 py-0.5 text-[10px] font-medium ${variants[action] ?? "bg-muted text-muted-foreground"}`}
    >
      {label || action}
    </span>
  );
}

function StatusBadge({ status }: { status: string }) {
  const isDone = status === "DONE" || status === "RESOLVED";
  return (
    <span
      className={`mt-0.5 h-2 w-2 shrink-0 rounded-full ${isDone ? "bg-green-500" : "bg-red-500"}`}
    />
  );
}
