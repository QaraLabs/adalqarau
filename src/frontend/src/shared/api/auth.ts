import { createClient } from "@connectrpc/connect";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { toast } from "sonner";
import { AuthService } from "@/gen/auth/v1/auth_pb";
import type { UserRole, Region } from "@/gen/shared/v1/shared_pb";
import { m } from "@/paraglide/messages.js";
import { getErrorMessage } from "./errors";
import { privateKey } from "./query-keys";
import { publicTransport, transport } from "./transport";

const client = createClient(AuthService, transport);
const publicClient = createClient(AuthService, publicTransport);

type LoginData = {
  username: string;
  password: string;
};

export function useLogin() {
  return useMutation({
    mutationFn: (data: LoginData) => publicClient.login(data),
  });
}

export function useGetUsers() {
  return useQuery({
    queryKey: privateKey("admin", "users"),
    queryFn: () => client.getUsers({}),
  });
}

export function useDeleteUser() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (username: string) => client.deleteUser({ username }),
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

export function useRegisterUser(opts?: { onSuccess?: () => void }) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (data: RegisterData) =>
      client.register({
        ...data,
        roles: data.roles as unknown as UserRole[],
        regions: data.regions as unknown as Region[],
      }),
    onSuccess: () => {
      toast.success(m.toast_user_created());
      qc.invalidateQueries({ queryKey: privateKey("admin", "users") });
      opts?.onSuccess?.();
    },
    onError: (error) => toast.error(getErrorMessage(error)),
  });
}

export function useChangePassword(opts?: { onSuccess?: () => void }) {
  return useMutation({
    mutationFn: (data: { currentPassword: string; newPassword: string }) =>
      client.changePassword(data),
    onSuccess: () => {
      toast.success(m.toast_password_changed());
      opts?.onSuccess?.();
    },
    onError: (error) => toast.error(getErrorMessage(error)),
  });
}

export function useSetUserRoles(opts?: { onSuccess?: () => void }) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (data: { username: string; roles: number[] }) =>
      client.setUserRoles({
        username: data.username,
        roles: data.roles as unknown as UserRole[],
      }),
    onSuccess: () => {
      toast.success(m.toast_roles_updated());
      qc.invalidateQueries({ queryKey: privateKey("admin", "users") });
      opts?.onSuccess?.();
    },
    onError: (error) => toast.error(getErrorMessage(error)),
  });
}

export function useUpdateUserRegions(opts?: { onSuccess?: () => void }) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (data: { username: string; regions: number[] }) =>
      client.updateUserRegions({
        username: data.username,
        regions: data.regions as unknown as Region[],
      }),
    onSuccess: () => {
      toast.success(m.toast_regions_updated());
      qc.invalidateQueries({ queryKey: privateKey("admin", "users") });
      opts?.onSuccess?.();
    },
    onError: (error) => toast.error(getErrorMessage(error)),
  });
}

export function useAdminChangePassword(opts?: { onSuccess?: () => void }) {
  return useMutation({
    mutationFn: (data: { username: string; newPassword: string }) =>
      client.adminChangePassword(data),
    onSuccess: () => {
      toast.success(m.toast_password_reset());
      opts?.onSuccess?.();
    },
    onError: (error) => toast.error(getErrorMessage(error)),
  });
}

export function useUpdateUserName(opts?: { onSuccess?: () => void }) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (data: { username: string; name: string }) =>
      client.updateUserName(data),
    onSuccess: () => {
      toast.success(m.toast_name_updated());
      qc.invalidateQueries({ queryKey: privateKey("admin", "users") });
      opts?.onSuccess?.();
    },
    onError: (error) => toast.error(getErrorMessage(error)),
  });
}
