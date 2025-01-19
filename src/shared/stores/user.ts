import { computed } from "vue";
import { defineStore } from "pinia";
import { useStorage, StorageSerializers } from "@vueuse/core";
import type { RemovableRef } from "@vueuse/core";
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

  const login = (
    newAccessToken: string,
    newRefreshToken: string,
    userData: IUser,
  ) => {
    accessToken.value = newAccessToken;
    refreshToken.value = newRefreshToken;
    user.value = userData;
  };

  const logout = () => {
    user.value = null;
    accessToken.value = "";
    refreshToken.value = "";
  };

  return {
    user,
    accessToken,
    refreshToken,
    authorized,
    login,
    logout,
  };
});
