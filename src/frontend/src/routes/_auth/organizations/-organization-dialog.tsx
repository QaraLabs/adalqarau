import { Link } from "@tanstack/react-router";
import { ArrowUpRight } from "lucide-react";
import { useState } from "react";
import { Button } from "@/components/ui/button";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
import { m } from "@/paraglide/messages.js";
import type { OrganizationSearch } from "./-organization-profile";
import { OrganizationProfile } from "./-organization-profile";

/**
 * An organization's page shown over the page the analyst came from, so the
 * list behind keeps its filters and scroll position. The tab, year and
 * indicator selection are local here; the header link carries them to the
 * full page, where they live in the URL.
 */
export function OrganizationDialog({
  bin,
  onClose,
}: {
  bin: string;
  onClose: () => void;
}) {
  const [search, setSearch] = useState<OrganizationSearch>({});

  return (
    <Dialog open onOpenChange={(open) => !open && onClose()}>
      {/* Organization links also sit inside other dialogs, so this one is
          lifted above the default dialog layer. */}
      <DialogContent
        overlayClassName="z-60"
        className="z-60 grid h-[90dvh] grid-rows-[auto_minmax(0,1fr)] gap-0 overflow-hidden p-0 sm:max-w-6xl"
      >
        <DialogHeader className="flex-row items-center justify-between gap-3 border-b px-6 py-3 pr-14">
          <DialogTitle>{m.organization_dialog_title()}</DialogTitle>
          <DialogDescription className="sr-only">{bin}</DialogDescription>
          <Button asChild variant="outline" size="sm">
            <Link to="/organizations/$bin" params={{ bin }} search={search}>
              {m.organization_open_page()}
              <ArrowUpRight data-icon="inline-end" />
            </Link>
          </Button>
        </DialogHeader>
        <div className="min-w-0 overflow-y-auto px-6 py-6">
          <OrganizationProfile
            bin={bin}
            search={search}
            onSearchChange={(patch) =>
              setSearch((previous) => ({ ...previous, ...patch }))
            }
          />
        </div>
      </DialogContent>
    </Dialog>
  );
}
