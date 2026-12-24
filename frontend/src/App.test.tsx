import { act, fireEvent, render, screen } from "@testing-library/react";
import { vi } from "vitest";

vi.mock("./api/client", () => ({
  api: {
    checkGitAvailable: vi.fn().mockResolvedValue({ available: true, version: "git 2.50", binaryPath: "git" }),
    getSettings: vi.fn().mockResolvedValue({ theme: "dark", avatarsOnlineEnabled: false, gitBinaryPath: "" }),
    saveSettings: vi.fn().mockResolvedValue(undefined),
    listRepos: vi.fn().mockResolvedValue([]),
    listRepoGroups: vi.fn().mockResolvedValue([]),
    listWorkspaces: vi.fn().mockResolvedValue([]),
    listAliases: vi.fn().mockResolvedValue({ groups: [], ungrouped: [], suggestions: [] }),
    listNoiseRules: vi.fn().mockResolvedValue([]),
    listBranches: vi.fn().mockResolvedValue([]),
    listGitHubProfiles: vi.fn().mockResolvedValue([]),
    listUnifiedProfiles: vi.fn().mockResolvedValue([]),
    createUnifiedProfile: vi.fn(),
    deleteUnifiedProfile: vi.fn().mockResolvedValue(undefined),
    getUISession: vi.fn().mockResolvedValue(null),
    saveUISession: vi.fn().mockResolvedValue(undefined),
    getDashboard: vi.fn().mockResolvedValue(null),
    getContributorDetail: vi.fn(),
    getTeamInsights: vi.fn().mockResolvedValue({
      heatmap: [],
      weekendPct: 0,
      nightPct: 0,
      chronotype: "balanced",
      peakHour: 0,
      peakWeekday: 0,
      totalCommits: 0,
      totalLines: 0,
      churnRatio: 0,
      avgCommitSize: 0,
      hotspots: [],
      ownership: [],
    }),
    getAppVersion: vi.fn().mockResolvedValue("dev"),
    checkForUpdate: vi.fn().mockResolvedValue({
      available: false,
      currentVersion: "dev",
      latestVersion: "dev",
      releaseUrl: "",
      releaseNotes: "",
      assetName: "",
      assetUrl: "",
      checksumsUrl: "",
      publishedAt: "",
    }),
    installUpdate: vi.fn().mockResolvedValue(undefined),
    onSyncProgress: vi.fn().mockReturnValue(() => {}),
    onUpdateProgress: vi.fn(() => () => {}),
  },
}));

vi.mock("./components/charts/LanguageChart", () => ({
  LanguageChart: () => <div data-testid="language-chart" />,
}));

import { api } from "./api/client";
import type { ContributorDetailResponse } from "./api/types";
import { useAppStore } from "./store/useAppStore";
import { App } from "./App";
import { ContributorDrawer } from "./components/drilldown/ContributorDrawer";
import { TeamInsightsPanel } from "./components/dashboard/TeamInsightsPanel";

function deferred<T>() {
  let resolve!: (val: T) => void;
  let reject!: (err: unknown) => void;
  const promise = new Promise<T>((res, rej) => {
    resolve = res;
    reject = rej;
  });
  return { promise, resolve, reject };
}

