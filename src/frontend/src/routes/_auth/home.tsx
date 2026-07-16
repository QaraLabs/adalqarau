import { createFileRoute, Link, redirect } from "@tanstack/react-router";
import {
  AlertTriangle,
  ArrowRight,
  CalendarClock,
  CheckCheck,
  ListChecks,
} from "lucide-react";
import { Badge } from "@/components/ui/badge";
import { Card, CardContent } from "@/components/ui/card";
import {
  Item,
  ItemActions,
  ItemContent,
  ItemDescription,
  ItemGroup,
  ItemTitle,
} from "@/components/ui/item";
import { Skeleton } from "@/components/ui/skeleton";
import { getCurrentSessionFn, isViewerOnlyUser } from "@/lib/api/auth";
import { useMyActivity, useMyTasks, useRecentDecisions } from "@/lib/api/home";
import { useIndicatorLabels } from "@/lib/bindings";
import {
  formatRelativeTime,
  formatTimestamp,
  timestampToDate,
} from "@/lib/formatters";
import { cn } from "@/lib/utils";
import { m } from "@/paraglide/messages.js";

type IndicatorPath =
  | "/indicators/contract-sum-increase"
  | "/indicators/contract-fragmentation"
  | "/indicators/super-dumping"
  | "/indicators/minimal-dumping"
  | "/indicators/accelerated-payments"
  | "/indicators/anomalous-prices"
  | "/indicators/partnership-intensity"
  | "/indicators/joint-bidders"
  | "/indicators/seasonal-year-end-spike"
  | "/indicators/duplicate-plan-costs"
  | "/indicators/unit-quantity-anomalies"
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
  seasonal_year_end_spike: "/indicators/seasonal-year-end-spike",
  duplicate_plan_costs: "/indicators/duplicate-plan-costs",
  unit_quantity_anomalies: "/indicators/unit-quantity-anomalies",
  company_search: "/indicators/company-search",
};

export const Route = createFileRoute("/_auth/home")({
  beforeLoad: async () => {
    const session = await getCurrentSessionFn();
    if (isViewerOnlyUser(session.user)) {
      throw redirect({ to: "/visualization" });
    }
  },
  component: HomePage,
});

function getHomeCopy() {
  return {
    greeting: {
      morning: m.home_greeting_morning(),
      afternoon: m.home_greeting_afternoon(),
      evening: m.home_greeting_evening(),
    },
    cards: {
      tasks: {
        label: m.home_card_tasks_label(),
        description: m.home_card_tasks_description(),
      },
      today: {
        label: m.home_card_today_label(),
        description: m.home_card_today_description(),
      },
      attention: {
        label: m.home_card_attention_label(),
        description: (stuck: number, aging: number) =>
          m.home_card_attention_description({ stuck, aging }),
      },
      decisions: {
        label: m.home_card_decisions_label(),
        description: m.home_card_decisions_description(),
      },
    },
    todayQueue: m.home_today_queue(),
    noUrgentTasks: m.home_no_urgent_tasks(),
    noUrgentDescription: m.home_no_urgent_description(),
    teamDecisions: m.home_team_decisions(),
    teamFeed: m.home_team_feed(),
    noDecisions: m.home_no_decisions(),
    myTasks: m.home_my_tasks(),
    tasksSorted: m.home_tasks_sorted(),
    noTasks: m.home_no_tasks(),
    myActivity: m.home_my_activity(),
    recentActions: m.home_recent_actions(),
    noActivity: m.home_no_activity(),
    noDate: m.home_no_date(),
    inProgress: (value: string) => m.home_in_progress({ value }),
    assigned: (value: string) => m.home_assigned({ value }),
    sla: {
      stuck: m.home_sla_stuck(),
      aging: m.home_sla_aging(),
      unknown: m.home_sla_unknown(),
      normal: m.home_sla_normal(),
    },
    decision: {
      done: m.status_done(),
      rejected: m.status_cancelled(),
    },
  };
}

