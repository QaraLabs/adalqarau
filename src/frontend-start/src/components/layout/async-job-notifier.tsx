import { useNavigate } from "@tanstack/react-router";
import { useEffect, useRef } from "react";
import { useAuth } from "@/lib/auth-context";
import { notifyReady } from "@/lib/notifications";
import type { MyCompanyReport } from "@/shared/api/company-indicators";
import { useListMyCompanyReports } from "@/shared/api/company-indicators";
import {
  Indicator,
  useUnloadList,
} from "@/shared/api/unloads";

const READY_STATUSES = new Set([3]);
const PENDING_STATUSES = new Set([1, 2]);

const UNLOAD_LABELS: Record<Indicator, string> = {
  [Indicator.UNSPECIFIED]: "выгрузка",
  [Indicator.CONTRACT_SUM_INCREASE]: "выгрузка по увеличению суммы договора",
  [Indicator.PARTNERSHIP_INTENSITY]: "выгрузка по интенсивности партнерства",
  [Indicator.ACCELERATED_PAYMENTS]: "выгрузка по ускоренным оплатам",
  [Indicator.ALL]: "выгрузка по всем индикаторам",
  [Indicator.SUPER_DUMPING]: "выгрузка по сверхдемпингу",
  [Indicator.MINIMAL_DUMPING]: "выгрузка по минимальному демпингу",
  [Indicator.JOINT_BIDDERS]: "выгрузка по совместным участникам",
  [Indicator.ANOMALOUS_PRICES]: "выгрузка по аномальным ценам",
  [Indicator.CONTRACT_FRAGMENTATION]: "выгрузка по фрагментации договора",
  [Indicator.SUSPICIOUS_CONTRACTS]: "выгрузка по подозрительным договорам",
};

function getReportLabel(report: MyCompanyReport) {
  return report.companyName?.trim() || report.bin || "отчет по компании";
}

export function AsyncJobNotifier() {
  const navigate = useNavigate();
  const { user, isAuthenticated } = useAuth();
  const previousUnloadStatuses = useRef<Map<string, number>>(new Map());
  const previousReportUrls = useRef<Map<string, string>>(new Map());

  const { data: unloadData } = useUnloadList(user?.username ?? "");
  const unloads = unloadData?.unloads ?? [];
  const pendingUnloads = unloads.some((unload) =>
    PENDING_STATUSES.has(unload.status),
  );

  const { data: pollingUnloadData } = useUnloadList(
    user?.username ?? "",
    pendingUnloads ? 5_000 : false,
  );
  const polledUnloads = pollingUnloadData?.unloads ?? unloads;

  const { data: reportsData } = useListMyCompanyReports(
    false,
    isAuthenticated,
  );
  const reports = reportsData?.reports ?? [];
  const generatingReports = reports.some((report) => !report.url);

  const { data: pollingReportsData } = useListMyCompanyReports(
    generatingReports ? 5_000 : false,
    isAuthenticated,
  );
  const polledReports = pollingReportsData?.reports ?? reports;

  useEffect(() => {
    if (!isAuthenticated) {
      previousUnloadStatuses.current = new Map();
      return;
    }

    if (!polledUnloads.length && previousUnloadStatuses.current.size === 0) {
      return;
    }

    const nextStatuses = new Map<string, number>();

    for (const unload of polledUnloads) {
      const unloadId = String(unload.unloadId);
      const previousStatus = previousUnloadStatuses.current.get(unloadId);
      nextStatuses.set(unloadId, unload.status);

      if (
        previousStatus !== undefined &&
        PENDING_STATUSES.has(previousStatus) &&
        READY_STATUSES.has(unload.status)
      ) {
        notifyReady({
          title: "Выгрузка готова",
          description: `${UNLOAD_LABELS[unload.indicator] ?? "Выгрузка"} доступна в разделе «Выгрузки».`,
          actionLabel: "Перейти",
          onAction: () => void navigate({ to: "/unloads" }),
        });
      }
    }

    previousUnloadStatuses.current = nextStatuses;
  }, [isAuthenticated, navigate, polledUnloads]);

  useEffect(() => {
    if (!isAuthenticated) {
      previousReportUrls.current = new Map();
      return;
    }

    if (!polledReports.length && previousReportUrls.current.size === 0) {
      return;
    }

    const nextUrls = new Map<string, string>();

    for (const report of polledReports) {
      const reportId = String(report.id);
      const previousUrl = previousReportUrls.current.get(reportId);
      const currentUrl = report.url?.trim() ?? "";
      nextUrls.set(reportId, currentUrl);

      if (
        previousReportUrls.current.has(reportId) &&
        !previousUrl &&
        currentUrl
      ) {
        notifyReady({
          title: "Отчет готов",
          description: `${getReportLabel(report)} доступен для скачивания.`,
          actionLabel: "Открыть",
          onAction: () =>
            window.open(currentUrl, "_blank", "noopener,noreferrer"),
        });
      }
    }

    previousReportUrls.current = nextUrls;
  }, [isAuthenticated, polledReports]);

  return null;
}
