import { getStorageKey } from "@/shared/lib/utils";

export const MODE = import.meta.env.MODE;
export const IS_PROD = import.meta.env.MODE === "production";
export const IS_DEV = import.meta.env.MODE === "development";

export const PRODUCTION_API_URL = "https://api.daca.kz";
export const TEST_API_URL = "https://test.api.daca.kz";

export const CUSTOM_API_URL = import.meta.env.VITE_SERVER_URL;

// Get environment from localStorage (without using pinia store to avoid circular deps)
const getStoredEnvironment = (): "prod" | "test" => {
  try {
    const stored = localStorage.getItem(getStorageKey("environment"));
    if (stored === '"test"' || stored === "test") return "test";
    return "prod";
  } catch {
    return "prod";
  }
};

const ENVIRONMENT_URLS = {
  prod: PRODUCTION_API_URL,
  test: TEST_API_URL,
};

export const API = {
  url: CUSTOM_API_URL || ENVIRONMENT_URLS[getStoredEnvironment()],
};

export const TELEGRAM_BOT_URL = "https://t.me/daca_info_bot";

export const NEWS_URL = "https://t.me/daca_news";

export const SUPPORT_URL = "https://t.me/daca_news_chat";
