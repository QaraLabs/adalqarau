import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useRouter } from "@tanstack/react-router";
import { createServerFn, useServerFn } from "@tanstack/react-start";
import { getCookie } from "@tanstack/react-start/server";
import { toast } from "sonner";
import { AuthService } from "@/gen/auth/v1/auth_pb";
import { UserRole, type Region } from "@/gen/shared/v1/shared_pb";
import { m } from "@/paraglide/messages.js";
import { API_BASE_URL } from "@/shared/config";
import type { User } from "./proto";
import { getErrorMessage } from "./errors";
import { privateKey } from "./query-keys";
import {
  APP_SESSION_ENDPOINT,
  AUTHULA_SESSION_COOKIE,
  AUTHULA_SIGN_OUT_ENDPOINT,
  emptyCurrentSession,
  type CurrentSession,
} from "./session";
import { createGoClient } from "./transport";

export function isViewerOnlyUser(user: Pick<User, "roles"> | null | undefined) {
  return (
    (user?.roles?.includes(UserRole.VIEWER) ?? false) &&
    !(user?.roles?.includes(UserRole.ADMIN) ?? false)
  );
}

export function getGoogleAuthUrl() {
  if (typeof window === "undefined") {
    const url = new URL(
      "/api/auth/oauth2/authorize/google",
      "http://same-origin",
    );
    url.searchParams.set("redirect_to", "/login?auth=callback");
    return url.pathname + url.search;
  }

  const origin = window.location.origin;
  const redirectTo = new URL("/login", origin);
  redirectTo.searchParams.set("auth", "callback");

  const url = new URL("/api/auth/oauth2/authorize/google", origin);
  url.searchParams.set("redirect_to", redirectTo.toString());
  return url.toString();
}

export function useCompleteGoogleLogin() {
  const queryClient = useQueryClient();
  const router = useRouter();
  const getCurrentSession = useServerFn(getCurrentSessionFn);

  return useMutation({
    mutationFn: () => getCurrentSession(),
    onSuccess: async (session) => {
      if (!session.accessToken || !session.user) {
        await router.navigate({ to: "/login" });
        return;
      }
      queryClient.setQueryData(currentSessionQueryKey, session);
      await router.invalidate();
      await router.navigate({
        to: isViewerOnlyUser(session.user) ? "/visualization" : "/home",
      });
    },
  });
}

export const currentSessionQueryKey = ["private", "auth", "session"] as const;

export const getCurrentSessionFn = createServerFn({ method: "GET" }).handler(
  async () => getCurrentSessionFromAuthula(),
);

export type { CurrentSession };

export function currentSessionQueryOptions() {
  return {
    queryKey: currentSessionQueryKey,
    queryFn: () => getCurrentSessionFn(),
    staleTime: 5 * 60 * 1000,
  };
}

export function useCurrentSession() {
  const getCurrentSession = useServerFn(getCurrentSessionFn);

  return useQuery({
    ...currentSessionQueryOptions(),
    queryFn: () => getCurrentSession(),
  });
}

export async function logoutFn() {
  await fetch(AUTHULA_SIGN_OUT_ENDPOINT, {
    method: "POST",
    credentials: "include",
    headers: { Accept: "application/json" },
    cache: "no-store",
  }).catch(() => undefined);
}

export function useLogout() {
  const queryClient = useQueryClient();
  const router = useRouter();

  return useMutation({
    mutationFn: () => logoutFn(),
    onSuccess: async () => {
      queryClient.clear();
      await router.invalidate();
      await router.navigate({ to: "/login" });
    },
  });
}

async function getCurrentSessionFromAuthula(): Promise<CurrentSession> {
  const authulaSession = getCookie(AUTHULA_SESSION_COOKIE);
  if (!authulaSession) {
    return emptyCurrentSession();
  }

  try {
    const response = await fetch(new URL(APP_SESSION_ENDPOINT, API_BASE_URL), {
      headers: {
        Accept: "application/json",
        Cookie: `${AUTHULA_SESSION_COOKIE}=${authulaSession}`,
      },
      cache: "no-store",
    });

    if (response.status === 401 || !response.ok) {
      return emptyCurrentSession();
    }

    const session = (await response.json()) as Partial<CurrentSession>;
    return {
      accessToken: session.accessToken ?? null,
      refreshToken: session.refreshToken ?? null,
      user: session.user ?? null,
    };
  } catch {
    return emptyCurrentSession();
  }
}

export const getUsersFn = createServerFn({ method: "GET" }).handler(
  async () => {
    const client = createGoClient(AuthService);
    return client.getUsers({});
  },
);

export function useGetUsers() {
  const getUsers = useServerFn(getUsersFn);
  return useQuery({
    queryKey: privateKey("admin", "users"),
    queryFn: () => getUsers(),
  });
}

export const deleteUserFn = createServerFn({ method: "POST" })
  .inputValidator((data: { username: string }) => data)
  .handler(async ({ data }) => {
    const client = createGoClient(AuthService);
    return client.deleteUser({ username: data.username });
  });

export function useDeleteUser() {
  const qc = useQueryClient();
  const deleteUser = useServerFn(deleteUserFn);
  return useMutation({
    mutationFn: (username: string) => deleteUser({ data: { username } }),
    onSuccess: () => {
      toast.success(m.toast_user_deleted());
      qc.invalidateQueries({ queryKey: privateKey("admin", "users") });
    },
    onError: (error) => toast.error(getErrorMessage(error)),
  });
}

