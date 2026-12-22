import { act, fireEvent, render, screen } from "@testing-library/react";
import { vi } from "vitest";

vi.mock("../../api/client", () => ({
  api: {
    pickLocalDirectory: vi.fn(),
    addLocalRepo: vi.fn(),
    saveWorkspace: vi.fn(),
    deleteWorkspace: vi.fn(),
    removeRepo: vi.fn(),
    syncRepo: vi.fn().mockResolvedValue(undefined),
    syncRepos: vi.fn().mockResolvedValue(undefined),
    cancelSync: vi.fn().mockResolvedValue(undefined),
    updateRemoteToken: vi.fn().mockResolvedValue(undefined),
    listRepos: vi.fn().mockResolvedValue([]),
    listWorkspaces: vi.fn().mockResolvedValue([]),
    listAliases: vi.fn().mockResolvedValue({ groups: [], ungrouped: [], suggestions: [] }),
    listBranches: vi.fn().mockResolvedValue([]),
    listGitHubProfiles: vi.fn().mockResolvedValue([]),
    addGitHubProfile: vi.fn(),
    syncGitHubProfile: vi.fn(),
    getGitHubProfileDetail: vi.fn().mockResolvedValue(null),
    setSelfGitHubProfile: vi.fn().mockResolvedValue(undefined),
    removeGitHubProfile: vi.fn().mockResolvedValue(undefined),
    getDashboard: vi.fn().mockResolvedValue(null),
    listRepoGroups: vi.fn().mockResolvedValue([]),
    createRepoGroup: vi.fn(),
    updateRepoGroup: vi.fn().mockResolvedValue(undefined),
    deleteRepoGroup: vi.fn().mockResolvedValue(undefined),
    reorderRepoGroups: vi.fn().mockResolvedValue(undefined),
    moveRepos: vi.fn().mockResolvedValue(undefined),
    autoGroupReposByOwner: vi.fn().mockResolvedValue(0),
  },
}));

import { api } from "../../api/client";
import type { GitHubProfile, RepoGroup, Repository } from "../../api/types";
import { useAppStore } from "../../store/useAppStore";
import { Sidebar } from "./Sidebar";

function makeGroup(overrides: Partial<RepoGroup> = {}): RepoGroup {
  return {
    id: 1,
    name: "Frontend",
    color: "#58a6ff",
    collapsed: false,
    sortOrder: 0,
    createdAt: 1700000000,
    ...overrides,
  };
}

function makeDataTransfer() {
  const data = new Map<string, string>();
  return {
    setData: (type: string, value: string) => {
      data.set(type, value);
    },
    getData: (type: string) => data.get(type) ?? "",
    types: [] as string[],
    effectAllowed: "move",
    dropEffect: "move",
  };
}

function makeRemoteRepo(overrides: Partial<Repository> = {}): Repository {
  return {
    id: 7,
    name: "private-repo",
    sourceType: "remote",
    sourceLocation: "https://github.com/org/private-repo.git",
    cachePath: "/cache/private-repo.git",
    defaultBranch: "main",
    hasToken: false,
    lastSyncedAt: null,
    lastError: "git error: Authentication failed",
    createdAt: 1700000000,
    ...overrides,
  };
}

