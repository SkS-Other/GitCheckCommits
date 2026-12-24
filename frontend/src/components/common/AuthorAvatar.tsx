import { useEffect, useState } from "react";
import { FolderGit2 } from "lucide-react";
import { getInitials } from "../../utils/format";
import { useT } from "../../i18n";

interface AuthorAvatarProps {
  displayName: string;
  avatarColor: string;
  candidates?: string[];
  onlineEnabled: boolean;
  sizeClass?: string;
  textSizeClass?: string;
}

export function AuthorAvatar({
  displayName,
  avatarColor,
  candidates = [],
  onlineEnabled,
  sizeClass = "w-9 h-9",
  textSizeClass = "text-xs",
}: AuthorAvatarProps) {
  const [idx, setIdx] = useState(0);
  const candidatesKey = candidates.join("|");

  useEffect(() => {
    setIdx(0);
  }, [candidatesKey, onlineEnabled]);

  const currentUrl = onlineEnabled && idx < candidates.length ? candidates[idx] : null;

  if (currentUrl) {
    return (
      <img
        src={currentUrl}
        alt={displayName}
        referrerPolicy="no-referrer"
        onError={() => setIdx((i) => i + 1)}
        className={`${sizeClass} rounded-full object-cover shrink-0 border border-[var(--border-default)] bg-[var(--bg-surface)]`}
      />
    );
  }

  return (
    <div
      style={{ backgroundColor: avatarColor || "#1f6feb" }}
      className={`${sizeClass} rounded-full flex items-center justify-center text-white ${textSizeClass} font-bold shrink-0`}
    >
      {getInitials(displayName)}
    </div>
  );
}

interface RepoOwnerIconProps {
  ownerName?: string;
  ownerAvatarUrl?: string;
  onlineEnabled: boolean;
  sizeClass?: string;
}

export function RepoOwnerIcon({
  ownerName,
  ownerAvatarUrl,
  onlineEnabled,
  sizeClass = "w-6 h-6",
}: RepoOwnerIconProps) {
  const t = useT();
  const [failed, setFailed] = useState(false);

  useEffect(() => {
    setFailed(false);
  }, [ownerAvatarUrl, onlineEnabled]);

  if (onlineEnabled && ownerAvatarUrl && !failed) {
    return (
      <img
        src={ownerAvatarUrl}
        alt={ownerName || t("repoOwnerAlt")}
        title={ownerName || undefined}
        referrerPolicy="no-referrer"
        onError={() => setFailed(true)}
        className={`${sizeClass} rounded-md object-cover shrink-0 border border-[var(--border-default)] bg-[var(--bg-canvas)]`}
      />
    );
  }

  if (ownerName) {
    return (
      <div
        title={ownerName}
        className={`${sizeClass} rounded-md flex items-center justify-center bg-[var(--bg-elevated)] border border-[var(--border-default)] text-[10px] font-semibold text-[var(--text-muted)] shrink-0`}
      >
        {getInitials(ownerName)}
      </div>
    );
  }

  return (
    <div
      className={`${sizeClass} rounded-md flex items-center justify-center bg-[var(--bg-elevated)] border border-[var(--border-default)] text-[var(--text-muted)] shrink-0`}
    >
      <FolderGit2 className="w-3.5 h-3.5" />
    </div>
  );
}
