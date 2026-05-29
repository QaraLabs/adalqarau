import { useNavigate } from "@tanstack/react-router";
import { useEffect, useRef } from "react";
import { useAuth } from "@/lib/auth-context";
import { t, useLocale } from "@/lib/i18n";
import { notifyReady } from "@/lib/notifications";
import type { MyCompanyReport } from "@/shared/api/company-indicators";
import { useListMyCompanyReports } from "@/shared/api/company-indicators";
import { Indicator, useUnloadList } from "@/shared/api/unloads";

const READY_STATUSES = new Set([3]);
const PENDING_STATUSES = new Set([1, 2]);

const UNLOAD_LABELS: Record<Indicator, string> = {
  [Indicator.UNSPECIFIED]: "notification.unloadDefault",
  [Indicator.CONTRACT_SUM_INCREASE]: "notification.unload.contractSumIncrease",
  [Indicator.PARTNERSHIP_INTENSITY]: "notification.unload.partnershipIntensity",
  [Indicator.ACCELERATED_PAYMENTS]: "notification.unload.acceleratedPayments",
  [Indicator.ALL]: "notification.unload.all",
  [Indicator.SUPER_DUMPING]: "notification.unload.superDumping",
  [Indicator.MINIMAL_DUMPING]: "notification.unload.minimalDumping",
  [Indicator.JOINT_BIDDERS]: "notification.unload.jointBidders",
  [Indicator.ANOMALOUS_PRICES]: "notification.unload.anomalousPrices",
  [Indicator.CONTRACT_FRAGMENTATION]:
    "notification.unload.contractFragmentation",
  [Indicator.SUSPICIOUS_CONTRACTS]: "notification.unload.suspiciousContracts",
};

function getReportLabel(report: MyCompanyReport) {
  return (
    report.companyName?.trim() ||
    report.bin ||
    t("notification.companyReportDefault")
  );
}

export function AsyncJobNotifier() {
  const navigate = useNavigate();
  const { user, isAuthenticated } = useAuth();
  const { locale } = useLocale();
  const previousUnloadStatuses = useRef<Map<string, number>>(new Map());
  const previousReportUrls = useRef<Map<string, string>>(new Map());

  const { data: unloadData } = useUnloadList(
    user?.username ?? "",
    true,
    isAuthenticated,
  );
  const polledUnloads = unloadData?.unloads;

  const { data: reportsData } = useListMyCompanyReports(true, isAuthenticated);
  const polledReports = reportsData?.reports;

  useEffect(() => {
    if (!isAuthenticated) {
      previousUnloadStatuses.current = new Map();
      return;
    }

    const unloads = polledUnloads ?? [];

    if (!unloads.length && previousUnloadStatuses.current.size === 0) {
      return;
    }

    const nextStatuses = new Map<string, number>();

    for (const unload of unloads) {
      const unloadId = String(unload.unloadId);
      const previousStatus = previousUnloadStatuses.current.get(unloadId);
      nextStatuses.set(unloadId, unload.status);

      if (
        previousStatus !== undefined &&
        PENDING_STATUSES.has(previousStatus) &&
        READY_STATUSES.has(unload.status)
      ) {
        notifyReady({
          title: t("notification.unloadReady"),
          description: t("notification.unloadDescription", {
            label: t(
              (UNLOAD_LABELS[unload.indicator] ??
                "notification.unloadDefault") as Parameters<typeof t>[0],
            ),
          }),
          actionLabel: t("notification.goTo"),
          onAction: () => void navigate({ to: "/unloads" }),
        });
      }
    }

    previousUnloadStatuses.current = nextStatuses;
  }, [isAuthenticated, locale, navigate, polledUnloads]);

  useEffect(() => {
    if (!isAuthenticated) {
      previousReportUrls.current = new Map();
      return;
    }

    const reports = polledReports ?? [];

    if (!reports.length && previousReportUrls.current.size === 0) {
      return;
    }

    const nextUrls = new Map<string, string>();

    for (const report of reports) {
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
          title: t("notification.reportReady"),
          description: t("notification.reportDescription", {
            label: getReportLabel(report),
          }),
          actionLabel: t("notification.open"),
          onAction: () =>
            window.open(currentUrl, "_blank", "noopener,noreferrer"),
        });
      }
    }

    previousReportUrls.current = nextUrls;
  }, [isAuthenticated, locale, polledReports]);

  return null;
}
