import { Link } from "@tanstack/react-router";
import { cn } from "@/lib/utils";

/**
 * An organization in a table or list: one click opens its page. The name is
 * clamped to two lines so long official names do not stretch rows; the full
 * name stays available as the tooltip. The BIN is shown under the name.
 */
export function CompanyLink({
  bin,
  name,
  className,
}: {
  bin: string;
  name?: string;
  className?: string;
}) {
  return (
    <Link
      to="/organizations/$bin"
      params={{ bin }}
      className={cn(
        "group block min-w-0 text-sm leading-5 underline-offset-4 focus-visible:rounded-sm focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none",
        className,
      )}
      title={name || bin}
      onClick={(event) => event.stopPropagation()}
    >
      <span className="line-clamp-2 break-words group-hover:underline">
        {name || bin}
      </span>
      {name ? (
        <span className="block font-mono text-xs text-muted-foreground">
          {bin}
        </span>
      ) : null}
    </Link>
  );
}
