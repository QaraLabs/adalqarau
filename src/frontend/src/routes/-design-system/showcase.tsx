import type { ReactNode } from "react";
import { useEffect, useRef, useState } from "react";
import { cn } from "@/lib/utils";

/** A top-level band of the page, addressable from the header anchors. */
export function Section({
  id,
  title,
  lede,
  children,
}: {
  id: string;
  title: string;
  lede: string;
  children: ReactNode;
}) {
  return (
    <section
      id={id}
      className="flex scroll-mt-24 flex-col gap-8 border-t pt-12"
    >
      <header className="flex max-w-2xl flex-col gap-3">
        <h2 className="type-headline-lg">{title}</h2>
        <p className="type-body-md text-muted-foreground">{lede}</p>
      </header>
      {children}
    </section>
  );
}

/** One component or foundation: its name, when to use it, then examples. */
export function Block({
  name,
  when,
  children,
}: {
  name: string;
  when?: string;
  children: ReactNode;
}) {
  return (
    <div className="flex min-w-0 flex-col gap-4">
      <div className="flex flex-col gap-1">
        <h3 className="type-label-md">{name}</h3>
        {when ? <p className="text-sm text-muted-foreground">{when}</p> : null}
      </div>
      {children}
    </div>
  );
}

/** A row of examples with an optional caption. */
export function Example({
  title,
  tone,
  className,
  children,
}: {
  title?: string;
  tone?: "dont";
  className?: string;
  children: ReactNode;
}) {
  return (
    <figure className="flex min-w-0 flex-col gap-2">
      {title ? (
        <figcaption
          className={cn(
            "font-mono text-xs text-muted-foreground",
            tone === "dont" && "text-destructive",
          )}
        >
          {title}
        </figcaption>
      ) : null}
      <div
        className={cn("flex min-w-0 flex-wrap items-center gap-3", className)}
      >
        {children}
      </div>
    </figure>
  );
}

const defaultStates = ["default", "hover", "focus", "active", "disabled"];

/** Variant × state table; states are pinned through `data-preview`. */
export function StateMatrix<TRow extends string>({
  rows,
  states = defaultStates,
  render,
}: {
  rows: ReadonlyArray<TRow>;
  states?: ReadonlyArray<string>;
  render: (row: TRow, state: string) => ReactNode;
}) {
  return (
    <div className="w-full overflow-x-auto">
      <table className="border-separate border-spacing-x-3 border-spacing-y-3">
        <thead>
          <tr>
            <th />
            {states.map((state) => (
              <th
                key={state}
                scope="col"
                className="text-left font-mono text-xs font-normal text-muted-foreground"
              >
                {state}
              </th>
            ))}
          </tr>
        </thead>
        <tbody>
          {rows.map((row) => (
            <tr key={row}>
              <th
                scope="row"
                className="pr-4 text-left font-mono text-xs font-normal text-muted-foreground"
              >
                {row}
              </th>
              {states.map((state) => (
                <td key={state}>{render(row, state)}</td>
              ))}
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}

/** Spread onto a component to pin a state without interaction. */
export function previewState(state: string) {
  if (state === "disabled") return { disabled: true };
  if (["hover", "focus", "active"].includes(state)) {
    return { "data-preview": state };
  }
  return {};
}

type Rgb = [number, number, number];

// Resolves any CSS color to sRGB by painting one pixel, compositing
// translucent colors over the backdrop as the browser would.
function toRgb(color: string, backdrop: string): Rgb | null {
  const canvas = document.createElement("canvas");
  canvas.width = canvas.height = 1;
  const context = canvas.getContext("2d", { willReadFrequently: true });
  if (!context) return null;
  context.fillStyle = backdrop;
  context.fillRect(0, 0, 1, 1);
  context.fillStyle = color;
  context.fillRect(0, 0, 1, 1);
  const [r, g, b] = context.getImageData(0, 0, 1, 1).data;
  return [r, g, b];
}

function toHex(rgb: Rgb) {
  return `#${rgb.map((value) => value.toString(16).padStart(2, "0")).join("")}`;
}

function luminance(rgb: Rgb) {
  const [r, g, b] = rgb.map((value) => {
    const channel = value / 255;
    return channel <= 0.03928
      ? channel / 12.92
      : ((channel + 0.055) / 1.055) ** 2.4;
  });
  return 0.2126 * r + 0.7152 * g + 0.0722 * b;
}

function contrast(a: Rgb, b: Rgb) {
  const [light, dark] = [luminance(a), luminance(b)].sort((x, y) => y - x);
  return (light + 0.05) / (dark + 0.05);
}

function wcagLevel(ratio: number) {
  if (ratio >= 7) return "AAA";
  if (ratio >= 4.5) return "AA";
  if (ratio >= 3) return "AA Large";
  return "Fail";
}

/** A surface with its foreground, resolved value and measured contrast. */
export function ColorPair({
  name,
  background,
  foreground,
}: {
  name: string;
  background: string;
  foreground: string;
}) {
  const ref = useRef<HTMLDivElement>(null);
  const [info, setInfo] = useState<{ ratio: number; bg: string } | null>(null);

  useEffect(() => {
    const element = ref.current;
    if (!element) return;
    // Re-measure when the theme class on <html> changes.
    const measure = () => {
      const style = getComputedStyle(element);
      const page = getComputedStyle(document.body).backgroundColor;
      const bg = toRgb(style.backgroundColor, page);
      if (!bg) return;
      const fg = toRgb(style.color, toHex(bg));
      if (fg) setInfo({ ratio: contrast(bg, fg), bg: toHex(bg) });
    };
    measure();
    const observer = new MutationObserver(measure);
    observer.observe(document.documentElement, { attributes: true });
    return () => observer.disconnect();
  }, []);

  return (
    <div className="flex flex-col overflow-hidden rounded-lg border">
      <div
        ref={ref}
        style={{
          backgroundColor: `var(--${background})`,
          color: `var(--${foreground})`,
        }}
        className="flex h-24 items-end justify-between p-4"
      >
        <span className="text-2xl font-medium">Aa</span>
        {info ? (
          <span className="font-mono text-xs">
            {info.ratio.toFixed(2)} {wcagLevel(info.ratio)}
          </span>
        ) : null}
      </div>
      <div className="flex flex-col gap-0.5 bg-background p-3">
        <span className="text-sm font-medium">{name}</span>
        <span className="font-mono text-xs text-muted-foreground">
          --{background} / --{foreground}
        </span>
        {info ? (
          <span className="font-mono text-xs text-muted-foreground">
            {info.bg}
          </span>
        ) : null}
      </div>
    </div>
  );
}
