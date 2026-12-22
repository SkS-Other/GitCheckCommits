import { vi } from "vitest";

vi.mock("../api/client", () => ({
  api: {
    checkGitAvailable: vi.fn().mockResolvedValue({ available: true, version: "2.45.0", binaryPath: "git" }),
    getSettings: vi.fn().mockResolvedValue({ theme: "dark", avatarsOnlineEnabled: false, gitBinaryPath: "" }),
    listRepos: vi.fn().mockResolvedValue([]),
    listWorkspaces: vi.fn().mockResolvedValue([]),
    listRepoGroups: vi.fn().mockResolvedValue([]),
    createRepoGroup: vi.fn(),
    updateRepoGroup: vi.fn().mockResolvedValue(undefined),
    deleteRepoGroup: vi.fn().mockResolvedValue(undefined),
    reorderRepoGroups: vi.fn().mockResolvedValue(undefined),
    moveRepos: vi.fn().mockResolvedValue(undefined),
    autoGroupReposByOwner: vi.fn().mockResolvedValue(0),
    listAliases: vi.fn().mockResolvedValue({ groups: [], ungrouped: [], suggestions: [] }),
    listNoiseRules: vi.fn().mockResolvedValue([]),
    listBranches: vi.fn().mockResolvedValue(["main"]),
    getDashboard: vi.fn().mockResolvedValue(null),
  },
}));

import { api } from "../api/client";
import type { DashboardResponse, RepoGroup, Repository } from "../api/types";
import { useAppStore } from "./useAppStore";

function makeRepo(id: number, name: string, groupId: number | null = null, sortOrder = 0): Repository {
  return {
    id,
    name,
    sourceType: "local",
    sourceLocation: `/repos/${name}`,
    cachePath: `/cache/${name}`,
    defaultBranch: "main",
    hasToken: false,
    lastSyncedAt: null,
    lastError: "",
    groupId,
    sortOrder,
    createdAt: 1700000000,
  };
}

function makeGroup(id: number, name: string, sortOrder = 0, color = "", collapsed = false): RepoGroup {
  return {
    id,
    name,
    color,
    collapsed,
    sortOrder,
    createdAt: 1700000000,
  };
}

function makeDashboard(totalCommits: number): DashboardResponse {
  return {
    resolvedGranularity: "week",
    minTimestamp: 1700000000,
    maxTimestamp: 1700604800,
    windowStart: 1700000000,
    windowEnd: 1700604800,
    totalCommits,
    totalAdditions: totalCommits * 10,
    totalDeletions: totalCommits * 2,
    fullTimeline: [],
    windowBuckets: [],
    sharedMaxY: totalCommits,
    contributors: [],
    noiseImpact: { excludedFiles: 0, excludedAdditions: 0, excludedDeletions: 0, activeRulesCount: 0 },
  };
}

function deferred<T>() {
  let resolve!: (val: T) => void;
  let reject!: (err: unknown) => void;
  const promise = new Promise<T>((res, rej) => {
    resolve = res;
    reject = rej;
  });
  return { promise, resolve, reject };
}

