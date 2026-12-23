import { BrowserOpenURL } from "../../wailsjs/runtime/runtime";

export function openExternalUrl(url: string): void {
  if (!url) return;
  try {
    BrowserOpenURL(url);
  } catch {
    window.open(url, "_blank", "noopener,noreferrer");
  }
}
