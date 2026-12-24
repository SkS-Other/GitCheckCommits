import { create } from "zustand";
import { api } from "../api/client";
import type {
  AliasState,
  AnalyticsQuery,
  AppSettings,
  BranchMode,
  DashboardResponse,
  DeviceCodeResponse,
  GitHubProfile,
  GitHubProfileDetail,
  GitStatus,
  MetricType,
  NoiseRule,
  PeriodPreset,
  RepoGroup,
  Repository,
  SyncProgress,
  UnifiedProfile,
  UpdateInfo,
  UpdateProgress,
  UISession,
  ViewMode,
  Workspace,
} from "../api/types";
import { computePeriodBounds } from "../utils/format";
import { translate, type TranslationKey } from "../i18n";
import { applyThemeToDocument } from "../utils/themes";

interface AppStoreState {
  gitStatus: GitStatus | null;
  settings: AppSettings;
  viewMode: ViewMode;
  repos: Repository[];
  repoGroups: RepoGroup[];
  selectedRepoIds: number[];
  profiles: GitHubProfile[];
  selectedProfileIds: number[];
  unifiedProfiles: UnifiedProfile[];
  activeUnifiedProfileId: number | null;
  profileDetails: Record<number, GitHubProfileDetail>;
  syncingProfileIds: Record<number, boolean>;
  deviceFlow: DeviceCodeResponse | null;
  deviceFlowBusy: boolean;
  deviceFlowError: string | null;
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
  firstParent: boolean;
  noiseFilterEnabled: boolean;
  hideNoiseOnlyCommits: boolean;
  searchAuthor: string;

  dashboard: DashboardResponse | null;
  loadingDashboard: boolean;
  syncProgress: Record<number, SyncProgress>;
  toast: string | null;
  activeAuthorKey: string | null;

  appVersion: string;
  updateInfo: UpdateInfo | null;
  updateProgress: UpdateProgress | null;
  checkingUpdate: boolean;
  installingUpdate: boolean;
  updateDismissed: boolean;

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
  setViewMode: (mode: ViewMode) => void;
  addGitHubProfile: (loginOrUrl: string, token: string, isSelf: boolean) => Promise<GitHubProfile | null>;
  addGitLabProfile: (usernameOrUrl: string, token: string, isSelf: boolean) => Promise<GitHubProfile | null>;
  syncGitHubProfile: (id: number) => Promise<void>;
  updateGitHubProfileToken: (profileId: number, token: string) => Promise<void>;
  removeGitHubProfile: (id: number) => Promise<void>;
  setSelfGitHubProfile: (id: number) => Promise<void>;
  startGitHubDeviceFlow: () => Promise<void>;
  startGitLabDeviceFlow: () => Promise<void>;
  cancelGitHubDeviceFlow: () => void;
  selectOnlyProfile: (id: number) => void;
  toggleProfileSelection: (id: number) => void;
  createUnifiedProfile: (displayName: string, memberIds: number[]) => Promise<UnifiedProfile | null>;
  deleteUnifiedProfile: (id: number) => Promise<void>;
  selectUnifiedProfile: (id: number) => void;
  setBranchFilter: (mode: BranchMode, name?: string) => void;
  setPeriodPreset: (preset: PeriodPreset) => void;
  setBrushRange: (fromUnix: number | null, toUnix: number | null) => void;
  setMetric: (metric: MetricType) => void;
  setExcludeMerges: (v: boolean) => void;
  setFirstParent: (v: boolean) => void;
  setNoiseFilterEnabled: (v: boolean) => void;
  setHideNoiseOnlyCommits: (v: boolean) => void;
  setSearchAuthor: (s: string) => void;
  setActiveAuthorKey: (key: string | null) => void;
  setToast: (msg: string | null) => void;
  handleSyncProgress: (p: SyncProgress) => void;
  handleUpdateProgress: (p: UpdateProgress) => void;
  applyTheme: (theme: string, customTheme?: string) => void;
  checkForUpdate: (silent?: boolean) => Promise<void>;
  installUpdate: () => Promise<void>;
  dismissUpdate: () => void;
}

export function isCommitsOnlySelection(repos: Repository[], selectedRepoIds: number[]): boolean {
  if (selectedRepoIds.length === 0) return false;
  const selected = repos.filter((r) => selectedRepoIds.includes(r.id));
  return selected.length > 0 && selected.every((r) => r.cloneMode === "commits_only");
}

let dashboardRequestId = 0;
let branchesRequestId = 0;
let deviceFlowSeq = 0;
let searchDebounceTimer: ReturnType<typeof setTimeout> | null = null;
const SEARCH_DEBOUNCE_MS = 200;

