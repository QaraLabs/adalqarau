import type {
  Indicator,
  IndicatorStatus,
  UnloadIndicator,
  UnloadPriority,
  UnloadStatus,
} from "@/shared/api";

export const INDICATOR_LABEL = {
  CONTRACT_DIFF: "Увеличение суммы договора",
  CUSTOMER_SUPPLIER_PAIR: "Анализ интенсивности партнерства",
  PROBLEMATIC_CONTRACT: "Ускоренное согласование оплаты",
  DUMPING_CONTRACT: "Сверх демпинговые договора",
  MINIMAL_DUMPING_CONTRACT: "Договора с минимальным демпингом",
  FREQUENT_COBIDDERS: "Частые совместные участия в тендерах",
  ANOMALOUS_PRICES: "Аномальные цены",
  COMPANY_INDICATORS: "Поиск по компании",
} satisfies Record<Indicator, string>;

export const UNLOAD_INDICATOR_LABEL = {
  INDICATOR_ALL: "Всё",
  INDICATOR_UNSPECIFIED: "Неизвестно",
  INDICATOR_CONTRACT_DIFF: INDICATOR_LABEL.CONTRACT_DIFF,
  INDICATOR_CUSTOMER_SUPPLIER_PAIR: INDICATOR_LABEL.CUSTOMER_SUPPLIER_PAIR,
  INDICATOR_PROBLEMATIC_CONTRACT: INDICATOR_LABEL.PROBLEMATIC_CONTRACT,
  INDICATOR_DUMPING_CONTRACT: INDICATOR_LABEL.DUMPING_CONTRACT,
  INDICATOR_MINIMAL_DUMPING_CONTRACT: INDICATOR_LABEL.MINIMAL_DUMPING_CONTRACT,
  INDICATOR_FREQUENT_COBIDDERS: INDICATOR_LABEL.FREQUENT_COBIDDERS,
  INDICATOR_ANOMALOUS_PRICES: INDICATOR_LABEL.ANOMALOUS_PRICES,
} satisfies Record<UnloadIndicator, string>;

export const UNLOAD_PRIORITY_LABEL = {
  PRIORITY_UNSPECIFIED: "Неизвестно",
  PRIORITY_LOW: "Низкий",
  PRIORITY_MEDIUM: "Средний",
  PRIORITY_HIGH: "Высокий",
} satisfies Record<UnloadPriority, string>;

export const UNLOAD_STATUS_LABEL = {
  UNLOAD_STATUS_UNSPECIFIED: "Неизвестно",
  UNLOAD_STATUS_PENDING: "Создано",
  UNLOAD_STATUS_PROCESSING: "В процессе",
  UNLOAD_STATUS_COMPLETED: "Завершено",
  UNLOAD_STATUS_FAILED: "Ошибка",
  UNLOAD_STATUS_CANCELLED: "Отменено",
} satisfies Record<UnloadStatus, string>;

export const INDICATOR_STATUS_LABEL = {
  INDICATOR_STATUS_UNSPECIFIED: "Все статусы",
  INDICATOR_STATUS_IN_REVIEW: "Ожидает рассмотрения",
  INDICATOR_STATUS_IN_PROGRESS: "В работе",
  INDICATOR_STATUS_DONE: "Завершено",
  INDICATOR_STATUS_CANCELLED: "Отменено",
} satisfies Record<IndicatorStatus, string>;
