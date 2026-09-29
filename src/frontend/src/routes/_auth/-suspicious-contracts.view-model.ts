import type { SuspiciousContract } from "@/lib/api/suspicious-contracts";
import { formatTimestamp } from "@/lib/formatters";
import type { Locale } from "@/lib/locale";
import type { SuspiciousContractsCopy } from "./-suspicious-contracts.copy";

const intlLocales: Record<Locale, string> = {
  ru: "ru-RU",
  en: "en-US",
  kk: "kk-KZ",
};

const ADMIN_ONLY_FACTORS = new Set([
  "collusive_competition",
  "dumping_early_sum_increase",
]);

const riskKeys: Record<string, keyof SuspiciousContractsCopy["risks"]> = {
  high: "high",
  medium: "medium",
  low: "low",
  HIGH: "high",
  MEDIUM: "medium",
  LOW: "low",
  CRITICAL: "critical",
};

type SuspiciousContractWithLocalizedNames = SuspiciousContract & {
  customerNameKk?: string | null;
  supplierNameKk?: string | null;
};

type ParticipantWithLocalizedName =
  SuspiciousContract["participants"][number] & {
    supplierNameKk?: string | null;
  };

function riskToneFromLevel(riskLevel: string) {
  const key = riskKeys[riskLevel] ?? riskKeys[riskLevel?.toLowerCase()];
  if (key === "critical") return "high";
  return key ?? "default";
}

export function getRiskInfo(riskLevel: string, copy: SuspiciousContractsCopy) {
  const key = riskKeys[riskLevel] ?? riskKeys[riskLevel?.toLowerCase()];
  return {
    label:
      riskLevel.toLowerCase() === "unknown"
        ? copy.undefinedRisk
        : key
          ? copy.risks[key]
          : riskLevel || copy.undefinedRisk,
    tone: riskToneFromLevel(riskLevel),
  };
}

export function getActiveFactors(
  contract: SuspiciousContract,
  isAdmin = false,
) {
  const factors = isAdmin
    ? contract.factorBreakdowns
    : contract.factorBreakdowns.filter(
        (factor) => !ADMIN_ONLY_FACTORS.has(factor.factor),
      );

  return [...factors]
    .filter(
      (factor) =>
        factor.available !== false &&
        (factor.contribution > 0 ||
          (factor.weight === 0 && factor.value === 100)),
    )
    .sort((a, b) => b.contribution - a.contribution);
}

export function getUnavailableFactors(
  contract: SuspiciousContract,
  isAdmin = false,
) {
  return contract.factorBreakdowns.filter(
    (factor) =>
      factor.available === false &&
      factor.factor !== "price_deviation" &&
      (isAdmin || !ADMIN_ONLY_FACTORS.has(factor.factor)),
  );
}

export function getFactorLabel(factor: string, copy: SuspiciousContractsCopy) {
  return copy.factors[factor as keyof typeof copy.factors] ?? factor;
}

export function formatContribution(value: number) {
  return `+${value.toFixed(1)}`;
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
