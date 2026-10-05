export const DEFAULT_AUTH_REDIRECT = "/visualization";

// Only used to parse relative paths; never navigated to.
const PARSE_ORIGIN = "https://adalqarau.invalid";

/**
 * Returns `value` normalized to a same-origin path when it is safe to
 * navigate to after sign-in, or undefined otherwise. Absolute and
 * protocol-relative URLs, backslashes (which browsers treat as `/`), control
 * characters, and the sign-in routes themselves are rejected.
 */
export function safeRedirectPath(value: unknown): string | undefined {
  if (typeof value !== "string") return undefined;
  if (!value.startsWith("/") || value.startsWith("//")) return undefined;
  // oxlint-disable-next-line no-control-regex
  if (/[\\\u0000-\u001f\u007f]/.test(value)) return undefined;

  let url: URL;
  try {
    url = new URL(value, PARSE_ORIGIN);
  } catch {
    return undefined;
  }
  if (url.origin !== PARSE_ORIGIN) return undefined;
  if (url.pathname === "/login" || url.pathname.startsWith("/auth/")) {
    return undefined;
  }
  return `${url.pathname}${url.search}${url.hash}`;
}

export function resolveAuthRedirect(value: unknown) {
  return safeRedirectPath(value) ?? DEFAULT_AUTH_REDIRECT;
}
