export const GOSZAKUP_SUPPLIER_URL =
  "https://old.goszakup.gov.kz/ru/registry/show_supplier";

export const GOSZAKUP_CONTRACT_URL =
  "https://old.goszakup.gov.kz/ru/egzcontract/cpublic/show";

export const GOSZAKUP_COMPANY_URL =
  "https://old.goszakup.gov.kz/ru/registry/company";

export const GOSZAKUP_SEARCH_URL = "https://old.goszakup.gov.kz/ru/search/lots";

export function createSupplierURL(pid: string): string {
  return `${GOSZAKUP_SUPPLIER_URL}/${pid}`;
}

export function createContractURL(id: bigint | number | string): string {
  return `${GOSZAKUP_CONTRACT_URL}/${String(id)}`;
}

export function createCompanyURL(pid: number | string): string {
  return `${GOSZAKUP_COMPANY_URL}/${pid}`;
}

export function createSearchByBinURL(bin: string): string {
  return `${GOSZAKUP_SEARCH_URL}?filter%5Bbin%5D=${bin}`;
}
