import { useEffect, useRef, useState } from "react";
import { X, Trash2, GitMerge, Pencil, Check, Plus, Info, GripVertical } from "lucide-react";
import { api } from "../../api/client";
import type { AliasGroup, AliasState } from "../../api/types";
import { useAppStore } from "../../store/useAppStore";
import { useT } from "../../i18n";
import { useEscapeKey } from "./useEscapeKey";

const ALIAS_DRAG_MIME = "application/x-gcc-alias-email";

export function AliasManagerModal({ open, onClose }: { open: boolean; onClose: () => void }) {
  const t = useT();
  const [state, setState] = useState<AliasState | null>(null);
  const [selected, setSelected] = useState<string[]>([]);
  const [canonicalName, setCanonicalName] = useState("");
  const [targetGroupId, setTargetGroupId] = useState<number | null>(null);
  const [editingGroupId, setEditingGroupId] = useState<number | null>(null);
  const [editingName, setEditingName] = useState("");
  const [addingEmailGroupId, setAddingEmailGroupId] = useState<number | null>(null);
  const [newEmailDraft, setNewEmailDraft] = useState("");
  const [newEmailError, setNewEmailError] = useState<string | null>(null);
  const [dropTargetGroupId, setDropTargetGroupId] = useState<number | null>(null);
  const draggedEmailRef = useRef<string | null>(null);
  const { selectedRepoIds, refreshRepos, refreshDashboard, setToast } = useAppStore();

  useEscapeKey(open, onClose);

  const reload = async () => {
    const s = await api.listAliases();
    setState(s);
    await refreshRepos();
    await refreshDashboard();
  };

  useEffect(() => {
    if (!open) {
      setSelected([]);
      setCanonicalName("");
      setTargetGroupId(null);
      setEditingGroupId(null);
      setEditingName("");
      setAddingEmailGroupId(null);
      setNewEmailDraft("");
      setNewEmailError(null);
      setDropTargetGroupId(null);
      draggedEmailRef.current = null;
      return;
    }
    let cancelled = false;
    api
      .listAliases()
      .then((s) => {
        if (!cancelled) {
          setState(s);
          setTargetGroupId((prev) =>
            prev !== null && s.groups.some((g) => g.id === prev) ? prev : s.groups[0]?.id ?? null
          );
        }
      })
      .catch((err) => {
        if (!cancelled) setToast(String(err));
      });
    return () => {
      cancelled = true;
    };
  }, [open, setToast]);

  useEffect(() => {
    if (!state) return;
    setTargetGroupId((prev) =>
      prev !== null && state.groups.some((g) => g.id === prev) ? prev : state.groups[0]?.id ?? null
    );
  }, [state]);

  if (!open) return null;

  const pickBestName = (emails: string[]): string => {
    if (!state) return emails[0] ?? "";
    const matched = state.ungrouped
      .filter((u) => emails.includes(u.emailNorm))
      .sort((a, b) => b.commitCount - a.commitCount);
    const named = matched.find((u) => u.latestName.trim() !== "" && !u.latestName.includes("@"));
    return named?.latestName.trim() || matched[0]?.latestName.trim() || emails[0] || "";
  };

  const pickBestEmail = (emails: string[]): string => {
    if (!state) return emails[0] ?? "";
    const matched = state.ungrouped
      .filter((u) => emails.includes(u.emailNorm))
      .sort((a, b) => b.commitCount - a.commitCount);
    return matched[0]?.emailNorm || emails[0] || "";
  };

  const mergeEmails = async (name: string, emails: string[]) => {
    if (emails.length < 2) return;
    const resolvedName = name.trim() || pickBestName(emails);
    const resolvedEmail = pickBestEmail(emails);
    try {
      await api.saveAliasGroup({
        id: 0,
        canonicalName: resolvedName,
        canonicalEmail: resolvedEmail,
        avatarColor: "",
        memberEmails: emails,
      });
      setSelected([]);
      setCanonicalName("");
      await reload();
    } catch (err) {
      setToast(String(err));
    }
  };

  const addEmailsToGroup = async (group: AliasGroup, rawEmails: string[]) => {
    const normalized = rawEmails.map((e) => e.trim().toLowerCase()).filter(Boolean);
    if (normalized.length === 0) return;
    const merged = [...group.memberEmails];
    let added = false;
    for (const email of normalized) {
      if (!merged.some((existing) => existing.toLowerCase() === email)) {
        merged.push(email);
        added = true;
      }
    }
    if (!added) {
      setNewEmailError(t("emailAlreadyInGroup"));
      return;
    }
    try {
      await api.saveAliasGroup({
        ...group,
        memberEmails: merged,
      });
      setNewEmailDraft("");
      setNewEmailError(null);
      setAddingEmailGroupId(null);
      setSelected((prev) => prev.filter((e) => !normalized.includes(e.toLowerCase())));
      await reload();
    } catch (err) {
      setToast(String(err));
    }
  };

  const removeEmailFromGroup = async (group: AliasGroup, emailToRemove: string) => {
    if (group.memberEmails.length <= 1) return;
    const nextEmails = group.memberEmails.filter((e) => e !== emailToRemove);
    if (nextEmails.length === 0) return;
    const nextCanonicalEmail =
      group.canonicalEmail === emailToRemove ? nextEmails[0] : group.canonicalEmail;
    try {
      await api.saveAliasGroup({
        ...group,
        canonicalEmail: nextCanonicalEmail,
        memberEmails: nextEmails,
      });
      await reload();
    } catch (err) {
      setToast(String(err));
    }
  };

  const handleAddCustomEmailSubmit = async (group: AliasGroup) => {
    const trimmed = newEmailDraft.trim().toLowerCase();
    if (!trimmed || !trimmed.includes("@")) {
      setNewEmailError(t("enterValidEmail"));
      return;
    }
    if (group.memberEmails.some((e) => e.toLowerCase() === trimmed)) {
      setNewEmailError(t("emailAlreadyInGroup"));
      return;
    }
    setNewEmailError(null);
    await addEmailsToGroup(group, [trimmed]);
  };

  const handleRenameGroup = async (group: AliasGroup) => {
    const trimmed = editingName.trim();
    if (!trimmed) return;
    try {
      await api.saveAliasGroup({
        ...group,
        canonicalName: trimmed,
      });
      setEditingGroupId(null);
      setEditingName("");
      await reload();
    } catch (err) {
      setToast(String(err));
    }
  };

  const handleImportMailmap = async () => {
    if (selectedRepoIds.length === 0) return;
    try {
      const count = await api.importMailmap(selectedRepoIds[0]);
      setToast(count > 0 ? `${t("importedMailmapPrefix")} ${count} ${t("importedMailmapSuffix")}` : t("noMailmapFound"));
      await reload();
    } catch (err) {
      setToast(String(err));
    }
  };

  const handleDeleteGroup = async (id: number) => {
    try {
      await api.deleteAliasGroup(id);
      await reload();
    } catch (err) {
      setToast(String(err));
    }
  };

  const handleAddSelectedToGroup = async () => {
    if (!state || selected.length === 0) return;
    const target = state.groups.find((g) => g.id === targetGroupId) ?? state.groups[0];
    if (!target) return;
    await addEmailsToGroup(target, selected);
  };

  return (
    <div className="fixed inset-0 z-50 bg-black/60 flex items-center justify-center p-4" onClick={onClose}>
      <div
        onClick={(e) => e.stopPropagation()}
        className="w-full max-w-2xl max-h-[85vh] rounded-lg bg-[var(--bg-surface)] border border-[var(--border-default)] flex flex-col"
      >
        <div className="p-4 border-b border-[var(--border-default)] flex items-center justify-between">
          <h2 className="text-sm font-semibold">{t("aliasTitle")}</h2>
          <div className="flex items-center gap-2">
            {selectedRepoIds.length > 0 && (
              <button onClick={() => void handleImportMailmap()} className="text-xs px-2.5 py-1 rounded border border-[var(--border-default)] hover:bg-[var(--bg-elevated)]">
                {t("importMailmap")}
              </button>
            )}
            <button onClick={onClose} aria-label={t("close")} className="p-1 rounded hover:bg-[var(--bg-elevated)]">
              <X className="w-4 h-4" />
            </button>
          </div>
        </div>

        <div className="p-4 overflow-y-auto space-y-5 text-xs">
          <div className="p-2.5 rounded-md border border-[var(--border-default)] bg-[var(--bg-canvas)]/60 flex items-start gap-2 text-[11px] text-[var(--text-muted)]">
            <Info className="w-3.5 h-3.5 text-[#58a6ff] shrink-0 mt-0.5" />
            <span>
              {t("aliasHintPart1")}{" "}
              <strong className="text-[var(--text-primary)]">{t("aliasHintAddEmail")}</strong> {t("aliasHintPart2")}{" "}
              <strong className="text-[var(--text-primary)]">{t("aliasHintDrag")}</strong> {t("aliasHintPart3")}{" "}
              <strong className="text-[var(--text-primary)]">{t("aliasHintSelect")}</strong> {t("aliasHintPart4")}
            </span>
          </div>

          {state && state.suggestions.length > 0 && (
            <div className="space-y-2">
              <h3 className="font-semibold text-[#58a6ff]">{t("suggestedDuplicates")}</h3>
              {state.suggestions.map((sug, i) => (
                <div key={i} className="p-2.5 rounded border border-[#1f6feb]/40 bg-[#1f6feb]/10 flex items-center justify-between gap-2">
                  <div>
                    <div className="font-medium">{sug.suggestedName} <span className="text-[var(--text-muted)]">({sug.reason})</span></div>
                    <div className="font-mono text-[11px] text-[var(--text-muted)]">{sug.emails.join(" + ")}</div>
                  </div>
                  <button
                    onClick={() => void mergeEmails(sug.suggestedName, sug.emails)}
                    className="px-2.5 py-1 rounded bg-[#1f6feb] text-white flex items-center gap-1 shrink-0"
                  >
                    <GitMerge className="w-3 h-3" /> {t("merge")}
                  </button>
                </div>
              ))}
            </div>
          )}

          {state && state.groups.length > 0 && (
            <div className="space-y-2">
              <h3 className="font-semibold">{t("mergedGroups")} ({state.groups.length})</h3>
              {state.groups.map((g) => {
                const isEditing = editingGroupId === g.id;
                const isAddingEmail = addingEmailGroupId === g.id;
                const isDropTarget = dropTargetGroupId === g.id;
                const isLastEmail = g.memberEmails.length <= 1;
                return (
                  <div
                    key={g.id}
                    data-testid={`alias-group-card-${g.id}`}
                    onDragOver={(e) => {
                      const types = Array.from(e.dataTransfer?.types ?? []);
                      if (draggedEmailRef.current || types.includes(ALIAS_DRAG_MIME)) {
                        e.preventDefault();
                        if (e.dataTransfer) e.dataTransfer.dropEffect = "move";
                        if (dropTargetGroupId !== g.id) setDropTargetGroupId(g.id);
                      }
                    }}
                    onDragLeave={(e) => {
                      if (!e.currentTarget.contains(e.relatedTarget as Node | null)) {
                        setDropTargetGroupId((prev) => (prev === g.id ? null : prev));
                      }
                    }}
                    onDrop={(e) => {
                      e.preventDefault();
                      const email = draggedEmailRef.current || e.dataTransfer?.getData(ALIAS_DRAG_MIME) || "";
                      draggedEmailRef.current = null;
                      setDropTargetGroupId(null);
                      if (email) {
                        void addEmailsToGroup(g, [email]);
                      }
                    }}
                    className={`p-2.5 rounded border transition-colors space-y-2 ${
                      isDropTarget
                        ? "border-[#58a6ff] bg-[#1f6feb]/10"
                        : "border-[var(--border-default)]"
                    }`}
                  >
                    <div className="flex items-start justify-between gap-2">
                      <div className="min-w-0 flex-1">
                        {isEditing ? (
                          <form
                            onSubmit={(e) => {
                              e.preventDefault();
                              void handleRenameGroup(g);
                            }}
                            className="flex items-center gap-1.5 mb-1"
                          >
                            <input
                              autoFocus
                              value={editingName}
                              onChange={(e) => setEditingName(e.target.value)}
                              placeholder={t("displayName")}
                              className="flex-1 px-2 py-1 text-xs rounded bg-[var(--bg-canvas)] border border-[#1f6feb]"
                            />
                            <button
                              type="submit"
                              title={t("saveName")}
                              className="p-1 rounded bg-[#238636] text-white"
                            >
                              <Check className="w-3.5 h-3.5" />
                            </button>
                            <button
                              type="button"
                              onClick={() => {
                                setEditingGroupId(null);
                                setEditingName("");
                              }}
                              title={t("cancelRename")}
                              className="p-1 rounded border border-[var(--border-default)] hover:bg-[var(--bg-elevated)]"
                            >
                              <X className="w-3.5 h-3.5" />
                            </button>
                          </form>
                        ) : (
                          <div className="font-medium truncate">{g.canonicalName}</div>
                        )}
                      </div>
                      <div className="flex items-center gap-1 shrink-0">
                        <button
                          type="button"
                          onClick={() => {
                            if (isAddingEmail) {
                              setAddingEmailGroupId(null);
                              setNewEmailDraft("");
                              setNewEmailError(null);
                            } else {
                              setAddingEmailGroupId(g.id);
                              setNewEmailDraft("");
                              setNewEmailError(null);
                            }
                          }}
                          className="px-2 py-1 rounded text-[11px] flex items-center gap-1 border border-[var(--border-default)] text-[var(--text-muted)] hover:text-[var(--text-primary)] hover:bg-[var(--bg-elevated)]"
                          title={t("addEmailToGroup")}
                        >
                          <Plus className="w-3 h-3" /> {t("addEmail")}
                        </button>
                        {!isEditing && (
                          <button
                            onClick={() => {
                              setEditingGroupId(g.id);
                              setEditingName(g.canonicalName);
                            }}
                            className="p-1.5 rounded text-[var(--text-muted)] hover:text-[var(--text-primary)] hover:bg-[var(--bg-elevated)]"
                            title={t("renameGroup")}
                          >
                            <Pencil className="w-3.5 h-3.5" />
                          </button>
                        )}
                        <button
                          onClick={() => void handleDeleteGroup(g.id)}
                          className="p-1.5 rounded text-[#f85149] hover:bg-[var(--bg-elevated)]"
                          title={t("unmergeGroup")}
                        >
                          <Trash2 className="w-3.5 h-3.5" />
                        </button>
                      </div>
                    </div>

                    <div className="flex flex-wrap gap-1.5">
                      {g.memberEmails.map((email) => (
                        <span
                          key={email}
                          className="inline-flex items-center gap-1 px-2 py-0.5 rounded bg-[var(--bg-canvas)] border border-[var(--border-default)] font-mono text-[11px] text-[var(--text-muted)]"
                        >
                          <span className="break-all">{email}</span>
                          <button
                            type="button"
                            disabled={isLastEmail}
                            onClick={() => void removeEmailFromGroup(g, email)}
                            aria-label={`Remove ${email} from ${g.canonicalName}`}
                            title={isLastEmail ? t("unmergeLastEmailHint") : `${t("remove")} ${email}`}
                            className="p-0.5 rounded hover:text-[#f85149] disabled:opacity-30 disabled:cursor-not-allowed"
                          >
                            <X className="w-3 h-3" />
                          </button>
                        </span>
                      ))}
                    </div>

                    {isAddingEmail && (
                      <div className="pt-1.5 border-t border-[var(--border-default)] space-y-2">
                        <form
                          onSubmit={(e) => {
                            e.preventDefault();
                            void handleAddCustomEmailSubmit(g);
                          }}
                          className="flex items-center gap-1.5"
                        >
                          <input
                            autoFocus
                            value={newEmailDraft}
                            onChange={(e) => {
                              setNewEmailDraft(e.target.value);
                              if (newEmailError) setNewEmailError(null);
                            }}
                            onKeyDown={(e) => {
                              if (e.key === "Escape") {
                                setAddingEmailGroupId(null);
                                setNewEmailDraft("");
                                setNewEmailError(null);
                              }
                            }}
                            aria-label={`Add email to ${g.canonicalName}`}
                            placeholder="name@example.com"
                            className="flex-1 px-2 py-1 text-xs font-mono rounded bg-[var(--bg-canvas)] border border-[var(--border-default)] focus:border-[#58a6ff] outline-none"
                          />
                          <button
                            type="submit"
                            className="px-2.5 py-1 rounded bg-[#238636] text-white font-medium"
                          >
                            {t("add")}
                          </button>
                          <button
                            type="button"
                            onClick={() => {
                              setAddingEmailGroupId(null);
                              setNewEmailDraft("");
                              setNewEmailError(null);
                            }}
                            className="px-2 py-1 rounded border border-[var(--border-default)] hover:bg-[var(--bg-elevated)]"
                          >
                            {t("cancel")}
                          </button>
                        </form>
                        {newEmailError && (
                          <div className="text-[11px] text-[#f85149]">{newEmailError}</div>
                        )}
                        {state.ungrouped.length > 0 && (
                          <div className="space-y-1">
                            <div className="text-[10px] text-[var(--text-muted)]">{t("quickAddFromUngrouped")}</div>
                            <div className="flex flex-wrap gap-1">
                              {state.ungrouped.slice(0, 8).map((u) => (
                                <button
                                  key={u.emailNorm}
                                  type="button"
                                  onClick={() => void addEmailsToGroup(g, [u.emailNorm])}
                                  className="px-1.5 py-0.5 rounded border border-[var(--border-default)] hover:border-[#58a6ff] font-mono text-[10px] text-[var(--text-muted)] hover:text-[var(--text-primary)]"
                                >
                                  + {u.emailNorm}
                                </button>
                              ))}
                            </div>
                          </div>
                        )}
                      </div>
                    )}
                  </div>
                );
              })}
            </div>
          )}

          {state && (
            <div className="space-y-2">
              <h3 className="font-semibold">
                {t("ungroupedAuthors")} {state.groups.length > 0 ? t("selectOrDragHint") : t("selectToMergeHint")}
              </h3>
              {selected.length >= 1 && state.groups.length > 0 && (
                <div className="flex items-center gap-2 p-2 rounded border border-[var(--border-default)] bg-[var(--bg-canvas)]/50">
                  <select
                    aria-label={t("targetGroup")}
                    value={targetGroupId ?? state.groups[0]?.id ?? ""}
                    onChange={(e) => setTargetGroupId(Number(e.target.value))}
                    className="flex-1 px-2 py-1 rounded bg-[var(--bg-canvas)] border border-[var(--border-default)] text-xs"
                  >
                    {state.groups.map((g) => (
                      <option key={g.id} value={g.id}>
                        {g.canonicalName}
                      </option>
                    ))}
                  </select>
                  <button
                    type="button"
                    onClick={() => void handleAddSelectedToGroup()}
                    className="px-3 py-1 rounded bg-[#1f6feb] text-white font-medium shrink-0"
                  >
                    {t("addToGroup")} ({selected.length})
                  </button>
                </div>
              )}
              {selected.length >= 2 && (
                <div className="flex gap-2">
                  <input
                    value={canonicalName}
                    onChange={(e) => setCanonicalName(e.target.value)}
                    placeholder={`${t("canonicalNamePlaceholder")} ${pickBestName(selected)})`}
                    className="flex-1 px-2.5 py-1.5 rounded bg-[var(--bg-canvas)] border border-[var(--border-default)]"
                  />
                  <button
                    onClick={() => void mergeEmails(canonicalName, selected)}
                    className="px-3 py-1.5 rounded bg-[#238636] text-white font-medium"
                  >
                    {t("merge")} {selected.length}
                  </button>
                </div>
              )}
              <div className="max-h-56 overflow-y-auto divide-y divide-[var(--border-default)] border border-[var(--border-default)] rounded">
                {state.ungrouped.length === 0 ? (
                  <div className="px-2.5 py-3 text-center text-[var(--text-muted)]">
                    {t("allEmailsGrouped")}
                  </div>
                ) : (
                  state.ungrouped.map((u) => {
                    const checked = selected.includes(u.emailNorm);
                    return (
                      <label
                        key={u.emailNorm}
                        data-testid={`ungrouped-author-${u.emailNorm}`}
                        draggable={true}
                        onDragStart={(e) => {
                          draggedEmailRef.current = u.emailNorm;
                          if (e.dataTransfer) {
                            e.dataTransfer.setData(ALIAS_DRAG_MIME, u.emailNorm);
                            e.dataTransfer.setData("text/plain", u.emailNorm);
                            e.dataTransfer.effectAllowed = "move";
                          }
                        }}
                        onDragEnd={() => {
                          draggedEmailRef.current = null;
                          setDropTargetGroupId(null);
                        }}
                        className="flex items-center justify-between px-2.5 py-1.5 cursor-grab active:cursor-grabbing hover:bg-[var(--bg-elevated)]/50"
                      >
                        <span className="flex items-center gap-2 min-w-0">
                          <GripVertical className="w-3 h-3 text-[var(--text-muted)] shrink-0" />
                          <input
                            type="checkbox"
                            checked={checked}
                            onChange={() =>
                              setSelected((prev) =>
                                prev.includes(u.emailNorm) ? prev.filter((x) => x !== u.emailNorm) : [...prev, u.emailNorm]
                              )
                            }
                            className="accent-[#1f6feb]"
                          />
                          <span className="font-medium truncate">{u.latestName}</span>
                          <span className="font-mono text-[var(--text-muted)] truncate">&lt;{u.emailNorm}&gt;</span>
                        </span>
                        <span className="text-[var(--text-muted)] shrink-0 ml-2">{u.commitCount} {t("commitsLower")}</span>
                      </label>
                    );
                  })
                )}
              </div>
            </div>
          )}
        </div>
      </div>
    </div>
  );
}
