import type { Region } from "@proto/shared/v1/shared_pb";
import { Code, ConnectError } from "@connectrpc/connect";
import { AuthService } from "@proto/auth/v1/auth_pb";
import { UserRole } from "@proto/shared/v1/shared_pb";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { redirect, useRouter } from "@tanstack/react-router";
import { createServerFn, useServerFn } from "@tanstack/react-start";
import { getCookie } from "@tanstack/react-start/server";
import { toast } from "sonner";
import { env } from "@/env";
import { m } from "@/paraglide/messages.js";
import type { User } from "./proto";
import { getErrorMessage } from "./errors";
import { privateKey, resetRoleVaryingQueries } from "./query-keys";
import { AUTHULA_SESSION_COOKIE } from "./session";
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

export const currentSessionQueryKey = ["private", "auth", "session"] as const;

export const getCurrentUserFn = createServerFn({ method: "GET" }).handler(
  async () => {
    if (!getCookie(AUTHULA_SESSION_COOKIE)) {
      return { user: null as User | null };
    }

    try {
      const client = createGoClient(AuthService);
      const response = await client.getCurrentUser({});
      return { user: response.user ?? null };
    } catch (error) {
      if (
        error instanceof ConnectError &&
        error.code === Code.Unauthenticated
      ) {
        return { user: null as User | null };
      }
      throw error;
    }
  },
);

export const getCurrentSessionFn = getCurrentUserFn;

export type CurrentSession = Awaited<ReturnType<typeof getCurrentUserFn>>;

export function currentSessionQueryOptions() {
  return {
    queryKey: currentSessionQueryKey,
    queryFn: () => getCurrentUserFn(),
    staleTime: 5 * 60 * 1000,
  };
}

export function useCurrentSession() {
  const serverFn = useServerFn(getCurrentUserFn);

  return useQuery({
    ...currentSessionQueryOptions(),
    queryFn: () => serverFn(),
  });
}

export const completeGoogleLoginFn = createServerFn({ method: "POST" }).handler(
  async () => {
    const session = await getCurrentUserFn();
    if (!session.user) {
      throw redirect({ to: "/login" });
    }
    return session;
  },
);

export function useCompleteGoogleLogin() {
  const queryClient = useQueryClient();
  const router = useRouter();
  const serverFn = useServerFn(completeGoogleLoginFn);

  return useMutation({
    mutationFn: () => serverFn(),
    onSuccess: async (session) => {
      resetRoleVaryingQueries(queryClient);
      queryClient.setQueryData(currentSessionQueryKey, session);
      await router.invalidate();
      await router.navigate({
        to: isViewerOnlyUser(session.user) ? "/visualization" : "/home",
      });
    },
  });
}

async function signOut() {
  await fetch("/api/auth/sign-out", {
    method: "POST",
    credentials: "include",
  });
}

export function useLogout() {
  const queryClient = useQueryClient();
  const router = useRouter();

  return useMutation({
    mutationFn: signOut,
    onSettled: async () => {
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
      resetRoleVaryingQueries(qc);
      qc.invalidateQueries({ queryKey: privateKey("admin", "users") });
      qc.invalidateQueries({ queryKey: currentSessionQueryKey });
      opts?.onSuccess?.();
    },
    onError: (error) => toast.error(getErrorMessage(error)),
  });
}

export const updateUserRegionsFn = createServerFn({ method: "POST" })
  .inputValidator((data: { username: string; regions: number[] }) => data)
  .handler(async ({ data }) => {
    const client = createGoClient(AuthService);
    return client.updateUserRegions({
      username: data.username,
      regions: data.regions as unknown as Region[],
    });
  });

export function useUpdateUserRegions(opts?: { onSuccess?: () => void }) {
  const qc = useQueryClient();
  const updateUserRegions = useServerFn(updateUserRegionsFn);
  return useMutation({
    mutationFn: (data: { username: string; regions: number[] }) =>
      updateUserRegions({ data }),
    onSuccess: () => {
      toast.success(m.toast_regions_updated());
      resetRoleVaryingQueries(qc);
      qc.invalidateQueries({ queryKey: privateKey("admin", "users") });
      qc.invalidateQueries({ queryKey: currentSessionQueryKey });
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
      qc.invalidateQueries({ queryKey: currentSessionQueryKey });
      opts?.onSuccess?.();
    },
    onError: (error) => toast.error(getErrorMessage(error)),
  });
}

export function authulaSignOutURL() {
  return new URL("/api/auth/sign-out", env.VITE_API_BASE_URL).toString();
}

export type { User };
