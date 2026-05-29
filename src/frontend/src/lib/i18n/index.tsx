import type { ReactNode } from "react";
import {
  createContext,
  useCallback,
  useContext,
  useEffect,
  useMemo,
  useSyncExternalStore,
} from "react";
import { messages, type MessageKey } from "./messages";

export type Locale = keyof typeof messages;

export const DEFAULT_LOCALE: Locale = "ru";
export const LOCALE_STORAGE_KEY = "adalq-locale";

const localeLabels: Record<Locale, MessageKey> = {
  ru: "language.ru",
  en: "language.en",
  kk: "language.kk",
};

const localeShortLabels: Record<Locale, MessageKey> = {
  ru: "language.short.ru",
  en: "language.short.en",
  kk: "language.short.kk",
};

export const LOCALES = ["ru", "en", "kk"] as const;

let currentLocale = loadLocale();
const listeners = new Set<() => void>();

function isLocale(value: string | null | undefined): value is Locale {
  return value === "ru" || value === "en" || value === "kk";
}

function loadLocale(): Locale {
  if (typeof window === "undefined") return DEFAULT_LOCALE;

  try {
    const stored = window.localStorage.getItem(LOCALE_STORAGE_KEY);
    return isLocale(stored) ? stored : DEFAULT_LOCALE;
  } catch {
    return DEFAULT_LOCALE;
  }
}

function saveLocale(locale: Locale) {
  try {
    window.localStorage.setItem(LOCALE_STORAGE_KEY, locale);
  } catch {}
}

function emitLocaleChange() {
  for (const listener of listeners) listener();
}

function subscribe(listener: () => void) {
  listeners.add(listener);
  return () => listeners.delete(listener);
}

function getSnapshot() {
  return currentLocale;
}

function getServerSnapshot() {
  return DEFAULT_LOCALE;
}

export function getCurrentLocale() {
  return currentLocale;
}

export function setCurrentLocale(locale: Locale) {
  if (locale === currentLocale) return;

  currentLocale = locale;
  if (typeof window !== "undefined") saveLocale(locale);
  emitLocaleChange();
}

type Replacements = Record<string, string | number | bigint>;

export function t(key: MessageKey, replacements?: Replacements): string {
  const template =
    messages[currentLocale][key] ?? messages[DEFAULT_LOCALE][key];

  if (!replacements) return template;

  return template.replace(/\{(\w+)\}/g, (_, name: string) =>
    String(replacements[name] ?? `{${name}}`),
  );
}

export function localeLabel(locale: Locale) {
  return t(localeLabels[locale]);
}

export function localeShortLabel(locale: Locale) {
  return t(localeShortLabels[locale]);
}

type LocaleContextValue = {
  locale: Locale;
  setLocale: (locale: Locale) => void;
  t: typeof t;
};

const LocaleContext = createContext<LocaleContextValue | null>(null);

export function LocaleProvider({ children }: { children: ReactNode }) {
  const locale = useSyncExternalStore(
    subscribe,
    getSnapshot,
    getServerSnapshot,
  );

  useEffect(() => {
    document.documentElement.lang = locale;
    document.title = t("app.title");
  }, [locale]);

  const setLocale = useCallback((nextLocale: Locale) => {
    setCurrentLocale(nextLocale);
  }, []);

  const value = useMemo(
    () => ({
      locale,
      setLocale,
      t,
    }),
    [locale, setLocale],
  );

  return (
    <LocaleContext.Provider value={value}>{children}</LocaleContext.Provider>
  );
}

export function useLocale() {
  const ctx = useContext(LocaleContext);
  if (!ctx) throw new Error("useLocale must be used within LocaleProvider");
  return ctx;
}

export function useT() {
  return useLocale().t;
}
