import type { User } from "./proto";

export const APP_SESSION_ENDPOINT = "/api/auth/app-session";
export const AUTHULA_SESSION_COOKIE = "adalqarau.authula";
export const AUTHULA_SIGN_OUT_ENDPOINT = "/api/auth/sign-out";

export type AppSessionData = {
  accessToken?: string | null;
  refreshToken?: string | null;
  user?: User | null;
};

export type CurrentSession = Required<AppSessionData>;

export function emptyCurrentSession(): CurrentSession {
  return {
    accessToken: null,
    refreshToken: null,
    user: null,
  };
}
