import { createFileRoute, Link, useNavigate } from "@tanstack/react-router";
import { zodValidator } from "@tanstack/zod-adapter";
import {
  AlertCircle,
  AlertTriangle,
  ArrowDownUp,
  Check,
  ChevronLeft,
  ChevronRight,
  Clock,
  Database,
  Download,
  ExternalLink,
  Filter,
  Link2,
  Loader2,
  ShieldAlert,
  TrendingUp,
  Users,
} from "lucide-react";
import { useState } from "react";
import { z } from "zod";
import {
  StatusActions,
  StatusBadge,
} from "@/components/indicators/status-actions";
import { Button } from "@/components/ui/button";
import { Card, CardContent } from "@/components/ui/card";
import { Checkbox } from "@/components/ui/checkbox";
import { DatePicker } from "@/components/ui/date-picker";
import {
  Dialog,
  DialogContent,
  DialogFooter,
  DialogHeader,
  DialogTitle,
  DialogDescription,
} from "@/components/ui/dialog";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import {
  Sheet,
  SheetContent,
  SheetHeader,
  SheetTitle,
} from "@/components/ui/sheet";
import { Skeleton } from "@/components/ui/skeleton";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import { Textarea } from "@/components/ui/textarea";
import {
  Tooltip,
  TooltipContent,
  TooltipProvider,
  TooltipTrigger,
} from "@/components/ui/tooltip";
import { useAuth } from "@/lib/auth-context";
import { ALL_REGIONS, useRegionLabels } from "@/lib/bindings";
import {
  formatCurrency,
  formatRelativeTime,
  formatTimestamp,
  timestampToDate,
} from "@/lib/formatters";
import { createContractURL } from "@/lib/goszakup";
import type { Locale } from "@/lib/locale";
import { getLocale } from "@/paraglide/runtime.js";
import { useContractSumIncreaseFaktTradeMethods } from "@/shared/api/indicators/contract-sum-increase";
import { IndicatorStatus } from "@/shared/api/proto";
import {
  ContractVerdict,
  IndicatorVerdict,
  useSetContractVerdict,
  useSuspiciousContracts,
  useSuspiciousContractHistory,
} from "@/shared/api/suspicious-contracts";
import type { SuspiciousContract } from "@/shared/api/suspicious-contracts";
import { Indicator, useCreateUnload } from "@/shared/api/unloads";

const CONTRACT_STATUS_OPTIONS = [
  { value: "active", statusIds: [190, 290, 310] },
  { value: "changed", statusIds: [455] },
  { value: "extra_agreement", statusIds: [450] },
  {
    value: "termination_pending",
    statusIds: [345],
  },
] as const;

const QUEUE_MODES = [
  { value: "risk" },
  { value: "review" },
  { value: "fresh" },
  { value: "amount" },
] as const;

type QueueMode = (typeof QUEUE_MODES)[number]["value"];

const intlLocales: Record<Locale, string> = {
  ru: "ru-RU",
  en: "en-US",
  kk: "kk-KZ",
};

