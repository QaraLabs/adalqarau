import { Download } from "lucide-react";
import { useState } from "react";
import {
  NumberField,
  NumberFieldDecrement,
  NumberFieldGroup,
  NumberFieldIncrement,
  NumberFieldInput,
} from "@/components/reui/number-field";
import { Button } from "@/components/ui/button";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
import { Label } from "@/components/ui/label";
import type { CommonFiltersInput, SortCriteriaInput } from "@/lib/api/proto";
import { useCreateUnload } from "@/lib/api/unloads";
import type { UnloadRequestInput } from "@/lib/api/unloads";
import { useAuth } from "@/lib/auth-context";
import { m } from "@/paraglide/messages.js";

const PAGE_SIZE = 20;
const MAX_PAGES = 200;

interface CreateUnloadButtonProps {
  indicator: number;
  disabled?: boolean;
  page: number;
  year?: number;
  searchText?: string;
  searchVariant?: "id" | "customer" | "supplier";
  commonFilters?: CommonFiltersInput;
  sort?: SortCriteriaInput;
  request?: UnloadRequestInput;
}

export function CreateUnloadButton({
  indicator,
  disabled,
  page,
  year,
  searchText,
  searchVariant,
  commonFilters,
  sort,
  request,
}: CreateUnloadButtonProps) {
  const { user } = useAuth();
  const [open, setOpen] = useState(false);
  const [tab, setTab] = useState<"current" | "extended">("current");
  const [selectedPages, setSelectedPages] = useState(10);
  const mutation = useCreateUnload({
    onSuccess: () => setOpen(false),
  });

  const handleSubmit = () => {
    if (!user || year == null) return;
    const isCurrentPage = tab === "current";
    mutation.mutate(
      {
        indicator,
        author: user.username,
        request: {
          ...request,
          pagination: {
            page: isCurrentPage ? page : 1,
            limit: isCurrentPage
              ? PAGE_SIZE
              : Math.min(selectedPages, MAX_PAGES) * PAGE_SIZE,
          },
          isFetchAll: false,
          commonFilters: request?.commonFilters ??
            commonFilters ?? {
              years: [year],
              search: searchText
                ? {
                    id: searchVariant === "id" ? searchText : undefined,
                    customer:
                      searchVariant === "customer" ? searchText : undefined,
                    supplier:
                      searchVariant === "supplier" ? searchText : undefined,
                  }
                : undefined,
            },
          sort: request?.sort ?? sort,
        },
      },
      {
        onSuccess: () => setOpen(false),
      },
    );
  };

  return (
    <>
      <Button
        size="sm"
        variant="outline"
        disabled={disabled || year == null}
        onClick={() => setOpen(true)}
      >
        <Download data-icon="inline-start" />
        {m.create_unload_button_unload()}
      </Button>

      <Dialog open={open} onOpenChange={setOpen}>
        <DialogContent className="max-w-sm">
          <DialogHeader>
            <DialogTitle>{m.create_unload_button_title()}</DialogTitle>
            <DialogDescription>
              {m.create_unload_button_description()}
            </DialogDescription>
          </DialogHeader>

          {searchText && (
            <p className="text-sm text-muted-foreground">
              {m.create_unload_button_request()}{" "}
              <code className="rounded bg-muted px-1 py-0.5 text-xs">
                {searchVariant}:{searchText}
              </code>
            </p>
          )}

          <div className="space-y-3">
            <p className="text-sm font-medium">
              {m.create_unload_button_pages()}
            </p>
            <div className="flex flex-col gap-2">
              <label className="flex cursor-pointer items-center gap-2">
                <input
                  type="radio"
                  checked={tab === "current"}
                  onChange={() => setTab("current")}
                />
                <span className="text-sm">
                  {m.create_unload_button_current_page({ page })}
                </span>
              </label>
              <label className="flex cursor-pointer items-center gap-2">
                <input
                  type="radio"
                  checked={tab === "extended"}
                  onChange={() => setTab("extended")}
                />
                <span className="text-sm">
                  {m.create_unload_button_extended()}
                </span>
              </label>
            </div>
            {tab === "extended" && (
              <div className="flex items-center gap-2">
                <Label htmlFor="pages-count" className="shrink-0 text-sm">
                  {m.create_unload_button_page_count({ maxPages: MAX_PAGES })}
                </Label>
                <NumberField
                  id="pages-count"
                  min={1}
                  max={MAX_PAGES}
                  step={1}
                  value={selectedPages}
                  onValueChange={(value) => {
                    if (value !== null) {
                      setSelectedPages(Math.min(Math.max(1, value), MAX_PAGES));
                    }
                  }}
                  className="w-20"
                >
                  <NumberFieldGroup>
                    <NumberFieldDecrement />
                    <NumberFieldInput />
                    <NumberFieldIncrement />
                  </NumberFieldGroup>
                </NumberField>
                <span className="text-xs text-muted-foreground">
                  (
                  {m.create_unload_button_records({
                    records: selectedPages * PAGE_SIZE,
                  })}
                  )
                </span>
              </div>
            )}
          </div>

          <DialogFooter>
            <Button variant="outline" onClick={() => setOpen(false)}>
              {m.common_cancel()}
            </Button>
            <Button onClick={handleSubmit} disabled={mutation.isPending}>
              {mutation.isPending
                ? m.create_unload_button_creating()
                : m.create_unload_button_submit()}
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </>
  );
}
