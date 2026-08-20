export const indicatorSlugs = [
  "contract-sum-increase",
  "super-dumping",
  "minimal-dumping",
  "accelerated-payments",
  "anomalous-prices",
  "contract-fragmentation",
  "partnership-intensity",
  "joint-bidders",
  "seasonal-year-end-spike",
  "duplicate-plan-costs",
  "unit-quantity-anomalies",
  "direct-award-concentration",
  "repeated-need",
  "multi-supplier-fragmentation",
  "payment-without-act",
  "shared-supplier-contacts",
  "anomalous-prepayment",
] as const;

type IndicatorSlug = (typeof indicatorSlugs)[number];
type Locale = "ru" | "kk" | "en";

type IndicatorCopy = {
  title: string;
  rule: string;
  rationale: string;
  limitations: string;
};

const sources = {
  ocp: {
    title: "Red Flags in Public Procurement",
    publisher: "Open Contracting Partnership",
    year: 2024,
    locator: "Catalogue of 73 red flags and implementation guidance",
    url: "https://www.open-contracting.org/resources/red-flags-in-public-procurement-a-guide-to-using-data-to-detect-and-mitigate-risks/",
  },
  worldBankWarningSigns: {
    title: "Warning Signs of Fraud and Corruption in Procurement",
    publisher: "World Bank Integrity Vice Presidency",
    year: 2019,
    locator: "Warning-sign catalogue",
    url: "https://documents1.worldbank.org/curated/en/223241573576857116/pdf/Warning-Signs-of-Fraud-and-Corruption-in-Procurement.pdf",
  },
  worldBankHandbook: {
    title: "Fraud and Corruption Awareness Handbook",
    publisher: "World Bank",
    year: 2010,
    locator: "Procurement planning and contract implementation chapters",
    url: "https://documents1.worldbank.org/curated/en/100851468321288111/pdf/575040WP0Box351Corruption1Awareness.pdf",
  },
  oecdAnalytics: {
    title: "Analytics for Integrity",
    publisher: "OECD",
    year: 2019,
    locator: "DOI 10.1787/b354a27e-en",
    url: "https://doi.org/10.1787/b354a27e-en",
  },
  oecdBidRigging: {
    title: "Guidelines for Fighting Bid Rigging in Public Procurement",
    publisher: "OECD",
    year: 2025,
    locator: "Bid-Rigging Detection List",
    url: "https://www.oecd.org/en/publications/2025/09/oecd-guidelines-for-fighting-bid-rigging-in-public-procurement-2025-update_127880ea/full-report/component-5.html",
  },
  fazekas: {
    title: "The extra-legal governance of corruption",
    publisher: "Governance",
    year: 2022,
    locator: "DOI 10.1111/gove.12648, section 3.3",
    url: "https://doi.org/10.1111/gove.12648",
  },
  collusionNetworks: {
    title: "Collusion risk in corporate networks",
    publisher: "Scientific Reports",
    year: 2024,
    locator: "DOI 10.1038/s41598-024-53625-9",
    url: "https://doi.org/10.1038/s41598-024-53625-9",
  },
  yearEndSpending: {
    title: "Do Expiring Budgets Lead to Wasteful Year-End Spending?",
    publisher: "American Economic Review",
    year: 2017,
    locator: "DOI 10.1257/aer.20131296",
    url: "https://doi.org/10.1257/aer.20131296",
  },
  yearEndPrices: {
    title: "Paying over the odds at the end of the fiscal year",
    publisher: "Journal of Econometrics",
    year: 2024,
    locator: "DOI 10.1016/j.jeconom.2024.105903",
    url: "https://doi.org/10.1016/j.jeconom.2024.105903",
  },
} as const;

type SourceID = keyof typeof sources;

const definitions: Record<
  IndicatorSlug,
  { formula?: string; sourceIds: [SourceID, SourceID, ...SourceID[]] }
> = {
  "contract-sum-increase": {
    formula: "\\Delta V=\\frac{V_2-V_1}{V_1}\\times100\\%",
    sourceIds: ["ocp", "worldBankWarningSigns"],
  },
  "super-dumping": {
    formula: "D=\\frac{P-C}{P}\\times100\\%",
    sourceIds: ["ocp", "worldBankWarningSigns"],
  },
  "minimal-dumping": {
    formula: "D=\\frac{P-C}{P}\\times100\\%",
    sourceIds: ["ocp", "worldBankWarningSigns"],
  },
  "accelerated-payments": {
    formula: "t=d_{pay}-d_{contract}",
    sourceIds: ["ocp", "oecdAnalytics"],
  },
  "anomalous-prices": {
    formula: "\\varepsilon=\\frac{|p-m|}{m}\\times100\\%",
    sourceIds: ["ocp", "worldBankWarningSigns"],
  },
  "contract-fragmentation": {
    formula: "S=\\sum_{i=1}^{n} pay_i",
    sourceIds: ["ocp", "worldBankHandbook"],
  },
  "partnership-intensity": {
    formula: "I=\\frac{n_{pair}}{N_{participant}}",
    sourceIds: ["ocp", "fazekas"],
  },
  "joint-bidders": {
    formula: "J=\\frac{T_{shared}}{T_{participant}}\\times100\\%",
    sourceIds: ["oecdBidRigging", "collusionNetworks"],
  },
  "seasonal-year-end-spike": {
    formula: "Y=\\frac{P_{Dec}}{P_{year}}",
    sourceIds: ["yearEndSpending", "yearEndPrices"],
  },
  "duplicate-plan-costs": {
    sourceIds: ["ocp", "worldBankHandbook"],
  },
  "unit-quantity-anomalies": {
    formula: "z=\\frac{p-\\bar p}{s}",
    sourceIds: ["ocp", "worldBankWarningSigns"],
  },
  "direct-award-concentration": {
    sourceIds: ["ocp", "fazekas"],
  },
  "repeated-need": {
    sourceIds: ["ocp", "worldBankHandbook"],
  },
  "multi-supplier-fragmentation": {
    sourceIds: ["ocp", "worldBankHandbook"],
  },
  "payment-without-act": {
    sourceIds: ["ocp", "worldBankWarningSigns"],
  },
  "shared-supplier-contacts": {
    sourceIds: ["oecdBidRigging", "collusionNetworks"],
  },
  "anomalous-prepayment": {
    formula: "z_r=\\frac{x-\\tilde{x}}{1.4826\\,MAD}",
    sourceIds: ["ocp", "worldBankHandbook"],
  },
};

