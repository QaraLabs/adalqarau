export function getStorageKey(key: string, storageVersion?: number) {
  return `daca-${key}` + (storageVersion ? `-${storageVersion}` : "");
}
