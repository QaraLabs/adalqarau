import { Region, UserRole, IndicatorStatus } from "@/gen/shared/v1/shared_pb";

export const REGION_LABELS: Record<number, string> = {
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
  contract_sum_increase: "Изменение суммы контракта",
  contract_fragmentation: "Дробление контракта",
  super_dumping: "Супер-демпинг",
  minimal_dumping: "Минимальный демпинг",
  accelerated_payments: "Ускоренные платежи",
  anomalous_prices: "Аномальные цены",
  partnership_intensity: "Интенсивность партнёрства",
  joint_bidders: "Совместные участники",
  company_search: "Поиск компании",
};

export const ALL_REGIONS = Object.values(Region).filter(
  (v) => typeof v === "number" && v !== Region.UNSPECIFIED,
) as number[];

export const ALL_ROLES = [
  UserRole.USER,
  UserRole.ADMIN,
  UserRole.VIEWER,
] as number[];
