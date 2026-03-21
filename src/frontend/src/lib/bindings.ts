import {
  IndicatorStatus,
  RefreshTarget,
  Region,
  SortIndicator,
  UserRole,
} from "@/shared/api/proto";

export const REGION_LABELS: Record<number, string> = {
  [Region.UNSPECIFIED]: "Не отсортированные",
  [Region.ASTANA]: "Астана",
  [Region.ALMATY]: "Алматы",
  [Region.SHYMKENT]: "Шымкент",
  [Region.ABAI]: "Абай",
  [Region.AKMOLA]: "Акмола",
  [Region.AKTOBE]: "Актобе",
  [Region.ALMATY_REGION]: "Алматинская обл.",
  [Region.ATYRAU]: "Атырау",
  [Region.EAST_KAZAKHSTAN]: "Восточно-Казахстанская обл.",
  [Region.ZHAMBYL]: "Жамбыл",
  [Region.JETISU]: "Жетысу",
  [Region.WEST_KAZAKHSTAN]: "Западно-Казахстанская обл.",
  [Region.KARAGANDA]: "Карагандинская обл.",
  [Region.KOSTANAY]: "Костанай",
  [Region.KYZYLORDA]: "Кызылорда",
  [Region.MANGYSTAU]: "Мангыстау",
  [Region.PAVLODAR]: "Павлодар",
  [Region.NORTH_KAZAKHSTAN]: "Северо-Казахстанская обл.",
  [Region.TURKESTAN]: "Туркестан",
  [Region.ULYTAU]: "Улытау",
};

export const ROLE_LABELS: Record<number, string> = {
  [UserRole.USER]: "Аналитик",
  [UserRole.ADMIN]: "Администратор",
  [UserRole.VIEWER]: "Наблюдатель",
};

export const INDICATOR_STATUS_LABELS: Record<number, string> = {
  [IndicatorStatus.IN_REVIEW]: "На рассмотрении",
  [IndicatorStatus.IN_PROGRESS]: "В работе",
  [IndicatorStatus.DONE]: "Решено",
  [IndicatorStatus.CANCELLED]: "Отклонено",
};

export const INDICATOR_LABELS: Record<string, string> = {
  contract_sum_increase: "Увеличение суммы договора",
  contract_fragmentation: "Фрагментация договора",
  super_dumping: "Сверхдемпинговые договоры",
  minimal_dumping: "Договоры с минимальным демпингом",
  accelerated_payments: "Ускоренное согласование оплаты",
  anomalous_prices: "Аномальные цены",
  partnership_intensity: "Анализ интенсивности партнёрства",
  joint_bidders: "Частые совместные участия в тендерах",
  company_search: "Поиск компаний",
};

export const SORT_INDICATOR_LABELS: Record<number, string> = {
  [SortIndicator.CONTRACT_SUM_INCREASE]: INDICATOR_LABELS.contract_sum_increase,
  [SortIndicator.CONTRACT_FRAGMENTATION]:
    INDICATOR_LABELS.contract_fragmentation,
  [SortIndicator.SUPER_DUMPING]: INDICATOR_LABELS.super_dumping,
  [SortIndicator.MINIMAL_DUMPING]: INDICATOR_LABELS.minimal_dumping,
  [SortIndicator.ACCELERATED_PAYMENTS]: INDICATOR_LABELS.accelerated_payments,
  [SortIndicator.ANOMALOUS_PRICES]: INDICATOR_LABELS.anomalous_prices,
  [SortIndicator.PARTNERSHIP_INTENSITY]: INDICATOR_LABELS.partnership_intensity,
  [SortIndicator.JOINT_BIDDERS]: INDICATOR_LABELS.joint_bidders,
};

export const REFRESH_TARGET_LABELS: Partial<Record<RefreshTarget, string>> = {
  [RefreshTarget.CONTRACT_SUM_INCREASE]: INDICATOR_LABELS.contract_sum_increase,
  [RefreshTarget.CONTRACT_FRAGMENTATION]:
    INDICATOR_LABELS.contract_fragmentation,
  [RefreshTarget.SUPER_DUMPING]: INDICATOR_LABELS.super_dumping,
  [RefreshTarget.MINIMAL_DUMPING]: INDICATOR_LABELS.minimal_dumping,
  [RefreshTarget.ACCELERATED_PAYMENTS]: INDICATOR_LABELS.accelerated_payments,
  [RefreshTarget.ANOMALOUS_PRICES]: INDICATOR_LABELS.anomalous_prices,
  [RefreshTarget.PARTNERSHIP_INTENSITY]: INDICATOR_LABELS.partnership_intensity,
  [RefreshTarget.JOINT_BIDDERS]: INDICATOR_LABELS.joint_bidders,
};

export const UNLOAD_INDICATOR_TOKEN_LABELS: Record<string, string> = {
  "1": INDICATOR_LABELS.contract_sum_increase,
  "2": INDICATOR_LABELS.partnership_intensity,
  "3": INDICATOR_LABELS.accelerated_payments,
  "4": "Все индикаторы",
  "5": INDICATOR_LABELS.super_dumping,
  "6": INDICATOR_LABELS.minimal_dumping,
  "7": INDICATOR_LABELS.joint_bidders,
  "8": INDICATOR_LABELS.anomalous_prices,
  "9": INDICATOR_LABELS.contract_fragmentation,
  "10": "Подозрительные договоры",
};

export const ALL_REGIONS = Object.values(Region).filter(
  (v) => typeof v === "number" && v !== Region.UNSPECIFIED,
) as number[];

export const INDICATOR_NAV = [
  {
    label: INDICATOR_LABELS.contract_sum_increase,
    to: "/indicators/contract-sum-increase",
  },
  {
    label: INDICATOR_LABELS.contract_fragmentation,
    to: "/indicators/contract-fragmentation",
  },
  {
    label: INDICATOR_LABELS.super_dumping,
    to: "/indicators/super-dumping",
  },
  {
    label: INDICATOR_LABELS.minimal_dumping,
    to: "/indicators/minimal-dumping",
  },
  {
    label: INDICATOR_LABELS.accelerated_payments,
    to: "/indicators/accelerated-payments",
  },
  {
    label: INDICATOR_LABELS.anomalous_prices,
    to: "/indicators/anomalous-prices",
  },
  {
    label: INDICATOR_LABELS.partnership_intensity,
    to: "/indicators/partnership-intensity",
  },
  {
    label: INDICATOR_LABELS.joint_bidders,
    to: "/indicators/joint-bidders",
  },
] as const;

export const ALL_ROLES = [
  UserRole.USER,
  UserRole.ADMIN,
  UserRole.VIEWER,
] as number[];
