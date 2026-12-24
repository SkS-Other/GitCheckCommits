export type ThemeId =
  | "dark"
  | "light"
  | "nord"
  | "dracula"
  | "tokyo-night"
  | "solarized-dark"
  | "custom"
  | "system";

export interface CustomThemeColors {
  bgCanvas: string;
  bgSurface: string;
  bgElevated: string;
  borderDefault: string;
  textPrimary: string;
  textMuted: string;
  accentBar: string;
  accentBarHover: string;
  statAdd: string;
  statDel: string;
}

export interface ThemePreset {
  id: Exclude<ThemeId, "custom" | "system">;
  label: string;
  colorScheme: "dark" | "light";
  colors: CustomThemeColors;
}

export const THEME_PRESETS: ThemePreset[] = [
  {
    id: "dark",
    label: "GitHub Dark",
    colorScheme: "dark",
    colors: {
      bgCanvas: "#0d1117",
      bgSurface: "#161b22",
      bgElevated: "#21262d",
      borderDefault: "#30363d",
      textPrimary: "#e6edf3",
      textMuted: "#8b949e",
      accentBar: "#1f6feb",
      accentBarHover: "#388bfd",
      statAdd: "#3fb950",
      statDel: "#f85149",
    },
  },
  {
    id: "light",
    label: "GitHub Light",
    colorScheme: "light",
    colors: {
      bgCanvas: "#ffffff",
      bgSurface: "#f6f8fa",
      bgElevated: "#eaeef2",
      borderDefault: "#d0d7de",
      textPrimary: "#1f2328",
      textMuted: "#656d76",
      accentBar: "#0969da",
      accentBarHover: "#218bff",
      statAdd: "#1a7f37",
      statDel: "#cf222e",
    },
  },
  {
    id: "nord",
    label: "Nord",
    colorScheme: "dark",
    colors: {
      bgCanvas: "#242933",
      bgSurface: "#2e3440",
      bgElevated: "#3b4252",
      borderDefault: "#4c566a",
      textPrimary: "#eceff4",
      textMuted: "#9aa5b8",
      accentBar: "#5e81ac",
      accentBarHover: "#81a1c1",
      statAdd: "#a3be8c",
      statDel: "#bf616a",
    },
  },
  {
    id: "dracula",
    label: "Dracula",
    colorScheme: "dark",
    colors: {
      bgCanvas: "#1e1f29",
      bgSurface: "#282a36",
      bgElevated: "#343746",
      borderDefault: "#44475a",
      textPrimary: "#f8f8f2",
      textMuted: "#9ea4c4",
      accentBar: "#bd93f9",
      accentBarHover: "#d1b3ff",
      statAdd: "#50fa7b",
      statDel: "#ff5555",
    },
  },
  {
    id: "tokyo-night",
    label: "Tokyo Night",
    colorScheme: "dark",
    colors: {
      bgCanvas: "#16161e",
      bgSurface: "#1a1b26",
      bgElevated: "#24283b",
      borderDefault: "#3b4261",
      textPrimary: "#c0caf5",
      textMuted: "#7982a9",
      accentBar: "#7aa2f7",
      accentBarHover: "#8db0ff",
      statAdd: "#9ece6a",
      statDel: "#f7768e",
    },
  },
  {
    id: "solarized-dark",
    label: "Solarized Dark",
    colorScheme: "dark",
    colors: {
      bgCanvas: "#00212b",
      bgSurface: "#002b36",
      bgElevated: "#073642",
      borderDefault: "#234a54",
      textPrimary: "#eee8d5",
      textMuted: "#839496",
      accentBar: "#268bd2",
      accentBarHover: "#4ba3e3",
      statAdd: "#859900",
      statDel: "#dc322f",
    },
  },
];

export const DEFAULT_CUSTOM_THEME: CustomThemeColors = { ...THEME_PRESETS[0].colors };

const COLOR_KEYS: (keyof CustomThemeColors)[] = [
  "bgCanvas",
  "bgSurface",
  "bgElevated",
  "borderDefault",
  "textPrimary",
  "textMuted",
  "accentBar",
  "accentBarHover",
  "statAdd",
  "statDel",
];

