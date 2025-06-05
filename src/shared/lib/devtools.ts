import { SERVER_URL, AVAILABLE_SEVERS, IS_PROD } from "@/shared/config";
import { getStorageKey } from "./storage";

export function getDevToolsKey() {
  return getStorageKey("dev-tools");
}

export function getDevSettings(): { api: string } {
  const savedSettings =
    JSON.parse(localStorage.getItem(getDevToolsKey()) ?? "{}") ?? null;

  const defaultSettings = {
    api: SERVER_URL || AVAILABLE_SEVERS.production,
  };

  return Object.assign({}, defaultSettings, savedSettings);
}

export function getServerURL() {
  if (IS_PROD) {
    return AVAILABLE_SEVERS.production;
  }

  const settings = getDevSettings();

  return settings.api;
}
