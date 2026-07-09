import { useNavigate } from "@tanstack/react-router";
import { useEffect, useRef } from "react";
import type { MyCompanyReport } from "@/lib/api/company-indicators";
import { useListMyCompanyReports } from "@/lib/api/company-indicators";
import { Indicator, useUnloadList } from "@/lib/api/unloads";
import { useAuth } from "@/lib/auth-context";
import { notifyReady } from "@/lib/notifications";
import { m } from "@/paraglide/messages.js";
import { getLocale } from "@/paraglide/runtime.js";

const READY_STATUSES = new Set([3]);
const PENDING_STATUSES = new Set([1, 2]);

const UNLOAD_LABELS: Record<Indicator, () => string> = {
  [Indicator.UNSPECIFIED]: m.notification_unload_default,
  [Indicator.CONTRACT_SUM_INCREASE]:
    m.notification_unload_contract_sum_increase,
  [Indicator.PARTNERSHIP_INTENSITY]:
    m.notification_unload_partnership_intensity,
  [Indicator.ACCELERATED_PAYMENTS]: m.notification_unload_accelerated_payments,
  [Indicator.ALL]: m.notification_unload_all,
  [Indicator.SUPER_DUMPING]: m.notification_unload_super_dumping,
  [Indicator.MINIMAL_DUMPING]: m.notification_unload_minimal_dumping,
  [Indicator.JOINT_BIDDERS]: m.notification_unload_joint_bidders,
  [Indicator.ANOMALOUS_PRICES]: m.notification_unload_anomalous_prices,
  [Indicator.CONTRACT_FRAGMENTATION]:
    m.notification_unload_contract_fragmentation,
  [Indicator.SUSPICIOUS_CONTRACTS]: m.notification_unload_suspicious_contracts,
  [Indicator.SEASONAL_YEAR_END_SPIKE]: () => "Seasonal year-end spike",
  [Indicator.DUPLICATE_PLAN_COSTS]: () => "Duplicate plan costs",
  [Indicator.UNIT_QUANTITY_ANOMALIES]: () => "Unit quantity anomalies",
  [Indicator.PRE_PAYMENT_SUM_MULTIPLIER]: () => "Pre-payment sum multiplier",
};

function getReportLabel(report: MyCompanyReport) {
  return (
    report.companyName?.trim() ||
    report.bin ||
    m.notification_company_report_default()
  );
}

export function AsyncJobNotifier() {
  const navigate = useNavigate();
  const { user, isAuthenticated } = useAuth();
  const locale = getLocale();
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
          title: m.notification_unload_ready(),
          description: m.notification_unload_description({
            label: (
              UNLOAD_LABELS[unload.indicator] ?? m.notification_unload_default
            )(),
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
