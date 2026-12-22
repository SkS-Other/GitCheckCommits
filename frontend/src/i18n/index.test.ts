import { describe, expect, it } from "vitest";
import { LANGUAGE_OPTIONS, translate, type TranslationKey } from "./index";

const ALL_KEYS: TranslationKey[] = [
  "local",
  "remote",
  "workspaces",
  "repositories",
  "ungrouped",
  "profiles",
  "sync",
  "authorAliases",
  "noiseFilter",
  "settings",
  "supportStar",
  "newGroup",
  "autoGroup",
  "addProfile",
  "compare",
  "myProfile",
  "me",
  "settingsTitle",
  "theme",
  "customTheme",
  "resetToDark",
  "language",
  "avatarsOnline",
  "gitBinaryPath",
  "autoCheckUpdates",
  "checkForUpdates",
  "checking",
  "upToDate",
  "updates",
  "save",
  "cancel",
  "supportTitle",
  "supportDesc",
  "starOnGitHub",
  "donateHint",
  "copyAddress",
  "copied",
  "close",
  "updateAvailable",
  "releaseNotes",
  "updateAndRestart",
  "updating",
  "emptySubtitle",
  "signInWithGitHub",
  "enterCodeOnGitHub",
  "waitingForAuth",
  "copyCode",
  "openGitHub",
  "signedInAs",
];

describe("i18n", () => {
  it("exposes all 4 supported languages", () => {
    expect(LANGUAGE_OPTIONS.map((l) => l.code)).toEqual(["en", "ru", "es", "zh"]);
  });

  it("returns non-empty translations for every key across en, ru, es, zh", () => {
    for (const lang of ["en", "ru", "es", "zh"] as const) {
      for (const key of ALL_KEYS) {
        const value = translate(lang, key);
        expect(typeof value).toBe("string");
        expect(value.trim().length).toBeGreaterThan(0);
      }
    }
  });

  it("falls back to English for unknown or missing language codes", () => {
    expect(translate("fr", "settingsTitle")).toBe(translate("en", "settingsTitle"));
    expect(translate(undefined, "supportStar")).toBe(translate("en", "supportStar"));
    expect(translate("", "save")).toBe(translate("en", "save"));
  });
});
