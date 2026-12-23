import type { SuspiciousContract } from "@/lib/api/suspicious-contracts";
import {
  formatCurrency,
  formatNumber,
  formatPercent,
  formatTimestamp,
} from "@/lib/formatters";
import type { Locale } from "@/lib/locale";
import { parseRiskBand } from "@/lib/risk-band";
import { m } from "@/paraglide/messages.js";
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

const contactTypes: Record<string, () => string> = {
  address: m.suspicious_contracts_reason_contact_address,
  domain: m.suspicious_contracts_reason_contact_domain,
  email: m.suspicious_contracts_reason_contact_email,
  phone: m.suspicious_contracts_reason_contact_phone,
};

/** The wording of a reason, or undefined when this client does not know its code. */
function describeReason(
  { code, numbers, contactTypes: types }: SuspiciousContract["reasons"][number],
  copy: SuspiciousContractsCopy,
): string | undefined {
  const count = (name: string) => formatNumber(numbers[name]);
  const share = (name: string) => formatPercent(numbers[name] * 100);

  switch (code) {
    case "low_competition":
      if (numbers.participant_count === 1)
        return m.suspicious_contracts_reason_single_bidder();
      if (numbers.participant_count === 2)
        return m.suspicious_contracts_reason_two_bidders();
      return m.suspicious_contracts_reason_few_bidders();
    case "fragmentation_risk":
      return m.suspicious_contracts_reason_repeated_contracts({
        contracts: count("contract_count"),
      });
    case "link_concentration":
      return m.suspicious_contracts_reason_concentration({
        share: share("share"),
      });
    case "dumping_early_sum_increase":
      return m.suspicious_contracts_reason_dumping({
        discount: formatPercent(numbers.discount_percentage),
        increase: formatPercent(numbers.increase_percentage),
        days: count("days"),
      });
    case "direct_award_concentration":
      return m.suspicious_contracts_reason_direct_awards({
        share: share("share"),
        contracts: count("contract_count"),
      });
    case "repeated_need":
      return m.suspicious_contracts_reason_repeated_need({
        contracts: count("contract_count"),
        suppliers: count("supplier_count"),
      });
    case "multi_supplier_fragmentation":
      return m.suspicious_contracts_reason_fragmentation({
        contracts: count("contract_count"),
        suppliers: count("supplier_count"),
        sum: formatCurrency(numbers.sum),
      });
    case "payment_without_act":
      return m.suspicious_contracts_reason_payment_without_act({
        paid: share("share"),
        coverage: share("act_coverage"),
      });
    case "shared_supplier_contacts":
      return m.suspicious_contracts_reason_shared_contacts({
        contacts: types
          .map((type) => contactTypes[type]?.() ?? type)
          .join(", "),
        suppliers: count("supplier_count"),
      });
    case "collusive_competition":
      return m.suspicious_contracts_reason_stable_group({
        tenders: count("tender_count"),
        winners: count("winner_count"),
        switches: count("winner_switch_count"),
      });
    case "no_risk_factors":
      return m.suspicious_contracts_reason_none();
    case "insufficient_data":
      return copy.undefinedRisk;
    default:
      return undefined;
  }
}

/**
 * The reasons of a score in the language of the page. The server words them in
 * Russian only, which remains for a reason this client cannot word.
 */
export function getReasons(
  contract: Pick<SuspiciousContract, "topReasons" | "reasons">,
  copy: SuspiciousContractsCopy,
): string[] {
  return contract.topReasons.map((text, index) => {
    const reason = contract.reasons[index];
    return (reason && describeReason(reason, copy)) ?? text;
  });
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
