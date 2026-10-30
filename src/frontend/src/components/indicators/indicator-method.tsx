import type { ComponentProps } from "react";
import { Link } from "@tanstack/react-router";
import katex from "katex";
import "katex/dist/katex.min.css";
import { ArrowUpRight } from "lucide-react";
import { useMemo } from "react";
import { Button } from "@/components/ui/button";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
import type {
  IndicatorEvidenceItem,
  IndicatorSlug,
} from "@/lib/indicator-evidence";
import { getIndicatorEvidence } from "@/lib/indicator-evidence";
import { cn } from "@/lib/utils";
import { m } from "@/paraglide/messages.js";
import { getLocale } from "@/paraglide/runtime.js";

type EvidenceLabels = ReturnType<typeof getIndicatorEvidence>["labels"];

function MathFormula({ value }: { value: string }) {
  const html = useMemo(
    () =>
      katex.renderToString(value, {
        displayMode: true,
        throwOnError: false,
        strict: false,
      }),
    [value],
  );

  return (
    <div
      className="flex min-w-0 justify-center [&_.katex]:text-[1rem] [&_.katex-display]:my-0 [&_.katex-display]:max-w-full"
      dangerouslySetInnerHTML={{ __html: html }}
    />
  );
}

/**
 * How one indicator works: its rule and signal threshold, formula, rationale
 * and limitations. Shared by the FAQ methodology section and the dialog that
 * indicator pages open over themselves.
 */
export function IndicatorMethod({
  item,
  labels,
  className,
}: {
  item: IndicatorEvidenceItem;
  labels: EvidenceLabels;
  className?: string;
}) {
  return (
    <dl className={cn("space-y-4 text-sm leading-6", className)}>
      <div>
        <dt className="font-medium">{labels.rule}</dt>
        <dd className="mt-1 text-muted-foreground">{item.rule}</dd>
        {item.signal ? (
          <dd className="mt-1 text-muted-foreground">
            <span className="font-medium text-foreground">
              {labels.signal}:
            </span>{" "}
            {item.signal}
          </dd>
        ) : null}
        {item.formula ? (
          <dd className="mt-3 rounded-md bg-muted px-4 py-3 text-foreground">
            <MathFormula value={item.formula} />
          </dd>
        ) : null}
      </div>
      <div>
        <dt className="font-medium">{labels.rationale}</dt>
        <dd className="mt-1 text-muted-foreground">{item.rationale}</dd>
      </div>
      <div>
        <dt className="font-medium">{labels.limitations}</dt>
        <dd className="mt-1 text-muted-foreground">{item.limitations}</dd>
      </div>
    </dl>
  );
}

/**
 * Opens an indicator's methodology in a dialog over the current page. The
 * location is masked as its FAQ entry: the address bar and "open in new tab"
 * use that page, and a reload opens it in full.
 */
export function IndicatorMethodLink({
  indicator,
  ...props
}: { indicator: IndicatorSlug } & Pick<
  ComponentProps<"a">,
  "className" | "children"
>) {
  return (
    <Link
      to="."
      search={(previous: Record<string, unknown>) => ({
        ...previous,
        method: indicator,
      })}
      mask={{ to: "/faq", hash: indicator, unmaskOnReload: true }}
      resetScroll={false}
      {...props}
    />
  );
}

export function IndicatorMethodDialog({
  indicator,
  onClose,
}: {
  indicator: IndicatorSlug;
  onClose: () => void;
}) {
  const { labels, item } = getIndicatorEvidence(indicator, getLocale());

  return (
    <Dialog open onOpenChange={(open) => !open && onClose()}>
      <DialogContent className="max-h-[90dvh] overflow-y-auto sm:max-w-2xl">
        <DialogHeader>
          <DialogTitle>{item.title}</DialogTitle>
          <DialogDescription>
            {m.indicator_layout_signal_note()}
          </DialogDescription>
        </DialogHeader>
        <IndicatorMethod item={item} labels={labels} />
        <DialogFooter>
          <Button asChild variant="outline" size="sm">
            <Link to="/faq" hash={indicator}>
              {m.indicator_method_open_faq()}
              <ArrowUpRight data-icon="inline-end" />
            </Link>
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}
