import type { ComponentProps } from "react";
import { Link } from "@tanstack/react-router";
import type { IndicatorSlug } from "@/lib/indicator-evidence";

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
