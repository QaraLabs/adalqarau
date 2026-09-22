export const GOSZAKUP_CONTRACT_URL =
  "https://old.goszakup.gov.kz/ru/egzcontract/cpublic/show";

export function createContractURL(id: bigint | number | string): string {
  return `${GOSZAKUP_CONTRACT_URL}/${String(id)}`;
}
