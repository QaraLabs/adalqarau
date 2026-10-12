import type { ComponentProps } from "react";
import { Link } from "@tanstack/react-router";
import { cn } from "@/lib/utils";

/**
 * Opens an organization in a dialog over the current page. The location is
 * masked as the organization page: the address bar and "open in new tab" use
 * that page, and a reload opens it in full.
 */
export function OrganizationLink({
  bin,
  ...props
}: { bin: string } & Pick<
  ComponentProps<"a">,
  "className" | "title" | "onClick" | "children"
>) {
  return (
    <Link
      to="."
      search={(previous: Record<string, unknown>) => ({
        ...previous,
        org: bin,
      })}
      mask={{
        to: "/organizations/$bin",
        params: { bin },
        unmaskOnReload: true,
      }}
      resetScroll={false}
      {...props}
    />
  );
}

/**
 * An organization in a table or list: one click opens it in a
 * dialog. The name is clamped to two lines so long official names do not stretch rows; the full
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
    <OrganizationLink
      bin={bin}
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
    </OrganizationLink>
  );
}
