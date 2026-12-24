import { Events } from "@wailsio/runtime";
import * as AppBindings from "../../bindings/github.com/krl76/GitCheckCommits/app";
import type {
  AliasGroup,
  AliasState,
  AnalyticsQuery,
  AppSettings,
  CloneMode,
  ContributorDetailResponse,
  DashboardResponse,
  DeviceCodeResponse,
  GitHubProfile,
  GitHubProfileDetail,
  GitStatus,
  NoiseRule,
  RemoteRepoPreview,
  RepoGroup,
  Repository,
  SyncProgress,
  TeamInsights,
  UnifiedProfile,
  UpdateInfo,
  UpdateProgress,
  UISession,
  Workspace,
  YearActivityPayload,
} from "./types";

// Runtime bridge delegates directly to Wails generated bindings.
const b = AppBindings;

const toAnalyticsQuery = (q: AnalyticsQuery) => ({
  ...q,
  firstParent: q.firstParent ?? false,
  hideNoiseOnlyCommits: q.hideNoiseOnlyCommits ?? false,
  timezoneMode: q.timezoneMode ?? "utc",
});

const toAppSettings = (s: AppSettings) => ({
  ...s,
  autoCheckUpdates: s.autoCheckUpdates ?? true,
  language: s.language ?? "en",
  customTheme: s.customTheme ?? "",
  autoSyncIntervalMin: s.autoSyncIntervalMin ?? 0,
  detectRenames: s.detectRenames ?? true,
  timezoneMode: s.timezoneMode ?? "utc",
});

