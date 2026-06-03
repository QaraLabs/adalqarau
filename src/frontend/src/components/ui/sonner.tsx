"use client";

import type { ToasterProps } from "sonner";
import { useEffect, useState } from "react";
import { Toaster as Sonner } from "sonner";

type ThemeMode = "light" | "dark" | "system";

function getCookie(name: string) {
  const prefix = `${name}=`;
  return (
    document.cookie
      .split(";")
      .map((cookie) => cookie.trim())
      .find((cookie) => cookie.startsWith(prefix))
      ?.slice(prefix.length) ?? null
  );
}

function getThemeMode(): ThemeMode {
  if (typeof window === "undefined") {
    return "system";
  }

  const stored = getCookie("theme");
  if (stored === "light" || stored === "dark") {
    return stored;
  }

  return "system";
}

export function Toaster(props: ToasterProps) {
  const [theme, setTheme] = useState<ThemeMode>("system");

  useEffect(() => {
    const syncTheme = () => {
      setTheme(getThemeMode());
    };

    syncTheme();

    const media = window.matchMedia("(prefers-color-scheme: dark)");
    const observer = new MutationObserver(syncTheme);

    observer.observe(document.documentElement, {
      attributes: true,
      attributeFilter: ["class", "data-theme"],
    });

    media.addEventListener("change", syncTheme);

    return () => {
      observer.disconnect();
      media.removeEventListener("change", syncTheme);
    };
  }, []);

  return <Sonner theme={theme} {...props} />;
}