const ru: Record<IndicatorSlug, IndicatorCopy> = {
  "contract-sum-increase": {
    title: "Рост суммы договора после заключения",
    rule: "Сравнивает начальную сумму корневого договора с последней версией после дополнительных соглашений. Сигнал: рост больше 15% при начальной сумме от 10 000 000 ₸.",
    rationale:
      "Необычное изменение цены и условий после присуждения договора признано красным флагом управления договором.",
    limitations:
      "Дополнительные работы, изменение объёма, инфляция или исправление проекта могут быть законными. Порог AdalQarau — эвристика, а не доказательство нарушения.",
  },
  "super-dumping": {
    title: "Значительная скидка от плановой суммы",
    rule: "Считает скидку итоговой суммы договора к плановой сумме. Сигнал: скидка 20% и выше и сумма договора от 10 000 000 ₸.",
    rationale:
      "Крайне низкая цена может сопровождать нереалистичную заявку, последующее ухудшение качества или изменение договора.",
    limitations:
      "Экономия, ошибка плановой цены, новая технология или высокая конкуренция могут объяснить скидку. Порог 20% — эвристика AdalQarau.",
  },
  "minimal-dumping": {
    title: "Цена почти без снижения",
    rule: "Считает скидку итоговой суммы договора к плановой сумме. Сигнал: скидка больше 0%, но меньше 5%, и сумма договора от 10 000 000 ₸.",
    rationale:
      "Цена, почти совпадающая с бюджетом, полезна для проверки конкуренции и качества исходной оценки.",
    limitations:
      "Точная оценка рынка и обычная ценовая конкуренция дают тот же рисунок. Порог 0–5% — эвристика и сам по себе не указывает на сговор.",
  },
  "accelerated-payments": {
    title: "Первый платёж вскоре после заключения",
    rule: "Находит договоры от 10 000 000 ₸, где первая запись платежа появилась менее чем через 5 дней после даты договора.",
    rationale:
      "Необычно короткий интервал между заключением и оплатой повышает ценность проверки документов исполнения.",
    limitations:
      "Предоплата, готовый товар, исправленная дата или срочная закупка могут быть законными. Пять дней — внутренняя эвристика без заявленной причинной точности.",
  },
  "anomalous-prices": {
    title: "Отклонение от медианной цены",
    rule: "Сравнивает цену позиции от 100 000 ₸ с медианой того же ТРУ, единицы и года; требуется не менее 3 значений. Сигнал: отклонение не менее 15%.",
    rationale:
      "Завышенные цены и необычные ценовые рисунки входят в признанные проверки закупочного риска.",
    limitations:
      "Качество, комплектация, логистика, количество и ошибки единиц могут менять цену. Порог 15% — эвристика; значения свыше 10 000% сохраняются как возможные ошибки данных.",
  },
  "contract-fragmentation": {
    title: "Дробление договоров у одного поставщика",
    rule: "Группирует не менее двух договоров до 3 000 000 ₸ между теми же заказчиком и поставщиком по одному ТРУ в календарном трёхмесячном блоке и суммирует платежи.",
    rationale:
      "Много небольших договоров и дробление ниже процедурных порогов — признанные красные флаги закупок.",
    limitations:
      "Повторная поставка, поэтапное финансирование или срочная потребность могут быть законными. Совпадение группы не доказывает обход процедуры.",
  },
  "partnership-intensity": {
    title: "Концентрация договоров заказчик–поставщик",
    rule: "Для пары заказчик–поставщик считает долю их совместных договоров среди всех договоров каждого участника за год. Сигнал: не менее 5 договоров и доля от 70% у любой стороны.",
    rationale:
      "Повторные отношения и концентрация расходов у одного поставщика используются как прокси закупочного риска.",
    limitations:
      "Узкий рынок, специализация, география и малый объём закупок могут создавать высокую долю законно. Порог 70% — эвристика.",
  },
  "joint-bidders": {
    title: "Повторное совместное участие поставщиков",
    rule: "Считает долю общих тендеров у пары поставщиков в одном месяце и году. Нужно не менее 3 общих тендеров; порог берётся из настройки, резервное значение — 70%.",
    rationale:
      "Повторяющиеся группы участников и структурные связи между конкурентами применяются при скрининге риска сговора.",
    limitations:
      "Малый рынок и специализация естественно повторяют состав участников. Совместное участие не доказывает координацию; настройка порога может отличаться от резервного значения.",
  },
  "seasonal-year-end-spike": {
    title: "Концентрация платежей в конце года",
    rule: "Сигнал создаётся, когда декабрьские положительные платежи составляют не менее 40% годовой суммы, годовая сумма не меньше 10 000 000 ₸, а платежей не меньше 3.",
    rationale:
      "Исследования разных систем закупок связывают конец финансового года с резким ростом расходов, более низким качеством и более высокими ценами.",
    limitations:
      "Сезонность работ, график бюджета и законное завершение этапов также концентрируют платежи в декабре. Порог 40% — эвристика AdalQarau.",
  },
  "duplicate-plan-costs": {
    title: "Дублирующиеся позиции плана",
    rule: "Внутри одного договора ищет не менее двух полностью совпадающих активных позиций: ТРУ, единица, описание, цена, количество и сумма.",
    rationale:
      "Дублирующиеся и ненужные позиции относятся к проверяемым признакам ошибки, завышения потребности или слабого контроля плана.",
    limitations:
      "Одинаковые партии могут быть намеренно разделены по этапам, местам или источникам финансирования. Точное совпадение — сигнал для проверки, не доказательство двойной оплаты.",
  },
  "unit-quantity-anomalies": {
    title: "Статистический выброс цены за единицу ТРУ",
    rule: "Сравнивает цену с группой того же ТРУ, единицы и года. Сигнал: группа от 30 позиций и абсолютное отклонение от среднего не меньше 3 стандартных отклонений.",
    rationale:
      "Выбросы цены помогают отбирать возможное завышение, занижение либо ошибки количества и единицы измерения.",
    limitations:
      "Распределение цен может быть не нормальным, а качество и условия поставки — неодинаковыми. Правило 3σ — статистическая эвристика, не оценка коррупции.",
  },
  "direct-award-concentration": {
    title: "Концентрация прямых закупок у поставщика",
    rule: "По заказчику, году и 4-значной категории ТРУ требует: прямые договоры от 10 000 000 ₸ и 70% категории, поставщик получает от 60% их суммы и не менее 3 договоров.",
    rationale:
      "Неконкурентные процедуры и концентрация расходов у одного поставщика — широко используемые индикаторы риска фаворитизма и слабой конкуренции.",
    limitations:
      "Исключительные основания, естественная монополия, совместимость и узкий рынок могут быть законными. Пороговые доли — эвристики, требующие проверки контекста.",
  },
  "repeated-need": {
    title: "Точное повторение оплаченной потребности",
    rule: "У одного заказчика в пределах 90 дней ищет договоры с одинаковыми ТРУ, единицей, нормализованным описанием, количеством и выделенной суммой.",
    rationale:
      "Повторение одинаковой потребности короткими сериями может соответствовать дроблению закупки или недостаточному планированию.",
    limitations:
      "Регулярное снабжение, новый спрос или поэтапная поставка дают тот же рисунок. Правило точного совпадения может пропускать слегка изменённые записи.",
  },
  "multi-supplier-fragmentation": {
    title: "Краткосрочное дробление потребности",
    rule: "В 30-дневном окне группирует одинаковую потребность по заказчику, региону, методу, ТРУ, единице и описанию. Сигнал: не менее 3 договоров либо 2 поставщиков; по умолчанию договоры до 3 000 000 ₸.",
    rationale:
      "Разделение одной потребности на несколько малых договоров, в том числе между поставщиками, является признанным предметом контроля.",
    limitations:
      "Лоты, ограничения мощности, сроки и диверсификация поставок могут объяснить группу. Диапазон сумм настраивается; результат не доказывает общий контроль поставщиков.",
  },
  "payment-without-act": {
    title: "Оплата при отсутствии акта в данных",
    rule: "Для методов, где акты есть минимум у 80% из не менее 30 договоров за год, находит договоры от 10 000 000 ₸ без акта и с оплатой в первые 30 дней либо не менее 80% суммы.",
    rationale:
      "Оплата при неполном следе исполнения и отсутствие подтверждающих записей — красные флаги управления договором.",
    limitations:
      "Неполная выгрузка актов, иной вид подтверждения, аванс или задержка публикации создают ложные сигналы. Проверка ограничена полнотой данных источника.",
  },
  "shared-supplier-contacts": {
    title: "Совпадающие контакты поставщиков",
    rule: "Связывает группы от 2 до 10 поставщиков по одинаковому email, телефону, домену или адресу; общий адрес учитывается только при совместных торгах либо общем заказчике.",
    rationale:
      "Связи между участниками и повторяющиеся группы заявителей полезны для скрининга возможной координации.",
    limitations:
      "Бухгалтер, холдинг, бизнес-центр, франшиза или общий провайдер могут законно давать один контакт. Контакт — слабая связь и не доказывает общего владельца или сговор.",
  },
  "anomalous-prepayment": {
    title: "Выброс высокой предоплаты",
    rule: "Сравнивает предоплату по году, методу и ТРУ в группе от 30 позиций. Сигнал: предоплата от 50% и робастное отклонение от медианы не меньше 3 MAD; платёж в первые 15 дней показывается как контекст.",
    rationale:
      "Необычные условия оплаты и авансы требуют дополнительной проверки исполнения и распределения риска договора.",
    limitations:
      "Отраслевые нормы, импорт, изготовление на заказ и обеспечение материалов могут оправдывать высокий аванс. Пороги 50% и 3 MAD — внутренние эвристики.",
  },
};

