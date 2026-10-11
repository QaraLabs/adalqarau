import { ArrowRight, Check, Search, TriangleAlert } from "lucide-react";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import { Block, ColorPair, Section } from "./showcase";

const ROLES = [
  ["Page", "background", "foreground"],
  ["Panel", "card", "card-foreground"],
  ["Floating layer", "popover", "popover-foreground"],
  ["Primary pill", "primary", "primary-foreground"],
  ["Secondary pill", "secondary", "secondary-foreground"],
  ["Muted text on pill", "muted", "muted-foreground"],
  ["Muted text on panel", "card", "muted-foreground"],
  ["Hover wash", "accent", "accent-foreground"],
  ["Error on page", "background", "destructive"],
] as const;

const PALETTE = [
  ["Paper", "background"],
  ["Beige panel", "card"],
  ["Pill", "secondary"],
  ["Pill hover", "secondary-hover"],
  ["Hairline", "border"],
  ["Field line", "input"],
  ["Focus", "ring"],
  ["Ink", "primary"],
  ["Data 1", "chart-1"],
  ["Data 2", "chart-2"],
  ["Data 3", "chart-3"],
  ["Data 4", "chart-4"],
  ["Data 5", "chart-5"],
] as const;

const TYPE = [
  {
    token: "type-headline-display",
    spec: "68 / 1.1 / 500 / -0.045em",
    use: "Landing hero",
    specimen: "Public spending, explained.",
  },
  {
    token: "type-headline-lg",
    spec: "44 / 48 / 500 / -0.045em",
    use: "Section headlines",
    specimen: "Every signal has evidence.",
  },
  {
    token: "type-headline-sm",
    spec: "24 / 30 / 500 / -0.045em",
    use: "Page titles in the app",
    specimen: "Suspicious contracts",
  },
  {
    token: "type-body-md",
    spec: "17 / 26 / 400 / -0.01em",
    use: "Ledes and long-form copy",
    specimen: "A risk signal is a reason to look closer, not a legal finding.",
  },
  {
    token: "type-label-md",
    spec: "15 / 600 / -0.01em",
    use: "Labels, block names",
    specimen: "Price anomalies",
  },
  {
    token: "text-sm",
    spec: "14 / 20 / 400",
    use: "Interface text, tables",
    specimen: "Contract 4821-KZ, signed 12 March 2026",
  },
  {
    token: "text-xs",
    spec: "13 / 17 / 400",
    use: "Captions, table headers",
    specimen: "Scores calculated on 10 October 2026",
  },
] as const;

const SPACING = [
  [1, "4px", "icon to label"],
  [2, "8px", "between related controls"],
  [3, "12px", "inside fields and rows"],
  [4, "16px", "between items in a group"],
  [6, "24px", "between groups on a page"],
  [8, "32px", "between blocks"],
  [16, "64px", "between sections"],
] as const;

const RADII = [
  ["rounded-sm", "6px", "chips: badges, menu items, tooltips"],
  ["rounded-md", "10px", "fields, menus, in-panel fragments"],
  ["rounded-lg", "12px", "panels: cards, dialogs, popovers"],
  ["rounded-4xl", "32px", "pills: buttons, toggles, tabs"],
] as const;

