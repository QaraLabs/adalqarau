import { m } from "@/paraglide/messages.js";

/**
 * Route `head` with the page name first, so browser tabs, history entries and
 * screen readers tell the pages apart. The product name alone is the fallback
 * from the root route.
 */
export function pageHead(title: string | undefined) {
  return {
    meta: [{ title: title ? `${title} · AdalQarau` : m.app_title() }],
  };
}
