import type { ColumnDef } from "@tanstack/react-table";
import { createFileRoute, redirect } from "@tanstack/react-router";
import { ArrowDown, ArrowUp, Minus, RotateCcw } from "lucide-react";
import { Button } from "@/components/ui/button";
import { DataTable } from "@/components/ui/data-table";
import { Skeleton } from "@/components/ui/skeleton";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs";
import { getCurrentSessionFn } from "@/lib/api/auth";
import {
  IndicatorLearningPhase,
  IndicatorWeightTrend,
  useIndicatorWeights,
  useResetIndicatorWeight,
} from "@/lib/api/suspicious-contracts";
import type { IndicatorWeightInfo } from "@/lib/api/suspicious-contracts";
import { formatTimestamp } from "@/lib/formatters";
import { m } from "@/paraglide/messages.js";
import {
  AdminActivityTab,
  AdminExportsTab,
  AdminUsersTab,
} from "./-admin-tabs";

export const Route = createFileRoute("/_auth/admin")({
  beforeLoad: async () => {
    const session = await getCurrentSessionFn();
    if (!session.user?.roles?.includes(2)) {
      throw redirect({ to: "/home" });
    }
  },
  component: AdminPageContent,
});

function getAdminPageCopy() {
  return {
    weights: {
      title: m.admin_weights_title(),
      description: m.admin_weights_description(),
      empty: m.admin_weights_empty(),
      indicator: m.unloads_indicator(),
      base: m.admin_weights_base(),
      current: m.admin_weights_current(),
      feedback: m.admin_weights_feedback(),
      precision: m.admin_weights_precision(),
      phase: m.admin_weights_phase(),
      trend: m.admin_weights_trend(),
      updated: m.suspicious_contracts_updated(),
      reset: m.suspicious_contracts_reset(),
      phaseUnspecified: m.admin_weights_phase_unspecified(),
      trendUp: m.admin_weights_trend_up(),
      trendDown: m.admin_weights_trend_down(),
      trendStable: m.admin_weights_trend_stable(),
    },
    page: {
      title: m.common_admin(),
      users: m.admin_users(),
      activity: m.admin_activity(),
      weights: m.admin_page_weights(),
      exports: m.common_unloads(),
    },
  };
}

function WeightTrendIcon({ trend }: { trend: IndicatorWeightTrend }) {
  if (trend === IndicatorWeightTrend.UP) {
    return <ArrowUp className="h-3.5 w-3.5 text-emerald-600" />;
  }
  if (trend === IndicatorWeightTrend.DOWN) {
    return <ArrowDown className="h-3.5 w-3.5 text-rose-600" />;
  }
  return <Minus className="h-3.5 w-3.5 text-muted-foreground" />;
}

