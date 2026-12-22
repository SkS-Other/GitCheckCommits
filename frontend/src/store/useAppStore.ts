import { create } from "zustand";
import { api } from "../api/client";
import type {
  AliasState,
  AnalyticsQuery,
  AppSettings,
  BranchMode,
  DashboardResponse,
  GitStatus,
  MetricType,
  NoiseRule,
  PeriodPreset,
  RepoGroup,
  Repository,
  SyncProgress,
  Workspace,
} from "../api/types";
import { computePeriodBounds } from "../utils/format";

interface AppStoreState {
  gitStatus: GitStatus | null;
  settings: AppSettings;
  repos: Repository[];
  repoGroups: RepoGroup[];
  selectedRepoIds: number[];
  workspaces: Workspace[];
  branches: string[];
  aliases: AliasState | null;
  noiseRules: NoiseRule[];

  branchMode: BranchMode;
  branchName: string;
  periodPreset: PeriodPreset;
  fromUnix: number | null;
  toUnix: number | null;
  metric: MetricType;
  granularity: "auto" | "day" | "week" | "month";
  excludeMerges: boolean;
  noiseFilterEnabled: boolean;
  hideNoiseOnlyCommits: boolean;
  searchAuthor: string;

  dashboard: DashboardResponse | null;
  loadingDashboard: boolean;
  syncProgress: Record<number, SyncProgress>;
  toast: string | null;
  activeAuthorKey: string | null;

  buildQuery: () => AnalyticsQuery;
  loadInitial: () => Promise<void>;
  refreshRepos: () => Promise<void>;
  refreshDashboard: () => Promise<void>;
  toggleRepoSelection: (repoId: number) => void;
  toggleGroupSelection: (groupId: number) => void;
  selectOnlyRepo: (repoId: number) => void;
  selectWorkspace: (ws: Workspace) => void;
  createRepoGroup: (name: string, color?: string, memberRepoIds?: number[]) => Promise<RepoGroup | null>;
  updateRepoGroup: (id: number, patch: { name?: string; color?: string; collapsed?: boolean }) => Promise<void>;
  deleteRepoGroup: (id: number) => Promise<void>;
  reorderRepoGroups: (groupIds: number[]) => Promise<void>;
  moveRepos: (groupId: number | null, orderedRepoIds: number[]) => Promise<void>;
  autoGroupReposByOwner: () => Promise<void>;
  setBranchFilter: (mode: BranchMode, name?: string) => void;
  setPeriodPreset: (preset: PeriodPreset) => void;
  setBrushRange: (fromUnix: number | null, toUnix: number | null) => void;
  setMetric: (metric: MetricType) => void;
  setExcludeMerges: (v: boolean) => void;
  setNoiseFilterEnabled: (v: boolean) => void;
  setHideNoiseOnlyCommits: (v: boolean) => void;
  setSearchAuthor: (s: string) => void;
  setActiveAuthorKey: (key: string | null) => void;
  setToast: (msg: string | null) => void;
  handleSyncProgress: (p: SyncProgress) => void;
  applyTheme: (theme: "dark" | "light") => void;
}

let dashboardRequestId = 0;
let branchesRequestId = 0;