const copyByLocale = {
  ru: {
    title: "Подозрительные договоры",
    subtitle: (total: string) =>
      `Закупки с признаками коррупционного риска · ${total} записей`,
    preventiveControl: "Раздел превентивного контроля",
    preventiveControlDescription:
      "Показывает закупки с выявленными признаками риска. Данные обновляются каждые 12 часов.",
    staleAttention: "Данные требуют внимания",
    freshData: "Данные актуальны",
    lastRecalculation: (value: string) => `Последний пересчёт: ${value}`,
    missingRecalculation: "Время пересчёта не передано API",
    inQueue: "В очереди",
    inProgress: "В работе",
    confirmedFactorsShort: "Подтв. факторов",
    highRiskCount: "Высокий риск (≥80)",
    mediumRiskCount: "Средний риск (60–79)",
    averageScoreOnPage: "Средний балл на странице",
    investigationQueue: "Очередь расследования",
    investigationQueueDescription:
      "Приоритет, фильтры и сортировка для текущего разбора",
    region: "Регион",
    allRegions: "Все регионы",
    riskLevel: "Уровень риска",
    any: "Любой",
    highRiskOption: "🔴 Высокий (≥80)",
    mediumRiskOption: "🟡 Средний (60–79)",
    lowRiskOption: "🟢 Низкий (<60)",
    minScore: "Минимальный балл",
    updatedFrom: "Обновлено с",
    updatedTo: "Обновлено по",
    customerBin: "БИН заказчика",
    supplierBin: "БИН поставщика",
    enterBin: "Введите БИН",
    contractStatus: "Статус договора",
    allStatuses: "Все статусы",
    procurementType: "Тип закупки",
    allTypes: "Все типы",
    pageSize: "Записей на странице",
    quick: "Быстро:",
    highRisk: "Высокий риск",
    scoreAtLeast80: "Балл ≥ 80",
    last24Hours: "За последние 24ч",
    reset: "Сбросить",
    copied: "Скопировано",
    copyFilterLink: "Копировать ссылку с фильтрами",
    requestExport: "Запросить выгрузку",
    noContracts: "По текущим фильтрам договоров не найдено",
    contractNumber: "Номер договора",
    customer: "Заказчик",
    supplier: "Поставщик",
    sum: "Сумма",
    score: "Балл",
    status: "Статус",
    mainRisks: "Основные риски",
    updated: "Обновлено",
    pagination: (
      total: string,
      shown: number,
      page: number,
      totalPages: number,
    ) =>
      `${total} записей · показано ${shown} · страница ${page} из ${totalPages}`,
    contractDetails: "Детали договора",
    riskScore: "Балл риска",
    contractSum: "Сумма договора",
    procurementParticipants: "Участники закупки",
    check: "Проверить",
    lastChange: (name: string, value: string) =>
      `Последнее изменение: ${name} · ${value}`,
    analyst: "аналитик",
    statusNeverChanged: "Статус ещё не изменялся.",
    riskFactorBreakdown: "Разбивка факторов риска",
    precision: (value: string) => `Точность ${value}`,
    contribution: (value: string) => `вклад: ${value}`,
    value: (value: number) => `Значение: ${value}`,
    weight: (value: string) => `Вес: ${value}`,
    statusHistory: "История статусов",
    scoreHistory: "История оценки",
    markDone: "Отметить как решено",
    markCancelled: "Отметить как отклонено",
    indicatorsQuestion: "Какие индикаторы реально сыграли роль?",
    noActiveFactors: "Для этого договора пока нет активных факторов риска.",
    contributionShort: (value: string) => `Вклад ${value}`,
    comment: "Комментарий",
    commentPlaceholder: "Коротко зафиксируйте изменение статуса",
    cancel: "Отмена",
    saving: "Сохраняем...",
    saveDone: "Сохранить как Решено",
    saveCancelled: "Сохранить как Отклонено",
    riskEvaluation: "Оценка риска",
    scoreByActiveFactors: "Вклад рассчитан по активным факторам договора",
    scoreNoActiveFactors: "API не вернул активные факторы для договора",
    activeFactors: "Активных факторов",
    confirmed: "Подтверждено",
    participants: "Участников",
    precisionInline: (value: string) => `точность ${value}`,
    undefinedRisk: "Не определён",
    queueModes: {
      risk: {
        label: "Сначала высокий риск",
        description: "Максимальный балл и активные факторы",
      },
      review: {
        label: "Очередь разбора",
        description: "Неразобранные договоры с баллом от 60",
      },
      fresh: {
        label: "Недавно обновлены",
        description: "Свежие пересчёты сверху",
      },
      amount: {
        label: "Крупные суммы",
        description: "Финансово значимые договоры",
      },
    },
    contractStatuses: {
      active: "Действует",
      changed: "Изменён",
      extra_agreement: "Доп. соглашение",
      termination_pending: "Ожид. расторжения",
    },
    factors: {
      low_competition: "Низкая конкуренция",
      price_deviation: "Отклонение цены",
      fragmentation_risk: "Риск фрагментации",
      link_concentration: "Концентрация связей",
      historical_issues: "Исторические нарушения",
      single_bidder: "Единственный участник",
      direct_award: "Прямое заключение",
      short_deadline: "Сжатые сроки",
      suspicious_supplier: "Подозрительный поставщик",
      supplier_dominance: "Доминирование поставщика",
      customer_supplier_link: "Связь заказчик-поставщик",
    },
    risks: {
      high: "Высокий",
      medium: "Средний",
      low: "Низкий",
      critical: "Критический",
    },
    indicatorVerdicts: {
      [IndicatorVerdict.UNSPECIFIED]: "Не задано",
      [IndicatorVerdict.CONFIRMED]: "Подтверждён",
      [IndicatorVerdict.IRRELEVANT]: "Не сыграл роли",
    },
  },
  en: {
    title: "Suspicious contracts",
    subtitle: (total: string) =>
      `Procurements with corruption-risk indicators · ${total} records`,
    preventiveControl: "Preventive control section",
    preventiveControlDescription:
      "Shows procurements with detected risk signals. Data is updated every 12 hours.",
    staleAttention: "Data needs attention",
    freshData: "Data is up to date",
    lastRecalculation: (value: string) => `Last recalculation: ${value}`,
    missingRecalculation: "Recalculation time was not returned by the API",
    inQueue: "In queue",
    inProgress: "In progress",
    confirmedFactorsShort: "Confirmed factors",
    highRiskCount: "High risk (≥80)",
    mediumRiskCount: "Medium risk (60–79)",
    averageScoreOnPage: "Average score on page",
    investigationQueue: "Investigation queue",
    investigationQueueDescription:
      "Priority, filters, and sorting for the current review",
    region: "Region",
    allRegions: "All regions",
    riskLevel: "Risk level",
    any: "Any",
    highRiskOption: "🔴 High (≥80)",
    mediumRiskOption: "🟡 Medium (60–79)",
    lowRiskOption: "🟢 Low (<60)",
    minScore: "Minimum score",
    updatedFrom: "Updated from",
    updatedTo: "Updated to",
    customerBin: "Customer BIN",
    supplierBin: "Supplier BIN",
    enterBin: "Enter BIN",
    contractStatus: "Contract status",
    allStatuses: "All statuses",
    procurementType: "Procurement type",
    allTypes: "All types",
    pageSize: "Records per page",
    quick: "Quick:",
    highRisk: "High risk",
    scoreAtLeast80: "Score ≥ 80",
    last24Hours: "Last 24h",
    reset: "Reset",
    copied: "Copied",
    copyFilterLink: "Copy filter link",
    requestExport: "Request export",
    noContracts: "No contracts found for the current filters",
    contractNumber: "Contract number",
    customer: "Customer",
    supplier: "Supplier",
    sum: "Amount",
    score: "Score",
    status: "Status",
    mainRisks: "Main risks",
    updated: "Updated",
    pagination: (
      total: string,
      shown: number,
      page: number,
      totalPages: number,
    ) => `${total} records · shown ${shown} · page ${page} of ${totalPages}`,
    contractDetails: "Contract details",
    riskScore: "Risk score",
    contractSum: "Contract amount",
    procurementParticipants: "Procurement participants",
    check: "Check",
    lastChange: (name: string, value: string) =>
      `Last change: ${name} · ${value}`,
    analyst: "analyst",
    statusNeverChanged: "Status has not been changed yet.",
    riskFactorBreakdown: "Risk factor breakdown",
    precision: (value: string) => `Precision ${value}`,
    contribution: (value: string) => `contribution: ${value}`,
    value: (value: number) => `Value: ${value}`,
    weight: (value: string) => `Weight: ${value}`,
    statusHistory: "Status history",
    scoreHistory: "Score history",
    markDone: "Mark as resolved",
    markCancelled: "Mark as rejected",
    indicatorsQuestion: "Which indicators were actually relevant?",
    noActiveFactors: "This contract has no active risk factors yet.",
    contributionShort: (value: string) => `Contribution ${value}`,
    comment: "Comment",
    commentPlaceholder: "Briefly describe the status change",
    cancel: "Cancel",
    saving: "Saving...",
    saveDone: "Save as Resolved",
    saveCancelled: "Save as Rejected",
    riskEvaluation: "Risk assessment",
    scoreByActiveFactors:
      "Contribution is calculated from active contract factors",
    scoreNoActiveFactors:
      "The API did not return active factors for the contract",
    activeFactors: "Active factors",
    confirmed: "Confirmed",
    participants: "Participants",
    precisionInline: (value: string) => `precision ${value}`,
    undefinedRisk: "Not defined",
    queueModes: {
      risk: {
        label: "Highest risk first",
        description: "Maximum score and active factors",
      },
      review: {
        label: "Review queue",
        description: "Unreviewed contracts with score from 60",
      },
      fresh: {
        label: "Recently updated",
        description: "Latest recalculations first",
      },
      amount: {
        label: "Large amounts",
        description: "Financially significant contracts",
      },
    },
    contractStatuses: {
      active: "Active",
      changed: "Changed",
      extra_agreement: "Addendum",
      termination_pending: "Termination pending",
    },
    factors: {
      low_competition: "Low competition",
      price_deviation: "Price deviation",
      fragmentation_risk: "Fragmentation risk",
      link_concentration: "Link concentration",
      historical_issues: "Historical issues",
      single_bidder: "Single bidder",
      direct_award: "Direct award",
      short_deadline: "Short deadline",
      suspicious_supplier: "Suspicious supplier",
      supplier_dominance: "Supplier dominance",
      customer_supplier_link: "Customer-supplier link",
    },
    risks: {
      high: "High",
      medium: "Medium",
      low: "Low",
      critical: "Critical",
    },
    indicatorVerdicts: {
      [IndicatorVerdict.UNSPECIFIED]: "Not set",
      [IndicatorVerdict.CONFIRMED]: "Confirmed",
      [IndicatorVerdict.IRRELEVANT]: "Not relevant",
    },
  },
  kk: {
    title: "Күдікті шарттар",
    subtitle: (total: string) =>
      `Сыбайлас жемқорлық тәуекелі белгілері бар сатып алулар · ${total} жазба`,
    preventiveControl: "Алдын ала бақылау бөлімі",
    preventiveControlDescription:
      "Анықталған тәуекел белгілері бар сатып алуларды көрсетеді. Деректер әр 12 сағат сайын жаңартылады.",
    staleAttention: "Деректер назар аударуды қажет етеді",
    freshData: "Деректер өзекті",
    lastRecalculation: (value: string) => `Соңғы қайта есептеу: ${value}`,
    missingRecalculation: "API қайта есептеу уақытын жібермеді",
    inQueue: "Кезекте",
    inProgress: "Жұмыста",
    confirmedFactorsShort: "Расталған факторлар",
    highRiskCount: "Жоғары тәуекел (≥80)",
    mediumRiskCount: "Орташа тәуекел (60–79)",
    averageScoreOnPage: "Беттегі орташа балл",
    investigationQueue: "Тексеру кезегі",
    investigationQueueDescription:
      "Ағымдағы талдау үшін басымдық, сүзгілер және сұрыптау",
    region: "Өңір",
    allRegions: "Барлық өңірлер",
    riskLevel: "Тәуекел деңгейі",
    any: "Кез келген",
    highRiskOption: "🔴 Жоғары (≥80)",
    mediumRiskOption: "🟡 Орташа (60–79)",
    lowRiskOption: "🟢 Төмен (<60)",
    minScore: "Ең төменгі балл",
    updatedFrom: "Жаңартылған күні бастап",
    updatedTo: "Жаңартылған күні дейін",
    customerBin: "Тапсырыс берушінің БСН",
    supplierBin: "Жеткізушінің БСН",
    enterBin: "БСН енгізіңіз",
    contractStatus: "Шарт мәртебесі",
    allStatuses: "Барлық мәртебелер",
    procurementType: "Сатып алу түрі",
    allTypes: "Барлық түрлер",
    pageSize: "Беттегі жазбалар",
    quick: "Жылдам:",
    highRisk: "Жоғары тәуекел",
    scoreAtLeast80: "Балл ≥ 80",
    last24Hours: "Соңғы 24 сағат",
    reset: "Тазарту",
    copied: "Көшірілді",
    copyFilterLink: "Сүзгілер сілтемесін көшіру",
    requestExport: "Экспорт сұрау",
    noContracts: "Ағымдағы сүзгілер бойынша шарттар табылмады",
    contractNumber: "Шарт нөмірі",
    customer: "Тапсырыс беруші",
    supplier: "Жеткізуші",
    sum: "Сома",
    score: "Балл",
    status: "Мәртебе",
    mainRisks: "Негізгі тәуекелдер",
    updated: "Жаңартылды",
    pagination: (
      total: string,
      shown: number,
      page: number,
      totalPages: number,
    ) => `${total} жазба · көрсетілді ${shown} · ${page}/${totalPages} бет`,
    contractDetails: "Шарт мәліметтері",
    riskScore: "Тәуекел балы",
    contractSum: "Шарт сомасы",
    procurementParticipants: "Сатып алу қатысушылары",
    check: "Тексеру",
    lastChange: (name: string, value: string) =>
      `Соңғы өзгеріс: ${name} · ${value}`,
    analyst: "талдаушы",
    statusNeverChanged: "Мәртебе әлі өзгертілмеген.",
    riskFactorBreakdown: "Тәуекел факторларының бөлінісі",
    precision: (value: string) => `Дәлдік ${value}`,
    contribution: (value: string) => `үлес: ${value}`,
    value: (value: number) => `Мәні: ${value}`,
    weight: (value: string) => `Салмақ: ${value}`,
    statusHistory: "Мәртебе тарихы",
    scoreHistory: "Бағалау тарихы",
    markDone: "Шешілді деп белгілеу",
    markCancelled: "Қабылданбады деп белгілеу",
    indicatorsQuestion: "Қай индикаторлар шынымен маңызды болды?",
    noActiveFactors: "Бұл шарт бойынша әзірге белсенді тәуекел факторлары жоқ.",
    contributionShort: (value: string) => `Үлес ${value}`,
    comment: "Пікір",
    commentPlaceholder: "Мәртебе өзгерісін қысқаша жазыңыз",
    cancel: "Болдырмау",
    saving: "Сақталуда...",
    saveDone: "Шешілді ретінде сақтау",
    saveCancelled: "Қабылданбады ретінде сақтау",
    riskEvaluation: "Тәуекел бағасы",
    scoreByActiveFactors: "Үлес шарттың белсенді факторлары бойынша есептелді",
    scoreNoActiveFactors: "API шарт бойынша белсенді факторларды қайтармады",
    activeFactors: "Белсенді факторлар",
    confirmed: "Расталды",
    participants: "Қатысушылар",
    precisionInline: (value: string) => `дәлдік ${value}`,
    undefinedRisk: "Анықталмаған",
    queueModes: {
      risk: {
        label: "Алдымен жоғары тәуекел",
        description: "Ең жоғары балл және белсенді факторлар",
      },
      review: {
        label: "Талдау кезегі",
        description: "60 балдан жоғары талданбаған шарттар",
      },
      fresh: {
        label: "Жақында жаңартылған",
        description: "Соңғы қайта есептеулер жоғарыда",
      },
      amount: {
        label: "Ірі сомалар",
        description: "Қаржылық тұрғыдан маңызды шарттар",
      },
    },
    contractStatuses: {
      active: "Қолданыста",
      changed: "Өзгертілген",
      extra_agreement: "Қосымша келісім",
      termination_pending: "Бұзуды күтуде",
    },
    factors: {
      low_competition: "Төмен бәсеке",
      price_deviation: "Баға ауытқуы",
      fragmentation_risk: "Бөлшектеу тәуекелі",
      link_concentration: "Байланыстар шоғырлануы",
      historical_issues: "Тарихи бұзушылықтар",
      single_bidder: "Жалғыз қатысушы",
      direct_award: "Тікелей жасасу",
      short_deadline: "Қысқа мерзім",
      suspicious_supplier: "Күдікті жеткізуші",
      supplier_dominance: "Жеткізушінің басымдығы",
      customer_supplier_link: "Тапсырыс беруші-жеткізуші байланысы",
    },
    risks: {
      high: "Жоғары",
      medium: "Орташа",
      low: "Төмен",
      critical: "Критикалық",
    },
    indicatorVerdicts: {
      [IndicatorVerdict.UNSPECIFIED]: "Берілмеген",
      [IndicatorVerdict.CONFIRMED]: "Расталды",
      [IndicatorVerdict.IRRELEVANT]: "Әсер етпеді",
    },
  },
} as const;

