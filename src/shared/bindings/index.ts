import type {
  SortIndicator,
  UnloadIndicator,
  UnloadPriority,
  UnloadStatus,
} from "@/shared/api";

export const UNLOAD_INDICATOR_LABEL = {
  INDICATOR_ALL: "Всё",
  INDICATOR_UNKNOWN: "Неизвестно",
  INDICATOR_CONTRACT_DIFFS: "Увеличение суммы договора",
  INDICATOR_CUSTOMER_SUPPLIER_PAIRS: "Анализ интенсивности партнерства",
  INDICATOR_PROBLEMATIC_CONTRACTS: "Ускоренное согласование оплаты",
} satisfies Record<UnloadIndicator, string>;

export const INDICATOR_LABEL = {
  ALL: UNLOAD_INDICATOR_LABEL.INDICATOR_ALL,
  UNDEFINED: UNLOAD_INDICATOR_LABEL.INDICATOR_UNKNOWN,
  CONTRACT_DIFF: UNLOAD_INDICATOR_LABEL.INDICATOR_CONTRACT_DIFFS,
  CUSTOMER_SUPPLIER_PAIR:
    UNLOAD_INDICATOR_LABEL.INDICATOR_CUSTOMER_SUPPLIER_PAIRS,
  PROBLEMATIC_CONTRACT: UNLOAD_INDICATOR_LABEL.INDICATOR_PROBLEMATIC_CONTRACTS,
  DUMPING_CONTRACT: "Сверх демпинговые договора",
} satisfies Record<SortIndicator, string>;

export const UNLOAD_PRIORITY_LABEL = {
  PRIORITY_UNKNOWN: "Неизвестно",
  PRIORITY_LOW: "Низкий",
  PRIORITY_MEDIUM: "Средний",
  PRIORITY_HIGH: "Высокий",
} satisfies Record<UnloadPriority, string>;

export const UNLOAD_STATUS_LABEL = {
  UNLOAD_STATUS_UNKNOWN: "Неизвестно",
  UNLOAD_STATUS_CREATED: "Создано",
  UNLOAD_STATUS_IN_PROGRESS: "В процессе",
  UNLOAD_STATUS_COMPLETED: "Завершено",
  UNLOAD_STATUS_FAILED: "Ошибка",
  UNLOAD_STATUS_CANCELLED: "Отменено",
} satisfies Record<UnloadStatus, string>;
