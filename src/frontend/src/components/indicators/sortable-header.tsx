import { ChevronDown, ChevronUp, ChevronsUpDown } from "lucide-react";
import { cn } from "@/lib/utils";
import { m } from "@/paraglide/messages.js";

interface SortableHeaderProps {
  field: string;
  sort: string;
  onSort: (sort: string) => void;
  className?: string;
  children: React.ReactNode;
}

export function SortableHeader({
  field,
  sort,
  onSort,
  className,
  children,
}: SortableHeaderProps) {
  const [currentField, currentOrder] = sort.split("::");
  const isActive = currentField === field;

  const handleClick = () => {
    if (!isActive) {
      onSort(`${field}::DESC`);
    } else if (currentOrder === "DESC") {
      onSort(`${field}::ASC`);
    } else {
      onSort("");
    }
  };

  const Icon = isActive
    ? currentOrder === "DESC"
      ? ChevronDown
      : ChevronUp
    : ChevronsUpDown;

  return (
    <button
      type="button"
      className={cn(
        "flex w-full items-center gap-1 transition-colors hover:text-foreground",
        className,
      )}
      onClick={handleClick}
    >
      {children}
      {isActive ? (
        <span className="sr-only">
          {currentOrder === "DESC"
            ? m.unloads_sort_desc()
            : m.unloads_sort_asc()}
        </span>
      ) : null}
      <Icon
        className={cn(
          "h-3.5 w-3.5 shrink-0",
          isActive ? "opacity-70" : "opacity-30",
        )}
      />
    </button>
  );
}
