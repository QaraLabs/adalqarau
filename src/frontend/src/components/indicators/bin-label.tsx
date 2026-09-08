import { Link } from "@tanstack/react-router";
import { Building2 } from "lucide-react";
import { useState } from "react";
import {
  Popover,
  PopoverContent,
  PopoverTrigger,
} from "@/components/ui/popover";
import { useSearchCompanies } from "@/lib/api/company-indicators";
import { useAuth } from "@/lib/auth-context";
import { localizedName } from "@/lib/localized-domain";
import { m } from "@/paraglide/messages.js";
import { getLocale } from "@/paraglide/runtime.js";

interface BinLabelProps {
  bin: string;
  name?: string; // if already known, skip fetch
  linkable?: boolean; // if true, clicking navigates to company search
}

export function BinLabel({ bin, name, linkable = false }: BinLabelProps) {
  const [open, setOpen] = useState(false);
  const [hovered, setHovered] = useState(false);
  const { isAuthenticated } = useAuth();
  const locale = getLocale();
  const { data } = useSearchCompanies(
    { query: bin },
    (hovered || open) && !name && isAuthenticated && /^\d{12}$/.test(bin),
  );
  const companyName =
    name ||
    localizedName(
      data?.companies?.find((result) => result.company?.bin === bin)?.company,
      locale,
    );

  const trigger = (
    <button
      className="font-mono text-xs text-foreground/80 transition-colors hover:text-foreground hover:underline"
      onMouseEnter={() => setHovered(true)}
      onFocus={() => setHovered(true)}
      onClick={() => setOpen(true)}
    >
      {bin}
    </button>
  );

  return (
    <Popover open={open} onOpenChange={setOpen}>
      <PopoverTrigger asChild>{trigger}</PopoverTrigger>
      <PopoverContent className="w-64 p-3" side="top">
        <div className="flex items-start gap-2">
          <Building2 className="mt-0.5 h-4 w-4 shrink-0 text-muted-foreground" />
          <div className="min-w-0">
            <p className="text-sm leading-tight font-medium">
              {companyName || bin}
            </p>
            <p className="mt-0.5 text-xs text-muted-foreground">
              {m.common_bin()}: {bin}
            </p>
            {linkable && (
              <Link
                to="/indicators/company-search"
                search={{ bin, tab: "indicators" }}
                className="mt-1 inline-block text-xs text-sky-600 underline-offset-4 hover:text-sky-500 hover:underline dark:text-sky-400 dark:hover:text-sky-300"
                onClick={() => setOpen(false)}
              >
                {m.common_open_profile()} →
              </Link>
            )}
          </div>
        </div>
      </PopoverContent>
    </Popover>
  );
}