describe("App empty state and banners", () => {
  beforeEach(() => {
    vi.clearAllMocks();
    vi.mocked(api.checkGitAvailable).mockResolvedValue({ available: true, version: "git 2.50", binaryPath: "git" });
    vi.mocked(api.getSettings).mockResolvedValue({ theme: "dark", avatarsOnlineEnabled: false, gitBinaryPath: "" });
    vi.mocked(api.listRepos).mockResolvedValue([]);
    vi.mocked(api.listRepoGroups).mockResolvedValue([]);
    vi.mocked(api.listWorkspaces).mockResolvedValue([]);
    vi.mocked(api.listAliases).mockResolvedValue({ groups: [], ungrouped: [], suggestions: [] });
    vi.mocked(api.listNoiseRules).mockResolvedValue([]);
    vi.mocked(api.listGitHubProfiles).mockResolvedValue([]);
    vi.mocked(api.getAppVersion).mockResolvedValue("dev");
    vi.mocked(api.onSyncProgress).mockReturnValue(() => {});
    vi.mocked(api.onUpdateProgress).mockReturnValue(() => {});

    useAppStore.setState({
      gitStatus: null,
      settings: { theme: "dark", avatarsOnlineEnabled: false, gitBinaryPath: "", autoCheckUpdates: true },
      repos: [],
      repoGroups: [],
      selectedRepoIds: [],
      workspaces: [],
      branches: [],
      aliases: null,
      noiseRules: [],
      dashboard: null,
      loadingDashboard: false,
      syncProgress: {},
      toast: null,
      activeAuthorKey: null,
      appVersion: "dev",
      updateInfo: null,
      updateProgress: null,
      checkingUpdate: false,
      installingUpdate: false,
      updateDismissed: false,
    });
  });

  it("shows dashboard skeleton while the first dashboard request is loading", async () => {
    useAppStore.setState({
      repos: [{
        id: 1, name: "repo", sourceType: "local", sourceLocation: "/repo", cachePath: "/repo",
        defaultBranch: "main", hasToken: false, lastSyncedAt: null, lastError: "", createdAt: 1700000000,
      }],
      selectedRepoIds: [1],
      dashboard: null,
      loadingDashboard: true,
    });
    render(<App />);
    expect(screen.getByTestId("dashboard-skeleton")).toBeTruthy();
  });

  it("renders onboarding prompt when no repositories are added", async () => {
    render(<App />);
    expect(await screen.findByText(/Add a local Git folder/i)).toBeTruthy();
    expect(screen.queryByText(/Git executable not found in PATH/i)).toBeNull();
    expect(screen.getByRole("button", { name: "Add repository" })).toBeTruthy();
    expect(screen.getByRole("button", { name: "Add GitHub/GitLab profile" })).toBeTruthy();
  });

  it("renders git-not-found banner and opens settings modal from it (dismissible via Escape)", async () => {
    vi.mocked(api.checkGitAvailable).mockResolvedValueOnce({ available: false, version: "", binaryPath: "" });

    render(<App />);

    expect(await screen.findByText(/Git executable not found in PATH/i)).toBeTruthy();
    const openSettingsBtn = screen.getByRole("button", { name: "Open Settings" });
    fireEvent.click(openSettingsBtn);

    expect(screen.getByText("Custom git binary path (leave empty for PATH)")).toBeTruthy();

    fireEvent.keyDown(document, { key: "Escape" });
    expect(screen.queryByText("Custom git binary path (leave empty for PATH)")).toBeNull();
  });

  it("renders update banner when updateInfo.available is true and allows dismissing it", async () => {
    useAppStore.setState({
      updateInfo: {
        available: true,
        currentVersion: "1.0.0",
        latestVersion: "1.2.0",
        releaseUrl: "https://github.com/krl76/GitCheckCommits/releases/tag/v1.2.0",
        releaseNotes: "Bug fixes",
        assetName: "GitCheckCommits-windows-amd64.exe",
        assetUrl: "https://example.com/asset.exe",
        checksumsUrl: "https://example.com/checksums.txt",
        publishedAt: "2026-12-22T00:00:00Z",
      },
      updateDismissed: false,
    });

    render(<App />);

    expect(await screen.findByText(/1\.2\.0/)).toBeTruthy();
    expect(screen.getByText(/Current version: 1\.0\.0/)).toBeTruthy();
    const link = screen.getByRole("link", { name: "Release notes" });
    expect(link.getAttribute("href")).toBe("https://github.com/krl76/GitCheckCommits/releases/tag/v1.2.0");

    fireEvent.click(screen.getByRole("button", { name: "Dismiss update" }));
    expect(screen.queryByText(/New version/i)).toBeNull();
  });
});

