export interface GitStatus {
  available: boolean;
  version: string;
  binaryPath: string;
  versionWarning?: string;
}

export type CloneMode = "full" | "commits_only";

export interface Repository {
  id: number;
  name: string;
  sourceType: "local" | "remote";
  sourceLocation: string;
  cachePath: string;
  cloneMode?: CloneMode;
  defaultBranch: string;
  ownerName?: string;
  ownerAvatarUrl?: string;
  hasToken: boolean;
  lastSyncedAt: number | null;
  lastError: string;
  groupId?: number | null;
  sortOrder?: number;
  createdAt: number;
}

export interface RepoGroup {
  id: number;
  name: string;
  color: string;
  collapsed: boolean;
  sortOrder: number;
  createdAt: number;
}

export interface RemoteRepoPreview {
  reachable: boolean;
  sanitizedUrl: string;
  name: string;
  ownerName: string;
  ownerAvatarUrl: string;
  defaultBranch: string;
  branchCount: number;
  error: string;
}

export interface SyncProgress {
  repoId: number;
  stage: "cloning" | "fetching" | "indexing" | "done" | "error" | "cancelled";
  processedCommits: number;
  message: string;
  percent?: number;
  bytes?: number;
}

export interface Workspace {
  id: number;
  name: string;
  repoIds: number[];
  createdAt: number;
}

export type MetricType = "commits" | "additions" | "deletions";
export type PeriodPreset = "all" | "30d" | "3m" | "1y" | "custom";
export type BranchMode = "default" | "all" | "specific";

export interface AnalyticsQuery {
  repoIds: number[];
  branchMode: BranchMode;
  branchName: string;
  excludeMerges: boolean;
  fromUnix: number | null;
  toUnix: number | null;
  metric: MetricType;
  granularity: "auto" | "day" | "week" | "month";
  noiseFilterEnabled: boolean;
  hideNoiseOnlyCommits: boolean;
  searchAuthor: string;
  timezoneMode?: "utc" | "author";
  firstParent?: boolean;
}

export interface TimeBucket {
  timestamp: number;
  commits: number;
  additions: number;
  deletions: number;
}

export interface RepoContribution {
  repoId: number;
  repoName: string;
  commits: number;
  additions: number;
  deletions: number;
}

export interface ContributorSummary {
  key: string;
  groupId: number;
  rank: number;
  displayName: string;
  primaryEmail: string;
  avatarColor: string;
  avatarCandidates?: string[];
  commits: number;
  additions: number;
  deletions: number;
  series: number[];
  repoBreakdown: RepoContribution[];
}

export interface NoiseImpactSummary {
  excludedFiles: number;
  excludedAdditions: number;
  excludedDeletions: number;
  activeRulesCount: number;
}

export interface DashboardResponse {
  resolvedGranularity: string;
  minTimestamp: number;
  maxTimestamp: number;
  windowStart: number;
  windowEnd: number;
  totalCommits: number;
  totalAdditions: number;
  totalDeletions: number;
  fullTimeline: TimeBucket[];
  windowBuckets: TimeBucket[];
  sharedMaxY: number;
  contributors: ContributorSummary[];
  noiseImpact: NoiseImpactSummary;
  busFactorSeries?: BusFactorPoint[];
}

export interface BusFactorPoint {
  timestamp: number;
  busFactor: number;
  topShare: number;
}

export interface CommitFileDetail {
  filePath: string;
  extension: string;
  additions: number;
  deletions: number;
  isBinary: boolean;
  isNoisy: boolean;
}

export interface CommitDetail {
  repoId: number;
  repoName: string;
  sha: string;
  shortSha: string;
  authoredAt: number;
  subject: string;
  isMerge: boolean;
  additions: number;
  deletions: number;
  files: CommitFileDetail[];
}

export interface PathStat {
  path: string;
  commits: number;
  additions: number;
  deletions: number;
}

export interface LanguageStat {
  extension: string;
  language: string;
  commits: number;
  additions: number;
  deletions: number;
  percentage: number;
}

export interface ContributorDetailResponse {
  summary: ContributorSummary;
  commits: CommitDetail[];
  topDirectories: PathStat[];
  topFiles: PathStat[];
  languages: LanguageStat[];
}

export interface AliasGroup {
  id: number;
  canonicalName: string;
  canonicalEmail: string;
  avatarColor: string;
  memberEmails: string[];
}

