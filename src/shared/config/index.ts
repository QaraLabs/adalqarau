export const MODE = import.meta.env.MODE;
export const IS_PROD = import.meta.env.MODE === "production";
export const IS_DEV = import.meta.env.MODE === "development";

export const SERVER_URL = import.meta.env.VITE_SERVER_URL;

export const AVAILABLE_SEVERS = {
  production: "https://api.daca.kz/",
  stage: "https://dev-api.daca.kz/",
} as const;
