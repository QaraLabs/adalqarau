import type { ReactNode } from "react";
import { BookOpenCheck, FlaskConical, ServerCog } from "lucide-react";
import { Badge } from "@/components/ui/badge";
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import { ToggleGroup, ToggleGroupItem } from "@/components/ui/toggle-group";
import { m } from "@/paraglide/messages.js";
import { getLocale } from "@/paraglide/runtime.js";

export const HAZARD_CODES = [
  "H1",
  "H2",
  "H3",
  "H4",
  "H5",
  "H6",
  "H7",
  "H8",
] as const;

export type HazardCode = (typeof HAZARD_CODES)[number];

export const HAZARDS: Record<
  HazardCode,
  { name: () => string; description: () => string }
> = {
  H1: { name: m.lab_hazard_h1_name, description: m.lab_hazard_h1_description },
  H2: { name: m.lab_hazard_h2_name, description: m.lab_hazard_h2_description },
  H3: { name: m.lab_hazard_h3_name, description: m.lab_hazard_h3_description },
  H4: { name: m.lab_hazard_h4_name, description: m.lab_hazard_h4_description },
  H5: { name: m.lab_hazard_h5_name, description: m.lab_hazard_h5_description },
  H6: { name: m.lab_hazard_h6_name, description: m.lab_hazard_h6_description },
  H7: { name: m.lab_hazard_h7_name, description: m.lab_hazard_h7_description },
  H8: { name: m.lab_hazard_h8_name, description: m.lab_hazard_h8_description },
};

export const LAB_METHODS = [
  {
    code: "M2",
    to: "/lab/funnel",
    title: m.lab_funnel_title,
    summary: m.lab_funnel_summary,
    hazards: ["H1", "H2", "H5"],
  },
  {
    code: "M4",
    to: "/lab/combinations",
    title: m.lab_combos_title,
    summary: m.lab_combos_summary,
    hazards: ["H3", "H4"],
  },
  {
    code: "M5",
    to: "/lab/explanation",
    title: m.lab_explain_title,
    summary: m.lab_explain_summary,
    hazards: ["H6", "H7"],
  },
  {
    code: "M6",
    to: "/lab/provenance",
    title: m.lab_prov_title,
    summary: m.lab_prov_summary,
    hazards: ["H7", "H8"],
  },
] as const satisfies readonly {
  code: string;
  to: string;
  title: () => string;
  summary: () => string;
  hazards: readonly HazardCode[];
}[];

export type LabMethodCode = (typeof LAB_METHODS)[number]["code"];

/** Persistent notice shown above every lab page. */
export function LabBanner() {
  return (
    <div
      role="note"
      className="flex items-start gap-3 rounded-2xl border border-dashed border-amber-500/60 bg-amber-500/10 px-4 py-3 text-sm"
    >
      <FlaskConical
        aria-hidden
        className="mt-0.5 size-4 shrink-0 text-amber-700 dark:text-amber-400"
      />
      <div className="min-w-0 space-y-0.5">
        <p className="font-semibold">{m.lab_banner()}</p>
        <p className="text-muted-foreground">{m.lab_banner_detail()}</p>
      </div>
    </div>
  );
}

export function HazardBadges({ codes }: { codes: readonly HazardCode[] }) {
  return (
    <ul className="flex flex-wrap gap-1.5" aria-label={m.lab_hazards_label()}>
      {codes.map((code) => (
        <li key={code}>
          <Badge variant="outline">
            {code} {HAZARDS[code].name()}
          </Badge>
        </li>
      ))}
    </ul>
  );
}

/** Frame of one method page: title, hazards, and the analyst-facing intro. */
export function LabMethodPage({
  code,
  children,
}: {
  code: LabMethodCode;
  children: ReactNode;
}) {
  const method = LAB_METHODS.find((item) => item.code === code);
  if (!method) return null;
  return (
    <article className="flex min-w-0 flex-col gap-6">
      <header className="space-y-3">
        <h1 className="text-2xl font-semibold">
          <span className="text-muted-foreground">{method.code}</span>{" "}
          {method.title()}
        </h1>
        <HazardBadges codes={method.hazards} />
      </header>
      {children}
    </article>
  );
}