export interface RawAuthorIdentity {
  emailNorm: string;
  latestName: string;
  commitCount: number;
}

export interface DuplicateSuggestion {
  reason: string;
  suggestedName: string;
  emails: string[];
}

export interface AliasState {
  groups: AliasGroup[];
  ungrouped: RawAuthorIdentity[];
  suggestions: DuplicateSuggestion[];
}

export interface NoiseRule {
  id: number;
  pattern: string;
  category: string;
  enabled: boolean;
  isPreset: boolean;
}

export interface AppSettings {
  theme: string;
  avatarsOnlineEnabled: boolean;
  gitBinaryPath: string;
  autoCheckUpdates?: boolean;
  language?: string;
  customTheme?: string;
  autoSyncIntervalMin?: number;
  detectRenames?: boolean;
  timezoneMode?: "utc" | "author";
  lastSeenVersion?: string;
}

export interface UISession {
  viewMode: ViewMode;
  selectedRepoIds: number[];
  selectedProfileIds: number[];
  activeUnifiedProfileId: number;
}

export interface UpdateInfo {
  available: boolean;
  currentVersion: string;
  latestVersion: string;
  releaseUrl: string;
  releaseNotes: string;
  assetName: string;
  assetUrl: string;
  checksumsUrl: string;
  publishedAt: string;
}

export interface UpdateProgress {
  stage: "downloading" | "verifying" | "installing" | "done" | "error";
  downloaded: number;
  total: number;
  percent: number;
  message: string;
}

export type ViewMode = "dashboard" | "profile" | "compare-profiles" | "unified-profile";

export interface UnifiedProfile {
  id: number;
  displayName: string;
  avatarUrl: string;
  memberIds: number[];
  createdAt: number;
}

export interface GitHubProfile {
  id: number;
  login: string;
  provider?: "github" | "gitlab";
  baseUrl?: string;
  displayName: string;
  avatarUrl: string;
  bio: string;
  company: string;
  location: string;
  blog: string;
  htmlUrl: string;
  publicRepos: number;
  followers: number;
  following: number;
  githubCreatedAt: number | null;
  isSelf: boolean;
  hasToken: boolean;
  lastSyncedAt: number | null;
  lastError: string;
  createdAt: number;
}

export interface GitHubProfileRepo {
  profileId: number;
  repoName: string;
  fullName: string;
  description: string;
  language: string;
  stars: number;
  forks: number;
  openIssues: number;
  isPrivate: boolean;
  isFork: boolean;
  cloneUrl: string;
  htmlUrl: string;
  pushedAt: number | null;
  trackedRepoId: number | null;
  localCommits: number;
}

export interface GitHubProfileActivity {
  profileId: number;
  dayBucket: string;
  commits: number;
  prs: number;
  issues: number;
}

export interface GitHubProfileDetail {
  profile: GitHubProfile;
  repos: GitHubProfileRepo[];
  activity: GitHubProfileActivity[];
  totalStars: number;
  totalForks: number;
  recentCommits: number;
  localCommits: number;
}

export interface DeviceCodeResponse {
  deviceCode: string;
  userCode: string;
  verificationUri: string;
  expiresIn: number;
  interval: number;
}

export interface YearRepoContribution {
  fullName: string;
  commits: number;
  isPrivate: boolean;
  language?: string;
}

export interface YearActivityPayload {
  year: number;
  activity: GitHubProfileActivity[];
  topRepos: YearRepoContribution[];
  total: number;
}

export interface FileHotspot {
  filePath: string;
  commits: number;
  additions: number;
  deletions: number;
  churn: number;
}

export interface DirOwnership {
  directory: string;
  topAuthor: string;
  sharePct: number;
  commits: number;
  busFactor: number;
}

export interface CommitHygiene {
  total: number;
  conventional: number;
  conventionalPct: number;
  typeCounts: Record<string, number>;
  fixupWip: number;
  avgSubjectLen: number;
  longSubjects: number;
}

export interface TeamInsights {
  heatmap: number[][];
  weekendPct: number;
  nightPct: number;
  chronotype: "owl" | "lark" | "balanced";
  peakHour: number;
  peakWeekday: number;
  totalCommits: number;
  totalLines: number;
  churnRatio: number;
  avgCommitSize: number;
  hotspots: FileHotspot[];
  ownership: DirOwnership[];
  commitHygiene?: CommitHygiene;
}
