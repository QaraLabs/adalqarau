import { ref } from "vue";
import { defineStore } from "pinia";
import { api, type SortIndicator } from "@/shared/api";

export type ReportStatus = "generating" | "failed";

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
      .then(() => {
        // Keep local entry in loading state until it appears
        // in /v1/unload/{login} response.
      })
      .catch(() => {
        entry.status = "failed";
        entry.error = "Не удалось сформировать отчет";
      });
  }

  function removeReport(index: number) {
    reports.value.splice(index, 1);
  }

  /** Remove in-flight entries whose BIN now appears in the server list. */
  function reconcileWithServer(serverBins: Set<string>) {
    reports.value = reports.value.filter(
      (r) => r.status === "failed" || !serverBins.has(r.bin),
    );
  }

  return { reports, startGeneration, removeReport, reconcileWithServer };
});