const en: Record<IndicatorSlug, IndicatorCopy> = {
  "contract-sum-increase": {
    title: "Post-award contract value increase",
    rule: "Compares the initial root-contract amount with the latest version after amendments. Signal: growth above 15% and an initial amount of at least KZT 10,000,000.",
    rationale:
      "Unusual changes to price and terms after award are recognized contract-management red flags.",
    limitations:
      "Additional work, scope changes, inflation, or design corrections may be lawful. The AdalQarau threshold is a heuristic, not proof of misconduct.",
  },
  "super-dumping": {
    title: "Excessive discount from planned value",
    rule: "Calculates the discount from the planned amount to the final contract amount. Signal: at least 20% and a contract amount of at least KZT 10,000,000.",
    rationale:
      "An extremely low price can accompany an unrealistic bid, later quality loss, or contract modification.",
    limitations:
      "Savings, a poor estimate, new technology, or strong competition may explain the discount. The 20% threshold is an AdalQarau heuristic.",
  },
  "minimal-dumping": {
    title: "Near-zero discount from planned value",
    rule: "Calculates the discount from the planned amount to the final contract amount. Signal: above 0% but below 5%, and a contract amount of at least KZT 10,000,000.",
    rationale:
      "A price very close to the budget is useful when reviewing competition and estimate quality.",
    limitations:
      "An accurate market estimate and ordinary price competition produce the same pattern. The 0–5% threshold is heuristic and does not itself indicate collusion.",
  },
  "accelerated-payments": {
    title: "Rapid first payment after signing",
    rule: "Finds contracts of at least KZT 10,000,000 whose first payment record appeared less than 5 days after the contract date.",
    rationale:
      "An unusually short award-to-payment interval makes the supporting performance documents worth reviewing.",
    limitations:
      "Advance payment, ready stock, a corrected date, or emergency procurement may be lawful. Five days is an internal heuristic without claimed causal accuracy.",
  },
  "anomalous-prices": {
    title: "Benchmark median price deviation",
    rule: "Compares an item price of at least KZT 100,000 with the median for the same TRU, unit, and year; at least 3 values are required. Signal: deviation of at least 15%.",
    rationale:
      "Overpricing and unusual price patterns are established procurement-risk checks.",
    limitations:
      "Quality, configuration, logistics, quantity, and unit errors can change price. The 15% threshold is heuristic; values above 10,000% remain visible as possible data errors.",
  },
  "contract-fragmentation": {
    title: "Same-supplier contract splitting",
    rule: "Groups at least two contracts up to KZT 3,000,000 between the same buyer and supplier for one TRU in the same calendar three-month block, and sums their payments.",
    rationale:
      "Many small contracts and splitting below procedural thresholds are recognized procurement red flags.",
    limitations:
      "Repeat delivery, staged funding, or urgent demand may be lawful. A matching group does not prove that a procedure was avoided.",
  },
  "partnership-intensity": {
    title: "Buyer–supplier contract concentration",
    rule: "For each buyer–supplier pair, calculates their joint contracts as a share of each party's annual contracts. Signal: at least 5 contracts and a share of 70% for either party.",
    rationale:
      "Repeated relationships and buyer spending concentrated on one supplier are used as procurement-risk proxies.",
    limitations:
      "A narrow market, specialization, geography, and low purchase volume may lawfully create a high share. The 70% threshold is heuristic.",
  },
  "joint-bidders": {
    title: "Recurrent joint bidding",
    rule: "Calculates the share of tenders shared by a supplier pair within one month and year. At least 3 shared tenders are required; the configured threshold is used, with a 70% fallback.",
    rationale:
      "Recurring bidder groups and structural links between competitors are used to screen for collusion risk.",
    limitations:
      "Small markets and specialization naturally repeat bidder sets. Co-bidding does not prove coordination; the configured threshold may differ from the fallback.",
  },
  "seasonal-year-end-spike": {
    title: "Year-end payment concentration",
    rule: "Signals when positive December payments are at least 40% of the annual total, the annual total is at least KZT 10,000,000, and there are at least 3 payments.",
    rationale:
      "Studies across procurement systems associate fiscal year-end with spending surges, lower quality, and higher prices.",
    limitations:
      "Work seasonality, budget schedules, and lawful milestone completion can also concentrate December payments. The 40% threshold is an AdalQarau heuristic.",
  },
  "duplicate-plan-costs": {
    title: "Duplicate plan items",
    rule: "Within one contract, finds at least two identical active items by TRU, unit, description, price, quantity, and amount.",
    rationale:
      "Duplicate or unnecessary items are reviewed as signs of error, overstated need, or weak planning controls.",
    limitations:
      "Identical batches may intentionally be split by stage, location, or funding source. An exact match is a review signal, not proof of double payment.",
  },
  "unit-quantity-anomalies": {
    title: "Statistical TRU unit-price outlier",
    rule: "Compares price with the same TRU, unit, and year group. Signal: at least 30 items and an absolute distance from the mean of at least 3 standard deviations.",
    rationale:
      "Price outliers help select possible overpricing, underpricing, or quantity and unit errors.",
    limitations:
      "Prices may not be normally distributed, while quality and delivery terms may differ. The 3σ rule is a statistical heuristic, not a corruption estimate.",
  },
  "direct-award-concentration": {
    title: "Supplier concentration in direct awards",
    rule: "By buyer, year, and 4-digit TRU category, requires direct awards of at least KZT 10,000,000 and 70% of the category; one supplier receives at least 60% of that amount across at least 3 contracts.",
    rationale:
      "Non-competitive procedures and spending concentrated on one supplier are widely used indicators of favoritism and weak-competition risk.",
    limitations:
      "Exceptional grounds, natural monopoly, compatibility, and a narrow market may be lawful. The shares are heuristics that require contextual review.",
  },
  "repeated-need": {
    title: "Exact recurrence of a paid need",
    rule: "For one buyer within 90 days, finds contracts with the same TRU, unit, normalized description, quantity, and allocated amount.",
    rationale:
      "Repeating an identical need in a short series may be consistent with contract splitting or weak planning.",
    limitations:
      "Routine replenishment, new demand, or staged delivery produce the same pattern. Exact matching may miss slightly altered records.",
  },
  "multi-supplier-fragmentation": {
    title: "Short-window need fragmentation",
    rule: "Within 30 days, groups the same need by buyer, region, method, TRU, unit, and description. Signal: at least 3 contracts or 2 suppliers; the default contract maximum is KZT 3,000,000.",
    rationale:
      "Splitting one need into several small contracts, including across suppliers, is a recognized audit concern.",
    limitations:
      "Lots, capacity constraints, timing, and supply diversification may explain the group. The amount range is configurable; the result does not prove common supplier control.",
  },
  "payment-without-act": {
    title: "Payment with no act in the data",
    rule: "For method/year cells where acts cover at least 80% of at least 30 contracts, finds contracts of at least KZT 10,000,000 with no act and payment within 30 days or at least 80% paid.",
    rationale:
      "Payment with an incomplete implementation trail and missing supporting records are contract-management red flags.",
    limitations:
      "Incomplete act exports, another form of evidence, an advance, or publication delay create false signals. The check is bounded by source-data completeness.",
  },
  "shared-supplier-contacts": {
    title: "Matching supplier contacts",
    rule: "Links groups of 2–10 suppliers sharing an email, phone, domain, or address; a shared address counts only when the firms also co-bid or serve the same buyer.",
    rationale:
      "Links between bidders and recurring bidder groups are useful for screening possible coordination.",
    limitations:
      "An accountant, group company, business center, franchise, or shared provider may lawfully create one contact. A contact is a weak link and proves neither common ownership nor collusion.",
  },
  "anomalous-prepayment": {
    title: "High-prepayment outlier",
    rule: "Compares prepayment by year, method, and TRU in a group of at least 30 items. Signal: at least 50% prepayment and robust deviation of at least 3 MAD; payment within 15 days is shown as context.",
    rationale:
      "Unusual payment terms and advances warrant additional review of performance and contract-risk allocation.",
    limitations:
      "Industry practice, imports, made-to-order goods, and material funding may justify a high advance. The 50% and 3 MAD thresholds are internal heuristics.",
  },
};

