import { IndicatorStatus, Region, UserRole } from "@/shared/api/proto";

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

export const ALL_REGIONS = Object.values(Region).filter(
  (v) => typeof v === "number" && v !== Region.UNSPECIFIED,
) as number[];

export const INDICATOR_NAV = [
  {
    label: "Увеличение суммы договора",
    shortLabel: "Изменение суммы",
    to: "/indicators/contract-sum-increase",
  },
  {
    label: "Фрагментация договора",
    shortLabel: "Фрагментация",
    to: "/indicators/contract-fragmentation",
  },
  {
    label: "Сверхдемпинговые договоры",
    shortLabel: "Сверхдемпинг",
    to: "/indicators/super-dumping",
  },
  {
    label: "Договоры с минимальным демпингом",
    shortLabel: "Мин. демпинг",
    to: "/indicators/minimal-dumping",
  },
  {
    label: "Ускоренное согласование оплаты",
    shortLabel: "Согласование оплаты",
    to: "/indicators/accelerated-payments",
  },
  {
    label: "Аномальные цены",
    shortLabel: "Аном. цены",
    to: "/indicators/anomalous-prices",
  },
  {
    label: "Анализ интенсивности партнёрства",
    shortLabel: "Партнёрство",
    to: "/indicators/partnership-intensity",
  },
  {
    label: "Частые совместные участия в тендерах",
    shortLabel: "Совм. участия",
    to: "/indicators/joint-bidders",
  },
] as const;

export const ALL_ROLES = [
  UserRole.USER,
  UserRole.ADMIN,
  UserRole.VIEWER,
] as number[];
