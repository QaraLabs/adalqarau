import { createFileRoute, Link } from "@tanstack/react-router";
import {
  AlertTriangle,
  ArrowRight,
  CalendarClock,
  CheckCheck,
  Clock3,
  ListChecks,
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
import { useIndicatorLabels } from "@/lib/bindings";
import {
  formatRelativeTime,
  formatTimestamp,
  timestampToDate,
} from "@/lib/formatters";
import { cn } from "@/lib/utils";
import { getLocale } from "@/paraglide/runtime.js";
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

const copyByLocale = {
  ru: {
    greeting: {
      morning: "Доброе утро",
      afternoon: "Добрый день",
      evening: "Добрый вечер",
    },
    cards: {
      tasks: {
        label: "Задачи в работе",
        description: "Закреплённые сигналы без решения.",
      },
      today: {
        label: "Приоритет сегодня",
        description: "Новые, стареющие и застрявшие задачи.",
      },
      attention: {
        label: "Требуют внимания",
        description: (stuck: number, aging: number) =>
          `${stuck} застряли, ${aging} стареют.`,
      },
      decisions: {
        label: "Решения команды",
        description: "Последние резолюции по индикаторам.",
      },
    },
    todayQueue:
      "Очередь на сегодня собрана из новых, стареющих и застрявших задач.",
    noUrgentTasks: "Нет срочных задач",
    noUrgentDescription:
      "Закреплённые задачи сейчас укладываются в рабочий SLA.",
    latestDecisions: "Последние решения",
    teamDecisions: "Командные решения по индикаторам",
    teamFeed: "Лента команды",
    noDecisions: "Нет решений",
    myTasks: "Мои задачи",
    tasksSorted: "Отсортировано по возрасту и статусу SLA",
    noTasks: "Нет задач в работе",
    myActivity: "Моя активность",
    recentActions: "Последние действия",
    noActivity: "Нет активности",
    noDate: "нет даты",
    inProgress: (value: string) => `В работе ${value}`,
    assigned: (value: string) => `Назначено ${value}`,
    sla: {
      stuck: "Застряла 72ч+",
      aging: "Стареет 24ч+",
      unknown: "Нет SLA",
      normal: "В SLA",
    },
    decision: {
      done: "Решено",
      rejected: "Отклонено",
    },
  },
  en: {
    greeting: {
      morning: "Good morning",
      afternoon: "Good afternoon",
      evening: "Good evening",
    },
    cards: {
      tasks: {
        label: "Tasks in progress",
        description: "Assigned signals without a decision.",
      },
      today: {
        label: "Priority today",
        description: "New, aging, and stuck tasks.",
      },
      attention: {
        label: "Need attention",
        description: (stuck: number, aging: number) =>
          `${stuck} stuck, ${aging} aging.`,
      },
      decisions: {
        label: "Team decisions",
        description: "Latest indicator resolutions.",
      },
    },
    todayQueue: "Today's queue is built from new, aging, and stuck tasks.",
    noUrgentTasks: "No urgent tasks",
    noUrgentDescription: "Assigned tasks are currently within the working SLA.",
    latestDecisions: "Latest decisions",
    teamDecisions: "Team decisions by indicator",
    teamFeed: "Team feed",
    noDecisions: "No decisions",
    myTasks: "My tasks",
    tasksSorted: "Sorted by age and SLA status",
    noTasks: "No tasks in progress",
    myActivity: "My activity",
    recentActions: "Recent actions",
    noActivity: "No activity",
    noDate: "no date",
    inProgress: (value: string) => `In progress ${value}`,
    assigned: (value: string) => `Assigned ${value}`,
    sla: {
      stuck: "Stuck 72h+",
      aging: "Aging 24h+",
      unknown: "No SLA",
      normal: "In SLA",
    },
    decision: {
      done: "Resolved",
      rejected: "Rejected",
    },
  },
  kk: {
    greeting: {
      morning: "Қайырлы таң",
      afternoon: "Қайырлы күн",
      evening: "Қайырлы кеш",
    },
    cards: {
      tasks: {
        label: "Жұмыстағы тапсырмалар",
        description: "Шешімі жоқ бекітілген сигналдар.",
      },
      today: {
        label: "Бүгінгі басымдық",
        description: "Жаңа, ескіріп жатқан және тұрып қалған тапсырмалар.",
      },
      attention: {
        label: "Назар қажет",
        description: (stuck: number, aging: number) =>
          `${stuck} тұрып қалды, ${aging} ескіріп жатыр.`,
      },
      decisions: {
        label: "Команда шешімдері",
        description: "Индикаторлар бойынша соңғы шешімдер.",
      },
    },
    todayQueue:
      "Бүгінгі кезек жаңа, ескіріп жатқан және тұрып қалған тапсырмалардан құралды.",
    noUrgentTasks: "Шұғыл тапсырмалар жоқ",
    noUrgentDescription: "Бекітілген тапсырмалар қазір жұмыс SLA шегінде.",
    latestDecisions: "Соңғы шешімдер",
    teamDecisions: "Индикаторлар бойынша команда шешімдері",
    teamFeed: "Команда лентасы",
    noDecisions: "Шешімдер жоқ",
    myTasks: "Менің тапсырмаларым",
    tasksSorted: "Жасы және SLA мәртебесі бойынша сұрыпталған",
    noTasks: "Жұмыста тапсырмалар жоқ",
    myActivity: "Менің белсенділігім",
    recentActions: "Соңғы әрекеттер",
    noActivity: "Белсенділік жоқ",
    noDate: "күні жоқ",
    inProgress: (value: string) => `Жұмыста ${value}`,
    assigned: (value: string) => `Тағайындалды ${value}`,
    sla: {
      stuck: "72 сағ+ тұрып қалды",
      aging: "24 сағ+ ескіріп жатыр",
      unknown: "SLA жоқ",
      normal: "SLA ішінде",
    },
    decision: {
      done: "Шешілді",
      rejected: "Қабылданбады",
    },
  },
};

function HomePage() {
  const locale = getLocale();
  const copy = copyByLocale[locale];
  const indicatorLabels = useIndicatorLabels();
  const user = useAuth().user;

  const { data: tasksData, isLoading: tasksLoading } = useMyTasks(10);
  const { data: activityData, isLoading: activityLoading } = useMyActivity(20);
  const { data: decisionsData, isLoading: decisionsLoading } =
    useRecentDecisions(10);

  const tasks = tasksData?.tasks ?? [];
  const taskViews = tasks
    .map((task) => toTaskView(task, copy, indicatorLabels))
    .sort((a, b) => b.priority - a.priority || b.ageHours - a.ageHours);
  const todayTaskViews = taskViews.filter(
    (task) => task.isAssignedToday || task.slaStatus !== "normal",
  );
  const stuckTasks = taskViews.filter((task) => task.slaStatus === "stuck");
  const agingTasks = taskViews.filter((task) => task.slaStatus === "aging");

  const hour = new Date().getHours();
  const greeting =
    hour < 12
      ? copy.greeting.morning
      : hour < 18
        ? copy.greeting.afternoon
        : copy.greeting.evening;

  const summaryCards = [
    {
      label: copy.cards.tasks.label,
      value: tasksLoading ? "—" : String(tasks.length),
      description: copy.cards.tasks.description,
      icon: ListChecks,
    },
    {
      label: copy.cards.today.label,
      value: tasksLoading ? "—" : String(todayTaskViews.length),
      description: copy.cards.today.description,
      icon: CalendarClock,
    },
    {
      label: copy.cards.attention.label,
      value: tasksLoading ? "—" : String(stuckTasks.length + agingTasks.length),
      description: copy.cards.attention.description(
        stuckTasks.length,
        agingTasks.length,
      ),
      icon: AlertTriangle,
      attention: stuckTasks.length > 0 || agingTasks.length > 0,
    },
    {
      label: copy.cards.decisions.label,
      value: decisionsLoading ? "—" : String(decisionsData?.items.length ?? 0),
      description: copy.cards.decisions.description,
      icon: CheckCheck,
    },
  ] as const;

  return (
    <div className="flex flex-col gap-4 pb-6">
      <section className="grid gap-4 md:grid-cols-2 xl:grid-cols-4">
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
              <div
                className={cn(
                  "flex size-10 shrink-0 items-center justify-center rounded-lg bg-secondary text-foreground",
                  "attention" in item && item.attention
                    ? "bg-destructive/10 text-destructive"
                    : null,
                )}
              >
                <item.icon className="size-5 shrink-0" />
              </div>
            </CardContent>
          </Card>
        ))}
      </section>

      <section className="grid gap-4 xl:grid-cols-[minmax(0,1.12fr)_minmax(340px,0.88fr)]">
        <Card className="min-h-[240px]">
          <CardHeader className="gap-3">
            <div className="flex flex-col gap-2">
              <CardTitle className="text-3xl">
                {greeting}, {user?.name?.split(" ")[0] ?? user?.username}
              </CardTitle>
              <CardDescription>{copy.todayQueue}</CardDescription>
            </div>
          </CardHeader>
          <CardContent className="flex flex-col gap-3">
            {tasksLoading ? (
              <div className="grid gap-2">
                {Array.from({ length: 3 }).map((_, index) => (
                  <Skeleton key={index} className="h-16 w-full" />
                ))}
              </div>
            ) : !todayTaskViews.length ? (
              <div className="rounded-lg border border-border bg-background/45 px-4 py-5">
                <p className="text-sm font-medium">{copy.noUrgentTasks}</p>
                <p className="text-sm text-muted-foreground">
                  {copy.noUrgentDescription}
                </p>
              </div>
            ) : (
              <div className="grid gap-2">
                {todayTaskViews.slice(0, 4).map((task) => (
                  <TaskRow key={task.key} task={task} copy={copy} compact />
                ))}
              </div>
            )}
          </CardContent>
        </Card>

        <Card>
          <CardHeader className="pb-0">
            <CardTitle className="text-base">{copy.latestDecisions}</CardTitle>
            <CardDescription>{copy.teamDecisions}</CardDescription>
            <CardAction>
              <Badge variant="outline" className="rounded-full px-3 py-1">
                {copy.teamFeed}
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
                {copy.noDecisions}
              </p>
            ) : (
              <div className="flex flex-col gap-2">
                {decisionsData.items.slice(0, 6).map((item, index) => (
                  <div
                    key={index}
                    className="flex items-start gap-3 rounded-lg border border-border bg-background/40 px-3 py-3"
                  >
                    <DecisionBadge status={item.status} copy={copy} />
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
              {copy.myTasks}
            </CardTitle>
            <CardDescription>{copy.tasksSorted}</CardDescription>
          </CardHeader>
          <CardContent>
            {tasksLoading ? (
              <div className="flex flex-col gap-2">
                {Array.from({ length: 3 }).map((_, index) => (
                  <Skeleton key={index} className="h-14 w-full" />
                ))}
              </div>
            ) : !taskViews.length ? (
              <p className="py-4 text-center text-sm text-muted-foreground">
                {copy.noTasks}
              </p>
            ) : (
              <div className="flex flex-col gap-3">
                {taskViews.map((task) => (
                  <TaskRow key={task.key} task={task} copy={copy} />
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
                {copy.myActivity}
              </CardTitle>
              <CardDescription>{copy.recentActions}</CardDescription>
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
                  {copy.noActivity}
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

type TaskView = ReturnType<typeof toTaskView>;
type HomeCopy = (typeof copyByLocale)["ru"];
type TaskRow = {
  assignedAt?: { seconds?: bigint; nanos?: number } | null;
  indicator: string;
  entityId: bigint | number | string;
  description?: string | null;
  regionName?: string | null;
  mainValue?: string | null;
};

function toTaskView(
  task: TaskRow,
  copy: HomeCopy,
  indicatorLabels: ReturnType<typeof useIndicatorLabels>,
) {
  const assignedAtDate = timestampToDate(task.assignedAt);
  const ageHours = assignedAtDate
    ? Math.max(0, (Date.now() - assignedAtDate.getTime()) / 3_600_000)
    : -1;
  const slaStatus = !assignedAtDate
    ? "unknown"
    : ageHours >= 72
      ? "stuck"
      : ageHours >= 24
        ? "aging"
        : "normal";
  const priority =
    slaStatus === "stuck"
      ? 30
      : slaStatus === "aging"
        ? 20
        : isToday(assignedAtDate)
          ? 10
          : slaStatus === "unknown"
            ? 5
            : 0;

  return {
    ...task,
    key: `${task.indicator}-${task.entityId}`,
    path: INDICATOR_PATHS[task.indicator.toLowerCase()] ?? "/home",
    label: indicatorLabels[task.indicator.toLowerCase()] ?? task.indicator,
    assignedAtDate,
    assignedLabel: assignedAtDate
      ? formatRelativeTime(assignedAtDate)
      : copy.noDate,
    ageHours,
    slaStatus,
    priority,
    isAssignedToday: isToday(assignedAtDate),
  };
}

function isToday(value: Date | null) {
  if (!value) return false;
  const now = new Date();
  return value.toDateString() === now.toDateString();
}

function TaskRow({
  task,
  copy,
  compact = false,
}: {
  task: TaskView;
  copy: HomeCopy;
  compact?: boolean;
}) {
  return (
    <Link
      to={task.path}
      className={cn(
        "group flex items-start justify-between gap-4 rounded-lg border bg-background/45 transition-colors hover:bg-accent",
        compact ? "px-3 py-3" : "px-4 py-4",
        task.slaStatus === "stuck"
          ? "border-destructive/35 bg-destructive/5"
          : task.slaStatus === "aging"
            ? "border-amber-500/35 bg-amber-500/5"
            : "border-border",
      )}
    >
      <div className="flex min-w-0 flex-col gap-1">
        <div className="flex min-w-0 flex-wrap items-center gap-2">
          <p className="truncate text-sm font-medium">{task.label}</p>
          <TaskSlaBadge status={task.slaStatus} copy={copy} />
        </div>
        <p className="truncate text-sm text-muted-foreground">
          {task.description}
        </p>
        <div className="flex flex-wrap gap-x-3 gap-y-1 text-xs text-muted-foreground">
          {task.regionName ? <span>{task.regionName}</span> : null}
          <span>{copy.inProgress(task.assignedLabel)}</span>
          {task.assignedAtDate ? (
            <span>{copy.assigned(formatTimestamp(task.assignedAt))}</span>
          ) : null}
        </div>
      </div>
      <div className="flex shrink-0 flex-col items-end gap-2">
        <Badge variant="secondary" className="rounded-full px-3 py-1">
          {task.mainValue}
        </Badge>
        <ArrowRight className="text-muted-foreground transition-colors group-hover:text-foreground" />
      </div>
    </Link>
  );
}

function TaskSlaBadge({
  status,
  copy,
}: {
  status: TaskView["slaStatus"];
  copy: HomeCopy;
}) {
  if (status === "stuck") {
    return (
      <Badge variant="destructive" className="rounded-full px-2 py-0.5">
        {copy.sla.stuck}
      </Badge>
    );
  }

  if (status === "aging") {
    return (
      <Badge
        variant="outline"
        className="rounded-full border-amber-500/45 px-2 py-0.5 text-amber-700 dark:text-amber-400"
      >
        {copy.sla.aging}
      </Badge>
    );
  }

  if (status === "unknown") {
    return (
      <Badge variant="outline" className="rounded-full px-2 py-0.5">
        {copy.sla.unknown}
      </Badge>
    );
  }

  return (
    <Badge variant="secondary" className="rounded-full px-2 py-0.5">
      {copy.sla.normal}
    </Badge>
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

function DecisionBadge({ status, copy }: { status: string; copy: HomeCopy }) {
  const isDone = status === "DONE" || status === "RESOLVED";

  return (
    <Badge
      variant={isDone ? "secondary" : "destructive"}
      className="shrink-0 rounded-full px-2 py-1"
    >
      {isDone ? copy.decision.done : copy.decision.rejected}
    </Badge>
  );
}