export function LabIntro({ children }: { children: ReactNode }) {
  return (
    <section className="max-w-3xl space-y-1">
      <h2 className="text-sm font-semibold text-muted-foreground">
        {m.lab_section_learns()}
      </h2>
      <p className="text-sm leading-6">{children}</p>
    </section>
  );
}

export function ReadingRules({ items }: { items: readonly string[] }) {
  return (
    <Card size="sm">
      <CardHeader>
        <CardTitle className="flex items-center gap-2">
          <BookOpenCheck aria-hidden className="size-4" />
          {m.lab_section_reading_rules()}
        </CardTitle>
      </CardHeader>
      <CardContent>
        <ol className="list-decimal space-y-2 pl-5 text-sm leading-6">
          {items.map((item) => (
            <li key={item}>{item}</li>
          ))}
        </ol>
      </CardContent>
    </Card>
  );
}

export type BackendRequirement = {
  /** API field or endpoint identifier; not localized. */
  field: string;
  note: string;
};

export function BackendRequirements({
  items,
}: {
  items: readonly BackendRequirement[];
}) {
  return (
    <Card size="sm">
      <CardHeader>
        <CardTitle className="flex items-center gap-2">
          <ServerCog aria-hidden className="size-4" />
          {m.lab_section_backend()}
        </CardTitle>
        <CardDescription>{m.lab_section_backend_hint()}</CardDescription>
      </CardHeader>
      <CardContent>
        <dl className="space-y-3 text-sm">
          {items.map((item) => (
            <div key={item.field} className="min-w-0 space-y-1">
              <dt>
                <code className="rounded bg-muted px-1.5 py-0.5 font-mono text-xs break-all">
                  {item.field}
                </code>
              </dt>
              <dd className="leading-6 text-muted-foreground">{item.note}</dd>
            </div>
          ))}
        </dl>
      </CardContent>
    </Card>
  );
}

/** Two-column footer for reading rules and backend requirements. */
export function LabFooter({ children }: { children: ReactNode }) {
  return <div className="grid min-w-0 gap-4 lg:grid-cols-2">{children}</div>;
}

const decimalFormatters = new Map<string, Intl.NumberFormat>();

/** Fixed-precision number in the active locale. */
export function formatFixed(value: number, digits: number) {
  const locale = getLocale();
  const key = `${locale}:${digits}`;
  let formatter = decimalFormatters.get(key);
  if (!formatter) {
    formatter = new Intl.NumberFormat(locale, {
      minimumFractionDigits: digits,
      maximumFractionDigits: digits,
    });
    decimalFormatters.set(key, formatter);
  }
  return formatter.format(value);
}

/** Labeled single-choice switch between synthetic fixture scenarios. */
export function ScenarioToggle<T extends string>({
  options,
  value,
  onChange,
}: {
  options: readonly { value: T; label: string }[];
  value: T;
  onChange: (value: T) => void;
}) {
  return (
    <div className="flex min-w-0 flex-wrap items-center gap-3">
      <span id="lab-scenario-label" className="text-sm font-medium">
        {m.lab_scenario_label()}
      </span>
      <ToggleGroup
        type="single"
        variant="outline"
        aria-labelledby="lab-scenario-label"
        value={value}
        onValueChange={(next) => {
          const option = options.find((item) => item.value === next);
          if (option) onChange(option.value);
        }}
        className="flex-wrap"
      >
        {options.map((option) => (
          <ToggleGroupItem key={option.value} value={option.value}>
            {option.label}
          </ToggleGroupItem>
        ))}
      </ToggleGroup>
    </div>
  );
}
