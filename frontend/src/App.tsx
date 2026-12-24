import { useEffect, useRef, useState } from "react";
import type * as echarts from "echarts";
import { AlertTriangle, FolderGit2, Loader2 } from "lucide-react";
import { api } from "./api/client";
import { useT } from "./i18n";
import { useAppStore, isCommitsOnlySelection } from "./store/useAppStore";
import { formatCount } from "./utils/format";
import { openExternalUrl } from "./utils/openExternal";
import { Sidebar } from "./components/sidebar/Sidebar";
import { FilterHeader } from "./components/dashboard/FilterHeader";
import { OverviewCard } from "./components/dashboard/OverviewCard";
import { TeamInsightsPanel } from "./components/dashboard/TeamInsightsPanel";
import { ContributorGrid } from "./components/dashboard/ContributorGrid";
import { DashboardSkeleton } from "./components/dashboard/DashboardSkeleton";
import { ContributorDrawer } from "./components/drilldown/ContributorDrawer";
import { ProfileView } from "./components/profiles/ProfileView";
import { ProfileCompareView } from "./components/profiles/ProfileCompareView";
import { UnifiedProfileView } from "./components/profiles/UnifiedProfileView";
import { AddRemoteModal } from "./components/modals/AddRemoteModal";
import { AddProfileModal } from "./components/modals/AddProfileModal";
import { AliasManagerModal } from "./components/modals/AliasManagerModal";
import { NoiseFilterModal } from "./components/modals/NoiseFilterModal";
import { ExportModal } from "./components/modals/ExportModal";
import { SettingsModal } from "./components/modals/SettingsModal";
import { SupportModal } from "./components/modals/SupportModal";
import { QuickSwitcherModal } from "./components/modals/QuickSwitcherModal";
import { ShortcutsModal } from "./components/modals/ShortcutsModal";
import { WhatsNewModal } from "./components/modals/WhatsNewModal";
import { UpdateProgressBar } from "./components/common/UpdateProgressBar";

