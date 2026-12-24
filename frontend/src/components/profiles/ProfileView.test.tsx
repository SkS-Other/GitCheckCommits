import { act, fireEvent, render, screen } from "@testing-library/react";
import { vi } from "vitest";

vi.mock("../../api/client", () => ({
  api: {
    addRemoteRepo: vi.fn(),
    trackGitHubProfileRepo: vi.fn(),
    updateGitHubProfileToken: vi.fn(),
    syncRepo: vi.fn().mockResolvedValue(undefined),
    setSelfGitHubProfile: vi.fn().mockResolvedValue(undefined),
    syncGitHubProfile: vi.fn(),
    getGitHubProfileDetail: vi.fn(),
    listGitHubProfiles: vi.fn().mockResolvedValue([]),
    removeGitHubProfile: vi.fn().mockResolvedValue(undefined),
    listRepos: vi.fn().mockResolvedValue([]),
    listRepoGroups: vi.fn().mockResolvedValue([]),
    listWorkspaces: vi.fn().mockResolvedValue([]),
    listAliases: vi.fn().mockResolvedValue({ groups: [], ungrouped: [], suggestions: [] }),
    listBranches: vi.fn().mockResolvedValue([]),
    getDashboard: vi.fn().mockResolvedValue(null),
  },
}));

vi.mock("../charts/EChartBox", () => ({
  EChartBox: ({ className }: { className?: string }) => (
    <div data-testid="mock-echart" className={className} />
  ),
}));

import { api } from "../../api/client";
import type { GitHubProfile, GitHubProfileDetail, Repository } from "../../api/types";
import { useAppStore } from "../../store/useAppStore";
import { ProfileView } from "./ProfileView";

function makeProfile(overrides: Partial<GitHubProfile> = {}): GitHubProfile {
  return {
    id: 1,
    login: "octocat",
    displayName: "The Octocat",
    avatarUrl: "https://avatars.githubusercontent.com/u/583231",
    bio: "GitHub mascot",
    company: "@github",
    location: "San Francisco",
    blog: "https://github.blog",
    htmlUrl: "https://github.com/octocat",
    publicRepos: 8,
    followers: 1200,
    following: 9,
    githubCreatedAt: 1295965667,
    isSelf: false,
    hasToken: false,
    lastSyncedAt: 1700000000,
    lastError: "",
    createdAt: 1700000000,
    ...overrides,
  };
}

function makeDetail(profile: GitHubProfile): GitHubProfileDetail {
  return {
    profile,
    repos: [
      {
        profileId: profile.id,
        repoName: "hello-world",
        fullName: "octocat/hello-world",
        description: "My first repository",
        language: "TypeScript",
        stars: 150,
        forks: 42,
        openIssues: 3,
        isPrivate: false,
        isFork: false,
        cloneUrl: "https://github.com/octocat/hello-world.git",
        htmlUrl: "https://github.com/octocat/hello-world",
        pushedAt: 1700000000,
        trackedRepoId: null,
        localCommits: 0,
      },
      {
        profileId: profile.id,
        repoName: "spoon-knife",
        fullName: "octocat/spoon-knife",
        description: "Tracked fork repo",
        language: "Go",
        stars: 80,
        forks: 15,
        openIssues: 0,
        isPrivate: false,
        isFork: true,
        cloneUrl: "https://github.com/octocat/spoon-knife.git",
        htmlUrl: "https://github.com/octocat/spoon-knife",
        pushedAt: 1700000000,
        trackedRepoId: 99,
        localCommits: 12,
      },
    ],
    activity: [
      { profileId: profile.id, dayBucket: "2026-12-20", commits: 4, prs: 1, issues: 0 },
      { profileId: profile.id, dayBucket: "2026-12-21", commits: 7, prs: 0, issues: 1 },
    ],
    totalStars: 230,
    totalForks: 57,
    recentCommits: 11,
    localCommits: 12,
  };
}

