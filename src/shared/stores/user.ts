import { useQueryClient } from "@tanstack/vue-query";
import { computed } from "vue";
import { defineStore } from "pinia";
import { useStorage, StorageSerializers } from "@vueuse/core";
import type { RemovableRef } from "@vueuse/core";
import { usePosthog } from "@/shared/services/posthog";
import { getStorageKey } from "@/shared/lib/helpers";

type IUser = {
  login: string;
};

export const useUserStore = defineStore("user", () => {
  const accessToken = useStorage(getStorageKey("accessToken"), "");
  const refreshToken = useStorage(getStorageKey("refreshToken"), "");

  const user: RemovableRef<IUser | undefined> = useStorage(
    getStorageKey("user"),
    null,
    undefined,
    { serializer: StorageSerializers.object },
  );

  const authorized = computed(() => {
    return !!user.value && !!accessToken.value && !!refreshToken.value;
  });

  const setTokens = (newAccessToken: string, newRefreshToken: string) => {
    accessToken.value = newAccessToken;
    refreshToken.value = newRefreshToken;
  };

  const posthog = usePosthog();

  const identify = (data: { login: string }) => {
    posthog.identify(data.login);
  };

  const login = (
    newAccessToken: string,
    newRefreshToken: string,
    userData: IUser,
  ) => {
    setTokens(newAccessToken, newRefreshToken);
    user.value = userData;
    identify(user.value);
  };

  const queryClient = useQueryClient();

  const logout = () => {
    user.value = null;
    accessToken.value = "";
    refreshToken.value = "";

    queryClient.removeQueries({ queryKey: ["private"] });

    posthog.reset();
  };

  return {
    user,
    setTokens,
    accessToken,
    refreshToken,
    authorized,
    identify,
    login,
    logout,
  };
});
