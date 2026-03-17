"use client";

import type { ToasterProps } from "sonner";
import { useEffect, useState } from "react";
import { Toaster as Sonner } from "sonner";

type ThemeMode = "light" | "dark" | "system";

function getThemeMode(): ThemeMode {
  if (typeof window === "undefined") {
    return "system";
  }

  const stored = window.localStorage.getItem("theme");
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

    window.addEventListener("storage", syncTheme);
    media.addEventListener("change", syncTheme);

    return () => {
      observer.disconnect();
      window.removeEventListener("storage", syncTheme);
      media.removeEventListener("change", syncTheme);
    };
  }, []);

  return <Sonner theme={theme} {...props} />;
}
