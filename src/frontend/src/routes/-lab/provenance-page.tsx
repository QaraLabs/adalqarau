import { Clock, History, TriangleAlert } from "lucide-react";
import { useState } from "react";
import { Alert, AlertDescription } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import {
  Popover,
  PopoverContent,
  PopoverTrigger,
} from "@/components/ui/popover";
import { formatDateTime, formatNumber } from "@/lib/formatters";
import { m } from "@/paraglide/messages.js";
import type {
  Freshness,
  LabProvenance,
  ProvenanceScenario,
} from "./provenance";
import {
  BackendRequirements,
  LabFooter,
  LabIntro,
  LabMethodPage,
  ReadingRules,
  ScenarioToggle,
} from "./lab-page";
import {
  buildExportManifest,
  freshness,
  hoursBetween,
  NOT_RECORDED,
  PROVENANCE_METRIC,
  PROVENANCE_SCENARIOS,
} from "./provenance";

export function ProvenancePage() {
  const [scenario, setScenario] = useState<ProvenanceScenario>("fresh");
  const provenance = PROVENANCE_SCENARIOS[scenario];
  const state = freshness(provenance);
  const manifest = buildExportManifest(provenance, PROVENANCE_METRIC);

  return (
    <LabMethodPage code="M6">
      <LabIntro>{m.lab_prov_intro()}</LabIntro>

      <ScenarioToggle
        value={scenario}
        onChange={setScenario}
        options={[
          { value: "fresh", label: m.lab_prov_scenario_fresh() },
          { value: "stale", label: m.lab_prov_scenario_stale() },
          { value: "unknown", label: m.lab_prov_scenario_unknown() },
        ]}
      />

      <Card size="sm" className="max-w-md">
        <CardHeader>
          <CardDescription>{m.lab_prov_metric_label()}</CardDescription>
          <CardTitle className="text-3xl tabular-nums">
            {formatNumber(PROVENANCE_METRIC.value)}
          </CardTitle>
        </CardHeader>
        <CardContent>
          <Popover>
            <PopoverTrigger asChild>
              <Button variant="outline" size="sm">
                {state.state === "fresh" ? (
                  <Clock data-icon="inline-start" aria-hidden />
                ) : (
                  <TriangleAlert data-icon="inline-start" aria-hidden />
                )}
                {chipLabel(state)}
              </Button>
            </PopoverTrigger>
            <PopoverContent className="w-[min(28rem,calc(100vw-2rem))]">
              <ProvenanceDetails provenance={provenance} state={state} />
            </PopoverContent>
          </Popover>
        </CardContent>
      </Card>

      <div className="grid min-w-0 gap-4 lg:grid-cols-2">
        <Card className="min-w-0">
          <CardHeader>
            <CardTitle className="flex items-center gap-2">
              <History aria-hidden className="size-4" />
              {m.lab_prov_panel_title()}
            </CardTitle>
          </CardHeader>
          <CardContent>
            <ProvenanceDetails provenance={provenance} state={state} />
          </CardContent>
        </Card>
        <Card className="min-w-0">
          <CardHeader>
            <CardTitle>{m.lab_prov_manifest_title()}</CardTitle>
            <CardDescription>{m.lab_prov_manifest_hint()}</CardDescription>
          </CardHeader>
          <CardContent>
            <pre
              tabIndex={0}
              aria-label={m.lab_prov_manifest_title()}
              className="max-h-[28rem] overflow-auto rounded-lg bg-muted p-3 font-mono text-xs leading-5 focus-visible:ring-[3px] focus-visible:ring-ring/50 focus-visible:outline-none"
            >
              {JSON.stringify(manifest, null, 2)}
            </pre>
          </CardContent>
        </Card>
      </div>

      <LabFooter>
        <ReadingRules
          items={[
            m.lab_prov_rule_1(),
            m.lab_prov_rule_2(),
            m.lab_prov_rule_3(),
          ]}
        />
        <BackendRequirements
          items={[
            {
              field: "source_coverage[] { source, kind, observed_through }",
              note: m.lab_prov_backend_source(),
            },
            {
              field: "calculation { calculated_at_min, calculated_at_max }",
              note: m.lab_prov_backend_calculation(),
            },
            {
              field: "versions { rule_version, scoring_version, build_commit }",
              note: m.lab_prov_backend_versions(),
            },
            {
              field:
                "effective_filters, configuration[] { key, value, origin, observed_at }",
              note: m.lab_prov_backend_filters(),
            },
            {
              field: "query_id, fixed_input_id (snapshot)",
              note: m.lab_prov_backend_query(),
            },
            {
              field: "expected_refresh_period",
              note: m.lab_prov_backend_refresh(),
            },
          ]}
        />
      </LabFooter>
    </LabMethodPage>
  );
}

