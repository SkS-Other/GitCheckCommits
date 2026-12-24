import { useEffect, useRef, useState } from "react";
import {
  ChevronDown,
  ChevronRight,
  FolderOpen,
  FolderPlus,
  Globe,
  RefreshCw,
  Search,
  Trash2,
  Users,
  Filter,
  Settings,
  PanelLeftClose,
  PanelLeftOpen,
  XCircle,
  Layers,
  Pencil,
  Wand2,
  UserPlus,
  Star,
} from "lucide-react";
import { api } from "../../api/client";
import type { RepoGroup, Repository } from "../../api/types";
import { useT } from "../../i18n";
import { useAppStore } from "../../store/useAppStore";
import { formatRelativeSync, getInitials } from "../../utils/format";
import { RepoOwnerIcon } from "../common/AuthorAvatar";

const MIME_REPO = "application/x-gcc-repo";
const MIME_GROUP = "application/x-gcc-group";

type DragPayload =
  | { kind: "repo"; id: number }
  | { kind: "group"; id: number };

type DropEdge = "before" | "after";

function computeDropEdge(clientY: number, el: HTMLElement): DropEdge {
  const rect = el.getBoundingClientRect();
  if (rect.height <= 0) return "after";
  return clientY < rect.top + rect.height / 2 ? "before" : "after";
}

function insertRelative(ids: number[], draggedId: number, targetId: number, edge: DropEdge): number[] {
  const without = ids.filter((id) => id !== draggedId);
  const idx = without.indexOf(targetId);
  if (idx === -1) return [...without, draggedId];
  const insertAt = edge === "before" ? idx : idx + 1;
  without.splice(insertAt, 0, draggedId);
  return without;
}

interface SidebarProps {
  onOpenAddRemote: () => void;
  onOpenAddProfile?: () => void;
  onOpenAliases: () => void;
  onOpenNoise: () => void;
  onOpenSettings: () => void;
  onOpenSupport?: () => void;
}