type RegisterData = {
  username: string;
  name: string;
  password: string;
  roles: number[];
  regions: number[];
};

export const registerUserFn = createServerFn({ method: "POST" })
  .inputValidator((data: RegisterData) => data)
  .handler(async ({ data }) => {
    const client = createGoClient(AuthService);
    return client.register({
      ...data,
      roles: data.roles as unknown as UserRole[],
      regions: data.regions as unknown as Region[],
    });
  });

export function useRegisterUser(opts?: { onSuccess?: () => void }) {
  const qc = useQueryClient();
  const registerUser = useServerFn(registerUserFn);
  return useMutation({
    mutationFn: (data: RegisterData) => registerUser({ data }),
    onSuccess: () => {
      toast.success(m.toast_user_created());
      qc.invalidateQueries({ queryKey: privateKey("admin", "users") });
      opts?.onSuccess?.();
    },
    onError: (error) => toast.error(getErrorMessage(error)),
  });
}

export const changePasswordFn = createServerFn({ method: "POST" })
  .inputValidator(
    (data: { currentPassword: string; newPassword: string }) => data,
  )
  .handler(async ({ data }) => {
    const client = createGoClient(AuthService);
    return client.changePassword(data);
  });

export function useChangePassword(opts?: { onSuccess?: () => void }) {
  const changePassword = useServerFn(changePasswordFn);
  return useMutation({
    mutationFn: (data: { currentPassword: string; newPassword: string }) =>
      changePassword({ data }),
    onSuccess: () => {
      toast.success(m.toast_password_changed());
      opts?.onSuccess?.();
    },
    onError: (error) => toast.error(getErrorMessage(error)),
  });
}

export const setUserRolesFn = createServerFn({ method: "POST" })
  .inputValidator((data: { username: string; roles: number[] }) => data)
  .handler(async ({ data }) => {
    const client = createGoClient(AuthService);
    return client.setUserRoles({
      username: data.username,
      roles: data.roles as unknown as UserRole[],
    });
  });

export function useSetUserRoles(opts?: { onSuccess?: () => void }) {
  const qc = useQueryClient();
  const setUserRoles = useServerFn(setUserRolesFn);
  return useMutation({
    mutationFn: (data: { username: string; roles: number[] }) =>
      setUserRoles({ data }),
    onSuccess: () => {
      toast.success(m.toast_roles_updated());
      qc.invalidateQueries({ queryKey: privateKey("admin", "users") });
      opts?.onSuccess?.();
    },
    onError: (error) => toast.error(getErrorMessage(error)),
  });
}

export const updateUserRegionsFn = createServerFn({ method: "POST" })
  .inputValidator((data: { username: string; regions: number[] }) => data)
  .handler(async ({ data }) => {
    const client = createGoClient(AuthService);
    const response = await client.updateUserRegions({
      username: data.username,
      regions: data.regions as unknown as Region[],
    });
    return response;
  });

export function useUpdateUserRegions(opts?: { onSuccess?: () => void }) {
  const qc = useQueryClient();
  const updateUserRegions = useServerFn(updateUserRegionsFn);
  return useMutation({
    mutationFn: (data: { username: string; regions: number[] }) =>
      updateUserRegions({ data }),
    onSuccess: () => {
      toast.success(m.toast_regions_updated());
      qc.invalidateQueries({ queryKey: privateKey("admin", "users") });
      qc.invalidateQueries({ queryKey: currentSessionQueryKey });
      opts?.onSuccess?.();
    },
    onError: (error) => toast.error(getErrorMessage(error)),
  });
}

export const adminChangePasswordFn = createServerFn({ method: "POST" })
  .inputValidator((data: { username: string; newPassword: string }) => data)
  .handler(async ({ data }) => {
    const client = createGoClient(AuthService);
    return client.adminChangePassword(data);
  });

export function useAdminChangePassword(opts?: { onSuccess?: () => void }) {
  const adminChangePassword = useServerFn(adminChangePasswordFn);
  return useMutation({
    mutationFn: (data: { username: string; newPassword: string }) =>
      adminChangePassword({ data }),
    onSuccess: () => {
      toast.success(m.toast_password_reset());
      opts?.onSuccess?.();
    },
    onError: (error) => toast.error(getErrorMessage(error)),
  });
}

export const updateUserNameFn = createServerFn({ method: "POST" })
  .inputValidator((data: { username: string; name: string }) => data)
  .handler(async ({ data }) => {
    const client = createGoClient(AuthService);
    return client.updateUserName(data);
  });

export function useUpdateUserName(opts?: { onSuccess?: () => void }) {
  const qc = useQueryClient();
  const updateUserName = useServerFn(updateUserNameFn);
  return useMutation({
    mutationFn: (data: { username: string; name: string }) =>
      updateUserName({ data }),
    onSuccess: () => {
      toast.success(m.toast_name_updated());
      qc.invalidateQueries({ queryKey: privateKey("admin", "users") });
      opts?.onSuccess?.();
    },
    onError: (error) => toast.error(getErrorMessage(error)),
  });
}

export type { User };
