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
    token.value = "";

    preferences.value = getDefaultPreferences();
    router.push("/login");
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
