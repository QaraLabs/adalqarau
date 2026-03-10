export function createCompanyIndicatorsURL(bin: string): string {
  const normalizedBin = bin.trim();
  if (!normalizedBin) {
    return "/indicators/COMPANY_INDICATORS";
  }

  return `/indicators/COMPANY_INDICATORS?bin=${encodeURIComponent(normalizedBin)}`;
}
