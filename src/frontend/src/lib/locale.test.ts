import { describe, expect, it } from "vitest";
import { LOCALES } from "@/lib/locale";
import { m } from "@/paraglide/messages.js";
import en from "../../messages/en.json";
import kk from "../../messages/kk.json";
import ru from "../../messages/ru.json";

const messages = { ru, en, kk } as const;

describe("paraglide messages", () => {
  it("keeps every locale catalog aligned with the Russian source keys", () => {
    const sourceKeys = Object.keys(ru).sort();

    for (const locale of LOCALES) {
      expect(Object.keys(messages[locale]).sort()).toEqual(sourceKeys);
    }
  });

  it("translates from the active locale", () => {
    expect(m.common_logout({}, { locale: "kk" })).toBe("Шығу");
    expect(m.common_logout({}, { locale: "en" })).toBe("Log out");
  });
});
