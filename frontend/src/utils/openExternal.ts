import { Browser } from "@wailsio/runtime";

export function openExternalUrl(url: string): void {
  if (!url) return;
  try {
    void Browser.OpenURL(url).catch(() => {
      window.open(url, "_blank", "noopener,noreferrer");
    });
  } catch {
    window.open(url, "_blank", "noopener,noreferrer");
  }
}

export function getPatCreationUrl(provider: "github" | "gitlab", inputOrBaseUrl?: string): string {
  if (provider === "github") {
    return "https://github.com/settings/tokens/new?scopes=repo,read:user&description=GitCheckCommits";
  }

  let origin = "https://gitlab.com";
  const trimmed = (inputOrBaseUrl ?? "").trim();
  if (trimmed.startsWith("http://") || trimmed.startsWith("https://")) {
    try {
      const parsed = new URL(trimmed);
      if (parsed.protocol === "http:" || parsed.protocol === "https:") {
        origin = parsed.origin;
      }
    } catch {
      // Fall back to https://gitlab.com
    }
  }

  return `${origin}/-/user_settings/personal_access_tokens?name=GitCheckCommits&scopes=read_api,read_repository,read_user`;
}