function isValidHex(value: unknown): value is string {
  return typeof value === "string" && /^#([0-9a-fA-F]{3}|[0-9a-fA-F]{6})$/.test(value.trim());
}

function expandHex(hex: string): string {
  const clean = hex.trim().slice(1);
  if (clean.length === 3) {
    return `#${clean[0]}${clean[0]}${clean[1]}${clean[1]}${clean[2]}${clean[2]}`;
  }
  return `#${clean}`;
}

function relativeLuminance(hex: string): number {
  const full = expandHex(hex).slice(1);
  const r = parseInt(full.slice(0, 2), 16) / 255;
  const g = parseInt(full.slice(2, 4), 16) / 255;
  const b = parseInt(full.slice(4, 6), 16) / 255;
  const toLinear = (c: number) => (c <= 0.03928 ? c / 12.92 : Math.pow((c + 0.055) / 1.055, 2.4));
  return 0.2126 * toLinear(r) + 0.7152 * toLinear(g) + 0.0722 * toLinear(b);
}

export function parseCustomTheme(raw?: string): CustomThemeColors {
  if (!raw || !raw.trim()) {
    return { ...DEFAULT_CUSTOM_THEME };
  }
  try {
    const parsed = JSON.parse(raw) as Partial<Record<keyof CustomThemeColors, unknown>>;
    const merged: CustomThemeColors = { ...DEFAULT_CUSTOM_THEME };
    for (const key of COLOR_KEYS) {
      const val = parsed[key];
      if (isValidHex(val)) {
        merged[key] = val.trim();
      }
    }
    return merged;
  } catch {
    return { ...DEFAULT_CUSTOM_THEME };
  }
}

export function systemPrefersDark(): boolean {
  if (typeof window === "undefined" || typeof window.matchMedia !== "function") {
    return true;
  }
  return window.matchMedia("(prefers-color-scheme: dark)").matches;
}

function resolveTheme(themeId: string, customThemeRaw?: string): { colors: CustomThemeColors; colorScheme: "dark" | "light" } {
  if (themeId === "system") {
    themeId = systemPrefersDark() ? "dark" : "light";
  }
  if (themeId === "custom") {
    const colors = parseCustomTheme(customThemeRaw);
    return { colors, colorScheme: relativeLuminance(colors.bgCanvas) > 0.5 ? "light" : "dark" };
  }
  const preset = THEME_PRESETS.find((p) => p.id === themeId) ?? THEME_PRESETS[0];
  return { colors: preset.colors, colorScheme: preset.colorScheme };
}

export function isDarkTheme(themeId: string, customThemeRaw?: string): boolean {
  return resolveTheme(themeId, customThemeRaw).colorScheme === "dark";
}

export function applyThemeToDocument(themeId: string, customThemeRaw?: string): void {
  const root = document.documentElement;
  const { colors, colorScheme } = resolveTheme(themeId, customThemeRaw);

  root.classList.remove("dark", "light");
  root.classList.add(colorScheme);

  root.style.setProperty("--bg-canvas", colors.bgCanvas);
  root.style.setProperty("--bg-surface", colors.bgSurface);
  root.style.setProperty("--bg-elevated", colors.bgElevated);
  root.style.setProperty("--border-default", colors.borderDefault);
  root.style.setProperty("--text-primary", colors.textPrimary);
  root.style.setProperty("--text-muted", colors.textMuted);
  root.style.setProperty("--accent-bar", colors.accentBar);
  root.style.setProperty("--accent-bar-hover", colors.accentBarHover);
  root.style.setProperty("--stat-add", colors.statAdd);
  root.style.setProperty("--stat-del", colors.statDel);

  const scrollbarTrack = colorScheme === "light" ? colors.bgSurface : colors.bgCanvas;
  const scrollbarThumb = colors.borderDefault;
  const scrollbarThumbHover = colorScheme === "light" ? "#afb8c1" : colors.textMuted;
  root.style.setProperty("--scrollbar-track", scrollbarTrack);
  root.style.setProperty("--scrollbar-thumb", scrollbarThumb);
  root.style.setProperty("--scrollbar-thumb-hover", scrollbarThumbHover);
  root.style.setProperty("color-scheme", colorScheme);
}
