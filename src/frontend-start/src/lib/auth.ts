export function decodeJwt(token: string): { exp?: number; sub?: string } {
  try {
    const payload = token.split(".")[1];
    if (!payload) return {};
    return JSON.parse(atob(payload.replace(/-/g, "+").replace(/_/g, "/")));
  } catch {
    return {};
  }
}

export function getJwtTtl(token: string): number {
  const { exp } = decodeJwt(token);
  if (!exp) return 0;
  return exp - Math.floor(Date.now() / 1000);
}

export function hasValidJwtTtl(token: string, minTtlSeconds = 30): boolean {
  return getJwtTtl(token) > minTtlSeconds;
}