describe("ProfileView", () => {
  beforeEach(() => {
    vi.clearAllMocks();
    const profile = makeProfile();
    const detail = makeDetail(profile);
    vi.mocked(api.listGitHubProfiles).mockResolvedValue([{ ...profile, isSelf: true }]);
    vi.mocked(api.trackGitHubProfileRepo).mockResolvedValue({
      id: 55,
      name: "hello-world",
      sourceType: "remote",
      sourceLocation: "https://github.com/octocat/hello-world.git",
      cachePath: "/cache/hello-world.git",
      defaultBranch: "main",
      hasToken: false,
      lastSyncedAt: null,
      lastError: "",
      createdAt: 1700000000,
    } satisfies Repository);
    vi.mocked(api.updateGitHubProfileToken).mockResolvedValue({
      ...detail,
      profile: { ...profile, hasToken: true },
    });
    useAppStore.setState({
      viewMode: "profile",
      profiles: [profile],
      selectedProfileIds: [profile.id],
      profileDetails: { [profile.id]: detail },
      syncingProfileIds: {},
      settings: { theme: "dark", avatarsOnlineEnabled: true, gitBinaryPath: "" },
      toast: null,
    });
  });

  it("renders profile metadata, KPIs, chart, languages, and repos", () => {
    render(<ProfileView />);

    expect(screen.getByText("The Octocat")).toBeTruthy();
    expect(screen.getByText("@octocat")).toBeTruthy();
    expect(screen.getByText("GitHub mascot")).toBeTruthy();
    expect(screen.getByText("@github")).toBeTruthy();
    expect(screen.getByText("San Francisco")).toBeTruthy();
    expect(screen.getByText("Public Repos")).toBeTruthy();
    expect(screen.getByText("Total Stars")).toBeTruthy();
    expect(screen.getByText("230")).toBeTruthy();
    expect(screen.getByText("1,200 / 9")).toBeTruthy();
    expect(screen.getByTestId("mock-echart")).toBeTruthy();
    expect(screen.getByText("octocat/hello-world")).toBeTruthy();
    expect(screen.getByText("Tracked (12)")).toBeTruthy();
  });

  it("tracks an untracked repository via api.trackGitHubProfileRepo and api.syncRepo", async () => {
    render(<ProfileView />);

    await act(async () => {
      fireEvent.click(screen.getByRole("button", { name: "Track" }));
      await Promise.resolve();
    });

    await act(async () => {
      fireEvent.click(screen.getByRole("menuitem", { name: /Full stats/i }));
      await Promise.resolve();
      await Promise.resolve();
    });

    expect(api.trackGitHubProfileRepo).toHaveBeenCalledWith(
      1,
      "https://github.com/octocat/hello-world.git",
      "hello-world",
      "full"
    );
    expect(api.syncRepo).toHaveBeenCalledWith(55);
  });

  it("opens inline token form and saves PAT via api.updateGitHubProfileToken", async () => {
    render(<ProfileView />);

    fireEvent.click(screen.getByRole("button", { name: "Connect Token" }));
    expect(screen.getByText("PAT (repo scope) unlocks private repos & activity")).toBeTruthy();

    const input = screen.getByLabelText("GitHub PAT (repo scope)");
    fireEvent.change(input, { target: { value: "ghp_secret123" } });

    await act(async () => {
      fireEvent.click(screen.getByRole("button", { name: "Save" }));
      await Promise.resolve();
      await Promise.resolve();
    });

    expect(api.updateGitHubProfileToken).toHaveBeenCalledWith(1, "ghp_secret123");
  });

  it("sets profile as self via api.setSelfGitHubProfile", async () => {
    render(<ProfileView />);

    await act(async () => {
      fireEvent.click(screen.getByRole("button", { name: "Set as my profile" }));
      await Promise.resolve();
    });

    expect(api.setSelfGitHubProfile).toHaveBeenCalledWith(1);
  });

  it("renders contribution heatmap and streak pills when activity exceeds 14 days", () => {
    const profile = makeProfile();
    const activity = Array.from({ length: 20 }, (_, i) => {
      const day = String(i + 1).padStart(2, "0");
      // Active on days 1..5 (streak 5), gap on day 6, active on days 7..9 (streak 3), gap on day 10..17, active on 18..20 (streak 3)
      const commits = i < 5 ? i + 1 : i >= 6 && i <= 8 ? 2 : i >= 17 ? 4 : 0;
      return { profileId: profile.id, dayBucket: `2026-11-${day}`, commits, prs: 0, issues: 0 };
    });
    useAppStore.setState({
      profileDetails: {
        [profile.id]: {
          ...makeDetail(profile),
          activity,
        },
      },
    });

    render(<ProfileView />);

    expect(screen.getByTestId("contribution-heatmap")).toBeTruthy();
    expect(screen.getByText(/Current streak:/i).textContent).toContain("3d");
    expect(screen.getByText(/Longest streak:/i).textContent).toContain("5d");
  });
});
