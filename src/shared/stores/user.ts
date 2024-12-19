import { ref, computed } from "vue";
import { useRouter, useRoute } from "vue-router";
import { defineStore } from "pinia";
import { useStorage, StorageSerializers } from "@vueuse/core";
import type { RemovableRef } from "@vueuse/core";
import { getStorageKey } from "@/shared/lib/helpers";

type IUser = {
  login: string;
};

export const useUserStore = defineStore("user", () => {
  const router = useRouter();
  const route = useRoute();

  const accessToken = useStorage(getStorageKey("accessToken"), "");
  const refreshToken = useStorage(getStorageKey("refreshToken"), "");
  // const tokenExpiration = useStorage(getStorageKey("tokenExpiration"), "");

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

    // чтоб наверняка нахуй
    localStorage.setItem("accessToken", newAccessToken);
    localStorage.setItem("refreshToken", newRefreshToken);

    const nextPath = route.query.next?.toString() || "/";
    router.push(nextPath);
  };

  const defaultPreferences = Object.freeze({
    toggledCourseCategories: [] as string[],
  });

  const getDefaultPreferences = () => {
    return Object.assign({}, defaultPreferences);
  };

  const preferences = useStorage(
    getStorageKey("user-preferences"),
    getDefaultPreferences(),
  );

  const showTelegramBanner = useStorage(
    getStorageKey("telegram-notifications-banner"),
    true,
  );

  const closeTelegramBanner = () => {
    showTelegramBanner.value = false;
  };

  const logout = () => {
    user.value = null;
    (accessToken.value = ""), (refreshToken.value = "");
    preferences.value = getDefaultPreferences();
    router.push("/login");
  };

  return {
    user,
    preferences,
    accessToken,
    refreshToken,
    authorized,
    login,
    logout,
    showTelegramBanner,
    closeTelegramBanner,
  };
});
