import type { SuspiciousContract } from "@/lib/api/suspicious-contracts";
import { formatTimestamp } from "@/lib/formatters";
import type { Locale } from "@/lib/locale";
import { parseRiskBand } from "@/lib/risk-band";
import type { SuspiciousContractsCopy } from "./-suspicious-contracts.copy";

const intlLocales: Record<Locale, string> = {
  ru: "ru-RU",
  en: "en-US",
  kk: "kk-KZ",
};

type SuspiciousContractWithLocalizedNames = SuspiciousContract & {
  customerNameKk?: string | null;
  supplierNameKk?: string | null;
};

type ParticipantWithLocalizedName =
  SuspiciousContract["participants"][number] & {
    supplierNameKk?: string | null;
  };

/** Label and tone for the band the server assigned. Never derived from the score. */
export function getRiskInfo(riskLevel: string, copy: SuspiciousContractsCopy) {
  const band = parseRiskBand(riskLevel);
  return {
    label: band ? copy.risks[band] : copy.undefinedRisk,
    tone: band ?? ("default" as const),
  };
}

export function getFactorLabel(factor: string, copy: SuspiciousContractsCopy) {
  return copy.factors[factor as keyof typeof copy.factors] ?? factor;
}

export function formatCount(value: number, locale: Locale) {
  return value.toLocaleString(intlLocales[locale]);
}

function localizedValue(
  locale: Locale,
  ru?: string | null,
  kk?: string | null,
) {
  return locale === "kk" ? kk || ru || "" : ru || "";
}

export function customerName(contract: SuspiciousContract, locale: Locale) {
  const localized = contract as SuspiciousContractWithLocalizedNames;
  return localizedValue(
    locale,
    localized.customerName,
    localized.customerNameKk,
  );
}

export function supplierName(contract: SuspiciousContract, locale: Locale) {
  const localized = contract as SuspiciousContractWithLocalizedNames;
  return localizedValue(
    locale,
    localized.supplierName,
    localized.supplierNameKk,
  );
}

export function participantSupplierName(
  participant: SuspiciousContract["participants"][number],
  locale: Locale,
) {
  const localized = participant as ParticipantWithLocalizedName;
  return localizedValue(
    locale,
    localized.supplierName,
    localized.supplierNameKk,
  );
}

export function groupScoreHistory(
  items: Array<{
    score: number;
    riskLevel: string;
    calculatedAt?: unknown;
    algorithmVersion: number;
  }>,
) {
  const groups: Array<{
    score: number;
    riskLevel: string;
    algorithmVersion: number;
    from: string;
    to: string;
  }> = [];

  for (const item of items) {
    const dateStr = formatTimestamp(
      item.calculatedAt as Parameters<typeof formatTimestamp>[0],
    );
    const last = groups[groups.length - 1];
    if (
      last &&
      last.score === item.score &&
      last.riskLevel === item.riskLevel &&
      last.algorithmVersion === item.algorithmVersion
    ) {
      last.to = dateStr;
    } else {
      groups.push({
        score: item.score,
        riskLevel: item.riskLevel,
        algorithmVersion: item.algorithmVersion,
        from: dateStr,
        to: dateStr,
      });
    }
  }

  return groups;
}
