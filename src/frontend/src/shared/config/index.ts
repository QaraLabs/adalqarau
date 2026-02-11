export const MODE = import.meta.env.MODE;
export const IS_PROD = import.meta.env.MODE === "production";
export const IS_DEV = import.meta.env.MODE === "development";

export const PRODUCTION_API_URL = "https://api.adalqarau.kz";

export const API = {
  url: PRODUCTION_API_URL,
} as const;

export const TELEGRAM_BOT_URL = "https://t.me/daca_info_bot";

export const NEWS_URL = "https://t.me/daca_news";

export const SUPPORT_URL = "https://t.me/daca_news_chat";
