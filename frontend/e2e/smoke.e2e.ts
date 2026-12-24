import { expect, test } from "@playwright/test";

test.beforeEach(async ({ page }) => {
  await page.route("**/wails/runtime", async (route) => {
    let body: { object?: number; method?: number; args?: { methodID?: number; args?: unknown[] } | null } = {};
    try {
      body = route.request().postDataJSON();
    } catch {
      body = {};
    }
    if (body.object === 8) {
      await route.fulfill({ status: 200, contentType: "application/json", body: "null" });
      return;
    }
    let result: unknown = null;
    switch (body.args?.methodID) {
      case 1489604760: // CheckGitAvailable
        result = { available: true, version: "git version 2.45.0", binaryPath: "git" };
        break;
      case 2554697378: // GetSettings
        result = {
          theme: "dark",
          avatarsOnlineEnabled: false,
          gitBinaryPath: "",
          autoCheckUpdates: false,
          language: "en",
          customTheme: "",
          autoSyncIntervalMin: 0,
          detectRenames: true,
          timezoneMode: "utc",
        };
        break;
      case 1802013974: // ListRepos
      case 2132097265: // ListRepoGroups
      case 1856021707: // ListWorkspaces
      case 4081225392: // ListGitHubProfiles
      case 1219242339: // ListUnifiedProfiles
      case 928568976: // ListNoiseRules
        result = [];
        break;
      case 410197931: // ListAliases
        result = { groups: [], ungrouped: [], suggestions: [] };
        break;
      case 1480556887: // GetUISession
        result = null;
        break;
      case 1780012486: // GetAppVersion
        result = "1.0.0";
        break;
      case 2347956003: // CheckForUpdate
        result = { available: false };
        break;
      default:
        result = null;
    }
    await route.fulfill({ status: 200, contentType: "application/json", body: JSON.stringify(result) });
  });
});

test("loads the dashboard shell with mocked Wails runtime", async ({ page }) => {
  await page.goto("/");
  await expect(page.getByText("GitCheckCommits").first()).toBeVisible();
  await expect(page.getByText("Add repository").first()).toBeVisible();
  await page.getByRole("button", { name: "Local" }).first().waitFor();
});