type SuspiciousContractsCopy = (typeof copyByLocale)[Locale];

export const Route = createFileRoute("/_auth/suspicious-contracts")({
  validateSearch: zodValidator(
    z.object({
      page: z.number().optional().catch(undefined),
      pageSize: z.number().optional().catch(undefined),
      regionId: z.number().optional().catch(undefined),
      riskLevel: z.coerce.string().optional(),
      minScore: z.coerce.string().optional(),
      fromDate: z.coerce.string().optional(),
      toDate: z.coerce.string().optional(),
      customerBin: z.coerce.string().optional(),
      supplierBin: z.coerce.string().optional(),
      sortBy: z.coerce.string().optional(),
      sortOrder: z.enum(["asc", "desc"]).optional(),
      contractStatus: z.coerce.string().optional(),
      faktTradeMethod: z.coerce.string().optional(),
      queueMode: z.enum(["risk", "review", "fresh", "amount"]).optional(),
    }),
  ),
  component: SuspiciousContractsPage,
});

const RISK_LEVEL_CLASSES: Record<string, string> = {
  high: "bg-red-100 text-red-700 dark:bg-red-900/30 dark:text-red-400",
  medium:
    "bg-amber-100 text-amber-700 dark:bg-amber-900/30 dark:text-amber-400",
  low: "bg-green-100 text-green-700 dark:bg-green-900/30 dark:text-green-400",
  HIGH: "bg-red-100 text-red-700 dark:bg-red-900/30 dark:text-red-400",
  MEDIUM:
    "bg-amber-100 text-amber-700 dark:bg-amber-900/30 dark:text-amber-400",
  LOW: "bg-green-100 text-green-700 dark:bg-green-900/30 dark:text-green-400",
  CRITICAL: "bg-red-100 text-red-800 dark:bg-red-900/40 dark:text-red-300",
};

const riskKeys: Record<string, keyof SuspiciousContractsCopy["risks"]> = {
  high: "high",
  medium: "medium",
  low: "low",
  HIGH: "high",
  MEDIUM: "medium",
  LOW: "low",
  CRITICAL: "critical",
};

const fallbackRiskClass = "bg-muted text-muted-foreground";

function riskBadgeClass(score: number) {
  if (score >= 80)
    return "bg-red-100 text-red-700 dark:bg-red-900/30 dark:text-red-400";
  if (score >= 60)
    return "bg-amber-100 text-amber-700 dark:bg-amber-900/30 dark:text-amber-400";
  return "bg-green-100 text-green-700 dark:bg-green-900/30 dark:text-green-400";
}

function formatPrecision(precision: number) {
  return `${Math.round(precision * 100)}%`;
}

function getRiskInfo(riskLevel: string, copy: SuspiciousContractsCopy) {
  const key = riskKeys[riskLevel] ?? riskKeys[riskLevel?.toLowerCase()];
  return {
    label: key ? copy.risks[key] : riskLevel || copy.undefinedRisk,
    class:
      RISK_LEVEL_CLASSES[riskLevel] ??
      RISK_LEVEL_CLASSES[riskLevel?.toLowerCase()] ??
      fallbackRiskClass,
  };
}

function getActiveFactors(contract: SuspiciousContract) {
  return [...contract.factorBreakdowns]
    .filter((factor) => factor.value > 0 || factor.contribution > 0)
    .sort((a, b) => b.contribution - a.contribution);
}

function getFactorLabel(factor: string, copy: SuspiciousContractsCopy) {
  return copy.factors[factor as keyof typeof copy.factors] ?? factor;
}

function formatContribution(value: number) {
  return `+${value.toFixed(1)}`;
}

function formatCount(value: number, locale: Locale) {
  return value.toLocaleString(intlLocales[locale]);
}

type SuspiciousContractWithLocalizedNames = SuspiciousContract & {
  customerNameKk?: string | null;
  supplierNameKk?: string | null;
};

type ParticipantWithLocalizedName =
  SuspiciousContract["participants"][number] & {
    supplierNameKk?: string | null;
  };

function localizedValue(
  locale: Locale,
  ru?: string | null,
  kk?: string | null,
) {
  return locale === "kk" ? kk || ru || "" : ru || "";
}

function customerName(contract: SuspiciousContract, locale: Locale) {
  const localized = contract as SuspiciousContractWithLocalizedNames;
  return localizedValue(
    locale,
    localized.customerName,
    localized.customerNameKk,
  );
}

function supplierName(contract: SuspiciousContract, locale: Locale) {
  const localized = contract as SuspiciousContractWithLocalizedNames;
  return localizedValue(
    locale,
    localized.supplierName,
    localized.supplierNameKk,
  );
}

