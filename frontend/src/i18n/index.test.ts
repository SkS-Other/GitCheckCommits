import { describe, expect, it } from "vitest";
import { LANGUAGE_OPTIONS, formatPlural, translate, type TranslationKey } from "./index";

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
  "quickSwitcherLabel",
  "quickSwitcherPlaceholder",
  "quickSwitcherAriaLabel",
  "quickSwitcherEmpty",
  "repoBadge",
  "profileBadge",
  "searchReposPlaceholder",
  "searchReposAria",
  "errorsFilter",
  "dropRepoHere",
  "remoteCommitsLabel",
  "cancelSync",
  "expandSidebar",
  "addLocalRepo",
  "addRemoteUrl",
  "deleteWorkspace",
  "groupNamePlaceholder",
  "includeSelected",
  "create",
  "syncGroup",
  "deleteGroup",
  "saveGroupAsPlaceholder",
  "tokenBtn",
  "patBlankToClear",
  "syncProfile",
  "removeProfile",
  "addGitHubProfile",
  "currentVersion",
  "settingsSaved",
  "colorCanvas",
  "colorSurface",
  "colorElevated",
  "colorBorder",
  "colorText",
  "colorMuted",
  "colorAccent",
  "colorAdditions",
  "colorDeletions",
  "previousSlide",
  "nextSlide",
  "heatmapLess",
  "heatmapMore",
  "dayMon",
  "dayTue",
  "dayWed",
  "dayThu",
  "dayFri",
  "daySat",
  "daySun",
  "deletionsOverAdditions",
  "commitsColumn",
  "commitSingular",
  "selectProfileHint",
  "pushedLabel",
  "trackingBtn",
  "contributionSingular",
  "contributionsLower",
  "moreCount",
  "repoSingular",
  "reposLower",
  "clearSelectedDay",
  "activityFromDate",
  "activityToDate",
  "copyBtn",
  "selectProfilesToCompare",
  "cardActions",
  "viewDetails",
  "mergeAlias",
  "exportCardPng",
];

describe("i18n plural formatting", () => {
  it("formats ICU plural categories per locale", () => {
    const enTemplate = "{count, plural, one {# commit} other {# commits}}";
    const ruTemplate = "{count, plural, one {# коммит} few {# коммита} many {# коммитов} other {# коммита}}";
    expect(formatPlural("en", enTemplate, 1)).toBe("1 commit");
    expect(formatPlural("en", enTemplate, 2)).toBe("2 commits");
    expect(formatPlural("ru", ruTemplate, 1)).toBe("1 коммит");
    expect(formatPlural("ru", ruTemplate, 2)).toBe("2 коммита");
    expect(formatPlural("ru", ruTemplate, 5)).toBe("5 коммитов");
    expect(formatPlural("ru", ruTemplate, 21)).toBe("21 коммит");
  });
});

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
