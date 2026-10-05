import { useSyncExternalStore } from "react";

export function isApplePlatform(platform: string) {
  return /mac|iphone|ipad|ipod/i.test(platform);
}

/** Formats a modifier shortcut the way the current platform labels it. */
export function formatModifierShortcut(key: string, applePlatform: boolean) {
  return applePlatform ? `⌘${key}` : `Ctrl+${key}`;
}

// The platform never changes during a session, so there is nothing to observe.
const subscribe = () => () => {};

/**
 * Returns the platform-correct label for a Cmd/Ctrl shortcut. The server
 * snapshot renders the non-Apple label; the client corrects it after hydration.
 */
export function useModifierShortcutLabel(key: string) {
  const applePlatform = useSyncExternalStore(
    subscribe,
    () => isApplePlatform(navigator.platform || navigator.userAgent),
    () => false,
  );
  return formatModifierShortcut(key, applePlatform);
}
