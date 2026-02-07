export type LastUpdatedValue = string | number | Date | null | undefined;

export const getLastUpdated = (value: unknown): LastUpdatedValue => {
  if (!value || typeof value !== "object") {
    return undefined;
  }

  return (value as { lastUpdated?: LastUpdatedValue }).lastUpdated;
};
