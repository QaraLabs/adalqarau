import { useSession } from "@tanstack/react-start/server";
import type { User } from "./proto";

export const APP_SESSION_COOKIE = "adalq-session";
export const AUTHULA_BRIDGE_COOKIE = "adalq_app_session";

export type AppSessionData = {
  accessToken?: string;
  refreshToken?: string;
  user?: User | null;
};

export function useAppSession() {
  return useSession<AppSessionData>({
    name: APP_SESSION_COOKIE,
    password:
      process.env.SESSION_SECRET ??
      process.env.AUTH_SESSION_SECRET ??
      process.env.JWT_AUTH_KEY ??
      "adalqarau-local-session-secret-32",
    cookie: {
      secure: process.env.NODE_ENV === "production",
      sameSite: "lax",
      httpOnly: true,
      maxAge: 30 * 24 * 60 * 60,
    },
  });
}
