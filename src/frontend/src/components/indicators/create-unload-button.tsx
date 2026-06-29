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
import { useCreateUnload } from "@/lib/api/unloads";
import { useAuth } from "@/lib/auth-context";
import { getLocale } from "@/paraglide/runtime.js";

const PAGE_SIZE = 20;
const MAX_PAGES = 200;

const copyByLocale = {
  ru: {
    unload: "Выгрузка",
    title: "Запросить выгрузку",
    description: "Подтвердите параметры выгрузки",
    request: "Запрос:",
    pages: "Страницы:",
    currentPage: (page: number) => `Текущая страница (${page})`,
    extended: "Расширенная",
    pageCount: (maxPages: number) => `Кол-во страниц (макс. ${maxPages}):`,
    records: (records: number) => `${records} записей`,
    cancel: "Отмена",
    creating: "Создание...",
    submit: "Подтвердить",
  },
  en: {
    unload: "Export",
    title: "Request export",
    description: "Confirm export parameters",
    request: "Query:",
    pages: "Pages:",
    currentPage: (page: number) => `Current page (${page})`,
    extended: "Extended",
    pageCount: (maxPages: number) => `Page count (max. ${maxPages}):`,
    records: (records: number) => `${records} records`,
    cancel: "Cancel",
    creating: "Creating...",
    submit: "Confirm",
  },
  kk: {
    unload: "Экспорт",
    title: "Экспортты сұрау",
    description: "Экспорт параметрлерін растаңыз",
    request: "Сұрау:",
    pages: "Беттер:",
    currentPage: (page: number) => `Ағымдағы бет (${page})`,
    extended: "Кеңейтілген",
    pageCount: (maxPages: number) => `Бет саны (ең көбі ${maxPages}):`,
    records: (records: number) => `${records} жазба`,
    cancel: "Бас тарту",
    creating: "Жасалуда...",
    submit: "Растау",
  },
} as const;

interface CreateUnloadButtonProps {
  indicator: number;
  disabled?: boolean;
  page: number;
  year?: number;
  searchText?: string;
  searchVariant?: "id" | "customer" | "supplier";
}

export function CreateUnloadButton({
  indicator,
  disabled,
  page,
  year,
  searchText,
  searchVariant,
}: CreateUnloadButtonProps) {
  const { user, isViewer } = useAuth();
  const locale = getLocale();
  const copy = copyByLocale[locale];
  const [open, setOpen] = useState(false);
  const [tab, setTab] = useState<"current" | "extended">("current");
  const [selectedPages, setSelectedPages] = useState(10);
  const mutation = useCreateUnload({
    onSuccess: () => setOpen(false),
  });

  if (isViewer) return null;

  const handleSubmit = () => {
    if (!user || year == null) return;
    const isCurrentPage = tab === "current";
    mutation.mutate(
      {
        indicator,
        author: user.username,
        request: {
          page: isCurrentPage ? page : 1,
          limit: isCurrentPage
            ? PAGE_SIZE
            : Math.min(selectedPages, MAX_PAGES) * PAGE_SIZE,
          isFetchAll: false,
          year,
          searchText: searchText
            ? {
                id: searchVariant === "id" ? searchText : undefined,
                customer: searchVariant === "customer" ? searchText : undefined,
                supplier: searchVariant === "supplier" ? searchText : undefined,
              }
            : undefined,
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
        {copy.unload}
      </Button>

      <Dialog open={open} onOpenChange={setOpen}>
        <DialogContent className="max-w-sm">
          <DialogHeader>
            <DialogTitle>{copy.title}</DialogTitle>
            <DialogDescription>{copy.description}</DialogDescription>
          </DialogHeader>

          {searchText && (
            <p className="text-sm text-muted-foreground">
              {copy.request}{" "}
              <code className="rounded bg-muted px-1 py-0.5 text-xs">
                {searchVariant}:{searchText}
              </code>
            </p>
          )}

          <div className="space-y-3">
            <p className="text-sm font-medium">{copy.pages}</p>
            <div className="flex flex-col gap-2">
              <label className="flex cursor-pointer items-center gap-2">
                <input
                  type="radio"
                  checked={tab === "current"}
                  onChange={() => setTab("current")}
                />
                <span className="text-sm">{copy.currentPage(page)}</span>
              </label>
              <label className="flex cursor-pointer items-center gap-2">
                <input
                  type="radio"
                  checked={tab === "extended"}
                  onChange={() => setTab("extended")}
                />
                <span className="text-sm">{copy.extended}</span>
              </label>
            </div>
            {tab === "extended" && (
              <div className="flex items-center gap-2">
                <Label htmlFor="pages-count" className="shrink-0 text-sm">
                  {copy.pageCount(MAX_PAGES)}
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
                  ({copy.records(selectedPages * PAGE_SIZE)})
                </span>
              </div>
            )}
          </div>

          <DialogFooter>
            <Button variant="outline" onClick={() => setOpen(false)}>
              {copy.cancel}
            </Button>
            <Button onClick={handleSubmit} disabled={mutation.isPending}>
              {mutation.isPending ? copy.creating : copy.submit}
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </>
  );
}
