import type {
  UnloadIndicator,
  UnloadPriority,
  UnloadStatus,
} from "@/shared/lib/use-api";

export const UNLOAD_INDICATOR_LABEL: Record<UnloadIndicator, string> = {
  INDICATOR_CONTRACT_DIFFS: "Увеличение суммы договора",
  INDICATOR_CUSTOMER_SUPPLIER_PAIRS: "Анализ интенсивности партнерства",
  INDICATOR_PROBLEMATIC_CONTRACTS: "Ускоренное согласование оплаты",
};

export const UNLOAD_PRIORITY_LABEL: Record<UnloadPriority, string> = {
  PRIORITY_UNKNOWN: "Неизвестно",
  PRIORITY_LOW: "Низкий",
  PRIORITY_MEDIUM: "Средний",
  PRIORITY_HIGH: "Высокий",
};

export const UNLOAD_STATUS_LABEL: Record<UnloadStatus, string> = {
  UNLOAD_STATUS_UNKNOWN: "Неизвестно",
  UNLOAD_STATUS_CREATED: "Создано",
  UNLOAD_STATUS_IN_PROGRESS: "В процессе",
  UNLOAD_STATUS_COMPLETED: "Завершено",
  UNLOAD_STATUS_FAILED: "Ошибка",
  UNLOAD_STATUS_CANCELLED: "Отменено",
};
