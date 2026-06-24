import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { redirect, useRouter } from "@tanstack/react-router";
import { createServerFn, useServerFn } from "@tanstack/react-start";
import { getCookie } from "@tanstack/react-start/server";
import { toast } from "sonner";
import { AuthService } from "@/gen/auth/v1/auth_pb";
import { UserRole, type Region } from "@/gen/shared/v1/shared_pb";
import { m } from "@/paraglide/messages.js";
import type { User } from "./proto";
import type { AppSessionData } from "./session";
import { getErrorMessage } from "./errors";
import { privateKey } from "./query-keys";
import {
  AUTHULA_BRIDGE_COOKIE,
  useAppSession as getAppSession,
} from "./session";
import { createGoClient } from "./transport";

type BridgePayload = Required<AppSessionData>;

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

export const completeGoogleLoginFn = createServerFn({ method: "POST" }).handler(
  async () => {
    const session = await getOptionalAppSession();
    const bridgeCookie = getCookie(AUTHULA_BRIDGE_COOKIE);

    if (!bridgeCookie) {
      if (session?.data.accessToken && session.data.user) {
        return session.data;
      }
      throw redirect({ to: "/login" });
    }

    const payload = parseBridgePayload(bridgeCookie);
    if (!payload) {
      if (session?.data.accessToken && session.data.user) {
        return session.data;
      }
      throw redirect({ to: "/login" });
    }

    if (!session) {
      throw redirect({ to: "/login" });
    }

    await session.update(payload);
    return payload;
  },
);

async function getOptionalAppSession() {
  try {
    return await getAppSession();
  } catch {
    return null;
  }
}

function parseBridgePayload(cookie: string): BridgePayload | null {
  try {
    const payload = JSON.parse(
      decodeURIComponent(cookie.replace(/\+/g, "%20")),
    ) as Partial<BridgePayload>;
    if (!payload.accessToken || !payload.refreshToken || !payload.user) {
      return null;
    }
    return payload as BridgePayload;
  } catch {
    return null;
  }
}

export function useCompleteGoogleLogin() {
  const queryClient = useQueryClient();
  const router = useRouter();
  const serverFn = useServerFn(completeGoogleLoginFn);

  return useMutation({
    mutationFn: () => serverFn(),
    onSuccess: async (session) => {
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
  async () => {
    const session = await getOptionalAppSession();
    return {
      accessToken: session?.data.accessToken ?? null,
      refreshToken: session?.data.refreshToken ?? null,
      user: session?.data.user ?? null,
    };
  },
);

export type CurrentSession = Awaited<ReturnType<typeof getCurrentSessionFn>>;

export function currentSessionQueryOptions() {
  return {
    queryKey: currentSessionQueryKey,
    queryFn: () => getCurrentSessionFn(),
    staleTime: 5 * 60 * 1000,
  };
}

export function useCurrentSession() {
  const serverFn = useServerFn(getCurrentSessionFn);

  return useQuery({
    ...currentSessionQueryOptions(),
    queryFn: () => serverFn(),
  });
}

export const logoutFn = createServerFn({ method: "POST" }).handler(async () => {
  const session = await getAppSession();
  await session.clear();
  throw redirect({ to: "/login" });
});

export function useLogout() {
  const queryClient = useQueryClient();
  const router = useRouter();
  const serverFn = useServerFn(logoutFn);

  return useMutation({
    mutationFn: () => serverFn(),
    onSuccess: async () => {
      queryClient.clear();
      await router.invalidate();
      await router.navigate({ to: "/login" });
    },
  });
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
    const session = await getOptionalAppSession();
    if (session?.data.user?.username === data.username) {
      await session.update({
        ...session.data,
        user: { ...session.data.user, regions: response.regions },
      });
    }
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