function HomePage() {
  const copy = getHomeCopy();
  const indicatorLabels = useIndicatorLabels();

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
    <div className="flex flex-col gap-8 pb-8">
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

      <div className="grid gap-12 xl:grid-cols-[minmax(0,1.2fr)_minmax(340px,0.8fr)]">
        <div className="grid min-w-0 gap-8">
          <section className="flex min-w-0 flex-col gap-4">
            <div className="flex flex-col gap-1">
              <h2 className="text-base font-medium tracking-tight">
                {copy.myTasks}
              </h2>
              <p className="text-sm text-muted-foreground">
                {copy.tasksSorted}
              </p>
            </div>
            <div>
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
                <div className="flex flex-col gap-4">
                  {taskViews.map((task) => (
                    <TaskRow key={task.key} task={task} copy={copy} />
                  ))}
                </div>
              )}
            </div>
          </section>

          <section className="flex min-w-0 flex-col gap-4">
            <div className="flex flex-col gap-1">
              <h2 className="text-base font-medium tracking-tight">
                {copy.myActivity}
              </h2>
              <p className="text-sm text-muted-foreground">
                {copy.recentActions}
              </p>
            </div>
            <div>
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
                <ItemGroup className="gap-2">
                  {activityData.items.map((item) => (
                    <Item
                      key={item.id}
                      variant="outline"
                      size="sm"
                      className="items-start bg-background/40"
                    >
                      <ActionBadge
                        action={item.action}
                        label={item.actionLabel}
                      />
                      <ItemContent>
                        <ItemTitle className="truncate">
                          {item.entityLabel || item.indicator}
                        </ItemTitle>
                        {item.comment ? (
                          <ItemDescription className="truncate text-xs">
                            {item.comment}
                          </ItemDescription>
                        ) : null}
                      </ItemContent>
                      <ItemActions className="shrink-0 self-start pt-0.5 text-xs text-muted-foreground">
                        {formatTimestamp(item.timestamp)}
                      </ItemActions>
                    </Item>
                  ))}
                </ItemGroup>
              )}
            </div>
          </section>
        </div>

        <div className="grid min-w-0 gap-12">
          <section className="flex min-w-0 flex-col gap-4">
            <div className="flex flex-col gap-1">
              <h2 className="text-base font-medium tracking-tight">
                {copy.teamFeed}
              </h2>
              <p className="text-sm text-muted-foreground">
                {copy.teamDecisions}
              </p>
            </div>
            <div>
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
                <ItemGroup className="gap-3">
                  {decisionsData.items.slice(0, 6).map((item, index) => (
                    <Item
                      key={index}
                      variant="outline"
                      size="sm"
                      className="items-start bg-background/40"
                    >
                      <DecisionBadge status={item.status} copy={copy} />
                      <ItemContent>
                        <ItemTitle className="truncate">
                          {item.indicatorLabel}
                        </ItemTitle>
                        <ItemDescription className="truncate text-xs">
                          {item.resolvedBy}
                        </ItemDescription>
                        {item.comment ? (
                          <ItemDescription className="truncate text-xs italic">
                            {item.comment}
                          </ItemDescription>
                        ) : null}
                      </ItemContent>
                      <ItemActions className="shrink-0 self-start pt-0.5 text-xs text-muted-foreground">
                        {formatTimestamp(item.resolvedAt)}
                      </ItemActions>
                    </Item>
                  ))}
                </ItemGroup>
              )}
            </div>
          </section>
        </div>
      </div>
    </div>
  );
}

type TaskView = ReturnType<typeof toTaskView>;
type HomeCopy = ReturnType<typeof getHomeCopy>;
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
    <Card
      size="sm"
      className={cn(
        "transition-colors hover:bg-accent",
        task.slaStatus === "stuck"
          ? "bg-destructive/5 ring-destructive/35"
          : task.slaStatus === "aging"
            ? "bg-amber-500/5 ring-amber-500/35"
            : null,
      )}
    >
      <Link to={task.path} className="group block">
        <CardContent
          className={cn(
            "flex items-start justify-between gap-4",
            compact ? "py-0" : "py-1",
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
        </CardContent>
      </Link>
    </Card>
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
