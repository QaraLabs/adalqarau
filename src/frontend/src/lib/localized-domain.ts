import type { Locale } from "@/lib/locale";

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
  return pickRuKk(locale, contract.faktTradeMethod, contract.faktTradeMethodKk);
}