export function App() {
  const t = useT();
  const {
    gitStatus,
    settings,
    repos,
    selectedRepoIds,
    dashboard,
    loadingDashboard,
    syncProgress,
    viewMode,
    appVersion,
    selectedProfileIds,
    activeUnifiedProfileId,
    toast,
    updateInfo,
    updateProgress,
    updateDismissed,
    installingUpdate,
    setToast,
    loadInitial,
    applyTheme,
    handleSyncProgress,
    handleUpdateProgress,
    installUpdate,
    dismissUpdate,
  } = useAppStore();
  const [addRemoteOpen, setAddRemoteOpen] = useState(false);
  const [addProfileOpen, setAddProfileOpen] = useState(false);
  const [aliasesOpen, setAliasesOpen] = useState(false);
  const [noiseOpen, setNoiseOpen] = useState(false);
  const [exportOpen, setExportOpen] = useState(false);
  const [settingsOpen, setSettingsOpen] = useState(false);
  const [supportOpen, setSupportOpen] = useState(false);
  const [quickSwitcherOpen, setQuickSwitcherOpen] = useState(false);
  const [shortcutsOpen, setShortcutsOpen] = useState(false);
  const [whatsNewOpen, setWhatsNewOpen] = useState(false);
  const dashboardRef = useRef<HTMLDivElement>(null);
  const overviewChartRef = useRef<echarts.ECharts | null>(null);

  useEffect(() => {
    void loadInitial();
    const unsub = api.onSyncProgress(handleSyncProgress);
    const unsubUpdate = api.onUpdateProgress(handleUpdateProgress);
    return () => {
      if (typeof unsub === "function") unsub();
      if (typeof unsubUpdate === "function") unsubUpdate();
    };
  }, [loadInitial, handleSyncProgress, handleUpdateProgress]);

  useEffect(() => {
    if (typeof api.saveUISession !== "function") return;
    const timer = window.setTimeout(() => {
      void api
        .saveUISession({ viewMode, selectedRepoIds, selectedProfileIds, activeUnifiedProfileId: activeUnifiedProfileId ?? 0 })
        .catch(() => {});
    }, 300);
    return () => window.clearTimeout(timer);
  }, [viewMode, selectedRepoIds, selectedProfileIds, activeUnifiedProfileId]);

  useEffect(() => {
    if (settings.theme !== "system" || typeof window.matchMedia !== "function") return;
    const media = window.matchMedia("(prefers-color-scheme: dark)");
    const handleChange = () => applyTheme("system", settings.customTheme);
    media.addEventListener("change", handleChange);
    return () => media.removeEventListener("change", handleChange);
  }, [settings.theme, settings.customTheme, applyTheme]);

  useEffect(() => {
    if (!toast) return;
    const t = window.setTimeout(() => setToast(null), 4000);
    return () => window.clearTimeout(t);
  }, [toast, setToast]);

  useEffect(() => {
    if (!appVersion || appVersion === "dev") return;
    const previous = settings.lastSeenVersion;
    if (previous === appVersion) return;
    if (previous) setWhatsNewOpen(true);
    const next = { ...settings, lastSeenVersion: appVersion };
    useAppStore.setState({ settings: next });
    void api.saveSettings(next).catch(() => {});
  }, [appVersion, settings]);

  useEffect(() => {
    const intervalMin = settings.autoSyncIntervalMin ?? 0;
    if (intervalMin <= 0 || selectedRepoIds.length === 0) return;
    const id = window.setInterval(() => {
      void api.syncRepos(selectedRepoIds).catch(() => {});
    }, intervalMin * 60_000);
    return () => window.clearInterval(id);
  }, [settings.autoSyncIntervalMin, selectedRepoIds]);

  useEffect(() => {
    const handleKeyDown = (e: KeyboardEvent) => {
      const target = e.target as HTMLElement | null;
      const typing =
        target &&
        (target.tagName === "INPUT" || target.tagName === "TEXTAREA" || target.tagName === "SELECT" || target.isContentEditable);
      if (!e.ctrlKey && !e.metaKey && !e.altKey && !typing && (e.key === "?" || (e.key === "/" && e.shiftKey))) {
        e.preventDefault();
        setShortcutsOpen(true);
        return;
      }
      if (!(e.ctrlKey || e.metaKey)) return;
      const key = e.key.toLowerCase();
      if (key === "k") {
        e.preventDefault();
        setQuickSwitcherOpen((prev) => !prev);
      } else if (key === "r") {
        e.preventDefault();
        if (selectedRepoIds.length > 0) {
          void api.syncRepos(selectedRepoIds).catch((err) => setToast(String(err)));
        }
      } else if (e.key === ",") {
        e.preventDefault();
        setSettingsOpen(true);
      }
    };
    window.addEventListener("keydown", handleKeyDown);
    return () => window.removeEventListener("keydown", handleKeyDown);
  }, [selectedRepoIds, setToast]);

  const activeSyncItems = selectedRepoIds
    .map((id) => ({ id, repo: repos.find((r) => r.id === id), progress: syncProgress[id] }))
    .filter(
      (item): item is { id: number; repo: (typeof repos)[number] | undefined; progress: NonNullable<(typeof syncProgress)[number]> } =>
        Boolean(item.progress && ["cloning", "fetching", "indexing"].includes(item.progress.stage))
    );

  const stageLabel = (stage: string) => {
    if (stage === "cloning") return t("syncStageCloning");
    if (stage === "fetching") return t("syncStageFetching");
    if (stage === "indexing") return t("syncStageIndexing");
    return stage;
  };

  const renderSyncCard = () =>
    activeSyncItems.length > 0 ? (
      <div className="space-y-2.5" data-testid="active-sync-banner">
        {activeSyncItems.map(({ id, repo, progress }) => (
          <div
            key={id}
            className="rounded-lg border border-[#1f6feb]/50 bg-[#1f6feb]/10 px-4 py-3 flex flex-wrap items-center justify-between gap-3 text-xs shadow-sm"
          >
            <div className="flex items-center gap-3 min-w-0">
              <Loader2 className="w-4 h-4 animate-spin text-[#58a6ff] shrink-0" />
              <div className="min-w-0 space-y-0.5">
                <div className="flex flex-wrap items-center gap-2">
                  <span className="font-semibold text-[var(--text-primary)] truncate">
                    {t("syncingRepoLabel")} {repo?.name ?? `#${id}`}
                  </span>
                  <span className="px-2 py-0.5 rounded-full text-[10px] font-medium uppercase tracking-wider bg-[#1f6feb]/20 text-[#58a6ff] border border-[#1f6feb]/40">
                    {stageLabel(progress.stage)}
                  </span>
                  {progress.processedCommits > 0 && (
                    <span className="font-mono text-[11px] text-[var(--text-primary)]">
                      {formatCount(progress.processedCommits)} {t("commitsProcessedLabel")}
                    </span>
                  )}
                  {typeof progress.percent === "number" && progress.percent > 0 && (
                    <span className="font-mono text-[11px] text-[var(--text-primary)]">
                      {progress.percent}%
                      {typeof progress.bytes === "number" && progress.bytes > 0
                        ? ` · ${(progress.bytes / (1024 * 1024)).toFixed(1)} MB`
                        : ""}
                    </span>
                  )}
                </div>
                {progress.message && (
                  <div className="text-[11px] text-[var(--text-muted)] truncate">{progress.message}</div>
                )}
              </div>
            </div>
            <button
              type="button"
              onClick={() => void api.cancelSync(id).catch((err) => setToast(String(err)))}
              className="shrink-0 px-2.5 py-1 rounded-md border border-[var(--border-default)] bg-[var(--bg-surface)] text-[var(--text-muted)] hover:text-[#f85149] hover:border-[#f85149]/60 cursor-pointer"
            >
              {t("cancel")}
            </button>
          </div>
        ))}
      </div>
    ) : null;

  return (
    <div className="h-screen flex overflow-hidden bg-[var(--bg-canvas)] text-[var(--text-primary)]">
      <Sidebar
        onOpenAddRemote={() => setAddRemoteOpen(true)}
        onOpenAddProfile={() => setAddProfileOpen(true)}
        onOpenAliases={() => setAliasesOpen(true)}
        onOpenNoise={() => setNoiseOpen(true)}
        onOpenSettings={() => setSettingsOpen(true)}
        onOpenSupport={() => setSupportOpen(true)}
      />

      <main className="flex-1 min-w-0 overflow-y-auto p-3 sm:p-4 lg:p-6 space-y-3 sm:space-y-4 lg:space-y-5">
        {updateInfo?.available && !updateDismissed && (
          <div className="rounded-lg border border-[#1f6feb]/50 bg-[#1f6feb]/10 px-4 py-2.5 space-y-2 text-xs">
            <div className="flex items-center justify-between gap-3">
              <div className="flex items-center gap-2 min-w-0">
                <span>
                  {t("updateAvailable")} <span className="font-semibold">{updateInfo.latestVersion}</span>
                  <span className="text-[var(--text-muted)]"> ({t("currentVersion")} {updateInfo.currentVersion})</span>
                </span>
                {updateInfo.releaseUrl && (
                  <a
                    href={updateInfo.releaseUrl}
                    target="_blank"
                    rel="noreferrer"
                    onClick={(e) => {
                      e.preventDefault();
                      openExternalUrl(updateInfo.releaseUrl);
                    }}
                    className="text-[#58a6ff] hover:underline shrink-0"
                  >
                    {t("releaseNotes")}
                  </a>
                )}
              </div>
              <div className="flex items-center gap-2 shrink-0">
                <button
                  type="button"
                  disabled={installingUpdate}
                  onClick={() => void installUpdate()}
                  className="px-2.5 py-1 rounded bg-[#238636] text-white font-medium disabled:opacity-50"
                >
                  {installingUpdate ? t("updating") : t("updateAndRestart")}
                </button>
                <button
                  type="button"
                  aria-label={t("dismissUpdate")}
                  onClick={dismissUpdate}
                  className="px-1.5 py-0.5 rounded hover:bg-[var(--bg-elevated)] text-sm leading-none"
                >
                  ×
                </button>
              </div>
            </div>
            {installingUpdate && updateProgress && <UpdateProgressBar progress={updateProgress} />}
          </div>
        )}

        {gitStatus && (!gitStatus.available || gitStatus.versionWarning) && (
          <div className="rounded-lg border border-[#f85149]/60 bg-[#f85149]/10 p-4 flex items-center justify-between text-xs">
            <div className="flex items-center gap-2">
              <AlertTriangle className="w-4 h-4 text-[#f85149]" />
              {!gitStatus.available ? (
                <span>{t("gitNotFoundMessage")}</span>
              ) : (
                <span>{gitStatus.versionWarning}</span>
              )}
            </div>
            <button onClick={() => setSettingsOpen(true)} className="px-2.5 py-1 rounded border border-[#f85149]/60">
              {t("openSettings")}
            </button>
          </div>
        )}

        {viewMode === "profile" ? (
          <ProfileView />
        ) : viewMode === "compare-profiles" ? (
          <ProfileCompareView />
        ) : viewMode === "unified-profile" ? (
          <UnifiedProfileView />
        ) : repos.length === 0 || selectedRepoIds.length === 0 ? (
          <div className="h-full flex flex-col items-center justify-center text-center max-w-md mx-auto space-y-3">
            <FolderGit2 className="w-12 h-12 text-[var(--text-muted)]" />
            <h1 className="text-lg font-semibold">GitCheckCommits</h1>
            <p className="text-xs text-[var(--text-muted)]">{t("emptySubtitle")}</p>
            <div className="flex flex-wrap items-center justify-center gap-2 pt-1">
              <button
                type="button"
                onClick={() => setAddRemoteOpen(true)}
                className="px-3 py-1.5 rounded-md bg-[var(--accent-bar)] hover:bg-[var(--accent-bar-hover)] text-white text-xs font-medium"
              >
                {t("emptyAddRepo")}
              </button>
              <button
                type="button"
                onClick={() => setAddProfileOpen(true)}
                className="px-3 py-1.5 rounded-md border border-[var(--border-default)] bg-[var(--bg-surface)] hover:bg-[var(--bg-elevated)] text-xs font-medium"
              >
                {t("emptyAddProfile")}
              </button>
            </div>
          </div>
        ) : (
          <div ref={dashboardRef} className="space-y-5">
            {renderSyncCard()}
            <FilterHeader onOpenExport={() => setExportOpen(true)} onOpenNoise={() => setNoiseOpen(true)} />
            {loadingDashboard && !dashboard ? (
              <DashboardSkeleton />
            ) : activeSyncItems.length > 0 && (!dashboard || dashboard.totalCommits === 0) ? null : (
              <>
                <OverviewCard onChartInstance={(inst) => (overviewChartRef.current = inst)} />
                {dashboard && (
                  <TeamInsightsPanel commitsOnly={isCommitsOnlySelection(repos, selectedRepoIds)} />
                )}
                <ContributorGrid onOpenAliases={() => setAliasesOpen(true)} />
              </>
            )}
          </div>
        )}
      </main>

      <ContributorDrawer />
      <AddRemoteModal open={addRemoteOpen} onClose={() => setAddRemoteOpen(false)} />
      <AddProfileModal open={addProfileOpen} onClose={() => setAddProfileOpen(false)} />
      <AliasManagerModal open={aliasesOpen} onClose={() => setAliasesOpen(false)} />
      <NoiseFilterModal open={noiseOpen} onClose={() => setNoiseOpen(false)} />
      <ExportModal
        open={exportOpen}
        onClose={() => setExportOpen(false)}
        getDashboardEl={() => dashboardRef.current}
        getOverviewChart={() => overviewChartRef.current}
      />
      <SettingsModal open={settingsOpen} onClose={() => setSettingsOpen(false)} />
      <SupportModal open={supportOpen} onClose={() => setSupportOpen(false)} />
      <QuickSwitcherModal open={quickSwitcherOpen} onClose={() => setQuickSwitcherOpen(false)} />
      <ShortcutsModal open={shortcutsOpen} onClose={() => setShortcutsOpen(false)} />
      <WhatsNewModal open={whatsNewOpen} version={appVersion} releaseUrl={updateInfo?.releaseUrl} onClose={() => setWhatsNewOpen(false)} />

      {toast && (
        <div className="fixed bottom-4 right-4 z-50 px-3.5 py-2 rounded-md bg-[var(--bg-elevated)] border border-[var(--border-default)] text-xs shadow-lg">
          {toast}
        </div>
      )}
    </div>
  );
}