export const api = {
  checkGitAvailable: () => b.CheckGitAvailable() as Promise<GitStatus>,
  pickLocalDirectory: () => b.PickLocalDirectory() as Promise<string>,
  addLocalRepo: (path: string, name: string) => b.AddLocalRepo(path, name) as Promise<Repository>,
  probeRemoteRepo: (url: string, token: string) =>
    b.ProbeRemoteRepo({ url, token }) as Promise<RemoteRepoPreview>,
  addRemoteRepo: (url: string, name: string, token: string, cloneMode: CloneMode = "full") =>
    b.AddRemoteRepo({ url, name, token, cloneMode }) as Promise<Repository>,
  openRepoLocation: (repoId: number) => b.OpenRepoLocation(repoId) as Promise<string>,
  updateRemoteToken: (repoId: number, token: string) => b.UpdateRemoteToken(repoId, token) as Promise<void>,
  removeRepo: (repoId: number) => b.RemoveRepo(repoId) as Promise<void>,
  listRepos: () => b.ListRepos() as Promise<Repository[]>,
  syncRepo: (repoId: number) => b.SyncRepo(repoId) as Promise<void>,
  syncRepos: (repoIds: number[]) => b.SyncRepos(repoIds) as Promise<void>,
  cancelSync: (repoId: number) => b.CancelSync(repoId) as Promise<void>,
  listBranches: (repoIds: number[]) => b.ListBranches(repoIds) as Promise<string[]>,
  listWorkspaces: () => b.ListWorkspaces() as Promise<Workspace[]>,
  saveWorkspace: (ws: Omit<Workspace, "createdAt">) =>
    b.SaveWorkspace({ ...ws, createdAt: 0 }) as Promise<Workspace>,
  deleteWorkspace: (id: number) => b.DeleteWorkspace(id) as Promise<void>,
  listRepoGroups: () => b.ListRepoGroups() as Promise<RepoGroup[]>,
  createRepoGroup: (name: string, color: string) => b.CreateRepoGroup(name, color) as Promise<RepoGroup>,
  updateRepoGroup: (id: number, name: string, color: string, collapsed: boolean) =>
    b.UpdateRepoGroup(id, name, color, collapsed) as Promise<void>,
  deleteRepoGroup: (id: number) => b.DeleteRepoGroup(id) as Promise<void>,
  reorderRepoGroups: (groupIds: number[]) => b.ReorderRepoGroups(groupIds) as Promise<void>,
  moveRepos: (groupId: number | null, orderedRepoIds: number[]) =>
    b.MoveRepos(groupId, orderedRepoIds) as Promise<void>,
  autoGroupReposByOwner: () => b.AutoGroupReposByOwner() as Promise<number>,
  listGitHubProfiles: () => b.ListGitHubProfiles() as Promise<GitHubProfile[]>,
  addGitHubProfile: (loginOrUrl: string, token: string, isSelf: boolean) =>
    b.AddGitHubProfile(loginOrUrl, token, isSelf) as Promise<GitHubProfile>,
  addGitLabProfile: (usernameOrUrl: string, token: string, isSelf: boolean) =>
    b.AddGitLabProfile(usernameOrUrl, token, isSelf) as Promise<GitHubProfile>,
  syncGitHubProfile: (profileId: number) =>
    b.SyncGitHubProfile(profileId) as Promise<GitHubProfileDetail>,
  getGitHubProfileDetail: (profileId: number) =>
    b.GetGitHubProfileDetail(profileId) as Promise<GitHubProfileDetail>,
  fetchGitHubYearActivity: (profileId: number, year: number) =>
    b.FetchGitHubYearActivity(profileId, year) as Promise<YearActivityPayload>,
  fetchGitHubRangeActivity: (profileId: number, fromDate: string, toDate: string) =>
    b.FetchGitHubRangeActivity(profileId, fromDate, toDate) as Promise<YearActivityPayload>,
  getTeamInsights: (q: AnalyticsQuery) => b.GetTeamInsights(toAnalyticsQuery(q)) as Promise<TeamInsights>,
  updateGitHubProfileToken: (profileId: number, token: string) =>
    b.UpdateGitHubProfileToken(profileId, token) as Promise<GitHubProfileDetail>,
  trackGitHubProfileRepo: (profileId: number, cloneUrl: string, repoName: string, cloneMode: CloneMode = "full") =>
    b.TrackGitHubProfileRepo(profileId, cloneUrl, repoName, cloneMode) as Promise<Repository>,
  fetchImageDataURL: (url: string) => b.FetchImageDataURL(url) as Promise<string>,
  setSelfGitHubProfile: (profileId: number) =>
    b.SetSelfGitHubProfile(profileId) as Promise<void>,
  removeGitHubProfile: (profileId: number) =>
    b.RemoveGitHubProfile(profileId) as Promise<void>,
  listUnifiedProfiles: () => b.ListUnifiedProfiles() as Promise<UnifiedProfile[]>,
  createUnifiedProfile: (displayName: string, memberIds: number[]) =>
    b.CreateUnifiedProfile(displayName, memberIds) as Promise<UnifiedProfile>,
  deleteUnifiedProfile: (id: number) => b.DeleteUnifiedProfile(id) as Promise<void>,
  startGitHubDeviceFlow: () => b.StartGitHubDeviceFlow() as Promise<DeviceCodeResponse>,
  completeGitHubDeviceFlow: (deviceCode: string, intervalSec: number) =>
    b.CompleteGitHubDeviceFlow(deviceCode, intervalSec) as Promise<GitHubProfile>,
  cancelGitHubDeviceFlow: () => b.CancelGitHubDeviceFlow() as Promise<void>,
  startGitLabDeviceFlow: () => b.StartGitLabDeviceFlow() as Promise<DeviceCodeResponse>,
  completeGitLabDeviceFlow: (deviceCode: string, intervalSec: number) =>
    b.CompleteGitLabDeviceFlow(deviceCode, intervalSec) as Promise<GitHubProfile>,
  getDashboard: (q: AnalyticsQuery) => b.GetDashboard(toAnalyticsQuery(q)) as Promise<DashboardResponse>,
  getContributorDetail: (q: AnalyticsQuery & { authorKey: string; searchText: string }) =>
    b.GetContributorDetail({
      ...toAnalyticsQuery(q),
      authorKey: q.authorKey,
      searchText: q.searchText,
    }) as Promise<ContributorDetailResponse>,
  listAliases: () => b.ListAliases() as Promise<AliasState>,
  saveAliasGroup: (g: AliasGroup) => b.SaveAliasGroup(g) as Promise<AliasGroup>,
  deleteAliasGroup: (id: number) => b.DeleteAliasGroup(id) as Promise<void>,
  importMailmap: (repoId: number) => b.ImportMailmap(repoId) as Promise<number>,
  listNoiseRules: () => b.ListNoiseRules() as Promise<NoiseRule[]>,
  saveNoiseRules: (rules: NoiseRule[]) => b.SaveNoiseRules(rules) as Promise<void>,
  resetNoiseRulesToDefault: () => b.ResetNoiseRulesToDefault() as Promise<NoiseRule[]>,
  getSettings: () => b.GetSettings() as Promise<AppSettings>,
  saveSettings: (s: AppSettings) => b.SaveSettings(toAppSettings(s)) as Promise<void>,
  getAppVersion: () => b.GetAppVersion() as Promise<string>,
  getUISession: () => b.GetUISession() as Promise<UISession>,
  saveUISession: (session: UISession) => b.SaveUISession(session) as Promise<void>,
  exportDiagnostics: () => b.ExportDiagnostics() as Promise<string>,
  checkForUpdate: () => b.CheckForUpdate() as Promise<UpdateInfo>,
  installUpdate: (info: UpdateInfo) => b.InstallUpdate(info) as Promise<void>,
  exportCSV: (q: AnalyticsQuery, mode: "summary" | "commits") => b.ExportCSV(toAnalyticsQuery(q), mode) as Promise<string>,
  exportJSON: (q: AnalyticsQuery) => b.ExportJSON(toAnalyticsQuery(q)) as Promise<string>,
  exportHTML: (q: AnalyticsQuery) => b.ExportHTML(toAnalyticsQuery(q)) as Promise<string>,
  exportXLSX: (q: AnalyticsQuery) => b.ExportXLSX(toAnalyticsQuery(q)) as Promise<string>,
  savePNGFile: (defaultName: string, dataURL: string) => b.SavePNGFile(defaultName, dataURL) as Promise<string>,
  savePNGsToFolder: (files: { fileName: string; dataUrl: string }[]) =>
    b.SavePNGsToFolder(files) as Promise<string>,
  onSyncProgress: (cb: (p: SyncProgress) => void) => {
    try {
      return Events.On("sync:progress", (ev) => cb(ev.data as SyncProgress));
    } catch {
      return () => {};
    }
  },
  onUpdateProgress: (cb: (p: UpdateProgress) => void) => {
    try {
      return Events.On("update:progress", (ev) => cb(ev.data as UpdateProgress));
    } catch {
      return () => {};
    }
  },
};
