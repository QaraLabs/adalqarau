import { Languages } from "lucide-react";
import { Button } from "@/components/ui/button";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu";
import { LOCALES } from "@/lib/locale";
import type { Locale } from "@/lib/locale";
import { m } from "@/paraglide/messages.js";
import {
  getLocale,
  setLocale as setParaglideLocale,
} from "@/paraglide/runtime.js";

const localeLabels: Record<Locale, () => string> = {
  ru: m.language_ru,
  en: m.language_en,
  kk: m.language_kk,
};

const localeShortLabels: Record<Locale, () => string> = {
  ru: m.language_short_ru,
  en: m.language_short_en,
  kk: m.language_short_kk,
};

export function LanguageSwitcher() {
  const locale = getLocale();

  return (
    <DropdownMenu>
      <DropdownMenuTrigger asChild>
        <Button
          type="button"
          variant="outline"
          size="sm"
          className="rounded-lg"
          aria-label={m.language_label()}
          title={m.language_label()}
        >
          <Languages data-icon="inline-start" />
          <span className="hidden sm:inline">
            {localeShortLabels[locale]()}
          </span>
        </Button>
      </DropdownMenuTrigger>
      <DropdownMenuContent align="end" className="w-40 rounded-xl">
        <DropdownMenuLabel>{m.language_label()}</DropdownMenuLabel>
        {LOCALES.map((item) => (
          <DropdownMenuItem
            key={item}
            onClick={() => setParaglideLocale(item)}
            className={item === locale ? "font-medium" : undefined}
          >
            {localeLabels[item]()}
          </DropdownMenuItem>
        ))}
      </DropdownMenuContent>
    </DropdownMenu>
  );
}
