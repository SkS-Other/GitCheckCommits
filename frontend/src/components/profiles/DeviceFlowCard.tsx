import { useState } from "react";
import { Check, Copy, ExternalLink, Loader2 } from "lucide-react";
import { useT } from "../../i18n";
import { useAppStore } from "../../store/useAppStore";
import { openExternalUrl } from "../../utils/openExternal";

export function DeviceFlowCard() {
  const t = useT();
  const deviceFlow = useAppStore((s) => s.deviceFlow);
  const cancelGitHubDeviceFlow = useAppStore((s) => s.cancelGitHubDeviceFlow);
  const [copied, setCopied] = useState(false);

  if (!deviceFlow) return null;

  const handleCopy = () => {
    void navigator.clipboard?.writeText(deviceFlow.userCode).then(() => {
      setCopied(true);
      setTimeout(() => setCopied(false), 2000);
    }).catch(() => {});
  };

  return (
    <div
      data-testid="device-flow-card"
      className="rounded-md border border-[#1f6feb]/50 bg-[#1f6feb]/10 p-3 space-y-2.5 text-xs"
    >
      <div className="font-medium text-[var(--text-primary)]">{t("enterCodeOnGitHub")}</div>

      <div className="flex items-center justify-between gap-2 rounded bg-[var(--bg-canvas)] border border-[var(--border-default)] px-2.5 py-2">
        <code className="font-mono text-base font-semibold tracking-widest text-[#58a6ff] select-all truncate">
          {deviceFlow.userCode}
        </code>
        <button
          type="button"
          onClick={handleCopy}
          title={t("copyCode")}
          aria-label={t("copyCode")}
          className="shrink-0 inline-flex items-center gap-1 px-2 py-1 rounded border border-[var(--border-default)] bg-[var(--bg-elevated)] text-[11px] hover:border-[#58a6ff] cursor-pointer"
        >
          {copied ? <Check className="w-3 h-3 text-[#3fb950]" /> : <Copy className="w-3 h-3" />}
          <span>{copied ? t("copied") : t("copyBtn")}</span>
        </button>
      </div>

      <a
        href={deviceFlow.verificationUri}
        target="_blank"
        rel="noreferrer"
        onClick={(e) => {
          e.preventDefault();
          openExternalUrl(deviceFlow.verificationUri);
        }}
        className="w-full inline-flex items-center justify-center gap-1.5 px-2.5 py-1.5 rounded-md bg-[#238636] text-white font-medium hover:bg-[#238636]/90"
      >
        <ExternalLink className="w-3.5 h-3.5" />
        <span>{t("openGitHub")}</span>
      </a>

      <div className="flex items-center justify-between gap-2 pt-0.5">
        <span className="inline-flex items-center gap-1.5 text-[11px] text-[var(--text-muted)] min-w-0 truncate">
          <Loader2 className="w-3 h-3 animate-spin text-[#58a6ff] shrink-0" />
          <span className="truncate">{t("waitingForAuth")}</span>
        </span>
        <button
          type="button"
          onClick={cancelGitHubDeviceFlow}
          className="shrink-0 text-[11px] px-2 py-0.5 rounded border border-[var(--border-default)] text-[var(--text-muted)] hover:text-[var(--text-primary)] cursor-pointer"
        >
          {t("cancel")}
        </button>
      </div>
    </div>
  );
}
