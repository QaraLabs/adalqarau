import { ref } from "vue";
import { defineStore } from "pinia";
import { api, type SortIndicator } from "@/shared/api";

export type ReportStatus = "generating" | "completed" | "failed";

export interface ReportEntry {
  bin: string;
  companyName: string;
  indicators: SortIndicator[];
  status: ReportStatus;
  url?: string;
  error?: string;
  createdAt: Date;
}

export const useReportStore = defineStore("report", () => {
  const reports = ref<ReportEntry[]>([]);

  function startGeneration(
    bin: string,
    companyName: string,
    indicators: SortIndicator[],
  ) {
    const entry: ReportEntry = {
      bin,
      companyName,
      indicators,
      status: "generating",
      createdAt: new Date(),
    };

    reports.value.unshift(entry);

    api
      .createCompanyReport(bin, indicators)
      .then((data) => {
        entry.status = "completed";
        entry.url = data.url;
      })
      .catch(() => {
        entry.status = "failed";
        entry.error = "Не удалось сформировать отчет";
      });
  }

  function downloadReport(entry: ReportEntry) {
    if (!entry.url) return;
    const newWindow = window.open(entry.url, "_blank", "noopener,noreferrer");
    if (newWindow) {
      newWindow.opener = null;
    }
  }

  function removeReport(index: number) {
    reports.value.splice(index, 1);
  }

  return { reports, startGeneration, downloadReport, removeReport };
});
