import { Moon, Monitor, Sun } from "lucide-react";
import { useEffect } from "react";
import { m } from "@/paraglide/messages.js";
import { Button } from "./ui/button";

type ThemeMode = "light" | "dark" | "auto";
const THEME_COOKIE = "theme";
const THEME_COOKIE_MAX_AGE = 60 * 60 * 24 * 365;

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

function setCookie(name: string, value: string) {
  document.cookie = `${name}=${encodeURIComponent(
    value,
  )}; Max-Age=${THEME_COOKIE_MAX_AGE}; Path=/; SameSite=Lax`;
}

function getInitialMode(): ThemeMode {
  if (typeof window === "undefined") {
    return "auto";
  }

  const stored = getCookie(THEME_COOKIE);
  if (stored === "light" || stored === "dark" || stored === "auto") {
    return stored;
  }

  return "auto";
}

function applyThemeMode(mode: ThemeMode) {
  const prefersDark = window.matchMedia("(prefers-color-scheme: dark)").matches;
  const resolved = mode === "auto" ? (prefersDark ? "dark" : "light") : mode;

  document.documentElement.classList.remove("light", "dark");
  document.documentElement.classList.add(resolved);

  if (mode === "auto") {
    document.documentElement.removeAttribute("data-theme");
  } else {
    document.documentElement.setAttribute("data-theme", mode);
  }

  document.documentElement.style.colorScheme = resolved;
}

export default function ThemeToggle() {
  useEffect(() => {
    const initialMode = getInitialMode();
    applyThemeMode(initialMode);
  }, []);

  useEffect(() => {
    const media = window.matchMedia("(prefers-color-scheme: dark)");
    const onChange = () => {
      if (getInitialMode() === "auto") applyThemeMode("auto");
    };

    media.addEventListener("change", onChange);
    return () => {
      media.removeEventListener("change", onChange);
    };
  }, []);

  function toggleMode() {
    const mode = getInitialMode();
    const nextMode: ThemeMode =
      mode === "light" ? "dark" : mode === "dark" ? "auto" : "light";
    applyThemeMode(nextMode);
    setCookie(THEME_COOKIE, nextMode);
  }

  return (
    <Button
      variant="outline"
      size="icon"
      onClick={toggleMode}
      aria-label={m.common_switch_theme()}
      title={m.common_switch_theme()}
      className="rounded-lg"
    >
      <Monitor className="theme-icon theme-icon-auto" />
      <Sun className="theme-icon theme-icon-dark" />
      <Moon className="theme-icon theme-icon-light" />
    </Button>
  );
}
