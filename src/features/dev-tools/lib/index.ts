import { API } from "@/shared/config";
import { getStorageKey } from "@/shared/lib/storage";

export function getDevToolsKey() {
  return getStorageKey("dev-tools");
}

export const DEFAULT_DEV_TOOLS_SETTINGS = Object.assign({}, { api: API.url });

export type DevSettings = typeof DEFAULT_DEV_TOOLS_SETTINGS;

export function getDevSettings(): DevSettings {
  try {
    const savedSettings =
      JSON.parse(localStorage.getItem(getDevToolsKey()) ?? "{}") ?? null;

    return Object.assign({}, DEFAULT_DEV_TOOLS_SETTINGS, savedSettings);
  } catch (error) {
    console.error(error);
    return DEFAULT_DEV_TOOLS_SETTINGS;
  }
}

export const initializeDevTools = () => {
  const settings = getDevSettings();

  API.url = settings.api;
};
