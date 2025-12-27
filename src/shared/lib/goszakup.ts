export const GOSZAKUP_SUPPLIER_URL =
  "https://goszakup.gov.kz/ru/registry/show_supplier";

export const GOSZAKUP_CONTRACT_URL =
  "https://goszakup.gov.kz/ru/egzcontract/cpublic/show";

export const GOSZAKUP_SEARCH_URL =
  "https://goszakup.gov.kz/ru/search/lots";

export function createSupplierURL(pid: string): string {
  return `${GOSZAKUP_SUPPLIER_URL}/${pid}`;
}

export function createContractURL(id: string): string {
  return `${GOSZAKUP_CONTRACT_URL}/${id}`;
}

export function createSearchByBinURL(bin: string): string {
  return `${GOSZAKUP_SEARCH_URL}?filter%5Bbin%5D=${bin}`;
}
