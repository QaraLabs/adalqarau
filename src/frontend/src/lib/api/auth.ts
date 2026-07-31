import type { Region } from "@proto/shared/v1/shared_pb";
import { Code, ConnectError } from "@connectrpc/connect";
import { AuthService } from "@proto/auth/v1/auth_pb";
import { UserRole } from "@proto/shared/v1/shared_pb";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { redirect, useRouter } from "@tanstack/react-router";
import { createServerFn, useServerFn } from "@tanstack/react-start";
import { toast } from "sonner";
import { env } from "@/env";
import { m } from "@/paraglide/messages.js";
import type { User } from "./proto";
import { getErrorMessage } from "./errors";
import { privateKey, resetRoleVaryingQueries } from "./query-keys";
import { getAuthSession, refreshAuthSession } from "./session";
import { createGoClient } from "./transport";

export function isViewerOnlyUser(user: Pick<User, "roles"> | null | undefined) {
  return (
    (user?.roles?.includes(UserRole.VIEWER) ?? false) &&
    !(user?.roles?.includes(UserRole.ADMIN) ?? false)
  );
}

export const currentSessionQueryKey = ["private", "auth", "session"] as const;

function isUnauthenticated(error: unknown) {
  return ConnectError.from(error).code === Code.Unauthenticated;
}

export const getCurrentUserFn = createServerFn({ method: "GET" }).handler(
  async () => {
    const session = await getAuthSession();
    if (!session.data.accessToken) {
      return { user: null as User | null };
    }

    try {
      const client = createGoClient(AuthService);
      const response = await client.getCurrentUser({});
      return { user: response.user ?? null };
    } catch (error) {
      if (isUnauthenticated(error)) {
        const refreshed = await refreshAuthSession();
        if (!refreshed) {
          return { user: null as User | null };
        }
        try {
          const client = createGoClient(AuthService, {
            accessToken: refreshed,
          });
          const response = await client.getCurrentUser({});
          return { user: response.user ?? null };
        } catch (retryError) {
          if (isUnauthenticated(retryError)) {
            await session.clear();
            return { user: null as User | null };
          }
          throw retryError;
        }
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

const authenticateWithGoogleFn = createServerFn({ method: "POST" })
  .inputValidator((data: { credential: string }) => data)
  .handler(async ({ data }) => {
    const credential = data.credential.trim();
    if (!credential) {
      throw new Error("Google credential is required");
    }
    const authClient = createGoClient(AuthService, { private: false });
    const tokens = await authClient.signInWithGoogle({ credential });
    if (!tokens.accessToken || !tokens.refreshToken) {
      throw new Error("Authentication tokens were not returned");
    }
    const session = await getAuthSession();
    await session.update({
      accessToken: tokens.accessToken,
      refreshToken: tokens.refreshToken,
    });

    const client = createGoClient(AuthService, {
      accessToken: tokens.accessToken,
    });
    const currentUser = await client.getCurrentUser({});
    if (!currentUser.user) {
      await session.clear();
      throw redirect({ to: "/login" });
    }
    return { user: currentUser.user };
  });

export function useGoogleCredentialLogin() {
  const queryClient = useQueryClient();
  const router = useRouter();
  const authenticateWithGoogle = useServerFn(authenticateWithGoogleFn);

  return useMutation({
    mutationFn: (credential: string) =>
      authenticateWithGoogle({ data: { credential } }),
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

export const signOutFn = createServerFn({ method: "POST" }).handler(
  async () => {
    const session = await getAuthSession();
    try {
      if (session.data.accessToken) {
        await fetch(new URL("/api/auth/sign-out", env.API_BASE_URL), {
          method: "POST",
          headers: {
            Authorization: `Bearer ${session.data.accessToken}`,
          },
        });
      }
    } finally {
      await session.clear();
    }
  },
);

export const refreshTokenFn = createServerFn({ method: "POST" }).handler(
  async () => {
    return (await refreshAuthSession()) !== null;
  },
);

export function useLogout() {
  const queryClient = useQueryClient();
  const router = useRouter();

  const signOut = useServerFn(signOutFn);

  return useMutation({
    mutationFn: () => signOut(),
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

export type { User };