export function Foundations() {
  return (
    <Section
      id="foundations"
      title="Foundations."
      lede="Warm-white paper, beige panels and near-black ink. Depth comes from the panel against the page, never from a shadow."
    >
      <Block
        name="Color roles"
        when="Each surface with its foreground and the measured contrast."
      >
        <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
          {ROLES.map(([name, background, foreground]) => (
            <ColorPair
              key={name}
              name={name}
              background={background}
              foreground={foreground}
            />
          ))}
        </div>
      </Block>

      <Block
        name="Palette"
        when="The interface is achromatic. Hue belongs to data and risk levels only."
      >
        <ul className="grid grid-cols-2 gap-4 sm:grid-cols-4 lg:grid-cols-7">
          {PALETTE.map(([name, token]) => (
            <li key={token} className="flex flex-col gap-2">
              <span
                className="h-14 rounded-md border"
                style={{ backgroundColor: `var(--${token})` }}
              />
              <span className="text-sm font-medium">{name}</span>
              <span className="font-mono text-xs text-muted-foreground">
                --{token}
              </span>
            </li>
          ))}
        </ul>
      </Block>

      <Block
        name="Typography"
        when="Manrope for headlines at weight 500, Inter for everything else."
      >
        <Table>
          <TableHeader>
            <TableRow>
              <TableHead>Token</TableHead>
              <TableHead>Spec</TableHead>
              <TableHead>Use</TableHead>
              <TableHead>Specimen</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {TYPE.map((row) => (
              <TableRow key={row.token}>
                <TableCell className="font-mono text-xs">{row.token}</TableCell>
                <TableCell className="font-mono text-xs">{row.spec}</TableCell>
                <TableCell>{row.use}</TableCell>
                <TableCell className="max-w-md">
                  <span className={`block truncate ${row.token}`}>
                    {row.specimen}
                  </span>
                </TableCell>
              </TableRow>
            ))}
          </TableBody>
        </Table>
        <p className="max-w-2xl type-body-md">
          AdalQarau scores public contracts against a set of indicators. Open
          the{" "}
          <a className="text-link" href="#recipes">
            review queue
          </a>{" "}
          to see how a score is composed, then check the evidence for each
          factor such as{" "}
          <code className="font-mono text-sm">price_deviation</code> before
          drawing a conclusion.
        </p>
      </Block>

      <Block name="Spacing" when="A 4px base unit.">
        <ul className="flex flex-col gap-2">
          {SPACING.map(([step, value, use]) => (
            <li key={step} className="flex items-center gap-4">
              <span className="w-28 shrink-0 font-mono text-xs text-muted-foreground">
                {step} · {value}
              </span>
              <span
                className="h-3 shrink-0 rounded-sm bg-primary"
                style={{ width: value }}
              />
              <span className="text-sm">{use}</span>
            </li>
          ))}
        </ul>
      </Block>

      <Block name="Radius" when="Four steps, each tied to a kind of object.">
        <ul className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
          {RADII.map(([token, value, use]) => (
            <li key={token} className="flex flex-col gap-2">
              <span className={`h-20 bg-secondary ${token}`} />
              <span className="font-mono text-xs">
                {token} · {value}
              </span>
              <span className="text-sm text-muted-foreground">{use}</span>
            </li>
          ))}
        </ul>
      </Block>

      <Block
        name="Elevation"
        when="Three levels. Only floating layers cast a shadow."
      >
        <ul className="grid gap-4 sm:grid-cols-3">
          <li className="flex flex-col gap-2">
            <span className="h-24 rounded-lg bg-card" />
            <span className="text-sm font-medium">Panel</span>
            <span className="text-sm text-muted-foreground">
              Beige fill, no border: cards, bands.
            </span>
          </li>
          <li className="flex flex-col gap-2">
            <span className="flex h-24 items-center justify-center rounded-lg bg-card">
              <span className="h-12 w-2/3 rounded-md bg-background ring-1 ring-border ring-inset" />
            </span>
            <span className="text-sm font-medium">Fragment</span>
            <span className="text-sm text-muted-foreground">
              White with a hairline ring: fields, tables, nested cards.
            </span>
          </li>
          <li className="flex flex-col gap-2">
            <span className="flex h-24 items-center justify-center">
              <span className="h-16 w-2/3 rounded-lg bg-popover shadow-lg ring-1 ring-foreground/5" />
            </span>
            <span className="text-sm font-medium">Floating</span>
            <span className="text-sm text-muted-foreground">
              The one drop shadow: menus, popovers, dialogs.
            </span>
          </li>
        </ul>
      </Block>

      <Block name="Motion" when="Only backgrounds and link colour animate.">
        <Table>
          <TableHeader>
            <TableRow>
              <TableHead>Token</TableHead>
              <TableHead>Value</TableHead>
              <TableHead>Use</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            <TableRow>
              <TableCell className="font-mono text-xs">duration-100</TableCell>
              <TableCell>100ms</TableCell>
              <TableCell>Pill backgrounds, row and card hovers</TableCell>
            </TableRow>
            <TableRow>
              <TableCell className="font-mono text-xs">duration-200</TableCell>
              <TableCell>200ms ease-out</TableCell>
              <TableCell>Link colour, field focus ring</TableCell>
            </TableRow>
            <TableRow>
              <TableCell className="font-mono text-xs">ease-travel</TableCell>
              <TableCell>cubic-bezier(.19, 1, .22, 1)</TableCell>
              <TableCell>Anything that changes position</TableCell>
            </TableRow>
          </TableBody>
        </Table>
      </Block>

      <Block
        name="Icons"
        when="Lucide, sized by the component that holds them."
      >
        <div className="flex items-center gap-6">
          <span className="flex items-center gap-3">
            <Search className="size-3" />
            <Check className="size-4" />
            <ArrowRight className="size-5" />
            <TriangleAlert className="size-6" />
          </span>
          <span className="flex items-center gap-3 text-muted-foreground">
            <Search className="size-3" />
            <Check className="size-4" />
            <ArrowRight className="size-5" />
            <TriangleAlert className="size-6" />
          </span>
        </div>
      </Block>
    </Section>
  );
}