describe("useAppStore", () => {
  beforeEach(() => {
    vi.clearAllMocks();
    useAppStore.setState({
      repos: [],
      repoGroups: [],
      selectedRepoIds: [],
      branches: [],
      dashboard: null,
      loadingDashboard: false,
      toast: null,
    });
  });

  it("toggles repository selection without duplicating IDs", () => {
    useAppStore.setState({ selectedRepoIds: [1] });
    useAppStore.getState().toggleRepoSelection(2);
    expect(useAppStore.getState().selectedRepoIds).toEqual([1, 2]);
    useAppStore.getState().toggleRepoSelection(1);
    expect(useAppStore.getState().selectedRepoIds).toEqual([2]);
  });

  it("ignores stale getDashboard responses that resolve out of order", async () => {
    const first = deferred<DashboardResponse>();
    const second = deferred<DashboardResponse>();
    vi.mocked(api.getDashboard)
      .mockReturnValueOnce(first.promise)
      .mockReturnValueOnce(second.promise);

    useAppStore.setState({ selectedRepoIds: [1] });

    const p1 = useAppStore.getState().refreshDashboard();
    const p2 = useAppStore.getState().refreshDashboard();

    second.resolve(makeDashboard(200));
    await p2;

    expect(useAppStore.getState().dashboard?.totalCommits).toBe(200);
    expect(useAppStore.getState().loadingDashboard).toBe(false);

    first.resolve(makeDashboard(100));
    await p1;

    expect(useAppStore.getState().dashboard?.totalCommits).toBe(200);
    expect(useAppStore.getState().loadingDashboard).toBe(false);
  });

  it("ignores stale getDashboard rejections without overwriting newer state or toast", async () => {
    const first = deferred<DashboardResponse>();
    const second = deferred<DashboardResponse>();
    vi.mocked(api.getDashboard)
      .mockReturnValueOnce(first.promise)
      .mockReturnValueOnce(second.promise);

    useAppStore.setState({ selectedRepoIds: [1] });

    const p1 = useAppStore.getState().refreshDashboard();
    const p2 = useAppStore.getState().refreshDashboard();

    second.resolve(makeDashboard(42));
    await p2;

    first.reject(new Error("stale failure"));
    await p1;

    expect(useAppStore.getState().dashboard?.totalCommits).toBe(42);
    expect(useAppStore.getState().toast).toBeNull();
    expect(useAppStore.getState().loadingDashboard).toBe(false);
  });

  it("surfaces errors from loadInitial, refreshRepos, listBranches, and handleSyncProgress via toast", async () => {
    vi.mocked(api.checkGitAvailable).mockRejectedValueOnce(new Error("git check failed"));
    await useAppStore.getState().loadInitial();
    expect(useAppStore.getState().toast).toContain("git check failed");

    useAppStore.setState({ toast: null });
    vi.mocked(api.listRepos).mockRejectedValueOnce(new Error("repos failed"));
    await useAppStore.getState().refreshRepos();
    expect(useAppStore.getState().toast).toContain("repos failed");

    useAppStore.setState({ toast: null, selectedRepoIds: [] });
    vi.mocked(api.listBranches).mockRejectedValueOnce(new Error("branches failed"));
    useAppStore.getState().selectOnlyRepo(1);
    await vi.waitFor(() => {
      expect(useAppStore.getState().toast).toContain("branches failed");
    });

    useAppStore.setState({ toast: null });
    vi.mocked(api.listRepos).mockRejectedValueOnce(new Error("sync refresh failed"));
    useAppStore.getState().handleSyncProgress({
      repoId: 1,
      stage: "done",
      processedCommits: 5,
      message: "done",
    });
    await vi.waitFor(() => {
      expect(useAppStore.getState().toast).toContain("sync refresh failed");
    });
  });

  it("toggleGroupSelection selects all group repos when none/some are selected and deselects all when all are selected", () => {
    const r1 = makeRepo(1, "alpha", 10, 0);
    const r2 = makeRepo(2, "beta", 10, 1);
    const r3 = makeRepo(3, "gamma", 20, 0);

    useAppStore.setState({
      repos: [r1, r2, r3],
      selectedRepoIds: [3],
      branchMode: "specific",
      branchName: "dev",
      periodPreset: "30d",
      fromUnix: 100,
      toUnix: 200,
    });

    // None selected in group 10 -> selects all in group 10, keeps repo 3
    useAppStore.getState().toggleGroupSelection(10);
    expect(useAppStore.getState().selectedRepoIds).toEqual([3, 1, 2]);
    expect(useAppStore.getState().branchMode).toBe("default");
    expect(useAppStore.getState().branchName).toBe("");
    expect(useAppStore.getState().periodPreset).toBe("all");
    expect(useAppStore.getState().fromUnix).toBeNull();
    expect(useAppStore.getState().toUnix).toBeNull();

    // All selected in group 10 -> deselects all in group 10, keeps repo 3
    useAppStore.getState().toggleGroupSelection(10);
    expect(useAppStore.getState().selectedRepoIds).toEqual([3]);

    // Only some selected in group 10 -> selects remaining in group 10, keeps repo 3
    useAppStore.setState({ selectedRepoIds: [3, 1] });
    useAppStore.getState().toggleGroupSelection(10);
    expect(useAppStore.getState().selectedRepoIds).toEqual([3, 1, 2]);
  });

  it("moveRepos optimistically updates groupId and sortOrder and rolls back with toast on error", async () => {
    const d = deferred<void>();
    vi.mocked(api.moveRepos).mockReturnValueOnce(d.promise);

    const r1 = makeRepo(1, "alpha", null, 0);
    const r2 = makeRepo(2, "beta", 10, 0);
    const r3 = makeRepo(3, "gamma", 10, 1);
    useAppStore.setState({ repos: [r1, r2, r3], toast: null });

    const promise = useAppStore.getState().moveRepos(10, [3, 1, 2]);

    // Optimistic state before promise settles
    const optimistic = useAppStore.getState().repos;
    const byId = Object.fromEntries(optimistic.map((r) => [r.id, r]));
    expect(byId[3].groupId).toBe(10);
    expect(byId[3].sortOrder).toBe(0);
    expect(byId[1].groupId).toBe(10);
    expect(byId[1].sortOrder).toBe(1);
    expect(byId[2].groupId).toBe(10);
    expect(byId[2].sortOrder).toBe(2);
    expect(optimistic.filter((r) => r.groupId === 10).map((r) => r.id)).toEqual([3, 1, 2]);

    // Reject triggers rollback and toast
    d.reject(new Error("move failed"));
    await promise;

    expect(useAppStore.getState().repos).toEqual([r1, r2, r3]);
    expect(useAppStore.getState().toast).toContain("move failed");
  });

  it("reorderRepoGroups optimistically reorders groups and rolls back with toast on error", async () => {
    const d = deferred<void>();
    vi.mocked(api.reorderRepoGroups).mockReturnValueOnce(d.promise);

    const g1 = makeGroup(1, "Core", 0);
    const g2 = makeGroup(2, "Tools", 1);
    const g3 = makeGroup(3, "Archive", 2);
    useAppStore.setState({ repoGroups: [g1, g2, g3], toast: null });

    const promise = useAppStore.getState().reorderRepoGroups([3, 1]);

    // Optimistic order preserves unmentioned groups after ordered ones
    const optimistic = useAppStore.getState().repoGroups;
    expect(optimistic.map((g) => g.id)).toEqual([3, 1, 2]);
    expect(optimistic.map((g) => g.sortOrder)).toEqual([0, 1, 2]);

    // Reject triggers rollback and toast
    d.reject(new Error("reorder failed"));
    await promise;

    expect(useAppStore.getState().repoGroups).toEqual([g1, g2, g3]);
    expect(useAppStore.getState().toast).toContain("reorder failed");
  });
});
