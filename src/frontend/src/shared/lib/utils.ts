export { camelize, getCurrentInstance, toHandlerKey } from "vue";

export { isObject, objectEntries } from "@vueuse/core";

export function isDefined<T>(value: T): value is NonNullable<T> {
  return value !== undefined && value !== null;
}

export function insertIf<T>(condition = true, ...elements: T[]) {
  return condition ? elements : [];
}

export function isEmptyString(value: string) {
  return value.trim() === "";
}

export function partition<T, U extends string>(
  arr: ReadonlyArray<T>,
  sorter: (el: T) => U,
): { [K in U]: T[] | undefined } {
  const res = {} as { [K in U]: T[] | undefined };
  for (const el of arr) {
    const key = sorter(el);
    const target: T[] = res[key] ?? (res[key] = []);
    target.push(el);
  }
  return res;
}

export function getStorageKey(key: string, storageVersion?: number) {
  return `adalq-${key}` + (storageVersion ? `-${storageVersion}` : "");
}

/**
 * Decode JWT token payload without verification
 */
export function decodeJwtPayload<T = Record<string, unknown>>(
  token: string,
): T | null {
  try {
    const [, payload] = token.split(".");
    if (!payload) return null;
    const decoded = atob(payload.replace(/-/g, "+").replace(/_/g, "/"));
    return JSON.parse(decoded) as T;
  } catch {
    return null;
  }
}

/**
 * Get remaining TTL of JWT token in seconds
 * Returns 0 if token is expired or invalid
 */
export function getJwtTtl(token: string): number {
  const payload = decodeJwtPayload<{ exp?: number }>(token);
  if (!payload?.exp) return 0;
  const now = Math.floor(Date.now() / 1000);
  return Math.max(0, payload.exp - now);
}

/**
 * Check if JWT token has enough TTL remaining
 * @param token JWT token
 * @param minTtlSeconds Minimum TTL required (default: 5 minutes)
 */
export function hasValidJwtTtl(token: string, minTtlSeconds = 300): boolean {
  return getJwtTtl(token) > minTtlSeconds;
}
