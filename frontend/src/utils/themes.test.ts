import { describe, expect, it, beforeEach } from "vitest";
import {
  DEFAULT_CUSTOM_THEME,
  THEME_PRESETS,
  applyThemeToDocument,
  isDarkTheme,
  parseCustomTheme,
} from "./themes";

describe("themes", () => {
  beforeEach(() => {
    document.documentElement.className = "";
    document.documentElement.removeAttribute("style");
  });

  describe("parseCustomTheme", () => {
    it("returns default dark theme when raw input is missing or blank", () => {
      expect(parseCustomTheme(undefined)).toEqual(DEFAULT_CUSTOM_THEME);
      expect(parseCustomTheme("")).toEqual(DEFAULT_CUSTOM_THEME);
      expect(parseCustomTheme("   ")).toEqual(DEFAULT_CUSTOM_THEME);
    });

    it("returns default dark theme on invalid JSON", () => {
      expect(parseCustomTheme("{not json")).toEqual(DEFAULT_CUSTOM_THEME);
    });

    it("merges valid hex overrides and ignores invalid values", () => {
      const parsed = parseCustomTheme(
        JSON.stringify({
          bgCanvas: "#112233",
          accentBar: "#abc",
          textPrimary: "not-a-hex",
          statAdd: 12345,
        })
      );

      expect(parsed.bgCanvas).toBe("#112233");
      expect(parsed.accentBar).toBe("#abc");
      expect(parsed.textPrimary).toBe(DEFAULT_CUSTOM_THEME.textPrimary);
      expect(parsed.statAdd).toBe(DEFAULT_CUSTOM_THEME.statAdd);
      expect(parsed.bgSurface).toBe(DEFAULT_CUSTOM_THEME.bgSurface);
    });
  });

  describe("isDarkTheme", () => {
    it("detects light/dark for every preset and custom luminance", () => {
      for (const preset of THEME_PRESETS) {
        expect(isDarkTheme(preset.id)).toBe(preset.colorScheme === "dark");
      }
      expect(isDarkTheme("custom", JSON.stringify({ bgCanvas: "#fafafa" }))).toBe(false);
      expect(isDarkTheme("custom", JSON.stringify({ bgCanvas: "#101010" }))).toBe(true);
      expect(isDarkTheme("unknown")).toBe(true);
      const originalMatchMedia = window.matchMedia;
      window.matchMedia = ((query: string) => ({ matches: false, media: query })) as typeof window.matchMedia;
      expect(isDarkTheme("system")).toBe(false);
      applyThemeToDocument("system");
      expect(document.documentElement.classList.contains("light")).toBe(true);
      window.matchMedia = ((query: string) => ({ matches: true, media: query })) as typeof window.matchMedia;
      expect(isDarkTheme("system")).toBe(true);
      window.matchMedia = originalMatchMedia;
    });
  });

  describe("applyThemeToDocument", () => {
    it("applies dark preset CSS variables and classList", () => {
      const dark = THEME_PRESETS.find((p) => p.id === "dark")!;
      applyThemeToDocument("dark");

      const root = document.documentElement;
      expect(root.classList.contains("dark")).toBe(true);
      expect(root.classList.contains("light")).toBe(false);
      expect(root.style.getPropertyValue("--bg-canvas")).toBe(dark.colors.bgCanvas);
      expect(root.style.getPropertyValue("--bg-surface")).toBe(dark.colors.bgSurface);
      expect(root.style.getPropertyValue("--accent-bar")).toBe(dark.colors.accentBar);
      expect(root.style.getPropertyValue("color-scheme")).toBe("dark");
    });

    it("applies light preset CSS variables and classList", () => {
      const light = THEME_PRESETS.find((p) => p.id === "light")!;
      applyThemeToDocument("light");

      const root = document.documentElement;
      expect(root.classList.contains("light")).toBe(true);
      expect(root.classList.contains("dark")).toBe(false);
      expect(root.style.getPropertyValue("--bg-canvas")).toBe(light.colors.bgCanvas);
      expect(root.style.getPropertyValue("--text-primary")).toBe(light.colors.textPrimary);
      expect(root.style.getPropertyValue("color-scheme")).toBe("light");
    });

    it("applies nord preset CSS variables", () => {
      const nord = THEME_PRESETS.find((p) => p.id === "nord")!;
      applyThemeToDocument("nord");

      const root = document.documentElement;
      expect(root.classList.contains("dark")).toBe(true);
      expect(root.style.getPropertyValue("--bg-canvas")).toBe(nord.colors.bgCanvas);
      expect(root.style.getPropertyValue("--accent-bar")).toBe(nord.colors.accentBar);
    });

    it("applies custom theme and computes light/dark color scheme from bgCanvas luminance", () => {
      applyThemeToDocument(
        "custom",
        JSON.stringify({
          bgCanvas: "#fafafa",
          bgSurface: "#f0f0f0",
          accentBar: "#ff0088",
        })
      );

      const root = document.documentElement;
      expect(root.classList.contains("light")).toBe(true);
      expect(root.style.getPropertyValue("--bg-canvas")).toBe("#fafafa");
      expect(root.style.getPropertyValue("--bg-surface")).toBe("#f0f0f0");
      expect(root.style.getPropertyValue("--accent-bar")).toBe("#ff0088");
      expect(root.style.getPropertyValue("color-scheme")).toBe("light");
    });
  });
});
