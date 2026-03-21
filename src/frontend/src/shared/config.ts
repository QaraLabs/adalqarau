const DEFAULT_API_BASE_URL = "https://api.adalqarau.kz";

export const API_BASE_URL =
  import.meta.env.VITE_API_BASE_URL ?? DEFAULT_API_BASE_URL;

export const API_HEALTH_URL = new URL("/health", API_BASE_URL).toString();