const kk: Record<IndicatorSlug, IndicatorCopy> = {
  "contract-sum-increase": {
    title: "Шарт жасалғаннан кейін оның сомасының өсуі",
    rule: "Негізгі шарттың бастапқы сомасын қосымша келісімдерден кейінгі соңғы нұсқамен салыстырады. Сигнал: бастапқы сома кемінде 10 000 000 ₸ болып, өсім 15%-дан асса.",
    rationale:
      "Шарт берілгеннен кейін баға мен талаптардың әдеттен тыс өзгеруі шартты басқару тәуекелінің белгісі саналады.",
    limitations:
      "Қосымша жұмыс, көлемнің өзгеруі, инфляция немесе жобаны түзету заңды болуы мүмкін. AdalQarau шегі — бұзушылықтың дәлелі емес, эвристика.",
  },
  "super-dumping": {
    title: "Жоспарлы сомадан елеулі жеңілдік",
    rule: "Жоспарлы сома мен шарттың соңғы сомасы арасындағы жеңілдікті есептейді. Сигнал: жеңілдік кемінде 20%, шарт сомасы кемінде 10 000 000 ₸.",
    rationale:
      "Өте төмен баға орындалмайтын өтініммен, сапаның кейін төмендеуімен немесе шарттың өзгеруімен қатар жүруі мүмкін.",
    limitations:
      "Үнем, жоспарлы баға қатесі, жаңа технология немесе жоғары бәсеке жеңілдікті заңды түрде түсіндіруі мүмкін. 20% — AdalQarau эвристикасы.",
  },
  "minimal-dumping": {
    title: "Жоспарлы сомадан болмашы жеңілдік",
    rule: "Жоспарлы сома мен шарттың соңғы сомасы арасындағы жеңілдікті есептейді. Сигнал: жеңілдік 0%-дан жоғары, бірақ 5%-дан төмен, шарт сомасы кемінде 10 000 000 ₸.",
    rationale:
      "Бюджетке тым жақын баға бәсеке мен бастапқы бағалаудың сапасын тексеруге негіз болады.",
    limitations:
      "Нарықтың дәл бағалануы мен қалыпты баға бәсекесі де осындай нәтиже береді. 0–5% шегі — сөз байласуды өздігінен көрсетпейтін эвристика.",
  },
  "accelerated-payments": {
    title: "Шарт жасалғаннан кейінгі жедел алғашқы төлем",
    rule: "Кемінде 10 000 000 ₸ шарттарда алғашқы төлем жазбасы шарт күнінен кейін 5 күнге жетпей пайда болған жағдайларды табады.",
    rationale:
      "Шарт жасасу мен төлем арасындағы әдеттен тыс қысқа мерзім орындауды растайтын құжаттарды тексеруді қажет етеді.",
    limitations:
      "Аванс, дайын тауар, түзетілген күн немесе шұғыл сатып алу заңды болуы мүмкін. Бес күн — себеп-салдар дәлдігін мәлімдемейтін ішкі эвристика.",
  },
  "anomalous-prices": {
    title: "Медианалық бағадан ауытқу",
    rule: "Кемінде 100 000 ₸ позиция бағасын сол ТЖҚ, өлшем бірлігі және жыл медианасымен салыстырады; кемінде 3 мән керек. Сигнал: ауытқу кемінде 15%.",
    rationale:
      "Бағаны көтеру және әдеттен тыс баға үлгілері сатып алу тәуекелін тексеруде қолданылады.",
    limitations:
      "Сапа, жиынтық, логистика, сан және өлшем бірлігі қатесі бағаны өзгерте алады. 15% — эвристика; 10 000%-дан жоғары мәндер ықтимал дерек қатесі ретінде сақталады.",
  },
  "contract-fragmentation": {
    title: "Бір жеткізушімен жасалған шарттарды бөлшектеу",
    rule: "Бір тапсырыс беруші мен жеткізуші арасындағы бір ТЖҚ бойынша бір күнтізбелік үш айлық кезеңде жасалған, әрқайсысы 3 000 000 ₸ дейінгі кемінде екі шартты топтап, төлемдерін қосады.",
    rationale:
      "Көптеген шағын шарт пен рәсімдік шектен төмен бөлшектеу сатып алудағы танылған тәуекел белгілеріне жатады.",
    limitations:
      "Қайталама жеткізу, кезеңдік қаржыландыру немесе шұғыл қажеттілік заңды болуы мүмкін. Топқа сәйкестік рәсімді айналып өтуді дәлелдемейді.",
  },
  "partnership-intensity": {
    title: "Тапсырыс беруші мен жеткізуші арасындағы шарттардың шоғырлануы",
    rule: "Тапсырыс беруші–жеткізуші жұбының ортақ шарттары әр тараптың жылдық шарттарындағы үлесін есептейді. Сигнал: кемінде 5 шарт және тараптардың бірінде 70%-дан жоғары үлес.",
    rationale:
      "Қайталанатын байланыстар мен бір жеткізушіге шоғырланған шығын сатып алу тәуекелінің жанама көрсеткіші ретінде қолданылады.",
    limitations:
      "Тар нарық, мамандану, география және сатып алу көлемінің аздығы жоғары үлесті заңды түрде қалыптастыруы мүмкін. 70% — эвристика.",
  },
  "joint-bidders": {
    title: "Жеткізушілердің тендерлерге қайталап бірге қатысуы",
    rule: "Бір ай мен жылдағы жеткізуші жұбының ортақ тендерлер үлесін есептейді. Кемінде 3 ортақ тендер керек; баптаудағы шек қолданылады, резервтік мәні — 70%.",
    rationale:
      "Қатысушылардың қайталанатын топтары мен бәсекелестер арасындағы құрылымдық байланыстар сөз байласу тәуекелін іріктеуге қолданылады.",
    limitations:
      "Шағын нарық пен мамандану қатысушылар құрамын табиғи түрде қайталайды. Бірге қатысу үйлестіруді дәлелдемейді; бапталған шек резервтік мәннен өзгеше болуы мүмкін.",
  },
  "seasonal-year-end-spike": {
    title: "Жыл соңындағы төлемдердің шоғырлануы",
    rule: "Желтоқсандағы оң төлемдер жылдық соманың кемінде 40%-ын құраса, жылдық сома кемінде 10 000 000 ₸ және төлем саны кемінде 3 болса, сигнал жасалады.",
    rationale:
      "Әртүрлі сатып алу жүйелеріндегі зерттеулер қаржы жылының соңын шығыс өсімімен, сапаның төмендеуімен және жоғары бағамен байланыстырады.",
    limitations:
      "Жұмыстың маусымдылығы, бюджет кестесі және кезеңнің заңды аяқталуы да желтоқсанда төлемді шоғырландырады. 40% — AdalQarau эвристикасы.",
  },
  "duplicate-plan-costs": {
    title: "Жоспардағы қайталанатын позициялар",
    rule: "Бір шарт ішінде ТЖҚ, өлшем бірлігі, сипаттама, баға, сан және сома бойынша толық сәйкес келетін кемінде екі белсенді позицияны табады.",
    rationale:
      "Қайталанатын немесе қажетсіз позициялар қате болуы, қажеттіліктің асыра көрсетілуі не жоспарлау бақылауының әлсіздігі тұрғысынан тексеріледі.",
    limitations:
      "Бірдей партиялар кезең, орын немесе қаржы көзі бойынша әдейі бөлінуі мүмкін. Толық сәйкестік — қосарлы төлемнің дәлелі емес, тексеру сигналы.",
  },
  "unit-quantity-anomalies": {
    title: "ТЖҚ бірлігі бағасының статистикалық ауытқуы",
    rule: "Бағаны сол ТЖҚ, өлшем бірлігі және жыл тобымен салыстырады. Сигнал: топта кемінде 30 позиция және орташа мәннен ауытқу кемінде 3 стандартты ауытқу.",
    rationale:
      "Бағаның шектен тыс ауытқуы ықтимал қымбаттату, арзандату немесе сан мен өлшем бірлігі қатесін іріктеуге көмектеседі.",
    limitations:
      "Бағалар қалыпты үлестірімге бағынбауы, ал сапа мен жеткізу талаптары әртүрлі болуы мүмкін. 3σ ережесі сыбайлас жемқорлық деңгейін бағаламайды; бұл — статистикалық эвристика.",
  },
  "direct-award-concentration": {
    title: "Тікелей сатып алулардың бір жеткізушіде шоғырлануы",
    rule: "Тапсырыс беруші, жыл және ТЖҚ-ның 4 таңбалы санаты бойынша тікелей шарттар кемінде 10 000 000 ₸ және санаттың 70%-ын құрауы керек; бір жеткізуші кемінде 3 шартпен осы соманың 60%-ын алады.",
    rationale:
      "Бәсекесіз рәсімдер мен шығыстың бір жеткізушіге шоғырлануы жекелеген жеткізушіге артықшылық беру және әлсіз бәсеке тәуекелінің кең тараған көрсеткіштері.",
    limitations:
      "Ерекше негіз, табиғи монополия, үйлесімділік және тар нарық заңды болуы мүмкін. Үлес шектері мәнмәтінді тексеруді қажет ететін эвристикалар.",
  },
  "repeated-need": {
    title: "Төленген қажеттіліктің дәл қайталануы",
    rule: "Бір тапсырыс берушіде 90 күн ішінде ТЖҚ, өлшем бірлігі, қалыптандырылған сипаттама, сан және бөлінген сома бойынша бірдей шарттарды табады.",
    rationale:
      "Бір қажеттіліктің қысқа мерзімде қайталануы сатып алуды бөлшектеуге немесе жоспарлаудың әлсіздігіне сәйкес келуі мүмкін.",
    limitations:
      "Тұрақты жабдықтау, жаңа сұраныс немесе кезеңдік жеткізу де осындай үлгі береді. Толық сәйкестік ережесі сәл өзгертілген жазбаларды өткізіп алуы мүмкін.",
  },
  "multi-supplier-fragmentation": {
    title: "Қажеттілікті қысқа мерзімде бөлшектеу",
    rule: "30 күн ішінде тапсырыс беруші, өңір, әдіс, ТЖҚ, өлшем бірлігі және сипаттама бойынша бір қажеттілікті топтайды. Сигнал: кемінде 3 шарт немесе 2 жеткізуші; әдепкі шарт шегі — 3 000 000 ₸.",
    rationale:
      "Бір қажеттілікті бірнеше шағын шартқа, соның ішінде жеткізушілер арасында бөлу — танылған аудит мәселесі.",
    limitations:
      "Лоттар, қуат шектеуі, мерзім және жеткізуді әртараптандыру топты түсіндіруі мүмкін. Сома ауқымы бапталады; нәтиже жеткізушілердің ортақ бақылауын дәлелдемейді.",
  },
  "payment-without-act": {
    title: "Деректерде акт болмаған кездегі төлем",
    rule: "Кемінде 30 шарттың 80%-ында акт бар әдіс пен жыл топтарында актісі жоқ, сомасы кемінде 10 000 000 ₸ және алғашқы 30 күнде төленген немесе кемінде 80% өтелген шарттарды табады.",
    rationale:
      "Орындау ізі толық емес төлем мен растаушы жазбалардың болмауы шартты басқару тәуекелінің белгілері.",
    limitations:
      "Актілердің толық жүктелмеуі, өзге растау түрі, аванс немесе жариялау кідірісі жалған сигнал туғызады. Тексеру бастапқы деректің толықтығына тәуелді.",
  },
  "shared-supplier-contacts": {
    title: "Жеткізушілердің сәйкес келетін байланыс деректері",
    rule: "Электрондық поштасы, телефоны, домені немесе мекенжайы бірдей 2–10 жеткізушіні байланыстырады; ортақ мекенжай тек компаниялар бірге саудаға қатысса немесе бір тапсырыс берушімен жұмыс істесе есепке алынады.",
    rationale:
      "Қатысушылар арасындағы байланыстар мен қайталанатын топтар ықтимал үйлестіруді іріктеуге пайдалы.",
    limitations:
      "Бухгалтер, компаниялар тобы, бизнес-орталық, франшиза немесе ортақ қызмет көрсетуші бір байланыс дерегінің ортақ болуына заңды түрде себеп болуы мүмкін. Байланыс ортақ меншік пен сөз байласуды дәлелдемейді.",
  },
  "anomalous-prepayment": {
    title: "Жоғары алдын ала төлемнің статистикалық ауытқуы",
    rule: "Кемінде 30 позициядан тұратын топта жыл, әдіс және ТЖҚ бойынша алдын ала төлемді салыстырады. Сигнал: алдын ала төлем кемінде 50% және MAD негізіндегі ауытқу кемінде 3; алғашқы 15 күндегі төлем мәнмәтін ретінде көрсетіледі.",
    rationale:
      "Әдеттен тыс төлем талаптары мен аванс шарттың орындалуы және тәуекелдің бөлінуі бойынша қосымша тексеруді қажет етеді.",
    limitations:
      "Салалық тәжірибе, импорт, тапсырыспен өндіру және материалды қаржыландыру жоғары авансты ақтауы мүмкін. 50% және 3 MAD — ішкі эвристикалар.",
  },
};

