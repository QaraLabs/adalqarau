import {
  createFileRoute,
  Link,
  Outlet,
  useNavigate,
  useRouterState,
} from "@tanstack/react-router";
import { PanelLeftClose, PanelLeftOpen } from "lucide-react";
import { Fragment, useState } from "react";
import { IndicatorCode } from "@/components/indicators/indicator-code";
import { Button } from "@/components/ui/button";
import {
  Select,
  SelectContent,
  SelectGroup,
  SelectItem,
  SelectLabel,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import { getActiveIndicatorNavItem, useIndicatorNav } from "@/lib/bindings";
import { cn } from "@/lib/utils";
import { m } from "@/paraglide/messages.js";

export const Route = createFileRoute("/_auth/indicators")({
  staticData: { wide: true },
  component: IndicatorsSection,
});

const CATALOG_VALUE = "catalog";

/**
 * The indicators section: 17 lists that share one local navigation. On wide
 * screens it is a collapsible column; on narrow screens a select, so the
 * list keeps the full width.
 */
function IndicatorsSection() {
  const navigation = useIndicatorNav();
  const navigate = useNavigate();
  const location = useRouterState({ select: (state) => state.location });
  const active = getActiveIndicatorNavItem(
    navigation,
    location.pathname,
    location.search.indicator,
  );
  const [open, setOpen] = useState(true);

  return (
    <div className="flex min-w-0 gap-6">
      {open ? (
        <nav
          aria-label={m.common_risk_indicators()}
          className="sticky top-32 hidden max-h-[calc(100dvh-9rem)] w-64 shrink-0 flex-col overflow-y-auto lg:flex"
        >
          <div className="mb-2 flex items-center justify-between gap-2">
            <Link
              to="/indicators"
              activeOptions={{ exact: true }}
              className="rounded-md px-2 py-1.5 text-sm font-medium hover:bg-muted data-[status=active]:bg-muted"
            >
              {m.nav_all_indicators()}
            </Link>
            <Button
              type="button"
              variant="ghost"
              size="icon"
              aria-label={m.nav_hide_section_menu()}
              title={m.nav_hide_section_menu()}
              onClick={() => setOpen(false)}
            >
              <PanelLeftClose />
            </Button>
          </div>
          <ul className="flex flex-col gap-0.5">
            {navigation.map((item, index) => (
              <Fragment key={item.key}>
                {navigation[index - 1]?.group !== item.group ? (
                  <li className="mt-3 border-t px-2 pt-4 pb-1 text-xs font-semibold text-foreground first:mt-0 first:border-t-0 first:pt-0">
                    {item.group}
                  </li>
                ) : null}
                <li>
                  <Link
                    to={item.to}
                    search={item.search ?? {}}
                    aria-current={active?.key === item.key ? "page" : undefined}
                    className={cn(
                      "flex items-start gap-2 rounded-md px-2 py-1.5 text-sm leading-snug text-muted-foreground transition-colors hover:bg-muted hover:text-foreground focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none",
                      active?.key === item.key &&
                        "bg-muted font-medium text-foreground",
                    )}
                  >
                    <IndicatorCode code={item.code} />
                    {item.label}
                  </Link>
                </li>
              </Fragment>
            ))}
          </ul>
        </nav>
      ) : null}
      <div className="flex min-w-0 flex-1 flex-col gap-4">
        <div className="flex items-center gap-2">
          {open ? null : (
            <Button
              type="button"
              variant="ghost"
              size="icon"
              className="hidden lg:inline-flex"
              aria-label={m.nav_show_section_menu()}
              title={m.nav_show_section_menu()}
              onClick={() => setOpen(true)}
            >
              <PanelLeftOpen />
            </Button>
          )}
          <Select
            value={active?.key ?? CATALOG_VALUE}
            onValueChange={(value) => {
              const item = navigation.find((entry) => entry.key === value);
              void navigate(
                item
                  ? { to: item.to, search: item.search ?? {} }
                  : { to: "/indicators" },
              );
            }}
          >
            <SelectTrigger
              className="w-full sm:w-96 lg:hidden"
              aria-label={m.common_risk_indicators()}
            >
              <SelectValue />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value={CATALOG_VALUE}>
                {m.nav_all_indicators()}
              </SelectItem>
              {groupByLabel(navigation).map(([group, items]) => (
                <SelectGroup key={group}>
                  <SelectLabel>{group}</SelectLabel>
                  {items.map((item) => (
                    <SelectItem key={item.key} value={item.key}>
                      <IndicatorCode code={item.code} />
                      {item.label}
                    </SelectItem>
                  ))}
                </SelectGroup>
              ))}
            </SelectContent>
          </Select>
        </div>
        <Outlet />
      </div>
    </div>
  );
}

function groupByLabel<T extends { group: string }>(items: readonly T[]) {
  const groups = new Map<string, T[]>();
  for (const item of items) {
    groups.set(item.group, [...(groups.get(item.group) ?? []), item]);
  }
  return [...groups.entries()];
}
