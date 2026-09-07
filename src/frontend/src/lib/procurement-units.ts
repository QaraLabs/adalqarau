import unitNames from "@/lib/data/procurement-units.json";
import type { Locale } from "@/lib/locale";
import { m } from "@/paraglide/messages.js";

// Official OWS ref_units dictionary, checked 2026-09-07. Codes remain unchanged
// in API data; only their presentation uses these Russian/Kazakh labels.
const units: Readonly<Record<string, { ru: string; kk: string }>> = unitNames;

export function procurementUnitLabel(code: string | undefined, locale: Locale) {
  if (!code) return "—";
  const unit = units[code];
  if (!unit) return m.common_unit_code({ code });
  return locale === "kk" ? unit.kk || unit.ru : unit.ru || unit.kk;
}
