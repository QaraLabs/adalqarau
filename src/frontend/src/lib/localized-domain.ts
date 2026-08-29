import type { Locale } from "@/lib/locale";
import { parseMessageJson } from "@/lib/message-json";
import { m } from "@/paraglide/messages.js";

type LocalizedName = {
  name?: string | null;
  nameKk?: string | null;
};

type LocalizedFullName = LocalizedName & {
  fullName?: string | null;
  fullNameKk?: string | null;
};

function pickRuKk(
  locale: Locale,
  ruValue?: string | null,
  kkValue?: string | null,
) {
  return locale === "kk" ? kkValue || ruValue || "" : ruValue || "";
}

export function localizedName(
  entity: LocalizedName | null | undefined,
  locale: Locale,
) {
  return pickRuKk(locale, entity?.name, entity?.nameKk);
}

export function localizedFullName(
  entity: LocalizedFullName | null | undefined,
  locale: Locale,
) {
  return pickRuKk(locale, entity?.fullName, entity?.fullNameKk);
}

export function localizedTradeMethod(
  contract: {
    faktTradeMethod?: string | null;
    faktTradeMethodKk?: string | null;
  },
  locale: Locale,
) {
  return localizedTradeMethodName(
    contract.faktTradeMethod,
    contract.faktTradeMethodKk,
    locale,
  );
}

export function localizedTradeMethodName(
  tradeMethod: string | null | undefined,
  tradeMethodKk: string | null | undefined,
  locale: Locale,
) {
  const source = tradeMethod?.trim() ?? "";
  if (locale === "ru") return source;
  if (locale === "kk" && tradeMethodKk?.trim()) return tradeMethodKk.trim();

  const labels = parseMessageJson<Record<string, string>>(
    m.trade_method_labels_json({}, { locale }),
  );
  return labels[source] || source;
}
