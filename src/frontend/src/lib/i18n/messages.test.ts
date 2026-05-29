import { describe, expect, it } from "vitest";
import { LOCALES, t, setCurrentLocale } from ".";
import { messages, ru } from "./messages";

describe("i18n messages", () => {
  it("keeps every locale catalog aligned with the Russian source keys", () => {
    const sourceKeys = Object.keys(ru).sort();

    for (const locale of LOCALES) {
      expect(Object.keys(messages[locale]).sort()).toEqual(sourceKeys);
    }
  });

  it("translates from the active locale", () => {
    setCurrentLocale("kk");
    expect(t("common.logout")).toBe("Шығу");

    setCurrentLocale("en");
    expect(t("common.logout")).toBe("Log out");

    setCurrentLocale("ru");
  });
});
