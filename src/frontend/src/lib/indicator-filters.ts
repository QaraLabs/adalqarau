export function getLatestAvailableYear(
  years: ReadonlyArray<number | string> | null | undefined,
) {
  const numericYears = (years ?? [])
    .map((year) => Number(year))
    .filter((year) => Number.isFinite(year));

  if (numericYears.length === 0) {
    return undefined;
  }

  return Math.max(...numericYears);
}

export function getEffectiveDefaultYear(now = new Date()) {
  const year = now.getFullYear();
  return now.getMonth() >= 3 ? year : year - 1;
}

export function getSortedYearsDesc(
  years: ReadonlyArray<number | string> | null | undefined,
) {
  return Array.from(
    new Set(
      [...(years ?? [])]
        .map((year) => Number(year))
        .filter((year) => Number.isFinite(year)),
    ),
  ).sort((left, right) => right - left);
}
