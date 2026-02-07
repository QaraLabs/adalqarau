import { useQuery, useQueryClient } from "@tanstack/vue-query";
import { computed, watchEffect } from "vue";
import { defineStore } from "pinia";
import { useStorage, StorageSerializers } from "@vueuse/core";
import type { RemovableRef } from "@vueuse/core";
import { getStorageKey, getJwtTtl } from "@/shared/lib/utils";
import { api, type User } from "@/shared/api";
import { usePosthog } from "@/shared/lib/posthog";

// Minimum TTL in seconds before we need to revalidate (5 minutes)
const MIN_TTL_FOR_SKIP_VALIDATE = 5 * 60;

export const useUserStore = defineStore("user", () => {
  const user: RemovableRef<User | undefined> = useStorage(
    getStorageKey("user"),
    null,
    undefined,
    { serializer: StorageSerializers.object },
  );

  const accessToken = useStorage(getStorageKey("accessToken"), "");
  const refreshToken = useStorage(getStorageKey("refreshToken"), "");

  const authorized = computed(() => {
    return !!user.value && !!accessToken.value && !!refreshToken.value;
  });

  const posthog = usePosthog();

  watchEffect(() => {
    if (user.value) {
      posthog.identify(user.value.username);
    }
  });

  const {
    data: profile,
    isPending,
    isFetching,
    error,
  } = useQuery({
    queryKey: ["private", "user"],
    queryFn: async () => {
      // Skip validate if token has enough TTL remaining
      const ttl = getJwtTtl(accessToken.value);
      if (ttl > MIN_TTL_FOR_SKIP_VALIDATE && user.value) {
        return user.value;
      }

      const data = await api.authValidate({
        accessToken: accessToken.value,
      });
      return data.user;
    },
    enabled: authorized,
  });

  const isValidating = computed(() => authorized.value && isFetching.value);

  watchEffect(() => {
    if (profile.value) {
      user.value = profile.value;
    }
  });

  const login = (
    newAccessToken: string,
    newRefreshToken: string,
    userData: User,
  ) => {
    accessToken.value = newAccessToken;
    refreshToken.value = newRefreshToken;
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
    accessToken,
    refreshToken,
    authorized,
    isValidating,
    isPending,
    error,
    login,
    logout,
  };
});
