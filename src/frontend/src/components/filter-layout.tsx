import type { ReactNode } from "react";
import { X } from "lucide-react";
import { useId } from "react";
import { Button } from "@/components/ui/button";
import { Field, FieldGroup } from "@/components/ui/field";
import { cn } from "@/lib/utils";
import { m } from "@/paraglide/messages.js";

interface FilterGridProps {
  className?: string;
  children: ReactNode;
}

interface FilterFieldProps {
  label: ReactNode;
  className?: string;
  children: ReactNode;
}

interface FilterActionsProps {
  className?: string;
  children: ReactNode;
}

export interface ActiveFilter {
  id: string;
  label: string;
  value: string;
  onRemove: () => void;
}

interface ActiveFiltersProps {
  filters: ActiveFilter[];
  appliedLabel: string;
  clearAllLabel: string;
  onClearAll: () => void;
  className?: string;
}

function FilterGrid({ className, children }: FilterGridProps) {
  return (
    <FieldGroup
      className={cn(
        "grid grid-cols-[repeat(auto-fit,minmax(220px,1fr))] gap-3",
        className,
      )}
    >
      {children}
    </FieldGroup>
  );
}

function FilterField({ label, className, children }: FilterFieldProps) {
  const labelId = useId();

  return (
    <Field className={cn("min-w-0 gap-1", className)} aria-labelledby={labelId}>
      <span id={labelId} className="text-xs leading-none font-medium">
        {label}
      </span>
      {children}
    </Field>
  );
}

function FilterActions({ className, children }: FilterActionsProps) {
  return (
    <div className={cn("flex flex-wrap items-center gap-2", className)}>
      {children}
    </div>
  );
}

function ActiveFilters({
  filters,
  appliedLabel,
  clearAllLabel,
  onClearAll,
  className,
}: ActiveFiltersProps) {
  if (!filters.length) return null;

  return (
    <div
      role="group"
      className={cn("flex flex-wrap items-center gap-2", className)}
      aria-label={appliedLabel}
    >
      <span className="text-xs text-muted-foreground">
        {appliedLabel}: {filters.length}
      </span>
      {filters.map((filter) => (
        <Button
          key={filter.id}
          type="button"
          variant="outline"
          size="xs"
          onClick={filter.onRemove}
          aria-label={m.filter_remove({
            label: filter.label,
            value: filter.value,
          })}
        >
          <span className="font-medium">{filter.label}:</span> {filter.value}
          <X data-icon="inline-end" />
        </Button>
      ))}
      <Button type="button" variant="ghost" size="xs" onClick={onClearAll}>
        {clearAllLabel}
      </Button>
    </div>
  );
}

export { ActiveFilters, FilterGrid, FilterField, FilterActions };