describe("Sidebar", () => {
  beforeEach(() => {
    vi.clearAllMocks();
    vi.mocked(api.updateRemoteToken).mockResolvedValue(undefined);
    vi.mocked(api.syncRepo).mockResolvedValue(undefined);
    vi.mocked(api.cancelSync).mockResolvedValue(undefined);
    vi.mocked(api.listRepos).mockResolvedValue([]);
    vi.mocked(api.listWorkspaces).mockResolvedValue([]);
    vi.mocked(api.listAliases).mockResolvedValue({ groups: [], ungrouped: [], suggestions: [] });
    vi.mocked(api.listBranches).mockResolvedValue([]);
    vi.mocked(api.listGitHubProfiles).mockResolvedValue([]);
    vi.mocked(api.getDashboard).mockResolvedValue(null as never);
    vi.mocked(api.listRepoGroups).mockResolvedValue([]);
    vi.mocked(api.createRepoGroup).mockResolvedValue(makeGroup());
    vi.mocked(api.updateRepoGroup).mockResolvedValue(undefined);
    vi.mocked(api.deleteRepoGroup).mockResolvedValue(undefined);
    vi.mocked(api.reorderRepoGroups).mockResolvedValue(undefined);
    vi.mocked(api.moveRepos).mockResolvedValue(undefined);
    vi.mocked(api.autoGroupReposByOwner).mockResolvedValue(0);
    useAppStore.setState({
      viewMode: "dashboard",
      repos: [],
      repoGroups: [],
      selectedRepoIds: [],
      profiles: [],
      selectedProfileIds: [],
      profileDetails: {},
      syncingProfileIds: {},
      workspaces: [],
      aliases: null,
      syncProgress: {},
      toast: null,
    });
  });

  it("renders inline masked password input for PAT recovery without calling window.prompt", async () => {
    const promptSpy = vi.spyOn(window, "prompt").mockImplementation(() => "should-not-be-called");
    try {
      useAppStore.setState({
        repos: [makeRemoteRepo()],
        selectedRepoIds: [7],
      });

      render(
        <Sidebar
          onOpenAddRemote={vi.fn()}
          onOpenAliases={vi.fn()}
          onOpenNoise={vi.fn()}
          onOpenSettings={vi.fn()}
        />
      );

      fireEvent.click(screen.getByRole("button", { name: "Token" }));
      expect(promptSpy).not.toHaveBeenCalled();

      const input = screen.getByLabelText("Personal Access Token for private-repo") as HTMLInputElement;
      expect(input.type).toBe("password");

      fireEvent.change(input, { target: { value: "  ghp_new_secret_token  " } });
      await act(async () => {
        fireEvent.click(screen.getByRole("button", { name: "Save" }));
        await Promise.resolve();
      });

      expect(promptSpy).not.toHaveBeenCalled();
      expect(api.updateRemoteToken).toHaveBeenCalledWith(7, "ghp_new_secret_token");
      expect(api.syncRepo).toHaveBeenCalledWith(7);
      expect(screen.queryByLabelText("Personal Access Token for private-repo")).toBeNull();
    } finally {
      promptSpy.mockRestore();
    }
  });

  it("cancels inline PAT editor without updating token", () => {
    useAppStore.setState({
      repos: [makeRemoteRepo()],
      selectedRepoIds: [7],
    });

    render(
      <Sidebar
        onOpenAddRemote={vi.fn()}
        onOpenAliases={vi.fn()}
        onOpenNoise={vi.fn()}
        onOpenSettings={vi.fn()}
      />
    );

    fireEvent.click(screen.getByRole("button", { name: "Token" }));
    const input = screen.getByLabelText("Personal Access Token for private-repo") as HTMLInputElement;
    fireEvent.change(input, { target: { value: "ghp_partial" } });
    fireEvent.click(screen.getByRole("button", { name: "Cancel" }));

    expect(screen.queryByLabelText("Personal Access Token for private-repo")).toBeNull();
    expect(api.updateRemoteToken).not.toHaveBeenCalled();
    expect(api.syncRepo).not.toHaveBeenCalled();
  });

  it("keeps cancel sync button visible when repository is busy", () => {
    useAppStore.setState({
      repos: [makeRemoteRepo({ lastError: "" })],
      selectedRepoIds: [7],
      syncProgress: {
        7: {
          repoId: 7,
          stage: "indexing",
          processedCommits: 10,
          message: "Indexing main (10 commits)...",
        },
      },
    });

    render(
      <Sidebar
        onOpenAddRemote={vi.fn()}
        onOpenAliases={vi.fn()}
        onOpenNoise={vi.fn()}
        onOpenSettings={vi.fn()}
      />
    );

    const cancelButton = screen.getByTitle("Cancel sync");
    const actionContainer = cancelButton.parentElement;
    expect(actionContainer?.className).toContain("opacity-100");
    expect(actionContainer?.className).not.toContain("opacity-0");

    fireEvent.click(cancelButton);
    expect(api.cancelSync).toHaveBeenCalledWith(7);
  });

  it("renders groups and ungrouped repos, shows group repo count, and toggles collapse", async () => {
    const group = makeGroup({ id: 10, name: "Web Apps", collapsed: false });
    const repoA = makeRemoteRepo({ id: 1, name: "web-ui", groupId: 10, sortOrder: 0, lastError: "" });
    const repoB = makeRemoteRepo({ id: 2, name: "cli-tool", groupId: null, sortOrder: 0, lastError: "" });
    useAppStore.setState({
      repoGroups: [group],
      repos: [repoA, repoB],
      selectedRepoIds: [],
    });

    render(
      <Sidebar
        onOpenAddRemote={vi.fn()}
        onOpenAliases={vi.fn()}
        onOpenNoise={vi.fn()}
        onOpenSettings={vi.fn()}
      />
    );

    expect(screen.getByTestId("group-header-10")).toBeTruthy();
    expect(screen.getByText("Web Apps")).toBeTruthy();
    expect(screen.getByText("(1)")).toBeTruthy();
    expect(screen.getByTestId("ungrouped-drop-zone")).toBeTruthy();
    expect(screen.getByText("web-ui")).toBeTruthy();
    expect(screen.getByText("cli-tool")).toBeTruthy();

    await act(async () => {
      fireEvent.click(screen.getByRole("button", { name: "Collapse Web Apps" }));
      await Promise.resolve();
    });

    expect(api.updateRepoGroup).toHaveBeenCalledWith(10, "Web Apps", "#58a6ff", true);
    expect(screen.queryByText("web-ui")).toBeNull();
  });

  it("shows indeterminate group checkbox when partially selected and toggles all members on click", async () => {
    const group = makeGroup({ id: 10, name: "Web Apps" });
    const repoA = makeRemoteRepo({ id: 1, name: "web-ui", groupId: 10, sortOrder: 0, lastError: "" });
    const repoB = makeRemoteRepo({ id: 2, name: "web-api", groupId: 10, sortOrder: 1, lastError: "" });
    useAppStore.setState({
      repoGroups: [group],
      repos: [repoA, repoB],
      selectedRepoIds: [1],
    });

    render(
      <Sidebar
        onOpenAddRemote={vi.fn()}
        onOpenAliases={vi.fn()}
        onOpenNoise={vi.fn()}
        onOpenSettings={vi.fn()}
      />
    );

    const groupCheckbox = screen.getByLabelText("Select group Web Apps") as HTMLInputElement;
    expect(groupCheckbox.checked).toBe(false);
    expect(groupCheckbox.indeterminate).toBe(true);

    await act(async () => {
      fireEvent.click(groupCheckbox);
      await Promise.resolve();
    });
    expect(useAppStore.getState().selectedRepoIds).toEqual([1, 2]);
  });

  it("creates a new group from the inline form", async () => {
    const created = makeGroup({ id: 42, name: "Backend", color: "" });
    vi.mocked(api.createRepoGroup).mockResolvedValue(created);
    vi.mocked(api.listRepoGroups).mockResolvedValue([created]);
    useAppStore.setState({
      repos: [makeRemoteRepo({ id: 1, name: "api-server", lastError: "" })],
      repoGroups: [],
      selectedRepoIds: [],
    });

    render(
      <Sidebar
        onOpenAddRemote={vi.fn()}
        onOpenAliases={vi.fn()}
        onOpenNoise={vi.fn()}
        onOpenSettings={vi.fn()}
      />
    );

    fireEvent.click(screen.getByRole("button", { name: "New group" }));
    const input = screen.getByPlaceholderText("Group name");
    fireEvent.change(input, { target: { value: "  Backend  " } });

    await act(async () => {
      fireEvent.click(screen.getByRole("button", { name: "Create" }));
      await Promise.resolve();
    });

    expect(api.createRepoGroup).toHaveBeenCalledWith("Backend", "");
  });

  it("renames and deletes a group", async () => {
    const group = makeGroup({ id: 10, name: "Old Name", color: "#58a6ff" });
    useAppStore.setState({
      repoGroups: [group],
      repos: [makeRemoteRepo({ id: 1, name: "repo-1", groupId: 10, sortOrder: 0, lastError: "" })],
    });

    render(
      <Sidebar
        onOpenAddRemote={vi.fn()}
        onOpenAliases={vi.fn()}
        onOpenNoise={vi.fn()}
        onOpenSettings={vi.fn()}
      />
    );

    fireEvent.click(screen.getByTitle("Rename group"));
    const input = screen.getByDisplayValue("Old Name");
    fireEvent.change(input, { target: { value: "New Name" } });
    await act(async () => {
      fireEvent.keyDown(input, { key: "Enter" });
      await Promise.resolve();
    });

    expect(api.updateRepoGroup).toHaveBeenCalledWith(10, "New Name", "#58a6ff", false);

    await act(async () => {
      fireEvent.click(screen.getByTitle("Delete group"));
      await Promise.resolve();
    });

    expect(api.deleteRepoGroup).toHaveBeenCalledWith(10);
  });

  it("drags a repo onto a group header and calls moveRepos with target groupId", async () => {
    const group = makeGroup({ id: 10, name: "Frontend" });
    const repoA = makeRemoteRepo({ id: 1, name: "ui", groupId: 10, sortOrder: 0, lastError: "" });
    const repoB = makeRemoteRepo({ id: 2, name: "docs", groupId: null, sortOrder: 0, lastError: "" });
    useAppStore.setState({
      repoGroups: [group],
      repos: [repoA, repoB],
    });

    render(
      <Sidebar
        onOpenAddRemote={vi.fn()}
        onOpenAliases={vi.fn()}
        onOpenNoise={vi.fn()}
        onOpenSettings={vi.fn()}
      />
    );

    const dataTransfer = makeDataTransfer();
    const repoRow = screen.getByTestId("repo-row-2");
    const groupHeader = screen.getByTestId("group-header-10");

    fireEvent.dragStart(repoRow, { dataTransfer });
    fireEvent.dragOver(groupHeader, { dataTransfer });
    await act(async () => {
      fireEvent.drop(groupHeader, { dataTransfer });
      await Promise.resolve();
    });

    expect(api.moveRepos).toHaveBeenCalledWith(10, [1, 2]);
  });

  it("drags a repo onto ungrouped-drop-zone and calls moveRepos with null", async () => {
    const group = makeGroup({ id: 10, name: "Frontend" });
    const repoA = makeRemoteRepo({ id: 1, name: "ui", groupId: 10, sortOrder: 0, lastError: "" });
    const repoB = makeRemoteRepo({ id: 2, name: "docs", groupId: null, sortOrder: 0, lastError: "" });
    useAppStore.setState({
      repoGroups: [group],
      repos: [repoA, repoB],
    });

    render(
      <Sidebar
        onOpenAddRemote={vi.fn()}
        onOpenAliases={vi.fn()}
        onOpenNoise={vi.fn()}
        onOpenSettings={vi.fn()}
      />
    );

    const dataTransfer = makeDataTransfer();
    const repoRow = screen.getByTestId("repo-row-1");
    const ungroupedZone = screen.getByTestId("ungrouped-drop-zone");

    fireEvent.dragStart(repoRow, { dataTransfer });
    fireEvent.dragOver(ungroupedZone, { dataTransfer });
    await act(async () => {
      fireEvent.drop(ungroupedZone, { dataTransfer });
      await Promise.resolve();
    });

    expect(api.moveRepos).toHaveBeenCalledWith(null, [2, 1]);
  });

  it("drags a group header onto another group header and calls reorderRepoGroups", async () => {
    const g1 = makeGroup({ id: 10, name: "Alpha", sortOrder: 0 });
    const g2 = makeGroup({ id: 20, name: "Beta", sortOrder: 1 });
    useAppStore.setState({
      repoGroups: [g1, g2],
      repos: [],
    });

    render(
      <Sidebar
        onOpenAddRemote={vi.fn()}
        onOpenAliases={vi.fn()}
        onOpenNoise={vi.fn()}
        onOpenSettings={vi.fn()}
      />
    );

    const dataTransfer = makeDataTransfer();
    const header1 = screen.getByTestId("group-header-10");
    const header2 = screen.getByTestId("group-header-20");

    fireEvent.dragStart(header1, { dataTransfer });
    fireEvent.dragOver(header2, { dataTransfer, clientY: 100 });
    await act(async () => {
      fireEvent.drop(header2, { dataTransfer, clientY: 100 });
      await Promise.resolve();
    });

    expect(api.reorderRepoGroups).toHaveBeenCalledWith([20, 10]);
  });

  it("adds a GitHub profile from the inline sidebar form", async () => {
    const created: GitHubProfile = {
      id: 5,
      login: "torvalds",
      displayName: "Linus Torvalds",
      avatarUrl: "",
      bio: "",
      company: "",
      location: "",
      blog: "",
      htmlUrl: "https://github.com/torvalds",
      publicRepos: 10,
      followers: 1000,
      following: 0,
      githubCreatedAt: 1300000000,
      isSelf: true,
      hasToken: true,
      lastSyncedAt: null,
      lastError: "",
      createdAt: 1700000000,
    };
    vi.mocked(api.addGitHubProfile).mockResolvedValue(created);
    vi.mocked(api.listGitHubProfiles).mockResolvedValue([created]);

    render(
      <Sidebar
        onOpenAddRemote={vi.fn()}
        onOpenAliases={vi.fn()}
        onOpenNoise={vi.fn()}
        onOpenSettings={vi.fn()}
      />
    );

    fireEvent.click(screen.getByRole("button", { name: "Add GitHub profile" }));
    fireEvent.change(screen.getByLabelText("GitHub username or URL"), {
      target: { value: "  torvalds  " },
    });
    fireEvent.change(screen.getByLabelText("PAT (optional)"), {
      target: { value: "  ghp_secret  " },
    });
    fireEvent.click(screen.getByLabelText("My profile"));

    await act(async () => {
      fireEvent.click(screen.getByRole("button", { name: "Add" }));
      await Promise.resolve();
      await Promise.resolve();
    });

    expect(api.addGitHubProfile).toHaveBeenCalledWith("torvalds", "ghp_secret", true);
    expect(useAppStore.getState().viewMode).toBe("profile");
    expect(useAppStore.getState().selectedProfileIds).toEqual([5]);
  });

  it("sets viewMode to compare-profiles when 2 profiles are checked", () => {
    const p1: GitHubProfile = {
      id: 1,
      login: "alice",
      displayName: "Alice",
      avatarUrl: "",
      bio: "",
      company: "",
      location: "",
      blog: "",
      htmlUrl: "https://github.com/alice",
      publicRepos: 5,
      followers: 10,
      following: 2,
      githubCreatedAt: 1700000000,
      isSelf: true,
      hasToken: false,
      lastSyncedAt: 1700000000,
      lastError: "",
      createdAt: 1700000000,
    };
    const p2: GitHubProfile = {
      ...p1,
      id: 2,
      login: "bob",
      displayName: "Bob",
      isSelf: false,
    };
    useAppStore.setState({
      profiles: [p1, p2],
      selectedProfileIds: [],
      viewMode: "dashboard",
    });

    render(
      <Sidebar
        onOpenAddRemote={vi.fn()}
        onOpenAliases={vi.fn()}
        onOpenNoise={vi.fn()}
        onOpenSettings={vi.fn()}
      />
    );

    fireEvent.click(screen.getByLabelText("Select profile alice"));
    expect(useAppStore.getState().viewMode).toBe("profile");

    fireEvent.click(screen.getByLabelText("Select profile bob"));
    expect(useAppStore.getState().viewMode).toBe("compare-profiles");
    expect(useAppStore.getState().selectedProfileIds).toEqual([1, 2]);
    expect(screen.getByText("Compare")).toBeTruthy();
  });
});