function participantSupplierName(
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

function getQueueModeConfig(mode: QueueMode) {
  if (mode === "review") {
    return { sortBy: "score", sortOrder: "desc" as const, minScore: "60" };
  }
  if (mode === "fresh") {
    return {
      sortBy: "lastUpdateDate",
      sortOrder: "desc" as const,
      minScore: undefined,
    };
  }
  if (mode === "amount") {
    return {
      sortBy: "contractSum",
      sortOrder: "desc" as const,
      minScore: undefined,
    };
  }
  return { sortBy: "score", sortOrder: "desc" as const, minScore: undefined };
}

function isPendingReview(contract: SuspiciousContract) {
  return (
    contract.contractVerdict === ContractVerdict.UNSPECIFIED ||
    contract.contractVerdict === ContractVerdict.IN_REVIEW
  );
}

function SuspiciousContractsPage() {
  const { user, isViewer } = useAuth();
  const locale = getLocale();
  const copy = copyByLocale[locale];
  const regionLabels = useRegionLabels();
  const navigate = useNavigate({ from: Route.fullPath });
  const filterControlClassName = "h-9 w-full text-sm";
  const {
    page = 1,
    pageSize = 50,
    regionId,
    riskLevel,
    minScore = "",
    fromDate = "",
    toDate = "",
    customerBin = "",
    supplierBin = "",
    sortBy = "score",
    sortOrder = "desc",
    contractStatus = "",
    faktTradeMethod,
    queueMode = "risk",
  } = Route.useSearch();

  // UI state (not in URL)
  const [selectedId, setSelectedId] = useState<bigint | null>(null);
  const [copied, setCopied] = useState(false);
  const [verdictDialog, setVerdictDialog] = useState<{
    contract: SuspiciousContract;
    verdict: ContractVerdict;
  } | null>(null);
  const [verdictComment, setVerdictComment] = useState("");
  const [indicatorSelection, setIndicatorSelection] = useState<
    Record<string, boolean>
  >({});

  function update(updates: Record<string, unknown>, resetPage = true) {
    void navigate({
      search: (prev) => ({
        ...prev,
        ...updates,
        ...(resetPage ? { page: undefined } : {}),
      }),
    });
  }

  // User region access
  const userRegions: number[] = user?.regions ?? [];
  const hasAllRegions = !userRegions.length || userRegions.includes(0);
  const accessibleRegions: number[] = hasAllRegions
    ? ALL_REGIONS
    : userRegions.filter((r) => r !== 0);

  const selectedStatusIds = contractStatus
    ? (CONTRACT_STATUS_OPTIONS.find((o) => o.value === contractStatus)
        ?.statusIds ?? [])
    : [];

  const { data: methodsData } = useContractSumIncreaseFaktTradeMethods();

  const { data, isLoading, isFetching } = useSuspiciousContracts({
    page,
    pageSize,
    regionId,
    fromDate: fromDate || undefined,
    toDate: toDate || undefined,
    minScore: minScore ? Number(minScore) : undefined,
    riskLevel: riskLevel || undefined,
    customerBin: customerBin || undefined,
    supplierBin: supplierBin || undefined,
    sortBy,
    sortOrder,
    statusIds: selectedStatusIds.length ? [...selectedStatusIds] : undefined,
    faktTradeMethod: faktTradeMethod || undefined,
  });

  const { data: historyData } = useSuspiciousContractHistory(selectedId);
  const exportMutation = useCreateUnload();
  const setVerdictMutation = useSetContractVerdict();

  const items = data?.items ?? [];
  const meta = data?.meta;
  const total = meta ? Number(meta.total) : 0;
  const formattedTotal = formatCount(total, locale);
  const totalPages = meta ? Math.max(1, Math.ceil(total / pageSize)) : 1;
  const isStale = meta?.stale ?? false;
  const dataFreshness = meta?.dataFreshness
    ? timestampToDate(meta.dataFreshness)
    : null;
  const activeQueueMode = QUEUE_MODES.some((mode) => mode.value === queueMode)
    ? queueMode
    : "risk";
  const displayedItems =
    activeQueueMode === "review" ? items.filter(isPendingReview) : items;

  // Summary stats (from current page)
  const highRiskCount = displayedItems.filter((c) => c.score >= 80).length;
  const mediumRiskCount = displayedItems.filter(
    (c) => c.score >= 60 && c.score < 80,
  ).length;
  const avgScore = displayedItems.length
    ? Math.round(
        displayedItems.reduce((s, c) => s + c.score, 0) / displayedItems.length,
      )
    : null;
  const pendingReviewCount = items.filter(isPendingReview).length;
  const inProgressCount = items.filter(
    (c) => c.contractVerdict === ContractVerdict.IN_PROGRESS,
  ).length;
  const confirmedFeedbackCount = items.reduce(
    (sum, contract) =>
      sum +
      contract.indicatorFeedback.filter(
        (item) => item.verdict === IndicatorVerdict.CONFIRMED,
      ).length,
    0,
  );

  // Preset dates
  const yesterday = new Date();
  yesterday.setDate(yesterday.getDate() - 1);
  const yesterdayStr = yesterday.toISOString().slice(0, 10);

  const highPresetActive = riskLevel === "high";
  const score80PresetActive = minScore === "80";
  const new24PresetActive = fromDate === yesterdayStr;

  const hasActiveFilters =
    !!regionId ||
    !!fromDate ||
    !!toDate ||
    !!minScore ||
    !!riskLevel ||
    !!customerBin ||
    !!supplierBin ||
    !!contractStatus ||
    !!faktTradeMethod ||
    activeQueueMode !== "risk";

  function applyPreset(type: "high" | "score80" | "new24") {
    if (type === "high")
      update({ riskLevel: highPresetActive ? undefined : "high" });
    else if (type === "score80")
      update({ minScore: score80PresetActive ? undefined : "80" });
    else update({ fromDate: new24PresetActive ? undefined : yesterdayStr });
  }

  function clearFilters() {
    void navigate({
      search: () => ({
        sortBy: "score",
        sortOrder: "desc",
        pageSize: 50,
      }),
    });
  }

  function applyQueueMode(mode: QueueMode) {
    const config = getQueueModeConfig(mode);
    update({
      queueMode: mode === "risk" ? undefined : mode,
      sortBy: config.sortBy,
      sortOrder: config.sortOrder,
      minScore: config.minScore,
    });
  }

  function toggleSort(field: string) {
    if (sortBy === field) {
      update({ sortOrder: sortOrder === "desc" ? "asc" : "desc" });
    } else {
      update({ sortBy: field, sortOrder: "desc" });
    }
  }

  async function copyLink() {
    await navigator.clipboard.writeText(window.location.href);
    setCopied(true);
    setTimeout(() => setCopied(false), 1500);
  }

  const selectedContract = items.find((c) => c.contractId === selectedId);

  const verdictFactors = verdictDialog
    ? verdictDialog.contract.factorBreakdowns.filter(
        (factor) => factor.value > 0 || factor.contribution > 0,
      )
    : [];

  const sortIcon = (field: string) => {
    if (sortBy !== field) return "↕";
    return sortOrder === "desc" ? "↓" : "↑";
  };

  function openVerdictDialog(
    contract: SuspiciousContract,
    verdict: ContractVerdict,
  ) {
    const currentSelections = Object.fromEntries(
      contract.indicatorFeedback.map((item) => [
        item.indicatorId,
        item.verdict === IndicatorVerdict.CONFIRMED,
      ]),
    );
    const defaultSelections = Object.fromEntries(
      contract.factorBreakdowns
        .filter((factor) => factor.value > 0 || factor.contribution > 0)
        .map((factor) => [
          factor.factor,
          currentSelections[factor.factor] ?? verdict === ContractVerdict.DONE,
        ]),
    );

    setVerdictDialog({ contract, verdict });
    setVerdictComment(contract.verdictComment ?? "");
    setIndicatorSelection(defaultSelections);
  }

  async function updateContractStatus(
    contract: SuspiciousContract,
    status: number,
    comment?: string,
  ) {
    await setVerdictMutation.mutateAsync({
      contractId: contract.contractId,
      verdict: status as unknown as ContractVerdict,
      comment: comment?.trim() ?? "",
      indicatorVerdicts: [],
    });
  }

  function handleStatusChange(contract: SuspiciousContract, status: number) {
    if (
      status === IndicatorStatus.DONE ||
      status === IndicatorStatus.CANCELLED
    ) {
      openVerdictDialog(contract, status as unknown as ContractVerdict);
      return;
    }

    void updateContractStatus(contract, status);
  }

  async function submitVerdict() {
    if (!verdictDialog) return;

    await setVerdictMutation.mutateAsync({
      contractId: verdictDialog.contract.contractId,
      verdict: verdictDialog.verdict,
      comment: verdictComment.trim(),
      indicatorVerdicts: verdictFactors.map((factor) => ({
        indicatorId: factor.factor,
        verdict: indicatorSelection[factor.factor]
          ? IndicatorVerdict.CONFIRMED
          : IndicatorVerdict.IRRELEVANT,
        precision: factor.precision,
      })),
    });

    setVerdictDialog(null);
    setVerdictComment("");
    setIndicatorSelection({});
  }

  return (
    <div className="min-w-0 space-y-4">
      <div className="flex items-start justify-between">
        <div>
          <h2 className="flex items-center gap-2 text-xl font-semibold">
            <ShieldAlert className="h-5 w-5 text-amber-600" />
            {copy.title}
          </h2>
          <p className="mt-0.5 text-sm text-muted-foreground">
            {copy.subtitle(formattedTotal)}
          </p>
        </div>
        {isFetching && !isLoading && (
          <Loader2 className="mt-1 h-4 w-4 animate-spin text-muted-foreground" />
        )}
      </div>

      {/* Info banner */}
      <div className="rounded-lg border border-amber-200 bg-amber-50 px-4 py-3 text-sm text-amber-800 dark:border-amber-900 dark:bg-amber-950/30 dark:text-amber-400">
        <p className="font-medium">{copy.preventiveControl}</p>
        <p className="mt-0.5 text-amber-700 dark:text-amber-500">
          {copy.preventiveControlDescription}
        </p>
      </div>

      {/* Staleness indicator */}
      <div
        className={`grid gap-3 rounded-lg border px-4 py-3 md:grid-cols-[1.4fr_repeat(3,minmax(0,1fr))] ${
          isStale
            ? "border-amber-200 bg-amber-50 dark:border-amber-900 dark:bg-amber-950/30"
            : "bg-card"
        }`}
      >
        <div className="flex min-w-0 items-start gap-3">
          {isStale ? (
            <AlertTriangle className="mt-0.5 h-4 w-4 shrink-0 text-amber-600 dark:text-amber-400" />
          ) : (
            <Database className="mt-0.5 h-4 w-4 shrink-0 text-muted-foreground" />
          )}
          <div className="min-w-0">
            <p className="text-sm font-medium">
              {isStale ? copy.staleAttention : copy.freshData}
            </p>
            <p className="text-xs text-muted-foreground">
              {dataFreshness
                ? copy.lastRecalculation(formatRelativeTime(dataFreshness))
                : copy.missingRecalculation}
            </p>
          </div>
        </div>
        <QueueStat
          icon={<ShieldAlert className="h-4 w-4" />}
          label={copy.inQueue}
          value={pendingReviewCount}
        />
        <QueueStat
          icon={<Clock className="h-4 w-4" />}
          label={copy.inProgress}
          value={inProgressCount}
        />
        <QueueStat
          icon={<Check className="h-4 w-4" />}
          label={copy.confirmedFactorsShort}
          value={confirmedFeedbackCount}
        />
      </div>

      {/* Summary stats */}
      {displayedItems.length > 0 && (
        <div className="grid grid-cols-3 gap-3">
          <div className="rounded-lg border bg-card p-3 text-center">
            <div className="flex items-center justify-center gap-1.5 text-red-600 dark:text-red-400">
              <AlertCircle className="h-4 w-4" />
              <span className="text-2xl font-bold">{highRiskCount}</span>
            </div>
            <p className="mt-1 text-xs text-muted-foreground">
              {copy.highRiskCount}
            </p>
          </div>
          <div className="rounded-lg border bg-card p-3 text-center">
            <div className="flex items-center justify-center gap-1.5 text-amber-600 dark:text-amber-400">
              <AlertTriangle className="h-4 w-4" />
              <span className="text-2xl font-bold">{mediumRiskCount}</span>
            </div>
            <p className="mt-1 text-xs text-muted-foreground">
              {copy.mediumRiskCount}
            </p>
          </div>
          <div className="rounded-lg border bg-card p-3 text-center">
            <div className="flex items-center justify-center gap-1.5 text-blue-600 dark:text-blue-400">
              <TrendingUp className="h-4 w-4" />
              <span className="text-2xl font-bold">{avgScore ?? "—"}</span>
            </div>
            <p className="mt-1 text-xs text-muted-foreground">
              {copy.averageScoreOnPage}
            </p>
          </div>
        </div>
      )}

      {/* Filters */}
      <div className="min-w-0 rounded-lg border bg-card/50 p-4">
        <div className="mb-3 flex flex-wrap items-center justify-between gap-3">
          <div>
            <p className="text-sm font-medium">{copy.investigationQueue}</p>
            <p className="text-xs text-muted-foreground">
              {copy.investigationQueueDescription}
            </p>
          </div>
          <Select
            value={activeQueueMode}
            onValueChange={(value) => applyQueueMode(value as QueueMode)}
          >
            <SelectTrigger className="h-9 w-full sm:w-[260px]">
              <SelectValue />
            </SelectTrigger>
            <SelectContent>
              {QUEUE_MODES.map((mode) => (
                <SelectItem key={mode.value} value={mode.value}>
                  {copy.queueModes[mode.value].label}
                </SelectItem>
              ))}
            </SelectContent>
          </Select>
        </div>
        <div className="mb-3 grid gap-2 md:grid-cols-4">
          {QUEUE_MODES.map((mode) => (
            <button
              key={mode.value}
              type="button"
              className={`rounded-lg border px-3 py-2 text-left transition-colors ${
                activeQueueMode === mode.value
                  ? "border-primary bg-primary/5"
                  : "bg-background hover:bg-muted/50"
              }`}
              onClick={() => applyQueueMode(mode.value)}
            >
              <div className="flex items-center gap-2 text-sm font-medium">
                {mode.value === "fresh" ? (
                  <Clock className="h-4 w-4 text-muted-foreground" />
                ) : mode.value === "amount" ? (
                  <TrendingUp className="h-4 w-4 text-muted-foreground" />
                ) : mode.value === "review" ? (
                  <Filter className="h-4 w-4 text-muted-foreground" />
                ) : (
                  <ArrowDownUp className="h-4 w-4 text-muted-foreground" />
                )}
                {copy.queueModes[mode.value].label}
              </div>
              <p className="mt-1 text-xs text-muted-foreground">
                {copy.queueModes[mode.value].description}
              </p>
            </button>
          ))}
        </div>
        <div className="grid grid-cols-[repeat(auto-fit,minmax(220px,1fr))] gap-3">
          {/* Region */}
          {accessibleRegions.length > 1 && (
            <div className="flex min-w-0 flex-col gap-1">
              <Label className="text-xs">{copy.region}</Label>
              <Select
                value={regionId ? String(regionId) : "all"}
                onValueChange={(v) =>
                  update({ regionId: v === "all" ? undefined : Number(v) })
                }
              >
                <SelectTrigger className={filterControlClassName}>
                  <SelectValue placeholder={copy.allRegions} />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value="all">{copy.allRegions}</SelectItem>
                  {accessibleRegions.map((r) => (
                    <SelectItem key={r} value={String(r)}>
                      {regionLabels[r] ?? String(r)}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
            </div>
          )}

          {/* Risk level */}
          <div className="flex min-w-0 flex-col gap-1">
            <Label className="text-xs">{copy.riskLevel}</Label>
            <Select
              value={riskLevel ?? "any"}
              onValueChange={(v) =>
                update({ riskLevel: v === "any" ? undefined : v })
              }
            >
              <SelectTrigger className={filterControlClassName}>
                <SelectValue placeholder={copy.any} />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value="any">{copy.any}</SelectItem>
                <SelectItem value="high">{copy.highRiskOption}</SelectItem>
                <SelectItem value="medium">{copy.mediumRiskOption}</SelectItem>
                <SelectItem value="low">{copy.lowRiskOption}</SelectItem>
              </SelectContent>
            </Select>
          </div>

          {/* Min score */}
          <div className="flex min-w-0 flex-col gap-1">
            <Label className="text-xs">{copy.minScore}</Label>
            <Input
              className={filterControlClassName}
              type="number"
              min="0"
              max="100"
              placeholder="0–100"
              value={minScore}
              onChange={(e) =>
                update({ minScore: e.target.value || undefined })
              }
            />
          </div>

          {/* Date from */}
          <div className="flex min-w-0 flex-col gap-1">
            <Label className="text-xs">{copy.updatedFrom}</Label>
            <DatePicker
              className={filterControlClassName}
              value={fromDate}
              onChange={(value) => update({ fromDate: value || undefined })}
            />
          </div>

          {/* Date to */}
          <div className="flex min-w-0 flex-col gap-1">
            <Label className="text-xs">{copy.updatedTo}</Label>
            <DatePicker
              className={filterControlClassName}
              value={toDate}
              onChange={(value) => update({ toDate: value || undefined })}
            />
          </div>

          {/* Customer BIN */}
          <div className="flex min-w-0 flex-col gap-1">
            <Label className="text-xs">{copy.customerBin}</Label>
            <Input
              className={filterControlClassName}
              placeholder={copy.enterBin}
              maxLength={12}
              value={customerBin}
              onChange={(e) =>
                update({ customerBin: e.target.value || undefined })
              }
            />
          </div>

          {/* Supplier BIN */}
          <div className="flex min-w-0 flex-col gap-1">
            <Label className="text-xs">{copy.supplierBin}</Label>
            <Input
              className={filterControlClassName}
              placeholder={copy.enterBin}
              maxLength={12}
              value={supplierBin}
              onChange={(e) =>
                update({ supplierBin: e.target.value || undefined })
              }
            />
          </div>

          {/* Contract status */}
          <div className="flex min-w-0 flex-col gap-1">
            <Label className="text-xs">{copy.contractStatus}</Label>
            <Select
              value={contractStatus || "all"}
              onValueChange={(v) =>
                update({ contractStatus: v === "all" ? undefined : v })
              }
            >
              <SelectTrigger className={filterControlClassName}>
                <SelectValue placeholder={copy.allStatuses} />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value="all">{copy.allStatuses}</SelectItem>
                {CONTRACT_STATUS_OPTIONS.map((o) => (
                  <SelectItem key={o.value} value={o.value}>
                    {copy.contractStatuses[o.value]}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
          </div>

          {/* Trade method */}
          {methodsData?.faktTradeMethods &&
            methodsData.faktTradeMethods.length > 0 && (
              <div className="flex min-w-0 flex-col gap-1">
                <Label className="text-xs">{copy.procurementType}</Label>
                <Select
                  value={faktTradeMethod ?? "all"}
                  onValueChange={(v) =>
                    update({ faktTradeMethod: v === "all" ? undefined : v })
                  }
                >
                  <SelectTrigger className={filterControlClassName}>
                    <SelectValue placeholder={copy.allTypes} />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectItem value="all">{copy.allTypes}</SelectItem>
                    {methodsData.faktTradeMethods.map((m) => (
                      <SelectItem key={m} value={m}>
                        {m}
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
              </div>
            )}

          {/* Page size */}
          <div className="flex min-w-0 flex-col gap-1">
            <Label className="text-xs">{copy.pageSize}</Label>
            <Select
              value={String(pageSize)}
              onValueChange={(v) => update({ pageSize: Number(v) })}
            >
              <SelectTrigger className={filterControlClassName}>
                <SelectValue />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value="25">25</SelectItem>
                <SelectItem value="50">50</SelectItem>
                <SelectItem value="100">100</SelectItem>
              </SelectContent>
            </Select>
          </div>
        </div>

        {/* Presets + actions */}
        <div className="mt-3 flex flex-wrap items-center gap-2">
          <span className="text-xs text-muted-foreground">{copy.quick}</span>
          <Button
            variant={highPresetActive ? "default" : "secondary"}
            size="sm"
            onClick={() => applyPreset("high")}
          >
            {copy.highRisk}
          </Button>
          <Button
            variant={score80PresetActive ? "default" : "secondary"}
            size="sm"
            onClick={() => applyPreset("score80")}
          >
            {copy.scoreAtLeast80}
          </Button>
          <Button
            variant={new24PresetActive ? "default" : "secondary"}
            size="sm"
            onClick={() => applyPreset("new24")}
          >
            {copy.last24Hours}
          </Button>

          <div className="ml-auto flex items-center gap-2">
            {hasActiveFilters && (
              <Button variant="ghost" size="sm" onClick={clearFilters}>
                {copy.reset}
              </Button>
            )}
            <Button
              variant="outline"
              size="icon"
              title={copied ? copy.copied : copy.copyFilterLink}
              onClick={copyLink}
            >
              {copied ? (
                <Check className="h-4 w-4 text-green-600" />
              ) : (
                <Link2 className="h-4 w-4" />
              )}
            </Button>
            {!isViewer && (
              <Button
                size="sm"
                variant="outline"
                disabled={exportMutation.isPending}
                onClick={() =>
                  exportMutation.mutate({
                    indicator: Indicator.SUSPICIOUS_CONTRACTS,
                    author: user?.username ?? "",
                  })
                }
              >
                {exportMutation.isPending ? (
                  <Loader2 className="mr-2 h-4 w-4 animate-spin" />
                ) : (
                  <Download className="mr-2 h-4 w-4" />
                )}
                {copy.requestExport}
              </Button>
            )}
          </div>
        </div>
      </div>

      {/* Table */}
      <Card className="min-w-0 overflow-hidden">
        <CardContent className="min-w-0 p-0">
          {isLoading ? (
            <div className="space-y-2 p-4">
              {Array.from({ length: 5 }).map((_, i) => (
                <Skeleton key={i} className="h-12 w-full" />
              ))}
            </div>
          ) : !displayedItems.length ? (
            <div className="py-16 text-center text-sm text-muted-foreground">
              {copy.noContracts}
            </div>
          ) : (
            <div className="max-w-full min-w-0 overflow-x-auto">
              <Table className="min-w-[1180px]">
                <TableHeader>
                  <TableRow>
                    <TableHead className="min-w-[180px]">
                      {copy.contractNumber}
                    </TableHead>
                    <TableHead className="min-w-[200px]">
                      {copy.customer}
                    </TableHead>
                    <TableHead className="min-w-[200px]">
                      {copy.supplier}
                    </TableHead>
                    <TableHead className="min-w-[140px]">
                      <button
                        className="flex items-center gap-1 font-medium transition-colors hover:text-foreground"
                        onClick={() => toggleSort("contractSum")}
                      >
                        {copy.sum}{" "}
                        <span className="text-muted-foreground">
                          {sortIcon("contractSum")}
                        </span>
                      </button>
                    </TableHead>
                    <TableHead className="min-w-[120px]">
                      <button
                        className="flex items-center gap-1 font-medium transition-colors hover:text-foreground"
                        onClick={() => toggleSort("score")}
                      >
                        {copy.score}{" "}
                        <span className="text-muted-foreground">
                          {sortIcon("score")}
                        </span>
                      </button>
                    </TableHead>
                    <TableHead className="min-w-[130px]">
                      {copy.status}
                    </TableHead>
                    {!isViewer && <TableHead className="w-14" />}
                    <TableHead className="min-w-[220px]">
                      {copy.mainRisks}
                    </TableHead>
                    <TableHead className="min-w-[120px]">
                      <button
                        className="flex items-center gap-1 font-medium transition-colors hover:text-foreground"
                        onClick={() => toggleSort("lastUpdateDate")}
                      >
                        {copy.updated}{" "}
                        <span className="text-muted-foreground">
                          {sortIcon("lastUpdateDate")}
                        </span>
                      </button>
                    </TableHead>
                  </TableRow>
                </TableHeader>
                <TableBody>
                  {displayedItems.map((contract) => {
                    const isSelected = contract.contractId === selectedId;
                    const activeFactors = getActiveFactors(contract);
                    const topFactor = activeFactors[0];
                    const riskInfo = getRiskInfo(contract.riskLevel, copy);
                    const localizedCustomerName = customerName(
                      contract,
                      locale,
                    );
                    const localizedSupplierName = supplierName(
                      contract,
                      locale,
                    );
                    return (
                      <TableRow
                        key={String(contract.contractId)}
                        className={`cursor-pointer ${isSelected ? "bg-muted/50" : ""}`}
                        onClick={() =>
                          setSelectedId(isSelected ? null : contract.contractId)
                        }
                      >
                        {/* Contract number */}
                        <TableCell>
                          <a
                            href={createContractURL(contract.contractId)}
                            target="_blank"
                            rel="noopener noreferrer"
                            className="flex items-center gap-1 font-mono text-xs text-primary underline-offset-4 hover:underline"
                            onClick={(e) => e.stopPropagation()}
                          >
                            <span
                              className="max-w-[160px] truncate"
                              title={
                                contract.contractNumber ||
                                String(contract.contractId)
                              }
                            >
                              {contract.contractNumber ||
                                String(contract.contractId)}
                            </span>
                            <ExternalLink className="h-3 w-3 shrink-0 opacity-60" />
                          </a>
                        </TableCell>

                        {/* Customer */}
                        <TableCell>
                          {contract.customerBin ? (
                            <Link
                              to="/indicators/company-search"
                              search={{ bin: contract.customerBin }}
                              className="block max-w-[200px] truncate text-sm text-primary underline-offset-4 hover:underline"
                              title={
                                localizedCustomerName || contract.customerBin
                              }
                              onClick={(e) => e.stopPropagation()}
                            >
                              {localizedCustomerName
                                ? `${localizedCustomerName} (${contract.customerBin})`
                                : contract.customerBin}
                            </Link>
                          ) : (
                            <span className="text-sm text-muted-foreground">
                              —
                            </span>
                          )}
                        </TableCell>

                        {/* Supplier */}
                        <TableCell>
                          {contract.supplierBin ? (
                            <Link
                              to="/indicators/company-search"
                              search={{ bin: contract.supplierBin }}
                              className="block max-w-[200px] truncate text-sm text-primary underline-offset-4 hover:underline"
                              title={
                                localizedSupplierName || contract.supplierBin
                              }
                              onClick={(e) => e.stopPropagation()}
                            >
                              {localizedSupplierName
                                ? `${localizedSupplierName} (${contract.supplierBin})`
                                : contract.supplierBin}
                            </Link>
                          ) : (
                            <span className="text-sm text-muted-foreground">
                              —
                            </span>
                          )}
                        </TableCell>

                        {/* Sum */}
                        <TableCell className="text-sm font-medium whitespace-nowrap">
                          {contract.contractSum
                            ? formatCurrency(contract.contractSum)
                            : "—"}
                        </TableCell>

                        {/* Score */}
                        <TableCell>
                          <div className="flex items-center gap-1.5">
                            <span
                              className={`rounded px-1.5 py-0.5 text-xs font-semibold ${riskBadgeClass(contract.score)}`}
                            >
                              {contract.score}
                            </span>
                            <span className="hidden text-xs text-muted-foreground md:block">
                              {riskInfo.label}
                            </span>
                          </div>
                        </TableCell>

                        <TableCell>
                          <StatusBadge
                            status={contract.contractVerdict}
                            reason={contract.verdictComment}
                            assignedToName={contract.verdictUpdatedByName}
                          />
                        </TableCell>

                        {!isViewer && (
                          <TableCell className="whitespace-nowrap">
                            <StatusActions
                              currentStatus={contract.contractVerdict}
                              onStatusChange={(status) =>
                                handleStatusChange(contract, status)
                              }
                              disabled={setVerdictMutation.isPending}
                            />
                          </TableCell>
                        )}

                        {/* Top reasons */}
                        <TableCell>
                          {contract.topReasons.length === 0 && !topFactor ? (
                            <span className="text-sm text-muted-foreground">
                              —
                            </span>
                          ) : (
                            <div className="space-y-1.5">
                              {topFactor ? (
                                <div className="flex items-center gap-2 text-xs">
                                  <span className="rounded bg-muted px-1.5 py-0.5 font-medium">
                                    {getFactorLabel(topFactor.factor, copy)}
                                  </span>
                                  <span className="text-muted-foreground">
                                    {formatContribution(topFactor.contribution)}
                                  </span>
                                </div>
                              ) : null}
                              {contract.topReasons.length > 0 ? (
                                <TooltipProvider>
                                  <Tooltip>
                                    <TooltipTrigger asChild>
                                      <div className="flex cursor-default items-center gap-1 text-sm">
                                        <span className="max-w-[180px] truncate">
                                          {contract.topReasons[0]}
                                        </span>
                                        {contract.topReasons.length > 1 ? (
                                          <span className="shrink-0 text-xs text-muted-foreground">
                                            +{contract.topReasons.length - 1}
                                          </span>
                                        ) : null}
                                      </div>
                                    </TooltipTrigger>
                                    <TooltipContent className="max-w-xs">
                                      <ul className="space-y-1">
                                        {contract.topReasons.map((r, i) => (
                                          <li key={i} className="text-xs">
                                            {r}
                                          </li>
                                        ))}
                                      </ul>
                                    </TooltipContent>
                                  </Tooltip>
                                </TooltipProvider>
                              ) : null}
                            </div>
                          )}
                        </TableCell>

                        {/* Updated */}
                        <TableCell className="text-xs whitespace-nowrap text-muted-foreground">
                          {formatRelativeTime(
                            timestampToDate(contract.lastUpdateDate),
                          )}
                        </TableCell>
                      </TableRow>
                    );
                  })}
                </TableBody>
              </Table>
            </div>
          )}
        </CardContent>
      </Card>

      {/* Pagination */}
      <div className="flex items-center justify-between">
        <p className="text-xs text-muted-foreground">
          {copy.pagination(
            formattedTotal,
            displayedItems.length,
            page,
            totalPages,
          )}
        </p>
        <div className="flex gap-1">
          <Button
            variant="outline"
            size="sm"
            onClick={() => update({ page: Math.max(1, page - 1) }, false)}
            disabled={page <= 1}
          >
            <ChevronLeft className="h-4 w-4" />
          </Button>
          <Button
            variant="outline"
            size="sm"
            onClick={() =>
              update({ page: Math.min(totalPages, page + 1) }, false)
            }
            disabled={page >= totalPages}
          >
            <ChevronRight className="h-4 w-4" />
          </Button>
        </div>
      </div>

      {/* Detail drawer */}
      <Sheet
        open={!!selectedId}
        onOpenChange={(open) => !open && setSelectedId(null)}
      >
        <SheetContent className="w-full overflow-y-auto sm:max-w-lg">
          <SheetHeader>
            <SheetTitle>{copy.contractDetails}</SheetTitle>
          </SheetHeader>
          {selectedContract && (
            <div className="mt-4 space-y-5">
              <ScoreExplanation contract={selectedContract} copy={copy} />

              {/* Basic info */}
              <div className="grid grid-cols-2 gap-3">
                <InfoItem
                  label={copy.contractNumber}
                  value={
                    <a
                      href={createContractURL(selectedContract.contractId)}
                      target="_blank"
                      rel="noopener noreferrer"
                      className="flex items-center gap-1 font-mono text-xs text-primary underline-offset-4 hover:underline"
                    >
                      {selectedContract.contractNumber ||
                        String(selectedContract.contractId)}
                      <ExternalLink className="h-3 w-3" />
                    </a>
                  }
                />
                <InfoItem
                  label={copy.riskScore}
                  value={
                    <span
                      className={`rounded px-1.5 py-0.5 text-xs font-semibold ${riskBadgeClass(selectedContract.score)}`}
                    >
                      {selectedContract.score} —{" "}
                      {getRiskInfo(selectedContract.riskLevel, copy).label}
                    </span>
                  }
                />
                <InfoItem
                  label={copy.customer}
                  value={
                    selectedContract.customerBin ? (
                      <Link
                        to="/indicators/company-search"
                        search={{ bin: selectedContract.customerBin }}
                        className="text-sm text-primary underline-offset-4 hover:underline"
                      >
                        {customerName(selectedContract, locale)
                          ? `${customerName(selectedContract, locale)} (${selectedContract.customerBin})`
                          : selectedContract.customerBin}
                      </Link>
                    ) : (
                      "—"
                    )
                  }
                />
                <InfoItem
                  label={copy.supplier}
                  value={
                    selectedContract.supplierBin ? (
                      <Link
                        to="/indicators/company-search"
                        search={{ bin: selectedContract.supplierBin }}
                        className="text-sm text-primary underline-offset-4 hover:underline"
                      >
                        {supplierName(selectedContract, locale)
                          ? `${supplierName(selectedContract, locale)} (${selectedContract.supplierBin})`
                          : selectedContract.supplierBin}
                      </Link>
                    ) : (
                      "—"
                    )
                  }
                />
                <InfoItem
                  label={copy.contractSum}
                  value={
                    selectedContract.contractSum
                      ? formatCurrency(selectedContract.contractSum)
                      : "—"
                  }
                />
                <InfoItem
                  label={copy.updated}
                  value={formatRelativeTime(
                    timestampToDate(selectedContract.lastUpdateDate),
                  )}
                />
              </div>

              {selectedContract.participants.length > 0 && (
                <div className="rounded-lg border bg-card px-4 py-3">
                  <div className="mb-2 flex items-center gap-2 text-sm font-medium">
                    <Users className="h-4 w-4 text-muted-foreground" />
                    {copy.procurementParticipants}
                  </div>
                  <div className="space-y-2">
                    {selectedContract.participants.map((participant) => (
                      <div
                        key={`${participant.supplierBin}-${String(
                          participant.supplierPid,
                        )}`}
                        className="flex min-w-0 items-center justify-between gap-3 rounded-md bg-muted/50 px-3 py-2"
                      >
                        <div className="min-w-0">
                          <p className="truncate text-sm font-medium">
                            {participantSupplierName(participant, locale) ||
                              participant.supplierBin}
                          </p>
                          <p className="text-xs text-muted-foreground">
                            {participant.supplierBin}
                          </p>
                        </div>
                        <Link
                          to="/indicators/company-search"
                          search={{ bin: participant.supplierBin }}
                          className="shrink-0 text-xs text-primary underline-offset-4 hover:underline"
                        >
                          {copy.check}
                        </Link>
                      </div>
                    ))}
                  </div>
                </div>
              )}

              <div className="rounded-lg border bg-card px-4 py-3">
                <div className="flex flex-wrap items-start justify-between gap-3">
                  <div className="space-y-2">
                    <div className="flex flex-wrap items-center gap-2">
                      <span className="text-sm text-muted-foreground">
                        {copy.status}
                      </span>
                      <StatusBadge
                        status={selectedContract.contractVerdict}
                        reason={selectedContract.verdictComment}
                        assignedToName={selectedContract.verdictUpdatedByName}
                      />
                    </div>
                    {selectedContract.verdictUpdatedAt ? (
                      <p className="text-xs text-muted-foreground">
                        {copy.lastChange(
                          selectedContract.verdictUpdatedByName || copy.analyst,
                          formatTimestamp(selectedContract.verdictUpdatedAt),
                        )}
                      </p>
                    ) : (
                      <p className="text-xs text-muted-foreground">
                        {copy.statusNeverChanged}
                      </p>
                    )}
                    {selectedContract.verdictComment ? (
                      <p className="text-sm text-muted-foreground">
                        {selectedContract.verdictComment}
                      </p>
                    ) : null}
                  </div>
                  {!isViewer && (
                    <StatusActions
                      currentStatus={selectedContract.contractVerdict}
                      onStatusChange={(status) =>
                        handleStatusChange(selectedContract, status)
                      }
                      disabled={setVerdictMutation.isPending}
                    />
                  )}
                </div>
              </div>

              {/* Factor breakdowns */}
              {selectedContract.factorBreakdowns.length > 0 && (
                <div>
                  <h4 className="mb-2 text-sm font-medium">
                    {copy.riskFactorBreakdown}
                  </h4>
                  <div className="space-y-2">
                    {[...selectedContract.factorBreakdowns]
                      .sort((a, b) => b.contribution - a.contribution)
                      .map((f, i) => {
                        const currentFeedback =
                          selectedContract.indicatorFeedback.find(
                            (item) => item.indicatorId === f.factor,
                          );

                        return (
                          <div
                            key={i}
                            className="space-y-1 rounded-lg border px-3 py-2"
                          >
                            <div className="flex items-start justify-between gap-2">
                              <div className="space-y-1">
                                <span className="text-sm font-medium">
                                  {getFactorLabel(f.factor, copy)}
                                </span>
                                <div className="flex flex-wrap gap-1">
                                  <span className="rounded bg-muted px-1.5 py-0.5 text-[11px] text-muted-foreground">
                                    {copy.precision(
                                      formatPrecision(f.precision),
                                    )}
                                  </span>
                                  {currentFeedback ? (
                                    <span className="rounded bg-muted px-1.5 py-0.5 text-[11px] text-muted-foreground">
                                      {
                                        copy.indicatorVerdicts[
                                          currentFeedback.verdict
                                        ]
                                      }
                                    </span>
                                  ) : null}
                                </div>
                              </div>
                              <span className="shrink-0 text-xs text-muted-foreground">
                                {copy.contribution(
                                  formatContribution(f.contribution),
                                )}
                              </span>
                            </div>
                            <div className="h-1.5 overflow-hidden rounded-full bg-muted">
                              <div
                                className="h-full rounded-full bg-primary"
                                style={{
                                  width: `${Math.min(100, Math.max(4, f.contribution))}%`,
                                }}
                              />
                            </div>
                            <div className="flex items-center gap-3 text-xs text-muted-foreground">
                              <span>{copy.value(f.value)}</span>
                              <span>
                                {copy.weight(`${(f.weight * 100).toFixed(0)}%`)}
                              </span>
                            </div>
                          </div>
                        );
                      })}
                  </div>
                </div>
              )}

              {/* All top reasons */}
              {selectedContract.topReasons.length > 0 && (
                <div>
                  <h4 className="mb-2 text-sm font-medium">{copy.mainRisks}</h4>
                  <ul className="space-y-1">
                    {selectedContract.topReasons.map((r, i) => (
                      <li
                        key={i}
                        className="flex items-start gap-2 text-sm text-muted-foreground"
                      >
                        <span className="mt-1 h-1.5 w-1.5 shrink-0 rounded-full bg-amber-500" />
                        {r}
                      </li>
                    ))}
                  </ul>
                </div>
              )}

              {selectedContract.verdictHistory.length > 0 && (
                <div>
                  <h4 className="mb-2 text-sm font-medium">
                    {copy.statusHistory}
                  </h4>
                  <div className="space-y-2">
                    {selectedContract.verdictHistory.map((entry, index) => (
                      <div
                        key={`${String(entry.createdBy)}-${index}`}
                        className="rounded-lg border px-3 py-2"
                      >
                        <div className="flex flex-wrap items-center justify-between gap-2">
                          <div className="flex items-center gap-2">
                            <StatusBadge status={entry.verdict} />
                            <span className="text-xs text-muted-foreground">
                              {entry.createdByName || copy.analyst}
                            </span>
                          </div>
                          <span className="text-xs text-muted-foreground">
                            {formatTimestamp(entry.createdAt)}
                          </span>
                        </div>
                        {entry.comment ? (
                          <p className="mt-2 text-sm text-muted-foreground">
                            {entry.comment}
                          </p>
                        ) : null}
                      </div>
                    ))}
                  </div>
                </div>
              )}

              {/* Score history */}
              {historyData?.items && historyData.items.length > 0 && (
                <div>
                  <h4 className="mb-2 text-sm font-medium">
                    {copy.scoreHistory}
                  </h4>
                  <div className="space-y-1.5">
                    {groupScoreHistory(historyData.items).map((group, i) => {
                      const riskInfo = getRiskInfo(group.riskLevel, copy);
                      return (
                        <div
                          key={i}
                          className="flex items-center justify-between rounded-lg border px-3 py-2"
                        >
                          <span className="font-mono text-sm font-semibold">
                            {group.score}
                          </span>
                          <span
                            className={`rounded px-1.5 py-0.5 text-xs font-medium ${riskInfo.class}`}
                          >
                            {riskInfo.label}
                          </span>
                          <span className="text-xs text-muted-foreground">
                            {group.from === group.to
                              ? group.from
                              : `${group.to} — ${group.from}`}
                          </span>
                        </div>
                      );
                    })}
                  </div>
                </div>
              )}
            </div>
          )}
        </SheetContent>
      </Sheet>

      <Dialog
        open={!!verdictDialog}
        onOpenChange={(open) => {
          if (!open) {
            setVerdictDialog(null);
            setVerdictComment("");
            setIndicatorSelection({});
          }
        }}
      >
        <DialogContent className="max-w-xl">
          <DialogHeader>
            <DialogTitle>
              {verdictDialog?.verdict === ContractVerdict.DONE
                ? copy.markDone
                : copy.markCancelled}
            </DialogTitle>
            <DialogDescription>
              {verdictDialog?.contract.contractNumber ||
                (verdictDialog
                  ? String(verdictDialog.contract.contractId)
                  : "")}
            </DialogDescription>
          </DialogHeader>

          <div className="space-y-4">
            <div className="space-y-2">
              <Label>{copy.indicatorsQuestion}</Label>
              {verdictFactors.length === 0 ? (
                <div className="rounded-lg border border-dashed px-3 py-4 text-sm text-muted-foreground">
                  {copy.noActiveFactors}
                </div>
              ) : (
                <div className="space-y-2 rounded-lg border px-3 py-3">
                  {verdictFactors.map((factor) => (
                    <label
                      key={factor.factor}
                      className="flex items-start gap-3 rounded-md px-2 py-1.5 hover:bg-muted/50"
                    >
                      <Checkbox
                        checked={indicatorSelection[factor.factor] ?? false}
                        onCheckedChange={(checked) =>
                          setIndicatorSelection((prev) => ({
                            ...prev,
                            [factor.factor]: checked === true,
                          }))
                        }
                      />
                      <div className="space-y-1">
                        <div className="text-sm font-medium">
                          {getFactorLabel(factor.factor, copy)}
                        </div>
                        <div className="flex flex-wrap gap-2 text-xs text-muted-foreground">
                          <span>
                            {copy.contributionShort(
                              formatContribution(factor.contribution),
                            )}
                          </span>
                          <span>
                            {copy.precision(formatPrecision(factor.precision))}
                          </span>
                        </div>
                      </div>
                    </label>
                  ))}
                </div>
              )}
            </div>

            <div className="space-y-2">
              <Label htmlFor="verdict-comment">{copy.comment}</Label>
              <Textarea
                id="verdict-comment"
                value={verdictComment}
                onChange={(event) => setVerdictComment(event.target.value)}
                placeholder={copy.commentPlaceholder}
                rows={4}
              />
            </div>
          </div>

          <DialogFooter>
            <Button
              variant="outline"
              onClick={() => {
                setVerdictDialog(null);
                setVerdictComment("");
                setIndicatorSelection({});
              }}
            >
              {copy.cancel}
            </Button>
            <Button
              onClick={() => void submitVerdict()}
              disabled={setVerdictMutation.isPending}
            >
              {setVerdictMutation.isPending
                ? copy.saving
                : verdictDialog?.verdict === ContractVerdict.DONE
                  ? copy.saveDone
                  : copy.saveCancelled}
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </div>
  );
}

function groupScoreHistory(
  items: Array<{ score: number; riskLevel: string; calculatedAt?: unknown }>,
) {
  const groups: Array<{
    score: number;
    riskLevel: string;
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
      last.riskLevel === item.riskLevel
    ) {
      last.to = dateStr;
    } else {
      groups.push({
        score: item.score,
        riskLevel: item.riskLevel,
        from: dateStr,
        to: dateStr,
      });
    }
  }

  return groups;
}

function QueueStat({
  icon,
  label,
  value,
}: {
  icon: React.ReactNode;
  label: string;
  value: number;
}) {
  return (
    <div className="flex items-center gap-3 rounded-md border bg-background/70 px-3 py-2">
      <div className="text-muted-foreground">{icon}</div>
      <div>
        <p className="text-sm font-semibold">{value}</p>
        <p className="text-xs text-muted-foreground">{label}</p>
      </div>
    </div>
  );
}

function ScoreExplanation({
  contract,
  copy,
}: {
  contract: SuspiciousContract;
  copy: SuspiciousContractsCopy;
}) {
  const riskInfo = getRiskInfo(contract.riskLevel, copy);
  const activeFactors = getActiveFactors(contract);
  const topFactors = activeFactors.slice(0, 3);
  const confirmedFactors = contract.indicatorFeedback.filter(
    (item) => item.verdict === IndicatorVerdict.CONFIRMED,
  ).length;

  return (
    <div className="rounded-lg border bg-card px-4 py-3">
      <div className="flex flex-wrap items-start justify-between gap-3">
        <div>
          <p className="text-sm font-medium">{copy.riskEvaluation}</p>
          <p className="text-xs text-muted-foreground">
            {topFactors.length
              ? copy.scoreByActiveFactors
              : copy.scoreNoActiveFactors}
          </p>
        </div>
        <span
          className={`rounded px-2 py-1 text-sm font-semibold ${riskInfo.class}`}
        >
          {contract.score} · {riskInfo.label}
        </span>
      </div>

      <div className="mt-3 h-2 overflow-hidden rounded-full bg-muted">
        <div
          className="h-full rounded-full bg-primary"
          style={{ width: `${Math.min(100, Math.max(0, contract.score))}%` }}
        />
      </div>

      <div className="mt-3 grid gap-2 sm:grid-cols-3">
        <ScoreMetric label={copy.activeFactors} value={activeFactors.length} />
        <ScoreMetric label={copy.confirmed} value={confirmedFactors} />
        <ScoreMetric
          label={copy.participants}
          value={contract.participants.length}
        />
      </div>

      {topFactors.length > 0 && (
        <div className="mt-3 space-y-2">
          {topFactors.map((factor) => (
            <div key={factor.factor} className="space-y-1.5">
              <div className="flex items-center justify-between gap-3 text-xs">
                <span className="font-medium">
                  {getFactorLabel(factor.factor, copy)}
                </span>
                <span className="text-muted-foreground">
                  {formatContribution(factor.contribution)} ·{" "}
                  {copy.precisionInline(formatPrecision(factor.precision))}
                </span>
              </div>
              <div className="h-1.5 overflow-hidden rounded-full bg-muted">
                <div
                  className="h-full rounded-full bg-primary"
                  style={{
                    width: `${Math.min(100, Math.max(4, factor.contribution))}%`,
                  }}
                />
              </div>
            </div>
          ))}
        </div>
      )}
    </div>
  );
}

function ScoreMetric({ label, value }: { label: string; value: number }) {
  return (
    <div className="rounded-md bg-muted/50 px-3 py-2">
      <p className="text-sm font-semibold">{value}</p>
      <p className="text-xs text-muted-foreground">{label}</p>
    </div>
  );
}

function InfoItem({ label, value }: { label: string; value: React.ReactNode }) {
  return (
    <div className="space-y-1">
      <p className="text-xs text-muted-foreground">{label}</p>
      <div className="text-sm font-medium">{value ?? "—"}</div>
    </div>
  );
}