const copies: Record<Locale, Record<IndicatorSlug, IndicatorCopy>> = {
  ru,
  kk,
  en,
};

const sourceNotes: Record<Locale, Record<SourceID, string>> = {
  ru: {
    ocp: "Каталог обосновывает применение структурированных красных флагов на этапах от планирования до исполнения договора.",
    worldBankWarningSigns:
      "Перечень относит малые договоры, изменение стоимости, завышение цены, рисунки торгов и слабое исполнение к поводам для проверки.",
    worldBankHandbook:
      "Руководство описывает риски ненужных позиций, прямых договоров, дробления и недостаточного контроля исполнения.",
    oecdAnalytics:
      "Отчёт объясняет, как аналитика данных используется для оценки рисков коррупции и мошенничества, а не для автоматического вывода о нарушении.",
    oecdBidRigging:
      "Чек-лист связывает повторяющиеся и необычные рисунки участия поставщиков с необходимостью дальнейшей проверки.",
    fazekas:
      "Эмпирическая работа рассматривает неконкурентные процедуры, концентрацию расходов и повторные связи как измеримые прокси риска.",
    collusionNetworks:
      "Исследование показывает, как связи собственности и совместного участия образуют сетевые показатели риска сговора.",
    yearEndSpending:
      "Исследование выявляет резкий рост закупок в конце финансового года и более низкие оценки качества части таких проектов.",
    yearEndPrices:
      "Исследование закупок Украины связывает конец финансового года с более высокими ценами и маржой поставщиков.",
  },
  kk: {
    ocp: "Каталог жоспарлаудан шартты орындауға дейінгі кезеңдерде құрылымдалған тәуекел белгілерін қолдануды негіздейді.",
    worldBankWarningSigns:
      "Тізім шағын шарттарды, құнның өзгеруін, бағаның көтерілуін, сауда үлгілерін және әлсіз орындалуды тексеру себептеріне жатқызады.",
    worldBankHandbook:
      "Нұсқаулық қажетсіз позициялар, тікелей шарттар, бөлшектеу және орындауды жеткіліксіз бақылау тәуекелдерін сипаттайды.",
    oecdAnalytics:
      "Есеп деректер талдауы бұзушылық туралы автоматты қорытынды үшін емес, сыбайлас жемқорлық пен алаяқтық тәуекелін бағалау үшін қолданылатынын түсіндіреді.",
    oecdBidRigging:
      "Тексеру тізімі жеткізушілер қатысуының қайталанатын және әдеттен тыс үлгілерін кейінгі тексеру қажеттілігімен байланыстырады.",
    fazekas:
      "Эмпирикалық зерттеу бәсекесіз рәсімдерді, шығыс шоғырлануын және қайталанатын байланыстарды тәуекелдің өлшенетін жанама көрсеткіштері ретінде қарайды.",
    collusionNetworks:
      "Зерттеу меншік пен бірге қатысу байланыстары сөз байласу тәуекелінің желілік көрсеткіштерін қалай қалыптастыратынын көрсетеді.",
    yearEndSpending:
      "Зерттеу қаржы жылының соңында сатып алу күрт өсетінін және кей жобалардың сапа бағасы төмен болатынын анықтайды.",
    yearEndPrices:
      "Украина сатып алуларының зерттеуі қаржы жылының соңын жоғары баға және жеткізуші маржасымен байланыстырады.",
  },
  en: {
    ocp: "The catalogue supports structured red flags across procurement stages from planning through contract implementation.",
    worldBankWarningSigns:
      "The list identifies many small contracts, value changes, overpricing, bidding patterns, and poor delivery as reasons for review.",
    worldBankHandbook:
      "The handbook describes risks around unnecessary items, direct awards, contract splitting, and weak implementation controls.",
    oecdAnalytics:
      "The report explains how data analytics supports corruption and fraud risk assessment rather than automatic findings of misconduct.",
    oecdBidRigging:
      "The checklist links recurring and unusual supplier participation patterns with the need for further review.",
    fazekas:
      "The empirical study treats non-competitive procedures, spending concentration, and repeated relationships as measurable risk proxies.",
    collusionNetworks:
      "The study shows how ownership and co-bidding ties can form network indicators of collusion risk.",
    yearEndSpending:
      "The study finds a sharp fiscal year-end procurement surge and lower quality ratings for part of that spending.",
    yearEndPrices:
      "The study of Ukrainian procurement associates fiscal year-end with higher prices and supplier margins.",
  },
};