export function Sidebar({
  onOpenAddRemote,
  onOpenAddProfile,
  onOpenAliases,
  onOpenNoise,
  onOpenSettings,
  onOpenSupport,
}: SidebarProps) {
  const t = useT();
  const [collapsed, setCollapsed] = useState(() => typeof window !== "undefined" && window.innerWidth < 760);
  const [wsName, setWsName] = useState("");
  const [editingTokenRepoId, setEditingTokenRepoId] = useState<number | null>(null);
  const [tokenDraft, setTokenDraft] = useState("");
  const [savingToken, setSavingToken] = useState(false);

  // Create group inline form state
  const [creatingGroup, setCreatingGroup] = useState(false);
  const [newGroupName, setNewGroupName] = useState("");
  const [includeSelectedInGroup, setIncludeSelectedInGroup] = useState(false);

  // Rename group inline state
  const [renamingGroupId, setRenamingGroupId] = useState<number | null>(null);
  const [renameDraft, setRenameDraft] = useState("");

  // Combine unified profile inline state
  const [combiningProfiles, setCombiningProfiles] = useState(false);
  const [unifiedNameDraft, setUnifiedNameDraft] = useState("");

  // Drag & drop state
  const dragRef = useRef<DragPayload | null>(null);
  const [draggingId, setDraggingId] = useState<DragPayload | null>(null);
  const [repoDropTarget, setRepoDropTarget] = useState<{ repoId: number; edge: DropEdge } | null>(null);
  const [groupDropHighlightId, setGroupDropHighlightId] = useState<number | null>(null);
  const [groupReorderTarget, setGroupReorderTarget] = useState<{ groupId: number; edge: DropEdge } | null>(null);
  const [ungroupedHighlight, setUngroupedHighlight] = useState(false);

  const [contextMenu, setContextMenu] = useState<
    | { kind: "repo"; repoId: number; x: number; y: number }
    | { kind: "group"; groupId: number; x: number; y: number }
    | null
  >(null);

  useEffect(() => {
    if (!contextMenu) return;
    const close = (e: Event) => {
      if (e.target instanceof Element && e.target.closest("[data-sidebar-menu]")) return;
      setContextMenu(null);
    };
    const onKey = (e: KeyboardEvent) => {
      if (e.key === "Escape") setContextMenu(null);
    };
    window.addEventListener("pointerdown", close);
    window.addEventListener("keydown", onKey);
    window.addEventListener("blur", close);
    return () => {
      window.removeEventListener("pointerdown", close);
      window.removeEventListener("keydown", onKey);
      window.removeEventListener("blur", close);
    };
  }, [contextMenu]);

  // Sidebar repo search & quick filter state
  const [repoSearch, setRepoSearch] = useState("");
  const [repoQuickFilter, setRepoQuickFilter] = useState<"all" | "local" | "remote" | "errors">("all");

  const {
    repos,
    repoGroups,
    selectedRepoIds,
    profiles,
    selectedProfileIds,
    unifiedProfiles,
    activeUnifiedProfileId,
    viewMode,
    syncingProfileIds,
    workspaces,
    aliases,
    settings,
    syncProgress,
    selectOnlyRepo,
    toggleRepoSelection,
    toggleGroupSelection,
    selectWorkspace,
    createRepoGroup,
    updateRepoGroup,
    deleteRepoGroup,
    reorderRepoGroups,
    moveRepos,
    autoGroupReposByOwner,
    syncGitHubProfile,
    removeGitHubProfile,
    setSelfGitHubProfile,
    selectOnlyProfile,
    toggleProfileSelection,
    createUnifiedProfile,
    deleteUnifiedProfile,
    selectUnifiedProfile,
    refreshRepos,
    refreshDashboard,
    setToast,
  } = useAppStore();

  useEffect(() => {
    const onResize = () => {
      if (window.innerWidth < 760) setCollapsed(true);
    };
    window.addEventListener("resize", onResize);
    return () => window.removeEventListener("resize", onResize);
  }, []);

  const clearDragState = () => {
    dragRef.current = null;
    setDraggingId(null);
    setRepoDropTarget(null);
    setGroupDropHighlightId(null);
    setGroupReorderTarget(null);
    setUngroupedHighlight(false);
  };

  const readDragPayload = (dt: DataTransfer | null): DragPayload | null => {
    if (dragRef.current) return dragRef.current;
    if (!dt) return null;
    const rawGroup = dt.getData(MIME_GROUP);
    if (rawGroup) {
      const id = Number(rawGroup);
      if (!Number.isNaN(id)) return { kind: "group", id };
    }
    const rawRepo = dt.getData(MIME_REPO);
    if (rawRepo) {
      const id = Number(rawRepo);
      if (!Number.isNaN(id)) return { kind: "repo", id };
    }
    return null;
  };

  const handleAddLocal = async () => {
    try {
      const dir = await api.pickLocalDirectory();
      if (!dir) return;
      const added = await api.addLocalRepo(dir, "");
      await refreshRepos();
      useAppStore.getState().selectOnlyRepo(added.id);
      void api.syncRepo(added.id).catch((err) => setToast(String(err)));
    } catch (err) {
      setToast(String(err));
    }
  };

  const handleSaveWorkspace = async () => {
    if (!wsName.trim() || selectedRepoIds.length === 0) return;
    try {
      await api.saveWorkspace({ id: 0, name: wsName.trim(), repoIds: selectedRepoIds });
      setWsName("");
      await refreshRepos();
    } catch (err) {
      setToast(String(err));
    }
  };

  const handleRemoveRepo = async (repoId: number) => {
    if (editingTokenRepoId === repoId) {
      setEditingTokenRepoId(null);
      setTokenDraft("");
    }
    try {
      await api.removeRepo(repoId);
      await refreshRepos();
      await refreshDashboard();
    } catch (err) {
      setToast(String(err));
    }
  };

  const handleRevealRepo = async (repoId: number) => {
    try {
      await api.openRepoLocation(repoId);
    } catch (err) {
      setToast(String(err));
    }
  };

  const handleSaveToken = async (repoId: number) => {
    setSavingToken(true);
    try {
      await api.updateRemoteToken(repoId, tokenDraft.trim());
      setEditingTokenRepoId(null);
      setTokenDraft("");
      void api.syncRepo(repoId).catch((err) => setToast(String(err)));
    } catch (err) {
      setToast(String(err));
    } finally {
      setSavingToken(false);
    }
  };

  const handleCreateGroup = async (e: React.FormEvent) => {
    e.preventDefault();
    const trimmed = newGroupName.trim();
    if (!trimmed) return;
    const memberIds = includeSelectedInGroup ? selectedRepoIds : [];
    const created = await createRepoGroup(trimmed, "", memberIds);
    if (created) {
      setNewGroupName("");
      setIncludeSelectedInGroup(false);
      setCreatingGroup(false);
    }
  };

  const handleCommitRename = async (group: RepoGroup) => {
    if (renamingGroupId !== group.id) return;
    const trimmed = renameDraft.trim();
    setRenamingGroupId(null);
    setRenameDraft("");
    if (!trimmed || trimmed === group.name) return;
    await updateRepoGroup(group.id, { name: trimmed });
  };

  const handleCombineProfiles = async (e: React.FormEvent) => {
    e.preventDefault();
    const trimmed = unifiedNameDraft.trim();
    if (!trimmed || selectedProfileIds.length < 2) return;
    const created = await createUnifiedProfile(trimmed, selectedProfileIds);
    if (created) {
      setUnifiedNameDraft("");
      setCombiningProfiles(false);
    }
  };

  const showRepoSearch = repos.length >= 4;
  const trimmedRepoSearch = repoSearch.trim().toLowerCase();
  const visibleRepos = showRepoSearch
    ? repos.filter((r) => {
        if (repoQuickFilter === "local" && r.sourceType !== "local") return false;
        if (repoQuickFilter === "remote" && r.sourceType !== "remote") return false;
        if (repoQuickFilter === "errors" && !r.lastError) return false;
        if (trimmedRepoSearch) {
          const hay = `${r.name} ${r.ownerName ?? ""} ${r.sourceLocation}`.toLowerCase();
          if (!hay.includes(trimmedRepoSearch)) return false;
        }
        return true;
      })
    : repos;

  const sortedGroups = [...repoGroups].sort((a, b) => a.sortOrder - b.sortOrder || a.id - b.id);
  const groupIdSet = new Set(sortedGroups.map((g) => g.id));
  const rawGroupCounts = new Map<number, number>();
  for (const g of sortedGroups) {
    rawGroupCounts.set(g.id, 0);
  }
  for (const r of repos) {
    const gid = r.groupId ?? null;
    if (gid !== null && groupIdSet.has(gid)) {
      rawGroupCounts.set(gid, (rawGroupCounts.get(gid) ?? 0) + 1);
    }
  }
  const reposByGroup = new Map<number, Repository[]>();
  for (const g of sortedGroups) {
    reposByGroup.set(g.id, []);
  }
  const ungroupedRepos: Repository[] = [];
  for (const r of visibleRepos) {
    const gid = r.groupId ?? null;
    if (gid !== null && groupIdSet.has(gid)) {
      reposByGroup.get(gid)!.push(r);
    } else {
      ungroupedRepos.push(r);
    }
  }
  for (const list of reposByGroup.values()) {
    list.sort((a, b) => (a.sortOrder ?? 0) - (b.sortOrder ?? 0) || a.id - b.id);
  }
  ungroupedRepos.sort((a, b) => (a.sortOrder ?? 0) - (b.sortOrder ?? 0) || a.id - b.id);

  const canAutoGroup = ungroupedRepos.some((r) => Boolean(r.ownerName && r.ownerName.trim()));

  const renderRepoRow = (r: Repository, containerGroupId: number | null, containerRepos: Repository[]) => {
    const checked = selectedRepoIds.includes(r.id);
    const prog = syncProgress[r.id];
    const busy = prog && ["cloning", "fetching", "indexing"].includes(prog.stage);
    const isDragging = draggingId?.kind === "repo" && draggingId.id === r.id;
    const dropEdge = repoDropTarget?.repoId === r.id ? repoDropTarget.edge : null;

    return (
      <div
        key={r.id}
        data-testid={`repo-row-${r.id}`}
        onContextMenu={(e) => {
          e.preventDefault();
          setContextMenu({ kind: "repo", repoId: r.id, x: e.clientX, y: e.clientY });
        }}
        draggable
        onDragStart={(e) => {
          e.stopPropagation();
          dragRef.current = { kind: "repo", id: r.id };
          setDraggingId({ kind: "repo", id: r.id });
          e.dataTransfer?.setData(MIME_REPO, String(r.id));
          if (e.dataTransfer) {
            e.dataTransfer.effectAllowed = "move";
          }
        }}
        onDragEnd={clearDragState}
        onDragOver={(e) => {
          const payload = readDragPayload(e.dataTransfer);
          if (!payload || payload.kind !== "repo" || payload.id === r.id) return;
          e.preventDefault();
          e.stopPropagation();
          if (e.dataTransfer) e.dataTransfer.dropEffect = "move";
          const edge = computeDropEdge(e.clientY, e.currentTarget);
          setRepoDropTarget({ repoId: r.id, edge });
          setGroupDropHighlightId(null);
          setUngroupedHighlight(false);
        }}
        onDragLeave={(e) => {
          if (!e.currentTarget.contains(e.relatedTarget as Node | null) && repoDropTarget?.repoId === r.id) {
            setRepoDropTarget(null);
          }
        }}
        onDrop={(e) => {
          const payload = readDragPayload(e.dataTransfer);
          if (!payload || payload.kind !== "repo" || payload.id === r.id) return;
          e.preventDefault();
          e.stopPropagation();
          const edge = computeDropEdge(e.clientY, e.currentTarget);
          const nextOrder = insertRelative(
            containerRepos.map((item) => item.id),
            payload.id,
            r.id,
            edge
          );
          clearDragState();
          void moveRepos(containerGroupId, nextOrder);
        }}
        className={`relative group rounded-md px-2 py-1.5 border ${
          checked ? "border-[#1f6feb]/70 bg-[#1f6feb]/10" : "border-transparent hover:bg-[var(--bg-elevated)]/60"
        } ${isDragging ? "opacity-50" : ""}`}
      >
        {dropEdge === "before" && (
          <div className="pointer-events-none absolute -top-0.5 left-1 right-1 h-0.5 bg-[#58a6ff] rounded-full" />
        )}
        {dropEdge === "after" && (
          <div className="pointer-events-none absolute -bottom-0.5 left-1 right-1 h-0.5 bg-[#58a6ff] rounded-full" />
        )}
        <div className="flex items-center gap-2">
          <input
            type="checkbox"
            checked={checked}
            onChange={() => toggleRepoSelection(r.id)}
            className="accent-[#1f6feb] rounded"
          />
          <button
            type="button"
            onClick={() => selectOnlyRepo(r.id)}
            className="min-w-0 flex-1 flex items-center gap-2 text-left cursor-pointer"
          >
            <RepoOwnerIcon
              ownerName={r.ownerName}
              ownerAvatarUrl={r.ownerAvatarUrl}
              onlineEnabled={settings.avatarsOnlineEnabled}
            />
            <div className="min-w-0 flex-1">
              <div className="text-xs font-medium truncate" title={r.ownerName ? `${r.ownerName}/${r.name}` : r.name}>
                {r.name}
              </div>
              <div className="text-[10px] text-[var(--text-muted)] truncate">
                {r.ownerName ? `${r.ownerName} • ` : ""}
                {r.sourceType === "remote" ? (r.cloneMode === "commits_only" ? t("remoteCommitsLabel") : t("remote")) : t("local")} •{" "}
                {formatRelativeSync(r.lastSyncedAt, t("neverSynced"))}
              </div>
            </div>
          </button>
          <div className={`flex items-center gap-1 ${busy ? "opacity-100" : "opacity-0 group-hover:opacity-100 group-focus-within:opacity-100"}`}>
            <button
              onClick={() => void handleRevealRepo(r.id)}
              title={r.sourceType === "remote" ? `${t("sidebarRevealCache")} (${r.cachePath})` : `${t("sidebarRevealFolder")} (${r.cachePath})`}
              className="text-[var(--text-muted)] hover:text-[var(--text-primary)]"
            >
              <FolderOpen className="w-3.5 h-3.5" />
            </button>
            {busy ? (
              <button
                onClick={() => void api.cancelSync(r.id).catch((err) => setToast(String(err)))}
                title={t("cancelSync")}
                className="text-[#f85149]"
              >
                <XCircle className="w-3.5 h-3.5" />
              </button>
            ) : (
              <button
                onClick={() => void api.syncRepo(r.id).catch((err) => setToast(String(err)))}
                title={t("sync")}
                className="text-[var(--text-muted)] hover:text-[var(--text-primary)]"
              >
                <RefreshCw className="w-3.5 h-3.5" />
              </button>
            )}
            <button
              onClick={() => void handleRemoveRepo(r.id)}
              title={r.sourceType === "remote" ? t("removeRepoCache") : t("removeRepoList")}
              className="text-[var(--text-muted)] hover:text-[#f85149]"
            >
              <Trash2 className="w-3.5 h-3.5" />
            </button>
          </div>
        </div>
        {busy && (
          <div className="mt-1 text-[10px] text-[#58a6ff] truncate">{prog.message}</div>
        )}
        {r.lastError && !busy && (
          <div className="mt-1 space-y-1">
            <div className="flex items-center justify-between gap-1 text-[10px] text-[#f85149]">
              <span className="truncate" title={r.lastError}>{r.lastError}</span>
              {r.sourceType === "remote" && editingTokenRepoId !== r.id && (
                <button
                  type="button"
                  onClick={() => {
                    setEditingTokenRepoId(r.id);
                    setTokenDraft("");
                  }}
                  className="shrink-0 underline text-[#58a6ff]"
                >
                  {t("tokenBtn")}
                </button>
              )}
            </div>
            {r.sourceType === "remote" && editingTokenRepoId === r.id && (
              <form
                onSubmit={(e) => {
                  e.preventDefault();
                  void handleSaveToken(r.id);
                }}
                className="flex items-center gap-1"
              >
                <input
                  type="password"
                  value={tokenDraft}
                  onChange={(e) => setTokenDraft(e.target.value)}
                  onKeyDown={(e) => {
                    if (e.key === "Escape") {
                      setEditingTokenRepoId(null);
                      setTokenDraft("");
                    }
                  }}
                  placeholder={t("patBlankToClear")}
                  aria-label={t("patTokenFor").replace("{name}", r.name)}
                  autoFocus
                  className="min-w-0 flex-1 text-[10px] px-1.5 py-0.5 rounded bg-[var(--bg-canvas)] border border-[var(--border-default)] text-[var(--text-primary)]"
                />
                <button
                  type="submit"
                  disabled={savingToken}
                  className="shrink-0 text-[10px] px-1.5 py-0.5 rounded bg-[#238636] text-white disabled:opacity-50"
                >
                  {t("save")}
                </button>
                <button
                  type="button"
                  onClick={() => {
                    setEditingTokenRepoId(null);
                    setTokenDraft("");
                  }}
                  className="shrink-0 text-[10px] px-1.5 py-0.5 rounded border border-[var(--border-default)] text-[var(--text-muted)] hover:text-[var(--text-primary)]"
                >
                  {t("cancel")}
                </button>
              </form>
            )}
          </div>
        )}
      </div>
    );
  };

  if (collapsed) {
    return (
      <aside className="w-12 border-r border-[var(--border-default)] bg-[var(--bg-surface)] flex flex-col items-center py-3 gap-3 shrink-0">
        <button onClick={() => setCollapsed(false)} title={t("expandSidebar")} className="p-2 rounded hover:bg-[var(--bg-elevated)]">
          <PanelLeftOpen className="w-4 h-4" />
        </button>
        <button onClick={handleAddLocal} title={t("addLocalRepo")} className="p-2 rounded hover:bg-[var(--bg-elevated)]">
          <FolderPlus className="w-4 h-4" />
        </button>
        <button onClick={onOpenAddRemote} title={t("addRemoteUrl")} className="p-2 rounded hover:bg-[var(--bg-elevated)]">
          <Globe className="w-4 h-4" />
        </button>
        {onOpenSupport && (
          <button
            onClick={onOpenSupport}
            title={t("supportStar")}
            aria-label={t("supportStar")}
            className="mt-auto p-2 rounded text-[var(--text-muted)] hover:text-[var(--text-primary)] hover:bg-[var(--bg-elevated)]"
          >
            <Star className="w-4 h-4" />
          </button>
        )}
      </aside>
    );
  }

  const suggestionCount = aliases?.suggestions?.length ?? 0;

  return (
    <aside className="w-56 lg:w-64 border-r border-[var(--border-default)] bg-[var(--bg-surface)] flex flex-col shrink-0">
      <div className="px-3 py-3 border-b border-[var(--border-default)] flex items-center justify-between">
        <span className="font-semibold text-sm tracking-tight">GitCheckCommits</span>
        <button onClick={() => setCollapsed(true)} className="p-1 rounded text-[var(--text-muted)] hover:bg-[var(--bg-elevated)]">
          <PanelLeftClose className="w-4 h-4" />
        </button>
      </div>

      <div className="p-3 flex gap-2 border-b border-[var(--border-default)]">
        <button
          onClick={handleAddLocal}
          className="flex-1 min-w-0 flex items-center justify-center gap-1.5 text-xs font-medium py-1.5 px-2 rounded-md border border-[var(--border-default)] bg-[var(--bg-elevated)] hover:border-[#8b949e] whitespace-nowrap"
        >
          <FolderPlus className="w-3.5 h-3.5 shrink-0" /> <span className="truncate">{t("local")}</span>
        </button>
        <button
          onClick={onOpenAddRemote}
          className="flex-1 min-w-0 flex items-center justify-center gap-1.5 text-xs font-medium py-1.5 px-2 rounded-md border border-[var(--border-default)] bg-[var(--bg-elevated)] hover:border-[#8b949e] whitespace-nowrap"
        >
          <Globe className="w-3.5 h-3.5 shrink-0" /> <span className="truncate">{t("remote")}</span>
        </button>
      </div>

      {workspaces.length > 0 && (
        <div className="px-3 py-2 border-b border-[var(--border-default)]">
          <div className="text-[11px] uppercase tracking-wider text-[var(--text-muted)] mb-1.5 flex items-center gap-1">
            <Layers className="w-3 h-3" /> {t("workspaces")}
          </div>
          <div className="flex flex-wrap gap-1">
            {workspaces.map((ws) => (
              <span
                key={ws.id}
                className="inline-flex items-center gap-1 text-xs px-2 py-0.5 rounded-full border border-[var(--border-default)] hover:border-[#58a6ff]"
              >
                <button onClick={() => selectWorkspace(ws)}>
                  {ws.name} ({ws.repoIds.length})
                </button>
                <button
                  onClick={async (e) => {
                    e.stopPropagation();
                    try {
                      await api.deleteWorkspace(ws.id);
                      await refreshRepos();
                    } catch (err) {
                      setToast(String(err));
                    }
                  }}
                  title={t("deleteWorkspace")}
                  className="text-[var(--text-muted)] hover:text-[#f85149]"
                >
                  ×
                </button>
              </span>
            ))}
          </div>
        </div>
      )}

      <div className="flex-1 overflow-y-auto px-2 py-2 space-y-1">
        <div className="px-1 text-[11px] uppercase tracking-wider text-[var(--text-muted)] flex items-center justify-between gap-1">
          <span className="truncate">{t("repositories")} ({repos.length})</span>
          <div className="flex items-center gap-1 shrink-0">
            {canAutoGroup && (
              <button
                type="button"
                onClick={() => void autoGroupReposByOwner()}
                title={t("autoGroup")}
                aria-label={t("autoGroup")}
                className="p-0.5 rounded text-[var(--text-muted)] hover:text-[var(--text-primary)] hover:bg-[var(--bg-elevated)]"
              >
                <Wand2 className="w-3 h-3" />
              </button>
            )}
            <button
              type="button"
              onClick={() => {
                setCreatingGroup((v) => !v);
                setNewGroupName("");
                setIncludeSelectedInGroup(false);
              }}
              title={t("newGroup")}
              aria-label={t("newGroup")}
              className="p-0.5 rounded text-[var(--text-muted)] hover:text-[var(--text-primary)] hover:bg-[var(--bg-elevated)]"
            >
              <FolderPlus className="w-3 h-3" />
            </button>
            {selectedRepoIds.length > 0 && (
              <button
                type="button"
                onClick={() => void api.syncRepos(selectedRepoIds).catch((err) => setToast(String(err)))}
                title={t("sync")}
                aria-label={t("sync")}
                className="p-0.5 rounded text-[#58a6ff] hover:bg-[var(--bg-elevated)]"
              >
                <RefreshCw className="w-3 h-3" />
              </button>
            )}
          </div>
        </div>

        {showRepoSearch && (
          <div className="px-1 py-1 space-y-1.5">
            <div className="relative">
              <Search className="w-3 h-3 text-[var(--text-muted)] absolute left-2 top-1/2 -translate-y-1/2" />
              <input
                type="text"
                value={repoSearch}
                onChange={(e) => setRepoSearch(e.target.value)}
                placeholder={t("searchReposPlaceholder")}
                aria-label={t("searchReposAria")}
                className="w-full text-[11px] pl-6 pr-2 py-1 rounded bg-[var(--bg-canvas)] border border-[var(--border-default)] text-[var(--text-primary)]"
              />
            </div>
            <div className="grid grid-cols-4 gap-0.5 p-0.5 rounded-md bg-[var(--bg-canvas)]/70 border border-[var(--border-default)]">
              {(["all", "local", "remote", "errors"] as const).map((chip) => {
                const active = repoQuickFilter === chip;
                const label =
                  chip === "all" ? t("all") : chip === "local" ? t("local") : chip === "remote" ? t("remote") : t("errorsFilter");
                return (
                  <button
                    key={chip}
                    type="button"
                    title={label}
                    onClick={() => setRepoQuickFilter(chip)}
                    className={`text-[10px] py-1 px-1 rounded truncate cursor-pointer transition-colors ${
                      active
                        ? "bg-[#1f6feb]/20 text-[#58a6ff] font-medium"
                        : "text-[var(--text-muted)] hover:text-[var(--text-primary)]"
                    }`}
                  >
                    {label}
                  </button>
                );
              })}
            </div>
          </div>
        )}

        {creatingGroup && (
          <form onSubmit={(e) => void handleCreateGroup(e)} className="px-1 py-1.5 space-y-1 rounded-md border border-[var(--border-default)] bg-[var(--bg-canvas)]/60">
            <input
              type="text"
              value={newGroupName}
              onChange={(e) => setNewGroupName(e.target.value)}
              onKeyDown={(e) => {
                if (e.key === "Escape") {
                  setCreatingGroup(false);
                  setNewGroupName("");
                }
              }}
              placeholder={t("groupNamePlaceholder")}
              autoFocus
              className="w-full text-xs px-2 py-1 rounded bg-[var(--bg-canvas)] border border-[var(--border-default)] text-[var(--text-primary)]"
            />
            {selectedRepoIds.length > 0 && (
              <label className="flex items-center gap-1.5 text-[10px] text-[var(--text-muted)] cursor-pointer">
                <input
                  type="checkbox"
                  checked={includeSelectedInGroup}
                  onChange={(e) => setIncludeSelectedInGroup(e.target.checked)}
                  className="accent-[#1f6feb] rounded"
                />
                {t("includeSelected")} ({selectedRepoIds.length})
              </label>
            )}
            <div className="flex items-center justify-end gap-1">
              <button
                type="button"
                onClick={() => {
                  setCreatingGroup(false);
                  setNewGroupName("");
                }}
                className="text-[10px] px-2 py-0.5 rounded border border-[var(--border-default)] text-[var(--text-muted)] hover:text-[var(--text-primary)]"
              >
                {t("cancel")}
              </button>
              <button
                type="submit"
                disabled={!newGroupName.trim()}
                className="text-[10px] px-2 py-0.5 rounded bg-[#238636] text-white disabled:opacity-50"
              >
                {t("create")}
              </button>
            </div>
          </form>
        )}

        {sortedGroups.map((g) => {
          const memberRepos = reposByGroup.get(g.id) ?? [];
          const memberIds = memberRepos.map((r) => r.id);
          const selectedCount = memberIds.filter((id) => selectedRepoIds.includes(id)).length;
          const allSelected = memberIds.length > 0 && selectedCount === memberIds.length;
          const someSelected = selectedCount > 0 && !allSelected;
          const isGroupDropHighlighted = groupDropHighlightId === g.id;
          const reorderEdge = groupReorderTarget?.groupId === g.id ? groupReorderTarget.edge : null;

          return (
            <div
              key={g.id}
              data-testid={`group-body-${g.id}`}
              onDragOver={(e) => {
                const payload = readDragPayload(e.dataTransfer);
                if (!payload || payload.kind !== "repo") return;
                e.preventDefault();
                if (e.dataTransfer) e.dataTransfer.dropEffect = "move";
                setGroupDropHighlightId(g.id);
                setUngroupedHighlight(false);
              }}
              onDragLeave={(e) => {
                if (!e.currentTarget.contains(e.relatedTarget as Node | null) && groupDropHighlightId === g.id) {
                  setGroupDropHighlightId(null);
                }
              }}
              onDrop={(e) => {
                const payload = readDragPayload(e.dataTransfer);
                if (!payload || payload.kind !== "repo") return;
                e.preventDefault();
                e.stopPropagation();
                const nextOrder = [...memberIds.filter((id) => id !== payload.id), payload.id];
                clearDragState();
                void moveRepos(g.id, nextOrder);
              }}
              className={`rounded-md border ${
                isGroupDropHighlighted ? "border-[#58a6ff]" : "border-transparent"
              }`}
            >
              <div
                data-testid={`group-header-${g.id}`}
                onContextMenu={(e) => {
                  e.preventDefault();
                  setContextMenu({ kind: "group", groupId: g.id, x: e.clientX, y: e.clientY });
                }}
                draggable={renamingGroupId !== g.id}
                onDragStart={(e) => {
                  dragRef.current = { kind: "group", id: g.id };
                  setDraggingId({ kind: "group", id: g.id });
                  e.dataTransfer?.setData(MIME_GROUP, String(g.id));
                  if (e.dataTransfer) {
                    e.dataTransfer.effectAllowed = "move";
                  }
                }}
                onDragEnd={clearDragState}
                onDragOver={(e) => {
                  const payload = readDragPayload(e.dataTransfer);
                  if (!payload) return;
                  if (payload.kind === "repo") {
                    e.preventDefault();
                    e.stopPropagation();
                    if (e.dataTransfer) e.dataTransfer.dropEffect = "move";
                    setGroupDropHighlightId(g.id);
                    setGroupReorderTarget(null);
                    setRepoDropTarget(null);
                  } else if (payload.kind === "group" && payload.id !== g.id) {
                    e.preventDefault();
                    e.stopPropagation();
                    if (e.dataTransfer) e.dataTransfer.dropEffect = "move";
                    const edge = computeDropEdge(e.clientY, e.currentTarget);
                    setGroupReorderTarget({ groupId: g.id, edge });
                    setGroupDropHighlightId(null);
                  }
                }}
                onDragLeave={(e) => {
                  if (!e.currentTarget.contains(e.relatedTarget as Node | null) && groupReorderTarget?.groupId === g.id) {
                    setGroupReorderTarget(null);
                  }
                }}
                onDrop={(e) => {
                  const payload = readDragPayload(e.dataTransfer);
                  if (!payload) return;
                  e.preventDefault();
                  e.stopPropagation();
                  if (payload.kind === "repo") {
                    const nextOrder = [...memberIds.filter((id) => id !== payload.id), payload.id];
                    clearDragState();
                    void moveRepos(g.id, nextOrder);
                  } else if (payload.kind === "group" && payload.id !== g.id) {
                    const edge = computeDropEdge(e.clientY, e.currentTarget);
                    const nextGroupIds = insertRelative(
                      sortedGroups.map((item) => item.id),
                      payload.id,
                      g.id,
                      edge
                    );
                    clearDragState();
                    void reorderRepoGroups(nextGroupIds);
                  }
                }}
                className={`relative group flex items-center gap-1.5 px-1 py-1 rounded-md border ${
                  isGroupDropHighlighted
                    ? "border-[#58a6ff] bg-[#58a6ff]/10"
                    : "border-transparent hover:bg-[var(--bg-elevated)]/60"
                } ${draggingId?.kind === "group" && draggingId.id === g.id ? "opacity-50" : ""}`}
              >
                {reorderEdge === "before" && (
                  <div className="pointer-events-none absolute -top-0.5 left-1 right-1 h-0.5 bg-[#58a6ff] rounded-full" />
                )}
                {reorderEdge === "after" && (
                  <div className="pointer-events-none absolute -bottom-0.5 left-1 right-1 h-0.5 bg-[#58a6ff] rounded-full" />
                )}
                <button
                  type="button"
                  onClick={() => void updateRepoGroup(g.id, { collapsed: !g.collapsed })}
                  aria-label={g.collapsed ? `Expand ${g.name}` : `Collapse ${g.name}`}
                  className="text-[var(--text-muted)] hover:text-[var(--text-primary)] shrink-0"
                >
                  {g.collapsed ? <ChevronRight className="w-3.5 h-3.5" /> : <ChevronDown className="w-3.5 h-3.5" />}
                </button>
                <input
                  type="checkbox"
                  aria-label={t("selectGroupLabel").replace("{name}", g.name)}
                  checked={allSelected}
                  ref={(el) => {
                    if (el) {
                      el.indeterminate = someSelected;
                    }
                  }}
                  onChange={() => toggleGroupSelection(g.id)}
                  className="accent-[#1f6feb] rounded shrink-0"
                />
                {g.color && (
                  <span
                    className="w-2 h-2 rounded-full shrink-0"
                    style={{ backgroundColor: g.color }}
                  />
                )}
                {renamingGroupId === g.id ? (
                  <input
                    type="text"
                    value={renameDraft}
                    onChange={(e) => setRenameDraft(e.target.value)}
                    onKeyDown={(e) => {
                      if (e.key === "Enter") {
                        e.preventDefault();
                        void handleCommitRename(g);
                      } else if (e.key === "Escape") {
                        setRenamingGroupId(null);
                        setRenameDraft("");
                      }
                    }}
                    onBlur={() => void handleCommitRename(g)}
                    autoFocus
                    className="min-w-0 flex-1 text-xs px-1 py-0.5 rounded bg-[var(--bg-canvas)] border border-[var(--border-default)] text-[var(--text-primary)]"
                  />
                ) : (
                  <div className="min-w-0 flex-1 flex items-center gap-1 text-xs font-medium">
                    <span className="truncate">{g.name}</span>
                    <span className="text-[10px] text-[var(--text-muted)] shrink-0">({memberRepos.length})</span>
                  </div>
                )}
                {renamingGroupId !== g.id && (
                  <div className="flex items-center gap-1 opacity-0 group-hover:opacity-100 group-focus-within:opacity-100 shrink-0">
                    <button
                      type="button"
                      onClick={() => {
                        if (memberIds.length > 0) {
                          void api.syncRepos(memberIds).catch((err) => setToast(String(err)));
                        }
                      }}
                      title={t("syncGroup")}
                      className="text-[var(--text-muted)] hover:text-[var(--text-primary)]"
                    >
                      <RefreshCw className="w-3 h-3" />
                    </button>
                    <button
                      type="button"
                      onClick={() => {
                        setRenamingGroupId(g.id);
                        setRenameDraft(g.name);
                      }}
                      title={t("renameGroup")}
                      className="text-[var(--text-muted)] hover:text-[var(--text-primary)]"
                    >
                      <Pencil className="w-3 h-3" />
                    </button>
                    <button
                      type="button"
                      onClick={() => void deleteRepoGroup(g.id)}
                      title={t("deleteGroup")}
                      className="text-[var(--text-muted)] hover:text-[#f85149]"
                    >
                      <Trash2 className="w-3 h-3" />
                    </button>
                  </div>
                )}
              </div>

              {!g.collapsed && memberRepos.length > 0 && (
                <div className="pl-2 space-y-0.5">
                  {memberRepos.map((r) => renderRepoRow(r, g.id, memberRepos))}
                </div>
              )}
              {!g.collapsed && (rawGroupCounts.get(g.id) ?? 0) === 0 && (
                <div className="mx-2 my-1 px-2 py-2 rounded border border-dashed border-[var(--border-default)] text-[10px] text-center text-[var(--text-muted)]">
                  {t("dropRepoHere")}
                </div>
              )}
            </div>
          );
        })}

        {sortedGroups.length > 0 && (
          <div
            data-testid="ungrouped-drop-zone"
            onDragOver={(e) => {
              const payload = readDragPayload(e.dataTransfer);
              if (!payload || payload.kind !== "repo") return;
              e.preventDefault();
              if (e.dataTransfer) e.dataTransfer.dropEffect = "move";
              setUngroupedHighlight(true);
              setGroupDropHighlightId(null);
            }}
            onDragLeave={() => setUngroupedHighlight(false)}
            onDrop={(e) => {
              const payload = readDragPayload(e.dataTransfer);
              if (!payload || payload.kind !== "repo") return;
              e.preventDefault();
              e.stopPropagation();
              const nextOrder = [...ungroupedRepos.map((r) => r.id).filter((id) => id !== payload.id), payload.id];
              clearDragState();
              void moveRepos(null, nextOrder);
            }}
            className={`px-1 pt-2 pb-0.5 text-[10px] uppercase tracking-wider text-[var(--text-muted)] rounded border ${
              ungroupedHighlight ? "border-[#58a6ff] bg-[#58a6ff]/10" : "border-transparent"
            }`}
          >
            {t("ungrouped")} ({ungroupedRepos.length})
          </div>
        )}

        <div className="space-y-0.5">
          {ungroupedRepos.map((r) => renderRepoRow(r, null, ungroupedRepos))}
        </div>

        {selectedRepoIds.length > 1 && (
          <div className="pt-2 px-1 flex gap-1">
            <input
              value={wsName}
              onChange={(e) => setWsName(e.target.value)}
              placeholder={t("saveGroupAsPlaceholder")}
              className="flex-1 text-xs px-2 py-1 rounded bg-[var(--bg-canvas)] border border-[var(--border-default)]"
            />
            <button onClick={handleSaveWorkspace} className="text-xs px-2 py-1 rounded bg-[#238636] text-white">
              {t("save")}
            </button>
          </div>
        )}

        <div className="pt-3 mt-2 border-t border-[var(--border-default)] space-y-1">
          <div className="px-1 text-[11px] uppercase tracking-wider text-[var(--text-muted)] flex items-center justify-between gap-1">
            <span className="truncate">{t("profiles")} ({profiles.length})</span>
            <div className="flex items-center gap-1 shrink-0">
              {selectedProfileIds.length >= 2 && (
                <>
                  <span className="px-1.5 py-0.5 text-[9px] font-semibold rounded-full bg-[#1f6feb]/20 text-[#58a6ff] border border-[#1f6feb]/40">
                    {t("compare")}
                  </span>
                  <button
                    type="button"
                    onClick={() => {
                      setCombiningProfiles((v) => !v);
                      if (!unifiedNameDraft) {
                        const first = profiles.find((p) => p.id === selectedProfileIds[0]);
                        setUnifiedNameDraft(first ? first.displayName || first.login : "");
                      }
                    }}
                    className="px-1.5 py-0.5 text-[9px] font-semibold rounded-full bg-gradient-to-r from-[#1f6feb]/25 to-[#fc6d26]/25 text-[var(--text-primary)] border border-[#58a6ff]/40 hover:border-[#58a6ff] cursor-pointer"
                  >
                    {t("combineProfiles")}
                  </button>
                </>
              )}
              <button
                type="button"
                onClick={() => onOpenAddProfile?.()}
                aria-label={t("addGitHubProfile")}
                title={t("addGitHubProfile")}
                className="p-0.5 rounded text-[var(--text-muted)] hover:text-[var(--text-primary)] hover:bg-[var(--bg-elevated)] cursor-pointer"
              >
                <UserPlus className="w-3 h-3" />
              </button>
            </div>
          </div>

          {combiningProfiles && selectedProfileIds.length >= 2 && (
            <form
              onSubmit={(e) => void handleCombineProfiles(e)}
              className="px-1 py-1.5 space-y-1.5 rounded-md border border-[var(--border-default)] bg-[var(--bg-canvas)]/60"
            >
              <input
                type="text"
                value={unifiedNameDraft}
                onChange={(e) => setUnifiedNameDraft(e.target.value)}
                onKeyDown={(e) => {
                  if (e.key === "Escape") {
                    setCombiningProfiles(false);
                    setUnifiedNameDraft("");
                  }
                }}
                placeholder={t("unifiedNamePlaceholder")}
                autoFocus
                className="w-full text-xs px-2 py-1 rounded bg-[var(--bg-canvas)] border border-[var(--border-default)] text-[var(--text-primary)]"
              />
              <div className="flex items-center justify-end gap-1">
                <button
                  type="button"
                  onClick={() => {
                    setCombiningProfiles(false);
                    setUnifiedNameDraft("");
                  }}
                  className="text-[10px] px-2 py-0.5 rounded border border-[var(--border-default)] text-[var(--text-muted)] hover:text-[var(--text-primary)]"
                >
                  {t("cancel")}
                </button>
                <button
                  type="submit"
                  disabled={!unifiedNameDraft.trim()}
                  className="text-[10px] px-2 py-0.5 rounded bg-[#238636] text-white disabled:opacity-50"
                >
                  {t("save")}
                </button>
              </div>
            </form>
          )}

          {unifiedProfiles.length > 0 && (
            <div className="space-y-0.5 pb-1 mb-1 border-b border-[var(--border-default)]/50">
              {unifiedProfiles.map((u) => {
                const isActive = viewMode === "unified-profile" && activeUnifiedProfileId === u.id;
                const memberProfiles = u.memberIds
                  .map((id) => profiles.find((p) => p.id === id))
                  .filter((p): p is NonNullable<typeof p> => Boolean(p));
                const hasGH = memberProfiles.some((p) => p.provider !== "gitlab");
                const hasGL = memberProfiles.some((p) => p.provider === "gitlab");
                const badgeText = hasGH && hasGL ? "GH+GL" : t("unifiedBadge");
                return (
                  <div
                    key={u.id}
                    data-testid={`unified-profile-row-${u.id}`}
                    className={`group rounded-md px-2 py-1.5 border ${
                      isActive
                        ? "border-[#58a6ff]/70 bg-gradient-to-r from-[#1f6feb]/15 to-[#fc6d26]/10"
                        : "border-transparent hover:bg-[var(--bg-elevated)]/60"
                    }`}
                  >
                    <div className="flex items-center gap-2">
                      <button
                        type="button"
                        onClick={() => selectUnifiedProfile(u.id)}
                        className="min-w-0 flex-1 flex items-center gap-2 text-left cursor-pointer"
                      >
                        {u.avatarUrl ? (
                          <img
                            src={u.avatarUrl}
                            alt={u.displayName}
                            className="w-5 h-5 rounded-full object-cover border border-[var(--border-default)] shrink-0"
                          />
                        ) : (
                          <div className="w-5 h-5 rounded-full bg-gradient-to-br from-[#1f6feb]/30 to-[#fc6d26]/30 text-[var(--text-primary)] flex items-center justify-center text-[9px] font-semibold shrink-0">
                            {getInitials(u.displayName)}
                          </div>
                        )}
                        <span className="text-xs font-semibold truncate">{u.displayName}</span>
                        <span className="px-1 py-0.2 text-[8px] font-bold uppercase rounded bg-gradient-to-r from-[#1f6feb]/25 to-[#fc6d26]/25 text-[var(--text-primary)] border border-[#58a6ff]/40 shrink-0">
                          {badgeText}
                        </span>
                        <span className="text-[10px] text-[var(--text-muted)] shrink-0">
                          ({u.memberIds.length})
                        </span>
                      </button>
                      <button
                        type="button"
                        onClick={() => void deleteUnifiedProfile(u.id)}
                        title={t("deleteUnified")}
                        aria-label={t("deleteUnified")}
                        className="opacity-0 group-hover:opacity-100 group-focus-within:opacity-100 text-[var(--text-muted)] hover:text-[#f85149] shrink-0"
                      >
                        <Trash2 className="w-3 h-3" />
                      </button>
                    </div>
                  </div>
                );
              })}
            </div>
          )}

          {profiles.length === 0 && (
            <button
              type="button"
              onClick={() => onOpenAddProfile?.()}
              className="w-full flex items-center justify-center gap-1.5 px-2 py-2 rounded-md border border-dashed border-[var(--border-default)] text-xs text-[var(--text-muted)] hover:text-[var(--text-primary)] hover:border-[#58a6ff] hover:bg-[var(--bg-elevated)]/40 transition-colors cursor-pointer"
            >
              <UserPlus className="w-3.5 h-3.5 shrink-0" />
              <span>{t("emptyProfileHint")}</span>
            </button>
          )}

          <div className="space-y-0.5">
            {profiles.map((p) => {
              const checked = selectedProfileIds.includes(p.id);
              const syncing = Boolean(syncingProfileIds[p.id]);
              return (
                <div
                  key={p.id}
                  data-testid={`profile-row-${p.id}`}
                  className={`group rounded-md px-2 py-1.5 border ${
                    checked ? "border-[#1f6feb]/70 bg-[#1f6feb]/10" : "border-transparent hover:bg-[var(--bg-elevated)]/60"
                  }`}
                >
                  <div className="flex items-center gap-2">
                    <input
                      type="checkbox"
                      aria-label={t("selectProfileLabel").replace("{login}", p.login)}
                      checked={checked}
                      onChange={() => toggleProfileSelection(p.id)}
                      className="accent-[#1f6feb] rounded shrink-0"
                    />
                    <button
                      type="button"
                      onClick={() => selectOnlyProfile(p.id)}
                      className="min-w-0 flex-1 flex items-center gap-2 text-left cursor-pointer"
                    >
                      {p.avatarUrl ? (
                        <img
                          src={p.avatarUrl}
                          alt={p.login}
                          className="w-5 h-5 rounded-full object-cover border border-[var(--border-default)] shrink-0"
                        />
                      ) : (
                        <div className="w-5 h-5 rounded-full bg-[#1f6feb]/20 text-[#58a6ff] flex items-center justify-center text-[9px] font-semibold shrink-0">
                          {getInitials(p.displayName || p.login)}
                        </div>
                      )}
                      <span className="text-xs font-medium truncate">{p.login}</span>
                      {p.provider === "gitlab" && (
                        <span className="px-1 py-0.2 text-[9px] font-semibold uppercase rounded bg-[#fc6d26]/20 text-[#fc6d26] border border-[#fc6d26]/40 shrink-0">
                          GL
                        </span>
                      )}
                      {p.isSelf && (
                        <span className="px-1 py-0.2 text-[9px] font-semibold uppercase rounded bg-[#238636]/20 text-[#3fb950] border border-[#238636]/50 shrink-0">
                          {t("me")}
                        </span>
                      )}
                    </button>
                    <div
                      className={`flex items-center gap-1 shrink-0 ${
                        syncing ? "opacity-100" : "opacity-0 group-hover:opacity-100 group-focus-within:opacity-100"
                      }`}
                    >
                      <button
                        type="button"
                        onClick={() => void syncGitHubProfile(p.id)}
                        title={t("syncProfile")}
                        className="text-[var(--text-muted)] hover:text-[var(--text-primary)]"
                      >
                        <RefreshCw className={`w-3 h-3 ${syncing ? "animate-spin" : ""}`} />
                      </button>
                      {!p.isSelf && (
                        <button
                          type="button"
                          onClick={() => void setSelfGitHubProfile(p.id)}
                          title={t("setAsMyProfile")}
                          className="text-[var(--text-muted)] hover:text-[#e3b341]"
                        >
                          <Star className="w-3 h-3" />
                        </button>
                      )}
                      <button
                        type="button"
                        onClick={() => void removeGitHubProfile(p.id)}
                        title={t("removeProfile")}
                        className="text-[var(--text-muted)] hover:text-[#f85149]"
                      >
                        <Trash2 className="w-3 h-3" />
                      </button>
                    </div>
                  </div>
                  {p.lastError && (
                    <div className="mt-1 text-[10px] text-[#f85149] truncate" title={p.lastError}>
                      {p.lastError}
                    </div>
                  )}
                </div>
              );
            })}
          </div>
        </div>
      </div>

      {contextMenu && (() => {
        const menuRepos = contextMenu.kind === "repo" ? repos.find((r) => r.id === contextMenu.repoId) : undefined;
        const menuGroup = contextMenu.kind === "group" ? sortedGroups.find((g) => g.id === contextMenu.groupId) : undefined;
        if (!menuRepos && !menuGroup) return null;
        const maxX = typeof window !== "undefined" ? window.innerWidth - 190 : contextMenu.x;
        const maxY = typeof window !== "undefined" ? window.innerHeight - 180 : contextMenu.y;
        const left = Math.max(8, Math.min(contextMenu.x, maxX));
        const top = Math.max(8, Math.min(contextMenu.y, maxY));
        const itemClass = "w-full text-left px-3 py-1.5 text-xs hover:bg-[var(--bg-elevated)] flex items-center gap-2";
        const run = (action: () => void) => {
          setContextMenu(null);
          action();
        };
        return (
          <div
            role="menu"
            data-testid="sidebar-context-menu"
            data-sidebar-menu
            onPointerDown={(e) => e.stopPropagation()}
            className="fixed z-50 w-44 rounded-md border border-[var(--border-default)] bg-[var(--bg-surface)] shadow-lg py-1"
            style={{ left, top }}
          >
            {menuRepos && (
              <>
                <button type="button" role="menuitem" className={itemClass} onClick={() => run(() => selectOnlyRepo(menuRepos.id))}>
                  {t("viewDetails")}
                </button>
                <button type="button" role="menuitem" className={itemClass} onClick={() => run(() => void api.syncRepo(menuRepos.id).catch((err) => setToast(String(err))))}>
                  {t("sync")}
                </button>
                <button type="button" role="menuitem" className={itemClass} onClick={() => run(() => void handleRevealRepo(menuRepos.id))}>
                  {t("openLocation")}
                </button>
                <button
                  type="button"
                  role="menuitem"
                  className={itemClass + " text-[#f85149]"}
                  onClick={() => run(() => void handleRemoveRepo(menuRepos.id))}
                >
                  {t("remove")}
                </button>
              </>
            )}
            {menuGroup && (
              <>
                <button
                  type="button"
                  role="menuitem"
                  className={itemClass}
                  onClick={() =>
                    run(() => {
                      const ids = repos.filter((r) => r.groupId === menuGroup.id).map((r) => r.id);
                      if (ids.length > 0) void api.syncRepos(ids).catch((err) => setToast(String(err)));
                    })
                  }
                >
                  {t("syncGroup")}
                </button>
                <button
                  type="button"
                  role="menuitem"
                  className={itemClass}
                  onClick={() =>
                    run(() => {
                      setRenamingGroupId(menuGroup.id);
                      setRenameDraft(menuGroup.name);
                    })
                  }
                >
                  {t("renameGroup")}
                </button>
                <button
                  type="button"
                  role="menuitem"
                  className={itemClass + " text-[#f85149]"}
                  onClick={() => run(() => void deleteRepoGroup(menuGroup.id))}
                >
                  {t("deleteGroup")}
                </button>
              </>
            )}
          </div>
        );
      })()}

      <div className="p-2 border-t border-[var(--border-default)] space-y-1 text-xs">
        <button onClick={onOpenAliases} className="w-full flex items-center justify-between px-2 py-1.5 rounded hover:bg-[var(--bg-elevated)]">
          <span className="flex items-center gap-2"><Users className="w-3.5 h-3.5" /> {t("authorAliases")}</span>
          {suggestionCount > 0 && (
            <span className="px-1.5 py-0.5 text-[10px] rounded-full bg-[#1f6feb] text-white">{suggestionCount}</span>
          )}
        </button>
        <button onClick={onOpenNoise} className="w-full flex items-center gap-2 px-2 py-1.5 rounded hover:bg-[var(--bg-elevated)]">
          <Filter className="w-3.5 h-3.5" /> {t("noiseFilter")}
        </button>
        <button onClick={onOpenSettings} className="w-full flex items-center gap-2 px-2 py-1.5 rounded hover:bg-[var(--bg-elevated)]">
          <Settings className="w-3.5 h-3.5" /> {t("settings")}
        </button>
        {onOpenSupport && (
          <button
            type="button"
            onClick={onOpenSupport}
            className="w-full flex items-center gap-2 px-2 py-1.5 rounded text-[var(--text-muted)] hover:text-[var(--text-primary)] hover:bg-[var(--bg-elevated)] transition-colors"
          >
            <Star className="w-3.5 h-3.5" /> {t("supportStar")}
          </button>
        )}
      </div>
    </aside>
  );
}
