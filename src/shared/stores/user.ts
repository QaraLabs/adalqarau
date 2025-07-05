import { useQueryClient } from "@tanstack/vue-query";
import { computed, watchEffect } from "vue";
import { defineStore } from "pinia";
import { useStorage, StorageSerializers } from "@vueuse/core";
import type { RemovableRef } from "@vueuse/core";
import { getStorageKey } from "@/shared/lib/storage";
import { usePosthog } from "@/shared/services/posthog";

type IUser = {
  name: string;
  username: string;
  roles: string[];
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

  const posthog = usePosthog();

  watchEffect(() => {
    if (user.value) {
      posthog.identify(user.value.username);
    }
  });

  const setTokens = (newAccessToken: string, newRefreshToken: string) => {
    accessToken.value = newAccessToken;
    refreshToken.value = newRefreshToken;
  };

  const login = (
    newAccessToken: string,
    newRefreshToken: string,
    userData: IUser,
  ) => {
    setTokens(newAccessToken, newRefreshToken);
    user.value = userData;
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
    login,
    logout,
  };
});
