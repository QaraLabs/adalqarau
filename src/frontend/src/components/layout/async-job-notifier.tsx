import { useNavigate } from "@tanstack/react-router";
import { useEffect, useRef } from "react";
import type { MyCompanyReport } from "@/lib/api/company-indicators";
import { useListMyCompanyReports } from "@/lib/api/company-indicators";
import { Indicator, useUnloadList } from "@/lib/api/unloads";
import { useAuth } from "@/lib/auth-context";
import { notifyReady } from "@/lib/notifications";
import { PRODUCT_INDICATOR_BY_UNLOAD } from "@/lib/product-catalog";
import { m } from "@/paraglide/messages.js";
import { getLocale } from "@/paraglide/runtime.js";

const READY_STATUSES = new Set([3]);
const PENDING_STATUSES = new Set([1, 2]);

const SPECIAL_UNLOAD_LABELS: Partial<Record<Indicator, () => string>> = {
  [Indicator.UNSPECIFIED]: m.notification_unload_default,
  [Indicator.ALL]: m.notification_unload_all,
  [Indicator.SUSPICIOUS_CONTRACTS]: m.notification_unload_suspicious_contracts,
};

function getUnloadLabel(indicator: Indicator) {
  return (
    SPECIAL_UNLOAD_LABELS[indicator] ??
    PRODUCT_INDICATOR_BY_UNLOAD.get(indicator)?.notificationMessage ??
    m.notification_unload_default
  )();
}

function getReportLabel(report: MyCompanyReport) {
  return (
    report.companyName?.trim() ||
    report.bin ||
    m.notification_company_report_default()
  );
}

export function AsyncJobNotifier() {
  const navigate = useNavigate();
  const { user, isAuthenticated, isParticipantOnly } = useAuth();
  const canPollJobs = isAuthenticated && !isParticipantOnly;
  const locale = getLocale();
  const previousUnloadStatuses = useRef<Map<string, number>>(new Map());
  const previousReportUrls = useRef<Map<string, string>>(new Map());

  const { data: unloadData } = useUnloadList(
    user?.username ?? "",
    true,
    canPollJobs,
  );
  const polledUnloads = unloadData?.unloads;

  const { data: reportsData } = useListMyCompanyReports(true, canPollJobs);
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
          title: m.notification_unload_ready(),
          description: m.notification_unload_description({
            label: getUnloadLabel(unload.indicator),
          }),
          actionLabel: m.notification_go_to(),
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
          title: m.notification_report_ready(),
          description: m.notification_report_description({
            label: getReportLabel(report),
          }),
          actionLabel: m.notification_go_to(),
          onAction: () => void navigate({ to: "/unloads" }),
        });
      }
    }

    previousReportUrls.current = nextUrls;
  }, [isAuthenticated, locale, navigate, polledReports]);

  return null;
}