const labels = {
  ru: {
    rule: "Правило",
    rationale: "Почему это риск-сигнал",
    limitations: "Ограничения",
    sources: "Источники",
    accessed: "дата обращения",
    disclaimer:
      "Индикаторы отбирают записи для проверки. Они не доказывают вину, сговор, фиктивное выполнение работ или коррупцию. Публичная оценка точности и полноты этих правил пока не проводилась.",
    compositeTitle: "Счёт подозрительных договоров",
    compositeDescription:
      "Это не восемнадцатый индикатор, а составной приоритет 0–100 из пяти факторов. Средний риск начинается с 60 баллов, высокий — с 80; счёт помогает выбрать порядок проверки, но не является вероятностью коррупции.",
  },
  kk: {
    rule: "Ереже",
    rationale: "Неліктен бұл тәуекел белгісі",
    limitations: "Шектеулер",
    sources: "Дереккөздер",
    accessed: "қаралған күні",
    disclaimer:
      "Индикаторлар жазбаларды тексеруге іріктейді. Олар кінәні, сөз байласуды, жұмыстың жалған орындалуын немесе сыбайлас жемқорлықты дәлелдемейді. Бұл ережелердің дәлдігі мен толықтығы әлі жария түрде бағаланған жоқ.",
    compositeTitle: "Күдікті шарттардың ұпайы",
    compositeDescription:
      "Бұл он сегізінші индикатор емес, бес фактордан есептелетін 0–100 аралығындағы жиынтық басымдық. Орташа тәуекел 60 ұпайдан, жоғары тәуекел 80 ұпайдан басталады; ұпай тексеру кезегін таңдауға көмектеседі, бірақ сыбайлас жемқорлық ықтималдығын білдірмейді.",
  },
  en: {
    rule: "Rule",
    rationale: "Why this is a risk signal",
    limitations: "Limitations",
    sources: "Sources",
    accessed: "accessed",
    disclaimer:
      "Indicators select records for review. They do not prove guilt, collusion, fictitious performance, or corruption. Their precision and recall have not yet been publicly evaluated.",
    compositeTitle: "Suspicious contract score",
    compositeDescription:
      "This is not an eighteenth indicator, but a 0–100 composite priority from five factors. Medium risk starts at 60 and high risk at 80; the score helps order reviews and is not a probability of corruption.",
  },
} satisfies Record<Locale, Record<string, string>>;

export function getFaqEvidence(locale: string) {
  const supportedLocale: Locale =
    locale === "kk" || locale === "en" ? locale : "ru";

  return {
    labels: labels[supportedLocale],
    items: indicatorSlugs.map((slug) => ({
      slug,
      ...copies[supportedLocale][slug],
      formula: definitions[slug].formula,
      sources: definitions[slug].sourceIds.map((id) => ({
        id,
        ...sources[id],
        note: sourceNotes[supportedLocale][id],
        accessed: "2026-08-14",
      })),
    })),
  };
}
