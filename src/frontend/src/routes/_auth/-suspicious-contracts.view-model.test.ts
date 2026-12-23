import { create } from "@bufbuild/protobuf";
import {
  SuspiciousContractSchema,
  SuspiciousContractScoreHistoryItemSchema,
} from "@proto/suspicious_contracts/v1/suspicious_contracts_pb";
import { describe, expect, it } from "vitest";
import { formatCurrency } from "@/lib/formatters";
import { overwriteGetLocale } from "@/paraglide/runtime.js";
import { getSuspiciousContractsCopy } from "./-suspicious-contracts.copy";
import {
  getReasons,
  getRiskInfo,
  groupScoreHistory,
} from "./-suspicious-contracts.view-model";

describe("suspicious contract view model", () => {
  it("labels an unknown risk level neutrally", () => {
    overwriteGetLocale(() => "en");

    expect(getRiskInfo("unknown", getSuspiciousContractsCopy())).toEqual({
      label: "Insufficient data for risk assessment",
      tone: "default",
    });
  });

  it("does not merge equal scores from different scoring versions", () => {
    const history = [1, 2].map((algorithmVersion) =>
      create(SuspiciousContractScoreHistoryItemSchema, {
        score: 0,
        riskLevel: "unknown",
        algorithmVersion,
      }),
    );

    expect(groupScoreHistory(history)).toHaveLength(2);
    expect(groupScoreHistory(history).map((group) => group.score)).toEqual([
      0, 0,
    ]);
  });

  // The Russian wording is the one of the analytics (sql/score.sql, sql/signals.sql).
  it.each([
    [
      "low_competition",
      { participant_count: 1 },
      "Only one bidder",
      "Единственный участник закупки",
      "Сатып алуға жалғыз қатысушы",
    ],
    [
      "low_competition",
      { participant_count: 2 },
      "Very low competition: 2 bidders",
      "Очень низкая конкуренция: 2 участника",
      "Бәсекелестік өте төмен: 2 қатысушы",
    ],
    [
      "low_competition",
      { participant_count: 3 },
      "Reduced competition among bidders",
      "Сниженная конкуренция среди участников",
      "Қатысушылар арасындағы бәсекелестік төмен",
    ],
    [
      "fragmentation_risk",
      { contract_count: 6 },
      "Repeated contracts between the customer and the supplier: 6 in the year",
      "Повторные договоры заказчика и поставщика: 6 за год",
      "Тапсырыс беруші мен жеткізушінің қайталанған шарттары: жылына 6",
    ],
    [
      "link_concentration",
      { share: 0.825 },
      "High concentration of the customer–supplier pair: 82.5%",
      "Высокая концентрация связки заказчик-поставщик: 82,5%",
      "Тапсырыс беруші–жеткізуші жұбының жоғары шоғырлануы: 82,5%",
    ],
    [
      "dumping_early_sum_increase",
      { discount_percentage: 25, increase_percentage: 40.5, days: 30 },
      "Discount of 25.0%, sum increased by 40.5% after 30 days",
      "Демпинг 25,0%, рост суммы 40,5% через 30 дн.",
      "Демпинг 25,0%, 30 күннен кейін сома 40,5% өсті",
    ],
    [
      "direct_award_concentration",
      { share: 0.9, contract_count: 12 },
      "Concentration of direct awards: supplier share 90.0%, contracts 12",
      "Концентрация прямых договоров: доля поставщика 90,0%, договоров 12",
      "Тікелей шарттардың шоғырлануы: жеткізушінің үлесі 90,0%, шарттар саны 12",
    ],
    [
      "repeated_need",
      { contract_count: 3, supplier_count: 2 },
      "Repeated payment for one need: contracts 3, suppliers 2",
      "Повторная оплата одной потребности: договоров 3, поставщиков 2",
      "Бір қажеттілікке қайталап төлеу: шарттар саны 3, жеткізушілер саны 2",
    ],
    [
      "payment_without_act",
      { share: 1, act_coverage: 0.95 },
      "Payment with no act in the data: paid 100.0%, act coverage in the group 95.0%",
      "Оплата без сведений об акте: оплачено 100,0%, покрытие актами в группе 95,0%",
      "Деректерде акт болмаған кездегі төлем: төленгені 100,0%, топтағы актілермен қамту 95,0%",
    ],
    [
      "shared_supplier_contacts",
      { supplier_count: 4 },
      "Contacts shared by suppliers: email, phone; group of up to 4 suppliers",
      "Общие контакты поставщиков: электронная почта, телефон; группа до 4 поставщиков",
      "Жеткізушілердің ортақ байланыс деректері: электрондық пошта, телефон; топта 4 жеткізушіге дейін",
    ],
    [
      "collusive_competition",
      { tender_count: 5, winner_count: 2, winner_switch_count: 3 },
      "Stable group of bidders: joint tenders 5, winners 2, changes of winner 3",
      "Устойчивая группа участников: совместных тендеров 5, победителей 2, смен победителя 3",
      "Қатысушылардың тұрақты тобы: бірлескен тендерлер 5, жеңімпаздар 2, жеңімпаздың ауысуы 3",
    ],
    [
      "no_risk_factors",
      {},
      "No clear risk factors found",
      "Явные риск-факторы не выявлены",
      "Айқын тәуекел факторлары анықталмады",
    ],
    [
      "insufficient_data",
      {},
      "Insufficient data for risk assessment",
      "Недостаточно данных для оценки риска",
      "Тәуекелді бағалау үшін деректер жеткіліксіз",
    ],
  ] satisfies [string, Record<string, number>, string, string, string][])(
    "words the reason %s %o in the language of the page",
    (code, numbers, en, ru, kk) => {
      const contract = create(SuspiciousContractSchema, {
        topReasons: ["текст сервера"],
        reasons: [
          {
            code,
            numbers,
            contactTypes:
              code === "shared_supplier_contacts" ? ["email", "phone"] : [],
          },
        ],
      });

      for (const [locale, text] of Object.entries({ en, ru, kk })) {
        overwriteGetLocale(() => locale as "en" | "ru" | "kk");
        expect(getReasons(contract, getSuspiciousContractsCopy())).toEqual([
          text,
        ]);
      }
    },
  );

  it("formats the sum of a split need as money", () => {
    overwriteGetLocale(() => "en");
    const [reason] = getReasons(
      create(SuspiciousContractSchema, {
        topReasons: ["текст сервера"],
        reasons: [
          {
            code: "multi_supplier_fragmentation",
            numbers: { contract_count: 4, supplier_count: 3, sum: 1500000 },
          },
        ],
      }),
      getSuspiciousContractsCopy(),
    );

    expect(reason).toBe(
      `Splitting between suppliers: contracts 4, suppliers 3, total ${formatCurrency(1500000)}`,
    );
  });

  it("keeps the wording of the server for a reason it cannot word", () => {
    overwriteGetLocale(() => "en");
    const contract = create(SuspiciousContractSchema, {
      topReasons: ["Новая причина", "Без кода"],
      reasons: [{ code: "a_later_factor" }],
    });

    expect(getReasons(contract, getSuspiciousContractsCopy())).toEqual([
      "Новая причина",
      "Без кода",
    ]);
  });
});