function chipLabel(state: Freshness) {
  switch (state.state) {
    case "fresh":
      return m.lab_prov_chip_fresh({
        hours: Math.floor(state.calculationAgeHours),
      });
    case "stale":
      return m.lab_prov_chip_stale({
        hours: Math.floor(state.calculationAgeHours),
      });
    case "unknown":
      return m.lab_prov_chip_unknown();
  }
}

function ProvenanceDetails({
  provenance,
  state,
}: {
  provenance: LabProvenance;
  state: Freshness;
}) {
  const calculated = provenance.calculatedAt;
  return (
    <div className="space-y-4 text-sm">
      {state.state === "stale" ? (
        <Alert>
          <TriangleAlert aria-hidden />
          <AlertDescription>
            {m.lab_prov_stale_warning({
              hours: provenance.expectedRefreshHours,
            })}
          </AlertDescription>
        </Alert>
      ) : null}
      {state.state === "unknown" ? (
        <Alert>
          <TriangleAlert aria-hidden />
          <AlertDescription>{m.lab_prov_unknown_warning()}</AlertDescription>
        </Alert>
      ) : null}

      <dl className="space-y-3">
        {provenance.sourceCoverage.map((source) => (
          <DetailRow
            key={source.source}
            term={m.lab_prov_source()}
            hint={m.lab_prov_source_hint()}
          >
            {formatDateTime(source.observedThrough)}{" "}
            <span className="text-muted-foreground">
              ({source.kind}, {source.source})
            </span>
          </DetailRow>
        ))}
        <DetailRow
          term={m.lab_prov_calculated()}
          hint={m.lab_prov_calculated_hint()}
        >
          {calculated === NOT_RECORDED ? (
            <span className="font-medium">{m.lab_prov_not_recorded()}</span>
          ) : (
            <>
              {formatDateTime(calculated.min)} –{" "}
              {formatDateTime(calculated.max)}{" "}
              <span className="text-muted-foreground">
                (
                {m.lab_prov_age({
                  hours: hoursBetween(calculated.min, provenance.fetchedAt),
                })}
                )
              </span>
            </>
          )}
        </DetailRow>
        <DetailRow term={m.lab_prov_fetched()} hint={m.lab_prov_fetched_hint()}>
          {formatDateTime(provenance.fetchedAt)}
        </DetailRow>
        <DetailRow term={m.lab_prov_version()}>
          <code className="font-mono text-xs">
            {provenance.versions.ruleVersion} · scoring_version{" "}
            {provenance.versions.scoringVersion} ·{" "}
            {provenance.versions.buildCommit}
          </code>
        </DetailRow>
        <DetailRow term={m.lab_prov_filters()}>
          <code className="font-mono text-xs break-all">
            years={provenance.filters.years.join(",")} regions=
            {provenance.filters.effectiveRegions.join(",")} trade_methods=
            {provenance.filters.tradeMethods.join(",")}
            {provenance.thresholds.map(
              (threshold) => ` ${threshold.key}=${threshold.value}`,
            )}
          </code>
        </DetailRow>
        <DetailRow term={m.lab_prov_query()}>
          <code className="font-mono text-xs break-all">
            {provenance.queryId}
          </code>
        </DetailRow>
        <DetailRow term={m.lab_prov_snapshot()}>
          {provenance.snapshotId === NOT_RECORDED ? (
            <span className="font-medium">{m.lab_prov_not_recorded()}</span>
          ) : (
            <code className="font-mono text-xs">{provenance.snapshotId}</code>
          )}
        </DetailRow>
      </dl>
    </div>
  );
}

function DetailRow({
  term,
  hint,
  children,
}: {
  term: string;
  hint?: string;
  children: React.ReactNode;
}) {
  return (
    <div className="min-w-0 space-y-0.5">
      <dt className="font-medium">{term}</dt>
      <dd className="min-w-0">{children}</dd>
      {hint ? <dd className="text-xs text-muted-foreground">{hint}</dd> : null}
    </div>
  );
}
