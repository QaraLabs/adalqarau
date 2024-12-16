import { ref, computed } from "vue";
import { defineStore } from "pinia";
import { useStorage, StorageSerializers } from "@vueuse/core";
import type { RemovableRef } from "@vueuse/core";
import { getStorageKey } from "@/shared/lib/helpers";

type IUser = {
  login: string;
  password: string;
};

export const useUserStore = defineStore("user", () => {
  const token = useStorage(getStorageKey("token"), "");

  const user: RemovableRef<IUser | undefined> = useStorage(
    getStorageKey("user"),
    null,
    undefined,
    { serializer: StorageSerializers.object },
  );

  const authorized = computed(() => {
    return !!user.value && !!token.value;
  });

  const login = (newToken: string, userData: IUser) => {
    token.value = newToken;
    user.value = userData;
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
    token.value = "";

    preferences.value = getDefaultPreferences();
  };

  return {
    user,
    preferences,
    token,
    authorized,
    login,
    logout,
    showTelegramBanner,
    closeTelegramBanner,
  };
});