export const useAppStore = create<AppStoreState>((set, get) => {
  const fetchBranches = (repoIds: number[]) => {
    const reqId = ++branchesRequestId;
    if (repoIds.length === 0) {
      set({ branches: [] });
      return;
    }
    void api
      .listBranches(repoIds)
      .then((branches) => {
        if (reqId === branchesRequestId) {
          set({ branches });
        }
      })
      .catch((err) => {
        if (reqId === branchesRequestId) {
          set({ toast: String(err) });
        }
      });
  };

  return {
  gitStatus: null,
  settings: { theme: "dark", avatarsOnlineEnabled: true, gitBinaryPath: "" },
  repos: [],
  repoGroups: [],
  selectedRepoIds: [],
  workspaces: [],
  branches: [],
  aliases: null,
  noiseRules: [],

  branchMode: "default",
  branchName: "",
  periodPreset: "all",
  fromUnix: null,
  toUnix: null,
  metric: "commits",
  granularity: "auto",
  excludeMerges: true,
  noiseFilterEnabled: true,
  hideNoiseOnlyCommits: false,
  searchAuthor: "",

  dashboard: null,
  loadingDashboard: false,
  syncProgress: {},
  toast: null,
  activeAuthorKey: null,

  buildQuery: () => {
    const s = get();
    return {
      repoIds: s.selectedRepoIds,
      branchMode: s.branchMode,
      branchName: s.branchName,
      excludeMerges: s.excludeMerges,
      fromUnix: s.fromUnix,
      toUnix: s.toUnix,
      metric: s.metric,
      granularity: s.granularity,
      noiseFilterEnabled: s.noiseFilterEnabled,
      hideNoiseOnlyCommits: s.hideNoiseOnlyCommits,
      searchAuthor: s.searchAuthor,
    };
  },

  applyTheme: (theme) => {
    const root = document.documentElement;
    root.classList.remove("dark", "light");
    root.classList.add(theme);
  },

  loadInitial: async () => {
    try {
      const [gitStatus, settings, repos, repoGroups, workspaces, aliases, noiseRules] = await Promise.all([
        api.checkGitAvailable(),
        api.getSettings(),
        api.listRepos(),
        api.listRepoGroups(),
        api.listWorkspaces(),
        api.listAliases(),
        api.listNoiseRules(),
      ]);
      get().applyTheme(settings.theme);
      const selected = repos.length > 0 ? [repos[0].id] : [];
      const branches = selected.length > 0 ? await api.listBranches(selected) : [];
      set({ gitStatus, settings, repos, repoGroups, selectedRepoIds: selected, workspaces, branches, aliases, noiseRules });
      if (selected.length > 0) {
        await get().refreshDashboard();
      }
    } catch (err) {
      set({ toast: String(err) });
    }
  },

  refreshRepos: async () => {
    try {
      const [repos, repoGroups, workspaces, aliases] = await Promise.all([
        api.listRepos(),
        api.listRepoGroups(),
        api.listWorkspaces(),
        api.listAliases(),
      ]);
      const validIds = new Set(repos.map((r) => r.id));
      let selected = get().selectedRepoIds.filter((id) => validIds.has(id));
      if (selected.length === 0 && repos.length > 0) {
        selected = [repos[0].id];
      }
      const branches = selected.length > 0 ? await api.listBranches(selected) : [];
      set({ repos, repoGroups, workspaces, aliases, selectedRepoIds: selected, branches });
    } catch (err) {
      set({ toast: String(err) });
    }
  },

  refreshDashboard: async () => {
    const reqId = ++dashboardRequestId;
    const q = get().buildQuery();
    if (q.repoIds.length === 0) {
      set({ dashboard: null, loadingDashboard: false });
      return;
    }
    set({ loadingDashboard: true });
    try {
      const dashboard = await api.getDashboard(q);
      if (reqId !== dashboardRequestId) return;
      set({ dashboard, loadingDashboard: false });
    } catch (err) {
      if (reqId !== dashboardRequestId) return;
      set({ loadingDashboard: false, toast: String(err) });
    }
  },

  toggleRepoSelection: (repoId) => {
    const cur = get().selectedRepoIds;
    const next = cur.includes(repoId) ? cur.filter((id) => id !== repoId) : [...cur, repoId];
    set({ selectedRepoIds: next, branchMode: "default", branchName: "", fromUnix: null, toUnix: null, periodPreset: "all" });
    fetchBranches(next);
    if (next.length === 0) {
      set({ dashboard: null });
    }
    void get().refreshDashboard();
  },

  toggleGroupSelection: (groupId) => {
    const memberIds = get()
      .repos.filter((r) => (r.groupId ?? null) === groupId)
      .map((r) => r.id);
    if (memberIds.length === 0) return;
    const cur = get().selectedRepoIds;
    const curSet = new Set(cur);
    const allSelected = memberIds.every((id) => curSet.has(id));
    const memberSet = new Set(memberIds);
    const next = allSelected
      ? cur.filter((id) => !memberSet.has(id))
      : [...cur, ...memberIds.filter((id) => !curSet.has(id))];
    set({ selectedRepoIds: next, branchMode: "default", branchName: "", fromUnix: null, toUnix: null, periodPreset: "all" });
    fetchBranches(next);
    if (next.length === 0) {
      set({ dashboard: null });
    }
    void get().refreshDashboard();
  },

  createRepoGroup: async (name, color = "", memberRepoIds = []) => {
    const trimmed = name.trim();
    if (!trimmed) return null;
    let created: RepoGroup | null = null;
    try {
      created = await api.createRepoGroup(trimmed, color);
      if (memberRepoIds.length > 0) {
        await api.moveRepos(created.id, memberRepoIds);
      }
      await get().refreshRepos();
      return created;
    } catch (err) {
      if (created) {
        await get().refreshRepos();
      }
      set({ toast: String(err) });
      return null;
    }
  },

  updateRepoGroup: async (id, patch) => {
    const snapshot = get().repoGroups;
    const existing = snapshot.find((g) => g.id === id);
    if (!existing) return;
    const nextName = patch.name !== undefined ? patch.name.trim() : existing.name;
    if (!nextName) return;
    const next: RepoGroup = {
      id: existing.id,
      name: nextName,
      color: patch.color ?? existing.color,
      collapsed: patch.collapsed ?? existing.collapsed,
      sortOrder: existing.sortOrder,
      createdAt: existing.createdAt,
    };
    set({ repoGroups: snapshot.map((g) => (g.id === id ? next : g)) });
    try {
      await api.updateRepoGroup(id, next.name, next.color, next.collapsed);
    } catch (err) {
      set({ repoGroups: snapshot, toast: String(err) });
    }
  },

  deleteRepoGroup: async (id) => {
    try {
      await api.deleteRepoGroup(id);
      set((state) => ({
        repoGroups: state.repoGroups.filter((g) => g.id !== id),
        repos: state.repos.map((r) => (r.groupId === id ? { ...r, groupId: null } : r)),
      }));
      await get().refreshRepos();
    } catch (err) {
      set({ toast: String(err) });
    }
  },

  reorderRepoGroups: async (groupIds) => {
    const snapshot = get().repoGroups;
    const byId = new Map(snapshot.map((g) => [g.id, g]));
    const seen = new Set<number>();
    const reordered: RepoGroup[] = [];
    for (const id of groupIds) {
      const g = byId.get(id);
      if (g && !seen.has(id)) {
        seen.add(id);
        reordered.push(g);
      }
    }
    for (const g of snapshot) {
      if (!seen.has(g.id)) {
        reordered.push(g);
      }
    }
    const next = reordered.map((g, idx) => ({ ...g, sortOrder: idx }));
    set({ repoGroups: next });
    try {
      await api.reorderRepoGroups(groupIds);
    } catch (err) {
      set({ repoGroups: snapshot, toast: String(err) });
    }
  },

  moveRepos: async (groupId, orderedRepoIds) => {
    const snapshot = get().repos;
    const orderById = new Map<number, number>();
    orderedRepoIds.forEach((id, idx) => {
      if (!orderById.has(id)) {
        orderById.set(id, idx);
      }
    });
    const updated = snapshot.map((r) => {
      const order = orderById.get(r.id);
      if (order === undefined) return r;
      return { ...r, groupId, sortOrder: order };
    });
    updated.sort((a, b) => (a.sortOrder ?? 0) - (b.sortOrder ?? 0));
    set({ repos: updated });
    try {
      await api.moveRepos(groupId, orderedRepoIds);
    } catch (err) {
      set({ repos: snapshot, toast: String(err) });
    }
  },

  autoGroupReposByOwner: async () => {
    try {
      const count = await api.autoGroupReposByOwner();
      await get().refreshRepos();
      if (count > 0) {
        set({ toast: `Grouped ${count} repositories by owner` });
      }
    } catch (err) {
      set({ toast: String(err) });
    }
  },

  selectOnlyRepo: (repoId) => {
    set({ selectedRepoIds: [repoId], branchMode: "default", branchName: "", fromUnix: null, toUnix: null, periodPreset: "all" });
    fetchBranches([repoId]);
    void get().refreshDashboard();
  },

  selectWorkspace: (ws) => {
    set({ selectedRepoIds: ws.repoIds, branchMode: "default", branchName: "", fromUnix: null, toUnix: null, periodPreset: "all" });
    fetchBranches(ws.repoIds);
    void get().refreshDashboard();
  },

  setBranchFilter: (mode, name = "") => {
    set({ branchMode: mode, branchName: name });
    void get().refreshDashboard();
  },

  setPeriodPreset: (preset) => {
    const maxTs = get().dashboard?.maxTimestamp ?? Math.floor(Date.now() / 1000);
    const { fromUnix, toUnix } = computePeriodBounds(preset, maxTs);
    set({ periodPreset: preset, fromUnix, toUnix });
    void get().refreshDashboard();
  },

  setBrushRange: (fromUnix, toUnix) => {
    set({ periodPreset: fromUnix === null && toUnix === null ? "all" : "custom", fromUnix, toUnix });
    void get().refreshDashboard();
  },

  setMetric: (metric) => {
    set({ metric });
    void get().refreshDashboard();
  },

  setExcludeMerges: (excludeMerges) => {
    set({ excludeMerges });
    void get().refreshDashboard();
  },

  setNoiseFilterEnabled: (noiseFilterEnabled) => {
    set({ noiseFilterEnabled });
    void get().refreshDashboard();
  },

  setHideNoiseOnlyCommits: (hideNoiseOnlyCommits) => {
    set({ hideNoiseOnlyCommits });
    void get().refreshDashboard();
  },

  setSearchAuthor: (searchAuthor) => {
    set({ searchAuthor });
    void get().refreshDashboard();
  },

  setActiveAuthorKey: (activeAuthorKey) => set({ activeAuthorKey }),
  setToast: (toast) => set({ toast }),

  handleSyncProgress: (p) => {
    set((state) => ({ syncProgress: { ...state.syncProgress, [p.repoId]: p } }));
    if (p.stage === "done" || p.stage === "error" || p.stage === "cancelled") {
      void get()
        .refreshRepos()
        .then(() => get().refreshDashboard())
        .catch((err) => set({ toast: String(err) }));
    }
  },
  };
});
