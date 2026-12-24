import { useEffect, useMemo, useRef, useState } from "react";
import { AlertCircle, CheckCircle2, ChevronDown, ChevronRight, Loader2, Lock, Search, X } from "lucide-react";
import { api } from "../../api/client";
import type { CloneMode, GitHubProfileDetail, GitHubProfileRepo, RemoteRepoPreview } from "../../api/types";
import { useAppStore } from "../../store/useAppStore";
import { useT } from "../../i18n";
import { RepoOwnerIcon } from "../common/AuthorAvatar";
import { useEscapeKey } from "./useEscapeKey";

function looksLikeRemoteURL(raw: string): boolean {
  const s = raw.trim();
  if (s.includes("://")) {
    const afterScheme = s.slice(s.indexOf("://") + 3);
    const parts = afterScheme.split("/").filter(Boolean);
    return parts.length >= 2;
  }
  if (s.includes(":")) {
    const colon = s.indexOf(":");
    const afterColon = s.slice(colon + 1).replace(/^\/+/, "");
    return colon > 0 && afterColon.length > 0 && !s.slice(0, colon).includes("/");
  }
  return false;
}

export function AddRemoteModal({ open, onClose }: { open: boolean; onClose: () => void }) {
  const t = useT();
  const settings = useAppStore((s) => s.settings);
  const profiles = useAppStore((s) => s.profiles ?? []);
  const profileDetails = useAppStore((s) => s.profileDetails ?? {});
  const [url, setUrl] = useState("");
  const [name, setName] = useState("");
  const [token, setToken] = useState("");
  const [cloneMode, setCloneMode] = useState<CloneMode>("full");
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);

  const [pickerOpen, setPickerOpen] = useState(false);
  const [pickerQuery, setPickerQuery] = useState("");
  const [pickedProfileId, setPickedProfileId] = useState<number | null>(null);
  const [pickedRepoUrl, setPickedRepoUrl] = useState("");
  const [loadedDetails, setLoadedDetails] = useState<Record<number, GitHubProfileDetail>>({});
  const [loadingProfiles, setLoadingProfiles] = useState(false);
  const fetchingProfileIdsRef = useRef<Set<number>>(new Set());

  const [checking, setChecking] = useState(false);
  const [preview, setPreview] = useState<RemoteRepoPreview | null>(null);
  const [previewKey, setPreviewKey] = useState("");
  const probeSeqRef = useRef(0);

  useEscapeKey(open, onClose);

  const currentKey = `${url.trim()}\n${token.trim()}`;

  useEffect(() => {
    if (open) {
      setError("");
    } else {
      probeSeqRef.current++;
      setChecking(false);
    }
  }, [open]);

  useEffect(() => {
    if (!open || !pickerOpen || profiles.length === 0) return;
    if (typeof api.getGitHubProfileDetail !== "function") return;
    const missing = profiles.filter(
      (p) => !profileDetails[p.id] && !loadedDetails[p.id] && !fetchingProfileIdsRef.current.has(p.id)
    );
    if (missing.length === 0) return;

    let cancelled = false;
    setLoadingProfiles(true);
    for (const p of missing) {
      fetchingProfileIdsRef.current.add(p.id);
    }

    void Promise.all(
      missing.map((p) =>
        api
          .getGitHubProfileDetail(p.id)
          .then((detail) => ({ id: p.id, detail }))
          .catch(() => null)
          .finally(() => {
            fetchingProfileIdsRef.current.delete(p.id);
          })
      )
    )
      .then((results) => {
        if (cancelled) return;
        const patch: Record<number, GitHubProfileDetail> = {};
        for (const res of results) {
          if (res?.detail) patch[res.id] = res.detail;
        }
        if (Object.keys(patch).length > 0) {
          setLoadedDetails((prev) => ({ ...prev, ...patch }));
        }
      })
      .finally(() => {
        if (!cancelled) setLoadingProfiles(false);
      });

    return () => {
      cancelled = true;
    };
  }, [open, pickerOpen, profiles, profileDetails, loadedDetails]);

  const pickerRepos = useMemo(() => {
    const q = pickerQuery.trim().toLowerCase();
    const seen = new Set<string>();
    const items: Array<{ profileId: number; login: string; provider: string; repo: GitHubProfileRepo }> = [];
    for (const p of profiles) {
      const detail = profileDetails[p.id] ?? loadedDetails[p.id];
      for (const repo of detail?.repos ?? []) {
        const key = `${p.id}:${repo.cloneUrl}`;
        if (!repo.cloneUrl || seen.has(key)) continue;
        seen.add(key);
        if (q) {
          const hay = `${repo.fullName} ${repo.repoName} ${repo.language} ${repo.description} ${p.login}`.toLowerCase();
          if (!hay.includes(q)) continue;
        }
        items.push({
          profileId: p.id,
          login: p.login,
          provider: p.provider === "gitlab" ? "GitLab" : "GitHub",
          repo,
        });
      }
    }
    return items.sort((a, b) => (b.repo.pushedAt ?? 0) - (a.repo.pushedAt ?? 0));
  }, [profiles, profileDetails, loadedDetails, pickerQuery]);

  const runProbe = async (targetUrl: string, targetToken: string): Promise<RemoteRepoPreview | null> => {
    const u = targetUrl.trim();
    const t = targetToken.trim();
    const key = `${u}\n${t}`;
    if (!u) return null;

    const seq = ++probeSeqRef.current;
    setChecking(true);
    try {
      const res = await api.probeRemoteRepo(u, t);
      if (seq === probeSeqRef.current) {
        setPreview(res);
        setPreviewKey(key);
        setChecking(false);
      }
      return res;
    } catch (err) {
      const fallback: RemoteRepoPreview = {
        reachable: false,
        sanitizedUrl: u,
        name: "",
        ownerName: "",
        ownerAvatarUrl: "",
        defaultBranch: "",
        branchCount: 0,
        error: String(err),
      };
      if (seq === probeSeqRef.current) {
        setPreview(fallback);
        setPreviewKey(key);
        setChecking(false);
      }
      return fallback;
    }
  };

  useEffect(() => {
    if (!open) return;
    const trimmedUrl = url.trim();
    const trimmedToken = token.trim();
    if (!looksLikeRemoteURL(trimmedUrl)) {
      probeSeqRef.current++;
      setChecking(false);
      setPreview(null);
      setPreviewKey("");
      return;
    }
    if (pickedProfileId != null && !trimmedToken && trimmedUrl === pickedRepoUrl) {
      probeSeqRef.current++;
      setChecking(false);
      return;
    }

    const key = `${trimmedUrl}\n${trimmedToken}`;
    if (key === previewKey) return;

    const timer = window.setTimeout(() => {
      void runProbe(trimmedUrl, trimmedToken);
    }, 450);

    return () => window.clearTimeout(timer);
  }, [open, url, token, previewKey, pickedProfileId, pickedRepoUrl]);

  if (!open) return null;

  const activePreview = previewKey === currentKey ? preview : null;
  const usingPickedProfile = pickedProfileId != null && !token.trim() && url.trim() === pickedRepoUrl;
  const pickedProfile = usingPickedProfile ? profiles.find((p) => p.id === pickedProfileId) : undefined;

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setError("");
    setBusy(true);
    try {
      let added: Awaited<ReturnType<typeof api.addRemoteRepo>>;
      if (usingPickedProfile && pickedProfileId != null) {
        added = await api.trackGitHubProfileRepo(pickedProfileId, url.trim(), name.trim(), cloneMode);
      } else {
        let checked = activePreview;
        if (!checked || !checked.reachable) {
          checked = await runProbe(url, token);
        }
        if (!checked || !checked.reachable) {
          setError(checked?.error || "Repository is unreachable or access is denied.");
          return;
        }
        added = await api.addRemoteRepo(url.trim(), name.trim(), token.trim(), cloneMode);
      }
      await useAppStore.getState().refreshRepos();
      useAppStore.getState().selectOnlyRepo(added.id);
      onClose();
      setUrl("");
      setName("");
      setToken("");
      setCloneMode("full");
      setPreview(null);
      setPreviewKey("");
      setPickedProfileId(null);
      setPickedRepoUrl("");
      setPickerOpen(false);
      setPickerQuery("");
      void api.syncRepo(added.id).catch((err) => useAppStore.getState().setToast(String(err)));
    } catch (err) {
      setError(String(err));
    } finally {
      setBusy(false);
    }
  };

  return (
    <div className="fixed inset-0 z-50 bg-black/60 flex items-center justify-center p-4" onClick={onClose}>
      <form
        onSubmit={handleSubmit}
        onClick={(e) => e.stopPropagation()}
        className="w-full max-w-md rounded-lg bg-[var(--bg-surface)] border border-[var(--border-default)] p-5 space-y-4"
      >
        <div className="flex items-center justify-between">
          <h2 className="text-sm font-semibold">{t("addRemoteTitle")}</h2>
          <button type="button" onClick={onClose} aria-label={t("close")} className="p-1 rounded hover:bg-[var(--bg-elevated)]">
            <X className="w-4 h-4" />
          </button>
        </div>

        <div className="space-y-3 text-xs">
          {profiles.length > 0 && (
            <div className="rounded-md border border-[var(--border-default)] bg-[var(--bg-canvas)]/70 overflow-hidden">
              <button
                type="button"
                aria-expanded={pickerOpen}
                onClick={() => setPickerOpen((v) => !v)}
                className="w-full px-3 py-2 flex items-center justify-between gap-2 text-left hover:bg-[var(--bg-elevated)]/60 cursor-pointer"
              >
                <span className="inline-flex items-center gap-1.5 font-medium text-[var(--text-primary)]">
                  {pickerOpen ? (
                    <ChevronDown className="w-3.5 h-3.5 text-[var(--text-muted)]" />
                  ) : (
                    <ChevronRight className="w-3.5 h-3.5 text-[var(--text-muted)]" />
                  )}
                  Pick from GitHub / GitLab
                </span>
                <span className="text-[10px] text-[var(--text-muted)]">
                  {profiles.length} {profiles.length === 1 ? "profile" : "profiles"}
                </span>
              </button>
              {pickerOpen && (
                <div className="border-t border-[var(--border-default)] p-2 space-y-2">
                  <div className="relative">
                    <Search className="w-3 h-3 text-[var(--text-muted)] absolute left-2 top-1/2 -translate-y-1/2" />
                    <input
                      type="text"
                      value={pickerQuery}
                      onChange={(e) => setPickerQuery(e.target.value)}
                      placeholder="Filter profile repositories..."
                      className="w-full pl-6 pr-2 py-1 text-[11px] rounded bg-[var(--bg-surface)] border border-[var(--border-default)]"
                    />
                  </div>
                  {loadingProfiles && pickerRepos.length === 0 ? (
                    <div className="py-3 flex items-center justify-center gap-1.5 text-[11px] text-[var(--text-muted)]">
                      <Loader2 className="w-3 h-3 animate-spin" /> Loading repositories...
                    </div>
                  ) : pickerRepos.length === 0 ? (
                    <div className="py-2 text-center text-[11px] text-[var(--text-muted)]">
                      No matching repositories found.
                    </div>
                  ) : (
                    <div className="max-h-40 overflow-y-auto divide-y divide-[var(--border-default)]/50">
                      {pickerRepos.map(({ profileId, login, provider, repo }) => {
                        const isPicked = pickedProfileId === profileId && pickedRepoUrl === repo.cloneUrl;
                        return (
                          <button
                            key={`${profileId}:${repo.cloneUrl}`}
                            type="button"
                            onClick={() => {
                              setUrl(repo.cloneUrl);
                              setName(repo.repoName);
                              setPickedProfileId(profileId);
                              setPickedRepoUrl(repo.cloneUrl);
                              setError("");
                              setPickerOpen(false);
                            }}
                            className={`w-full px-2 py-1.5 text-left flex items-center justify-between gap-2 cursor-pointer transition-colors ${
                              isPicked
                                ? "bg-[#1f6feb]/15 text-[#58a6ff]"
                                : "hover:bg-[var(--bg-elevated)]/70"
                            }`}
                          >
                            <div className="min-w-0 flex-1">
                              <div className="flex items-center gap-1.5">
                                {repo.isPrivate && (
                                  <Lock className="w-2.5 h-2.5 text-[var(--text-muted)] shrink-0" />
                                )}
                                <span className="font-medium truncate">{repo.fullName || repo.repoName}</span>
                              </div>
                              <div className="text-[10px] text-[var(--text-muted)] truncate">
                                {provider} • @{login}
                                {repo.language ? ` • ${repo.language}` : ""}
                              </div>
                            </div>
                          </button>
                        );
                      })}
                    </div>
                  )}
                </div>
              )}
            </div>
          )}

          <div>
            <div className="flex items-center justify-between mb-1">
              <label className="text-[var(--text-muted)]">{t("repoUrlLabel")}</label>
              {url.trim() && (
                <button
                  type="button"
                  disabled={checking || busy}
                  onClick={() => void runProbe(url, token)}
                  className="text-[11px] text-[#58a6ff] hover:underline disabled:opacity-50"
                >
                  {checking ? "Checking..." : "Check access"}
                </button>
              )}
            </div>
            <input
              required
              value={url}
              onChange={(e) => {
                const next = e.target.value;
                setUrl(next);
                if (pickedRepoUrl && next.trim() !== pickedRepoUrl) {
                  setPickedProfileId(null);
                  setPickedRepoUrl("");
                }
                setError("");
              }}
              placeholder={t("repoUrlPlaceholder")}
              className="w-full px-3 py-2 rounded bg-[var(--bg-canvas)] border border-[var(--border-default)]"
            />
          </div>

          {usingPickedProfile && !checking && !activePreview && (
            <div className="rounded-md border border-[#1f6feb]/50 bg-[#1f6feb]/10 px-2.5 py-2 flex items-center gap-2 text-[11px] text-[#58a6ff]">
              <CheckCircle2 className="w-3.5 h-3.5 shrink-0" />
              <span className="truncate">
                Selected from {pickedProfile?.provider === "gitlab" ? "GitLab" : "GitHub"} (@{pickedProfile?.login}) — saved token will be reused if private.
              </span>
            </div>
          )}

          {(checking || activePreview) && (
            <div
              className={`rounded-md border p-2.5 flex items-center gap-3 ${
                checking
                  ? "border-[var(--border-default)] bg-[var(--bg-canvas)]"
                  : activePreview?.reachable
                    ? "border-[#238636]/60 bg-[#238636]/10"
                    : "border-[#f85149]/60 bg-[#f85149]/10"
              }`}
            >
              {checking ? (
                <>
                  <Loader2 className="w-4 h-4 animate-spin text-[#58a6ff] shrink-0" />
                  <span className="text-[var(--text-muted)]">Checking repository and access...</span>
                </>
              ) : activePreview?.reachable ? (
                <>
                  <RepoOwnerIcon
                    ownerName={activePreview.ownerName}
                    ownerAvatarUrl={activePreview.ownerAvatarUrl}
                    onlineEnabled={settings.avatarsOnlineEnabled}
                    sizeClass="w-9 h-9"
                  />
                  <div className="min-w-0 flex-1">
                    <div className="font-semibold text-[var(--text-primary)] truncate">
                      {name.trim() || activePreview.name || activePreview.sanitizedUrl}
                    </div>
                    <div className="text-[11px] text-[var(--text-muted)] truncate">
                      {activePreview.ownerName ? `${activePreview.ownerName}/${activePreview.name}` : activePreview.sanitizedUrl}
                    </div>
                    <div className="mt-0.5 flex items-center gap-1.5 text-[11px] text-[#3fb950]">
                      <CheckCircle2 className="w-3.5 h-3.5 shrink-0" />
                      <span>
                        Accessible
                        {activePreview.defaultBranch ? ` • ${activePreview.defaultBranch}` : ""}
                        {activePreview.branchCount > 0
                          ? ` • ${activePreview.branchCount} ${activePreview.branchCount === 1 ? "branch" : "branches"}`
                          : " • empty repo"}
                      </span>
                    </div>
                  </div>
                </>
              ) : (
                <>
                  <AlertCircle className="w-4 h-4 text-[#f85149] shrink-0" />
                  <div className="min-w-0 flex-1">
                    <div className="font-medium text-[#f85149]">Repository not found or access denied</div>
                    <div className="text-[11px] text-[var(--text-muted)] break-words mt-0.5">
                      {activePreview?.error || "Verify the URL or provide a Personal Access Token below."}
                    </div>
                  </div>
                </>
              )}
            </div>
          )}

          <div>
            <label className="block mb-1 text-[var(--text-muted)]">{t("displayNameOptional")}</label>
            <input
              value={name}
              onChange={(e) => setName(e.target.value)}
              placeholder={activePreview?.reachable && activePreview.name ? activePreview.name : t("autoDetectedFromUrl")}
              className="w-full px-3 py-2 rounded bg-[var(--bg-canvas)] border border-[var(--border-default)]"
            />
          </div>

          <div>
            <label className="block mb-1 text-[var(--text-muted)]">{t("patOptionalLabel")}</label>
            <input
              type="password"
              value={token}
              onChange={(e) => {
                setToken(e.target.value);
                setError("");
              }}
              placeholder={t("patPlaceholder")}
              className="w-full px-3 py-2 rounded bg-[var(--bg-canvas)] border border-[var(--border-default)]"
            />
          </div>

          <div>
            <label className="block mb-1.5 text-[var(--text-muted)]">Sync Mode</label>
            <div className="grid grid-cols-2 gap-2">
              <button
                type="button"
                onClick={() => setCloneMode("full")}
                className={`text-left p-2.5 rounded-md border transition-colors ${
                  cloneMode === "full"
                    ? "border-[#1f6feb] bg-[#1f6feb]/15"
                    : "border-[var(--border-default)] bg-[var(--bg-canvas)] hover:bg-[var(--bg-elevated)]/60"
                }`}
              >
                <div className="font-semibold text-[var(--text-primary)]">Full Analytics</div>
                <div className="text-[11px] text-[var(--text-muted)] mt-0.5 leading-snug">
                  Commits, ++/-- lines, files, languages & noise filter.
                </div>
              </button>
              <button
                type="button"
                onClick={() => setCloneMode("commits_only")}
                className={`text-left p-2.5 rounded-md border transition-colors ${
                  cloneMode === "commits_only"
                    ? "border-[#1f6feb] bg-[#1f6feb]/15"
                    : "border-[var(--border-default)] bg-[var(--bg-canvas)] hover:bg-[var(--bg-elevated)]/60"
                }`}
              >
                <div className="font-semibold text-[var(--text-primary)]">Commits Only (Fast)</div>
                <div className="text-[11px] text-[var(--text-muted)] mt-0.5 leading-snug">
                  No file blobs downloaded (--filter=tree:0). No ++/-- stats.
                </div>
              </button>
            </div>
          </div>

          {error && <div className="text-[#f85149] break-words">{error}</div>}
        </div>

        <div className="flex justify-end gap-2 text-xs">
          <button type="button" onClick={onClose} className="px-3 py-1.5 rounded border border-[var(--border-default)]">
            {t("cancel")}
          </button>
          <button type="submit" disabled={busy} className="px-3 py-1.5 rounded bg-[#238636] text-white font-medium disabled:opacity-50">
            {busy ? t("adding") : cloneMode === "commits_only" ? "Add & Index Commits" : t("cloneAndIndex")}
          </button>
        </div>
      </form>
    </div>
  );
}
