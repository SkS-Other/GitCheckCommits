import { fireEvent, render, screen } from "@testing-library/react";
import { vi } from "vitest";

vi.mock("../../api/client", () => ({
  api: {
    getGitHubProfileDetail: vi.fn().mockResolvedValue(null),
    syncGitHubProfile: vi.fn(),
    listGitHubProfiles: vi.fn().mockResolvedValue([]),
  },
}));

vi.mock("../charts/EChartBox", () => ({
  EChartBox: ({ className }: { className?: string }) => (
    <div data-testid="mock-compare-echart" className={className} />
  ),
}));

import type { GitHubProfile, GitHubProfileDetail } from "../../api/types";
import { useAppStore } from "../../store/useAppStore";
import { ProfileCompareView } from "./ProfileCompareView";

function makeProfile(id: number, login: string, overrides: Partial<GitHubProfile> = {}): GitHubProfile {
  return {
    id,
    login,
    displayName: login.toUpperCase(),
    avatarUrl: "",
    bio: "",
    company: "",
    location: "",
    blog: "",
    htmlUrl: `https://github.com/${login}`,
    publicRepos: id * 10,
    followers: id * 100,
    following: 5,
    githubCreatedAt: 1700000000,
    isSelf: id === 1,
    hasToken: false,
    lastSyncedAt: 1700000000,
    lastError: "",
    createdAt: 1700000000,
    ...overrides,
  };
}

function makeDetail(profile: GitHubProfile, lang: string, stars: number, commits: number): GitHubProfileDetail {
  return {
    profile,
    repos: [
      {
        profileId: profile.id,
        repoName: "repo",
        fullName: `${profile.login}/repo`,
        description: "",
        language: lang,
        stars,
        forks: 3,
        openIssues: 0,
        isPrivate: false,
        isFork: false,
        cloneUrl: `https://github.com/${profile.login}/repo.git`,
        htmlUrl: `https://github.com/${profile.login}/repo`,
        pushedAt: 1700000000,
        trackedRepoId: null,
        localCommits: 0,
      },
    ],
    activity: [{ profileId: profile.id, dayBucket: "2026-12-20", commits, prs: 0, issues: 0 }],
    totalStars: stars,
    totalForks: 3,
    recentCommits: commits,
    localCommits: 0,
  };
}

describe("ProfileCompareView", () => {
  beforeEach(() => {
    vi.clearAllMocks();
    const p1 = makeProfile(1, "alice");
    const p2 = makeProfile(2, "bob");
    useAppStore.setState({
      viewMode: "compare-profiles",
      profiles: [p1, p2],
      selectedProfileIds: [1, 2],
      profileDetails: {
        1: makeDetail(p1, "TypeScript", 120, 15),
        2: makeDetail(p2, "Rust", 340, 22),
      },
      syncingProfileIds: {},
      settings: { theme: "dark", avatarsOnlineEnabled: true, gitBinaryPath: "" },
    });
  });

  it("renders side-by-side stats for 2 profiles and switches to single profile on View Profile", () => {
    render(<ProfileCompareView />);

    expect(screen.getByText("@alice vs @bob")).toBeTruthy();
    expect(screen.getByTestId("mock-compare-echart")).toBeTruthy();
    expect(screen.getByTestId("compare-card-1")).toBeTruthy();
    expect(screen.getByTestId("compare-card-2")).toBeTruthy();
    expect(screen.getByText("TypeScript")).toBeTruthy();
    expect(screen.getByText("Rust")).toBeTruthy();
    expect(screen.getByText("120")).toBeTruthy();
    expect(screen.getByText("340")).toBeTruthy();

    const viewButtons = screen.getAllByRole("button", { name: "View Profile" });
    fireEvent.click(viewButtons[1]);

    expect(useAppStore.getState().viewMode).toBe("profile");
    expect(useAppStore.getState().selectedProfileIds).toEqual([2]);
  });
});
