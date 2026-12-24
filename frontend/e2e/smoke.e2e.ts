import { expect, test } from "@playwright/test";

test.beforeEach(async ({ page }) => {
  await page.addInitScript(() => {
    const app = new Proxy(
      {},
      {
        get: (_target, prop) => async (...args: unknown[]) => {
          switch (prop) {
            case "CheckGitAvailable":
              return { available: true, version: "git version 2.45.0", binaryPath: "git" };
            case "GetSettings":
              return {
                theme: "dark",
                avatarsOnlineEnabled: false,
                gitBinaryPath: "",
                autoCheckUpdates: false,
                language: "en",
                customTheme: "",
                autoSyncIntervalMin: 0,
              };
            case "ListRepos":
            case "ListRepoGroups":
            case "ListWorkspaces":
            case "ListGitHubProfiles":
            case "ListUnifiedProfiles":
            case "ListNoiseRules":
              return [];
            case "ListAliases":
              return { groups: [], ungrouped: [], suggestions: [] };
            case "GetUISession":
              return null;
            case "GetAppVersion":
              return "1.0.0";
            case "CheckForUpdate":
              return { available: false };
            default:
              void args;
              return null;
          }
        },
      }
    );
    const runtime = new Proxy(
      {},
      {
        get: () => () => () => {},
      }
    );
    (window as unknown as { go: unknown; runtime: unknown }).go = { main: { App: app } };
    (window as unknown as { go: unknown; runtime: unknown }).runtime = runtime;
  });
});

test("loads the dashboard shell with mocked Wails bindings", async ({ page }) => {
  await page.goto("/");
  await expect(page.getByText("GitCheckCommits").first()).toBeVisible();
  await expect(page.getByText("Add repository").first()).toBeVisible();
  await page.getByRole("button", { name: "Local" }).first().waitFor();
});