describe("ContributorDrawer", () => {
  beforeEach(() => {
    vi.clearAllMocks();
    useAppStore.setState({
      selectedRepoIds: [1],
      activeAuthorKey: null,
      toast: null,
      dashboard: null,
      settings: { theme: "dark", avatarsOnlineEnabled: false, gitBinaryPath: "" },
    });
  });

  it("resets tab to commits when activeAuthorKey changes and dismisses on Escape", async () => {
    vi.mocked(api.getContributorDetail).mockResolvedValue({
      summary: {
        key: "alice@example.com",
        groupId: 0,
        rank: 1,
        displayName: "Alice",
        primaryEmail: "alice@example.com",
        avatarColor: "#1f6feb",
        commits: 5,
        additions: 100,
        deletions: 20,
        series: [],
        repoBreakdown: [],
      },
      commits: [],
      topDirectories: [],
      topFiles: [],
      languages: [],
    });

    useAppStore.setState({ activeAuthorKey: "alice@example.com" });
    render(<ContributorDrawer />);

    expect(await screen.findByText("Alice")).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Files & Directories" }));
    expect(screen.getByText("Top Directories")).toBeTruthy();

    vi.mocked(api.getContributorDetail).mockResolvedValueOnce({
      summary: {
        key: "bob@example.com",
        groupId: 0,
        rank: 2,
        displayName: "Bob",
        primaryEmail: "bob@example.com",
        avatarColor: "#3fb950",
        commits: 2,
        additions: 10,
        deletions: 5,
        series: [],
        repoBreakdown: [],
      },
      commits: [],
      topDirectories: [],
      topFiles: [],
      languages: [],
    });

    act(() => {
      useAppStore.setState({ activeAuthorKey: "bob@example.com" });
    });
    expect(await screen.findByText("Bob")).toBeTruthy();
    expect(screen.getByPlaceholderText("Search commit message or SHA...")).toBeTruthy();

    fireEvent.keyDown(document, { key: "Escape" });
    expect(useAppStore.getState().activeAuthorKey).toBeNull();
  });

  it("surfaces fetch errors in the drawer and toast", async () => {
    vi.mocked(api.getContributorDetail).mockRejectedValueOnce(new Error("sqlite query failed"));

    useAppStore.setState({ activeAuthorKey: "alice@example.com" });
    render(<ContributorDrawer />);

    expect(await screen.findByText("Failed to load contributor")).toBeTruthy();
    expect(screen.getByText(/sqlite query failed/)).toBeTruthy();
    expect(useAppStore.getState().toast).toContain("sqlite query failed");
  });


  it("does not refetch contributor detail or insights when only the dashboard object changes", async () => {
    vi.mocked(api.getContributorDetail).mockResolvedValue({
      summary: {
        key: "alice@example.com", groupId: 0, rank: 1, displayName: "Alice",
        primaryEmail: "alice@example.com", avatarColor: "#1f6feb", commits: 1,
        additions: 10, deletions: 2, series: [], repoBreakdown: [],
      },
      commits: [],
      topDirectories: [],
      topFiles: [],
      languages: [],
    });
    useAppStore.setState({ activeAuthorKey: "alice@example.com", selectedRepoIds: [1] });
    const { unmount } = render(<ContributorDrawer />);
    await act(async () => { await Promise.resolve(); });
    expect(api.getContributorDetail).toHaveBeenCalledTimes(1);
    act(() => { useAppStore.setState({ dashboard: { totalCommits: 5 } as never }); });
    await act(async () => { await Promise.resolve(); });
    expect(api.getContributorDetail).toHaveBeenCalledTimes(1);
    unmount();

    vi.clearAllMocks();
    useAppStore.setState({ selectedRepoIds: [1], dashboard: null });
    render(<TeamInsightsPanel />);
    await act(async () => { await Promise.resolve(); });
    expect(api.getTeamInsights).toHaveBeenCalledTimes(1);
    act(() => { useAppStore.setState({ dashboard: { totalCommits: 5 } as never }); });
    await act(async () => { await Promise.resolve(); });
    expect(api.getTeamInsights).toHaveBeenCalledTimes(1);
  });

  it("shows What's new once after the app version changes", async () => {
    vi.mocked(api.getSettings).mockResolvedValueOnce({
      theme: "dark",
      avatarsOnlineEnabled: false,
      gitBinaryPath: "",
      lastSeenVersion: "v2.2.0",
    });
    vi.mocked(api.getAppVersion).mockResolvedValueOnce("v2.2.1");
    render(<App />);
    expect(await screen.findByRole("dialog", { name: "What's new" })).toBeTruthy();
    expect(screen.getByText("v2.2.1")).toBeTruthy();
    expect(api.saveSettings).toHaveBeenCalledWith(expect.objectContaining({ lastSeenVersion: "v2.2.1" }));
  });

  it("opens the keyboard shortcuts help with ? and ignores it while typing", async () => {
    render(<App />);
    fireEvent.keyDown(document, { key: "?" });
    expect(screen.getByRole("dialog", { name: "Keyboard shortcuts" })).toBeTruthy();
    fireEvent.keyDown(document, { key: "Escape" });
    expect(screen.queryByRole("dialog", { name: "Keyboard shortcuts" })).toBeNull();

    const input = document.createElement("input");
    document.body.appendChild(input);
    fireEvent.keyDown(input, { key: "?" });
    expect(screen.queryByRole("dialog", { name: "Keyboard shortcuts" })).toBeNull();
    input.remove();
  });

  it("keeps the same commit search input mounted and focused across debounced re-fetches", async () => {
    vi.useFakeTimers();
    try {
      const makeDetail = (subjects: string[]): ContributorDetailResponse => ({
        summary: {
          key: "alice@example.com",
          groupId: 0,
          rank: 1,
          displayName: "Alice",
          primaryEmail: "alice@example.com",
          avatarColor: "#1f6feb",
          commits: subjects.length,
          additions: 100,
          deletions: 20,
          series: [],
          repoBreakdown: [],
        },
        commits: subjects.map((subject, i) => ({
          repoId: 1,
          repoName: "repo",
          sha: `abc000${i}`,
          shortSha: `abc000${i}`,
          authoredAt: 1700000000 + i,
          subject,
          isMerge: false,
          additions: 10,
          deletions: 2,
          files: [],
        })),
        topDirectories: [],
        topFiles: [],
        languages: [],
      });

      vi.mocked(api.getContributorDetail).mockResolvedValueOnce(makeDetail(["Initial commit"]));

      useAppStore.setState({ activeAuthorKey: "alice@example.com" });
      render(<ContributorDrawer />);

      await act(async () => {
        await Promise.resolve();
      });

      expect(screen.getByText("Initial commit")).toBeTruthy();

      const inputEl = screen.getByPlaceholderText("Search commit message or SHA...") as HTMLInputElement;
      inputEl.focus();
      expect(document.activeElement).toBe(inputEl);

      const pendingSearch = deferred<ContributorDetailResponse>();
      vi.mocked(api.getContributorDetail).mockReturnValueOnce(pendingSearch.promise);

      fireEvent.change(inputEl, { target: { value: "f" } });
      act(() => {
        vi.advanceTimersByTime(100);
      });
      expect(api.getContributorDetail).toHaveBeenCalledTimes(1);

      fireEvent.change(inputEl, { target: { value: "fix" } });
      act(() => {
        vi.advanceTimersByTime(150);
      });

      expect(api.getContributorDetail).toHaveBeenCalledTimes(2);
      expect(api.getContributorDetail).toHaveBeenLastCalledWith(
        expect.objectContaining({ authorKey: "alice@example.com", searchText: "fix" })
      );

      // Input stays mounted and focused while loading is active
      expect(screen.getByText("Loading...")).toBeTruthy();
      expect(screen.getByPlaceholderText("Search commit message or SHA...")).toBe(inputEl);
      expect(document.activeElement).toBe(inputEl);

      await act(async () => {
        pendingSearch.resolve(makeDetail(["Fix search focus bug"]));
        await Promise.resolve();
      });

      expect(screen.queryByText("Loading...")).toBeNull();
      expect(screen.getByText("Fix search focus bug")).toBeTruthy();
      expect(screen.getByPlaceholderText("Search commit message or SHA...")).toBe(inputEl);
      expect(document.activeElement).toBe(inputEl);
    } finally {
      vi.useRealTimers();
    }
  });
});