function clearSearchDebounce() {
  if (searchDebounceTimer !== null) {
    clearTimeout(searchDebounceTimer);
    searchDebounceTimer = null;
  }
}

export const useAppStore = create<AppStoreState>((set, get) => {
  const tr = (key: TranslationKey, vars?: Record<string, string | number>): string => {
    let msg = translate(get().settings.language, key);
    if (vars) {
      for (const [name, value] of Object.entries(vars)) {
        msg = msg.replaceAll(`{${name}}`, String(value));
      }
    }
    return msg;
  };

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
  settings: {
    theme: "dark",
    avatarsOnlineEnabled: true,
    gitBinaryPath: "",
    autoCheckUpdates: true,
    language: "en",
    customTheme: "",
    autoSyncIntervalMin: 0,
  },
  viewMode: "dashboard",
  repos: [],
  repoGroups: [],
  selectedRepoIds: [],
  profiles: [],
  selectedProfileIds: [],
  unifiedProfiles: [],
  activeUnifiedProfileId: null,
  profileDetails: {},
  syncingProfileIds: {},
  deviceFlow: null,
  deviceFlowBusy: false,
  deviceFlowError: null,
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
  firstParent: false,
  noiseFilterEnabled: true,
  hideNoiseOnlyCommits: false,
  searchAuthor: "",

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
      timezoneMode: s.settings.timezoneMode === "author" ? "author" : "utc",
      firstParent: s.firstParent,
    };
  },

  applyTheme: (theme, customTheme) => {
    applyThemeToDocument(theme, customTheme ?? get().settings.customTheme);
  },

  loadInitial: async () => {
    try {
      const sessionPromise: Promise<UISession | null> =
        typeof api.getUISession === "function" ? api.getUISession().catch(() => null as UISession | null) : Promise.resolve(null);
      const [gitStatus, settings, repos, repoGroups, workspaces, aliases, noiseRules, profiles, unifiedProfiles, appVersion, savedSession] = await Promise.all([
        api.checkGitAvailable(),
        api.getSettings(),
        api.listRepos(),
        api.listRepoGroups(),
        api.listWorkspaces(),
        api.listAliases(),
        api.listNoiseRules(),
        api.listGitHubProfiles(),
        api.listUnifiedProfiles().catch(() => []),
        api.getAppVersion().catch(() => "dev"),
        sessionPromise,
      ]);
      get().applyTheme(settings.theme, settings.customTheme);
      let selected = repos.length > 0 ? [repos[0].id] : [];
      let restoredViewMode: ViewMode = "dashboard";
      let restoredProfileIds: number[] = [];
      let restoredUnifiedId: number | null = null;
      if (savedSession) {
        const validRepoIds = (savedSession.selectedRepoIds ?? []).filter((id) => repos.some((r) => r.id === id));
        if (validRepoIds.length > 0) selected = validRepoIds;
        restoredProfileIds = (savedSession.selectedProfileIds ?? []).filter((id) => profiles.some((p) => p.id === id));
        restoredUnifiedId = unifiedProfiles.find((u) => u.id === savedSession.activeUnifiedProfileId)?.id ?? null;
        const savedMode = savedSession.viewMode;
        if (savedMode === "dashboard") {
          restoredViewMode = "dashboard";
        } else if (savedMode === "profile" && restoredProfileIds.length >= 1) {
          restoredViewMode = "profile";
        } else if (savedMode === "compare-profiles" && restoredProfileIds.length >= 2) {
          restoredViewMode = "compare-profiles";
        } else if (savedMode === "unified-profile" && restoredUnifiedId !== null) {
          restoredViewMode = "unified-profile";
        }
      }
      const branches = selected.length > 0 ? await api.listBranches(selected) : [];
      set({
        gitStatus,
        settings,
        repos,
        repoGroups,
        selectedRepoIds: selected,
        workspaces,
        branches,
        aliases,
        noiseRules,
        profiles,
        unifiedProfiles,
        selectedProfileIds: restoredProfileIds,
        activeUnifiedProfileId: restoredUnifiedId,
        viewMode: restoredViewMode,
        appVersion,
      });
      if (selected.length > 0) {
        await get().refreshDashboard();
      }
      if (settings.autoCheckUpdates !== false && appVersion !== "dev") {
        void get().checkForUpdate(true);
      }
    } catch (err) {
      set({ toast: String(err) });
    }
  },

  refreshRepos: async () => {
    try {
      const [repos, repoGroups, workspaces, aliases, profiles, unifiedProfiles] = await Promise.all([
        api.listRepos(),
        api.listRepoGroups(),
        api.listWorkspaces(),
        api.listAliases(),
        api.listGitHubProfiles(),
        api.listUnifiedProfiles().catch(() => []),
      ]);
      const validIds = new Set(repos.map((r) => r.id));
      let selected = get().selectedRepoIds.filter((id) => validIds.has(id));
      if (selected.length === 0 && repos.length > 0) {
        selected = [repos[0].id];
      }
      const selectedRepos = repos.filter((r) => selected.includes(r.id));
      const commitsOnly = selectedRepos.length > 0 && selectedRepos.every((r) => r.cloneMode === "commits_only");
      const branches = selected.length > 0 ? await api.listBranches(selected) : [];
      set((state) => ({
        repos,
        repoGroups,
        workspaces,
        aliases,
        profiles,
        unifiedProfiles,
        selectedRepoIds: selected,
        branches,
        metric: commitsOnly && state.metric !== "commits" ? "commits" : state.metric,
      }));
    } catch (err) {
      set({ toast: String(err) });
    }
  },

  refreshDashboard: async () => {
    clearSearchDebounce();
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
    const commitsOnly = isCommitsOnlySelection(get().repos, next);
    set((state) => ({
      viewMode: "dashboard",
      selectedRepoIds: next,
      branchMode: "default",
      branchName: "",
      fromUnix: null,
      toUnix: null,
      periodPreset: "all",
      metric: commitsOnly && state.metric !== "commits" ? "commits" : state.metric,
    }));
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
    set({ viewMode: "dashboard", selectedRepoIds: next, branchMode: "default", branchName: "", fromUnix: null, toUnix: null, periodPreset: "all" });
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
        set({ toast: tr("groupedReposToast", { count }) });
      }
    } catch (err) {
      set({ toast: String(err) });
    }
  },

  setViewMode: (viewMode) => set({ viewMode }),

  addGitHubProfile: async (loginOrUrl, token, isSelf) => {
    try {
      const created = await api.addGitHubProfile(loginOrUrl, token, isSelf);
      const profiles = await api.listGitHubProfiles();
      set({ profiles });
      get().selectOnlyProfile(created.id);
      return created;
    } catch (err) {
      set({ toast: String(err) });
      return null;
    }
  },

  addGitLabProfile: async (usernameOrUrl, token, isSelf) => {
    try {
      const created = await api.addGitLabProfile(usernameOrUrl, token, isSelf);
      const profiles = await api.listGitHubProfiles();
      set({ profiles });
      get().selectOnlyProfile(created.id);
      return created;
    } catch (err) {
      set({ toast: String(err) });
      return null;
    }
  },

  syncGitHubProfile: async (id) => {
    set((state) => ({ syncingProfileIds: { ...state.syncingProfileIds, [id]: true } }));
    try {
      const detail = await api.syncGitHubProfile(id);
      const profiles = await api.listGitHubProfiles();
      set((state) => ({
        profiles,
        profileDetails: { ...state.profileDetails, [id]: detail },
        syncingProfileIds: { ...state.syncingProfileIds, [id]: false },
      }));
    } catch (err) {
      set((state) => ({
        syncingProfileIds: { ...state.syncingProfileIds, [id]: false },
        toast: String(err),
      }));
      try {
        const profiles = await api.listGitHubProfiles();
        set({ profiles });
      } catch {
        // Keep the sync error toast visible.
      }
    }
  },

  updateGitHubProfileToken: async (profileId, token) => {
    set((state) => ({ syncingProfileIds: { ...state.syncingProfileIds, [profileId]: true } }));
    try {
      const detail = await api.updateGitHubProfileToken(profileId, token);
      const profiles = await api.listGitHubProfiles();
      set((state) => ({
        profiles,
        profileDetails: { ...state.profileDetails, [profileId]: detail },
        syncingProfileIds: { ...state.syncingProfileIds, [profileId]: false },
        toast: tr(token.trim() ? "githubTokenUpdated" : "githubTokenRemoved"),
      }));
    } catch (err) {
      set((state) => ({
        syncingProfileIds: { ...state.syncingProfileIds, [profileId]: false },
        toast: String(err),
      }));
    }
  },

  removeGitHubProfile: async (id) => {
    try {
      await api.removeGitHubProfile(id);
      set((state) => {
        const nextProfiles = state.profiles.filter((p) => p.id !== id);
        const nextSelected = state.selectedProfileIds.filter((pid) => pid !== id);
        const nextDetails = { ...state.profileDetails };
        delete nextDetails[id];
        let nextViewMode = state.viewMode;
        if (state.viewMode !== "dashboard") {
          if (nextSelected.length === 0) {
            nextViewMode = "dashboard";
          } else if (nextSelected.length === 1) {
            nextViewMode = "profile";
          } else {
            nextViewMode = "compare-profiles";
          }
        }
        return {
          profiles: nextProfiles,
          selectedProfileIds: nextSelected,
          profileDetails: nextDetails,
          viewMode: nextViewMode,
        };
      });
    } catch (err) {
      set({ toast: String(err) });
    }
  },

  setSelfGitHubProfile: async (id) => {
    try {
      await api.setSelfGitHubProfile(id);
      const profiles = await api.listGitHubProfiles();
      set((state) => {
        const nextDetails: Record<number, GitHubProfileDetail> = {};
        for (const [k, d] of Object.entries(state.profileDetails)) {
          const numId = Number(k);
          nextDetails[numId] = {
            ...d,
            profile: { ...d.profile, isSelf: numId === id },
          };
        }
        return { profiles, profileDetails: nextDetails };
      });
    } catch (err) {
      set({ toast: String(err) });
    }
  },

  startGitHubDeviceFlow: async () => {
    const seq = ++deviceFlowSeq;
    set({ deviceFlowBusy: true, deviceFlowError: null });
    try {
      const resp = await api.startGitHubDeviceFlow();
      if (seq !== deviceFlowSeq) return;
      set({ deviceFlow: resp, deviceFlowBusy: true, deviceFlowError: null });
      void api
        .completeGitHubDeviceFlow(resp.deviceCode, resp.interval)
        .then(async (profile) => {
          if (seq !== deviceFlowSeq) return;
          set({ deviceFlow: null, deviceFlowBusy: false, deviceFlowError: null });
          await get().refreshRepos();
          get().selectOnlyProfile(profile.id);
          set({ toast: tr("signedInAsToast", { login: profile.login }) });
        })
        .catch((err) => {
          if (seq !== deviceFlowSeq) return;
          const msg = String(err);
          set({ deviceFlow: null, deviceFlowBusy: false, deviceFlowError: msg, toast: msg });
        });
    } catch (err) {
      if (seq !== deviceFlowSeq) return;
      const msg = String(err);
      set({ deviceFlow: null, deviceFlowBusy: false, deviceFlowError: msg, toast: msg });
    }
  },

  startGitLabDeviceFlow: async () => {
    const seq = ++deviceFlowSeq;
    set({ deviceFlowBusy: true, deviceFlowError: null });
    try {
      const resp = await api.startGitLabDeviceFlow();
      if (seq !== deviceFlowSeq) return;
      set({ deviceFlow: resp, deviceFlowBusy: true, deviceFlowError: null });
      void api
        .completeGitLabDeviceFlow(resp.deviceCode, resp.interval)
        .then(async (profile) => {
          if (seq !== deviceFlowSeq) return;
          set({ deviceFlow: null, deviceFlowBusy: false, deviceFlowError: null });
          await get().refreshRepos();
          get().selectOnlyProfile(profile.id);
          set({ toast: tr("signedInAsToast", { login: profile.login }) });
        })
        .catch((err) => {
          if (seq !== deviceFlowSeq) return;
          const msg = String(err);
          set({ deviceFlow: null, deviceFlowBusy: false, deviceFlowError: msg, toast: msg });
        });
    } catch (err) {
      if (seq !== deviceFlowSeq) return;
      const msg = String(err);
      set({ deviceFlow: null, deviceFlowBusy: false, deviceFlowError: msg, toast: msg });
    }
  },

  cancelGitHubDeviceFlow: () => {
    deviceFlowSeq++;
    set({ deviceFlow: null, deviceFlowBusy: false, deviceFlowError: null });
    void Promise.resolve(api.cancelGitHubDeviceFlow()).catch(() => {});
  },

  selectOnlyProfile: (id) => {
    set({ selectedProfileIds: [id], activeUnifiedProfileId: null, viewMode: "profile" });
    if (!get().profileDetails[id]) {
      void api
        .getGitHubProfileDetail(id)
        .then((detail) => {
          set((state) => ({
            profileDetails: { ...state.profileDetails, [id]: detail },
          }));
        })
        .catch((err) => set({ toast: String(err) }));
    }
  },

  toggleProfileSelection: (id) => {
    const cur = get().selectedProfileIds;
    const next = cur.includes(id) ? cur.filter((pid) => pid !== id) : [...cur, id];
    const nextViewMode: ViewMode =
      next.length === 0 ? "dashboard" : next.length === 1 ? "profile" : "compare-profiles";
    set({ selectedProfileIds: next, activeUnifiedProfileId: null, viewMode: nextViewMode });
    const cache = get().profileDetails;
    for (const pid of next) {
      if (!cache[pid]) {
        void api
          .getGitHubProfileDetail(pid)
          .then((detail) => {
            set((state) => ({
              profileDetails: { ...state.profileDetails, [pid]: detail },
            }));
          })
          .catch((err) => set({ toast: String(err) }));
      }
    }
  },

  createUnifiedProfile: async (displayName, memberIds) => {
    const trimmed = displayName.trim();
    if (!trimmed || memberIds.length < 2) return null;
    try {
      const created = await api.createUnifiedProfile(trimmed, memberIds);
      const unifiedProfiles = await api.listUnifiedProfiles().catch(() => []);
      set({ unifiedProfiles });
      get().selectUnifiedProfile(created.id);
      return created;
    } catch (err) {
      set({ toast: String(err) });
      return null;
    }
  },

  deleteUnifiedProfile: async (id) => {
    try {
      await api.deleteUnifiedProfile(id);
      const wasActive = get().activeUnifiedProfileId === id && get().viewMode === "unified-profile";
      if (wasActive) {
        set({ activeUnifiedProfileId: null, viewMode: "dashboard" });
      }
      const unifiedProfiles = await api.listUnifiedProfiles().catch(() => []);
      set({ unifiedProfiles });
    } catch (err) {
      set({ toast: String(err) });
    }
  },

  selectUnifiedProfile: (id) => {
    const unified = get().unifiedProfiles.find((u) => u.id === id);
    set({ activeUnifiedProfileId: id, viewMode: "unified-profile" });
    if (!unified) return;
    const cache = get().profileDetails;
    for (const memberId of unified.memberIds) {
      if (!cache[memberId]) {
        void api
          .getGitHubProfileDetail(memberId)
          .then((detail) => {
            set((state) => ({
              profileDetails: { ...state.profileDetails, [memberId]: detail },
            }));
          })
          .catch((err) => set({ toast: String(err) }));
      }
    }
  },

  selectOnlyRepo: (repoId) => {
    const next = [repoId];
    const commitsOnly = isCommitsOnlySelection(get().repos, next);
    set((state) => ({
      viewMode: "dashboard",
      selectedRepoIds: next,
      branchMode: "default",
      branchName: "",
      fromUnix: null,
      toUnix: null,
      periodPreset: "all",
      metric: commitsOnly && state.metric !== "commits" ? "commits" : state.metric,
    }));
    fetchBranches(next);
    void get().refreshDashboard();
  },

  selectWorkspace: (ws) => {
    const commitsOnly = isCommitsOnlySelection(get().repos, ws.repoIds);
    set((state) => ({
      viewMode: "dashboard",
      selectedRepoIds: ws.repoIds,
      branchMode: "default",
      branchName: "",
      fromUnix: null,
      toUnix: null,
      periodPreset: "all",
      metric: commitsOnly && state.metric !== "commits" ? "commits" : state.metric,
    }));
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

  setFirstParent: (firstParent) => {
    set({ firstParent });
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
    clearSearchDebounce();
    searchDebounceTimer = setTimeout(() => {
      searchDebounceTimer = null;
      void get().refreshDashboard();
    }, SEARCH_DEBOUNCE_MS);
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

  handleUpdateProgress: (p) => {
    if (p.stage === "error") {
      set({
        updateProgress: p,
        installingUpdate: false,
        toast: p.message || tr("updateFailedToast"),
      });
      return;
    }
    if (p.stage === "done") {
      set({ updateProgress: p, installingUpdate: false });
      return;
    }
    set({ updateProgress: p });
  },

  checkForUpdate: async (silent = false) => {
    set({ checkingUpdate: true });
    try {
      const info = await api.checkForUpdate();
      set((state) => ({
        updateInfo: info,
        updateDismissed: info.available ? false : state.updateDismissed,
        checkingUpdate: false,
      }));
      if (!silent) {
        set({
          toast: info.available
            ? tr("updateAvailableToast", { version: info.latestVersion })
            : tr("upToDateToast", { version: info.currentVersion }),
        });
      }
    } catch (err) {
      set({ checkingUpdate: false });
      if (!silent) {
        set({ toast: String(err) });
      }
    }
  },

  installUpdate: async () => {
    const info = get().updateInfo;
    if (!info) return;
    set({
      installingUpdate: true,
      updateProgress: { stage: "downloading", downloaded: 0, total: 0, percent: 0, message: "" },
    });
    try {
      await api.installUpdate(info);
    } catch (err) {
      set({ toast: String(err) });
    } finally {
      set({ installingUpdate: false });
    }
  },

  dismissUpdate: () => set({ updateDismissed: true }),
  };
});
