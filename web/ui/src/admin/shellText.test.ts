import { describe, expect, it } from "vitest";
import { adminText, openNavigationText, unavailablePageText } from "./shellText";

const expectedLocales = ["en-US", "zh-TW", "zh-CN", "ja-JP", "ko-KR", "de-DE", "fr-FR", "it-IT", "es-ES", "pt-BR"];

describe("admin shell copy", () => {
  it("provides the same ten locales for shell and accessibility messages", () => {
    for (const resources of [adminText, openNavigationText, unavailablePageText]) {
      expect(Object.keys(resources).sort()).toEqual([...expectedLocales].sort());
    }
  });

  it("provides every English shell key with nonempty text in every locale", () => {
    const keys = Object.keys(adminText["en-US"]).sort();
    for (const text of Object.values(adminText)) {
      expect(Object.keys(text).sort()).toEqual(keys);
      for (const value of Object.values(text)) expect(value.trim().length).toBeGreaterThan(0);
    }
    for (const value of [...Object.values(openNavigationText), ...Object.values(unavailablePageText)]) {
      expect(value.trim().length).toBeGreaterThan(0);
    }
  });
});
