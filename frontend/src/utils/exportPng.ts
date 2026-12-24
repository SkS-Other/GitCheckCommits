import { toPng } from "html-to-image";

const TRANSPARENT_PIXEL =
  "data:image/png;base64,iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mNkYAAAAAYAAjCB0C8AAAAASUVORK5CYII=";

export function formatExportError(err: unknown): string {
  if (err instanceof Error) return err.message || String(err);
  if (typeof err === "string") return err;
  if (err && typeof err === "object" && "type" in err) {
    return `Failed to render image (${String((err as { type: unknown }).type)})`;
  }
  return String(err);
}

/**
 * Captures an HTML element to a PNG data URL with CORS-safe image fallback
 * and automatic 1x fallback if 2x rendering exceeds WebKit canvas limits.
 */
export async function captureElementToPng(element: HTMLElement, isDark: boolean): Promise<string> {
  const themeBg = getComputedStyle(element).getPropertyValue("--bg-canvas").trim();
  const backgroundColor = themeBg || (isDark ? "#0d1117" : "#ffffff");
  const baseOptions = {
    backgroundColor,
    skipFonts: true,
    imagePlaceholder: TRANSPARENT_PIXEL,
    onImageErrorHandler: () => true,
  };

  const maxDim = Math.max(element.clientWidth, element.clientHeight, 1);
  const preferredRatio = maxDim * 2 > 16000 ? 1 : 2;

  try {
    const dataUrl = await toPng(element, { ...baseOptions, pixelRatio: preferredRatio });
    if (dataUrl && dataUrl.startsWith("data:image/png") && dataUrl.length > 30) {
      return dataUrl;
    }
  } catch (err) {
    if (preferredRatio === 1) {
      throw new Error(formatExportError(err));
    }
  }

  try {
    const fallbackUrl = await toPng(element, { ...baseOptions, pixelRatio: 1 });
    if (!fallbackUrl || !fallbackUrl.startsWith("data:image/png") || fallbackUrl.length <= 30) {
      throw new Error("Rendered PNG image was empty.");
    }
    return fallbackUrl;
  } catch (err) {
    throw new Error(formatExportError(err));
  }
}
