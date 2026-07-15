import { useEffect, useState } from "react";
import { getLatestAvailableYear } from "@/lib/indicator-filters";

export function resolveAnalyticsYear(
  selectedYear: number,
  availableYears: number[],
) {
  return availableYears.includes(selectedYear)
    ? selectedYear
    : (getLatestAvailableYear(availableYears) ?? selectedYear);
}

export function resolveAnalyticsRegion(
  selectedRegionId: string,
  regionIds: Array<number | string>,
) {
  if (
    selectedRegionId &&
    regionIds.some((id) => String(id) === selectedRegionId)
  ) {
    return selectedRegionId;
  }
  return regionIds[0] == null ? "" : String(regionIds[0]);
}

export function usePublicAnalyticsYearModel(
  initialYear: number,
  availableYears: number[],
) {
  const [selectedYear, setSelectedYear] = useState(initialYear);
  const effectiveYear = resolveAnalyticsYear(selectedYear, availableYears);
  useEffect(() => {
    if (effectiveYear !== selectedYear) setSelectedYear(effectiveYear);
  }, [effectiveYear, selectedYear]);
  return { selectedYear: effectiveYear, setSelectedYear };
}

export function usePublicAnalyticsRegionModel(
  regionIds: Array<number | string>,
) {
  const [selectedRegionId, setSelectedRegionId] = useState("");
  useEffect(() => {
    const nextRegionId = resolveAnalyticsRegion(selectedRegionId, regionIds);
    if (nextRegionId !== selectedRegionId) setSelectedRegionId(nextRegionId);
  }, [regionIds, selectedRegionId]);
  return {
    selectedRegionId,
    setSelectedRegionId,
    numericRegionId: selectedRegionId ? Number(selectedRegionId) : undefined,
  };
}
