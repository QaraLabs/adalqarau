import { useQuery, useQueryClient } from "@tanstack/vue-query";
import { computed, watchEffect } from "vue";
import { defineStore } from "pinia";
import { useStorage, StorageSerializers } from "@vueuse/core";
import type { RemovableRef } from "@vueuse/core";
import { getStorageKey } from "@/shared/lib/storage";
import { client, type User } from "@/shared/api";
import { usePosthog } from "@/shared/services/posthog";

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
    error,
  } = useQuery({
    queryKey: ["private", "user"],
    queryFn: async () => {
      const { data, error } = await client.POST("/v1/auth/validate", {
        body: {
          accessToken: accessToken.value,
        },
      });

      if (error) {
        throw error;
      }

      return data.user;
    },
    enabled: authorized,
  });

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
    isPending,
    error,
    login,
    logout,
  };
});
