import type { ReactNode } from "react";
import { Field, FieldGroup, FieldLabel } from "@/components/ui/field";
import { cn } from "@/lib/utils";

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
  return (
    <Field className={cn("min-w-0 gap-1", className)}>
      <FieldLabel className="text-xs">{label}</FieldLabel>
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

export { FilterGrid, FilterField, FilterActions };