function IndicatorWeightsTab() {
  const copy = getAdminPageCopy();
  const { data, isLoading } = useIndicatorWeights();
  const resetMutation = useResetIndicatorWeight();
  const phaseLabels: Record<IndicatorLearningPhase, string> = {
    [IndicatorLearningPhase.UNSPECIFIED]: copy.weights.phaseUnspecified,
    [IndicatorLearningPhase.PRECISION]: "Precision",
    [IndicatorLearningPhase.LOGISTIC]: "LogReg",
  };
  const columns: ColumnDef<IndicatorWeightInfo>[] = [
    {
      accessorKey: "label",
      header: copy.weights.indicator,
      cell: ({ row }) => (
        <div>
          <p className="font-medium">{row.original.label}</p>
          <p className="font-mono text-xs text-muted-foreground">
            {row.original.indicatorId}
          </p>
        </div>
      ),
    },
    {
      accessorKey: "baseWeight",
      header: copy.weights.base,
      meta: {
        headerClassName: "text-right",
        cellClassName: "text-right text-sm",
      },
      cell: ({ row }) => row.original.baseWeight.toFixed(2),
    },
    {
      accessorKey: "learnedWeight",
      header: copy.weights.current,
      meta: {
        headerClassName: "text-right",
        cellClassName: "text-right text-sm font-medium",
      },
      cell: ({ row }) => row.original.learnedWeight.toFixed(2),
    },
    {
      accessorKey: "feedbackCount",
      header: copy.weights.feedback,
      meta: {
        headerClassName: "text-right",
        cellClassName: "text-right text-sm",
      },
    },
    {
      accessorKey: "precision",
      header: copy.weights.precision,
      meta: {
        headerClassName: "text-right",
        cellClassName: "text-right text-sm",
      },
      cell: ({ row }) => `${Math.round(row.original.precision * 100)}%`,
    },
    {
      accessorKey: "phase",
      header: copy.weights.phase,
      cell: ({ row }) => (
        <span className="rounded bg-muted px-2 py-1 text-xs font-medium text-muted-foreground">
          {phaseLabels[row.original.phase] ?? String(row.original.phase)}
        </span>
      ),
    },
    {
      accessorKey: "trend",
      header: copy.weights.trend,
      cell: ({ row }) => (
        <div className="flex items-center gap-1 text-sm">
          <WeightTrendIcon trend={row.original.trend} />
          <span>
            {row.original.trend === IndicatorWeightTrend.UP
              ? copy.weights.trendUp
              : row.original.trend === IndicatorWeightTrend.DOWN
                ? copy.weights.trendDown
                : copy.weights.trendStable}
          </span>
        </div>
      ),
    },
    {
      accessorKey: "updatedAt",
      header: copy.weights.updated,
      meta: {
        headerClassName: "text-right",
        cellClassName: "text-right text-xs text-muted-foreground",
      },
      cell: ({ row }) => formatTimestamp(row.original.updatedAt),
    },
    {
      id: "actions",
      header: "",
      cell: ({ row }) => (
        <div className="flex justify-end">
          <Button
            size="sm"
            variant="outline"
            className="h-8"
            onClick={() => resetMutation.mutate(row.original.indicatorId)}
            disabled={resetMutation.isPending}
          >
            <RotateCcw className="mr-1 h-3.5 w-3.5" />
            {copy.weights.reset}
          </Button>
        </div>
      ),
    },
  ];

  return (
    <section className="space-y-3">
      <div>
        <h3 className="text-base font-medium">{copy.weights.title}</h3>
        <p className="text-sm text-muted-foreground">
          {copy.weights.description}
        </p>
      </div>
      {isLoading ? (
        <div className="space-y-2">
          {Array.from({ length: 5 }).map((_, i) => (
            <Skeleton key={i} className="h-10 w-full" />
          ))}
        </div>
      ) : (
        <DataTable
          columns={columns}
          data={data?.items ?? []}
          getRowId={(item) => item.indicatorId}
          emptyMessage={copy.weights.empty}
        />
      )}
    </section>
  );
}

function AdminPageContent() {
  const copy = getAdminPageCopy();

  return (
    <div className="space-y-4">
      <h2 className="text-xl font-semibold">{copy.page.title}</h2>

      <Tabs defaultValue="users">
        <TabsList>
          <TabsTrigger value="users">{copy.page.users}</TabsTrigger>
          <TabsTrigger value="activity">{copy.page.activity}</TabsTrigger>
          <TabsTrigger value="weights">{copy.page.weights}</TabsTrigger>
          <TabsTrigger value="exports">{copy.page.exports}</TabsTrigger>
        </TabsList>

        <TabsContent
          value="users"
          forceMount
          className="mt-4 data-[state=inactive]:hidden"
        >
          <AdminUsersTab />
        </TabsContent>

        <TabsContent
          value="activity"
          forceMount
          className="mt-4 data-[state=inactive]:hidden"
        >
          <AdminActivityTab />
        </TabsContent>

        <TabsContent value="weights" className="mt-4">
          <IndicatorWeightsTab />
        </TabsContent>

        <TabsContent
          value="exports"
          forceMount
          className="mt-4 data-[state=inactive]:hidden"
        >
          <AdminExportsTab />
        </TabsContent>
      </Tabs>
    </div>
  );
}
