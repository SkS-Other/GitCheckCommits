import { useEffect, useReducer } from "react";
import { createInstance } from "i18next";
import { useAppStore } from "../store/useAppStore";
import { setLocaleLanguage } from "../utils/locale";
import en, { type TranslationKey } from "./locales/en";

export type { TranslationKey };
export type Language = "en" | "ru" | "es" | "zh";

export const LANGUAGE_OPTIONS: { code: Language; label: string }[] = [
  { code: "en", label: "English" },
  { code: "ru", label: "Русский" },
  { code: "es", label: "Español" },
  { code: "zh", label: "中文" },
];

const i18n = createInstance();
void i18n.init({
  lng: "en",
  fallbackLng: "en",
  initAsync: false,
  resources: { en: { translation: en } },
  interpolation: { escapeValue: false },
});

const loaded = new Set<Language>(["en"]);
const loading = new Map<Language, Promise<void>>();

const loaders: Record<Exclude<Language, "en">, () => Promise<{ default: Record<TranslationKey, string> }>> = {
  ru: () => import("./locales/ru"),
  es: () => import("./locales/es"),
  zh: () => import("./locales/zh"),
};

if (import.meta.env.MODE === "test") {
  const mods = import.meta.glob<{ default: Record<TranslationKey, string> }>("./locales/*.ts", { eager: true });
  for (const [path, mod] of Object.entries(mods)) {
    const code = path.split("/").pop()?.replace(".ts", "") as Language | undefined;
    if (code && code !== "en") {
      i18n.addResourceBundle(code, "translation", mod.default, true, true);
      loaded.add(code);
    }
  }
}

function normalizeLanguage(lang: string | undefined): Language {
  return lang === "ru" || lang === "es" || lang === "zh" ? lang : "en";
}

export function ensureLanguage(lang: string | undefined): Promise<Language> {
  const code = normalizeLanguage(lang);
  if (loaded.has(code)) return Promise.resolve(code);
  const pending = loading.get(code);
  if (pending) return pending.then(() => code);
  const load = loaders[code as Exclude<Language, "en">]()
    .then((mod) => {
      i18n.addResourceBundle(code, "translation", mod.default, true, true);
      loaded.add(code);
      loading.delete(code);
    })
    .catch(() => {
      loading.delete(code);
    });
  loading.set(code, load);
  return load.then(() => code);
}

export function translate(lang: string | undefined, key: TranslationKey): string {
  const code = normalizeLanguage(lang);
  const result = i18n.t(key, { lng: code, defaultValue: en[key] });
  return typeof result === "string" && result.length > 0 ? result : en[key];
}

function useLanguageReady(lang: string | undefined) {
  const code = normalizeLanguage(lang);
  const [, force] = useReducer((n: number) => n + 1, 0);
  useEffect(() => {
    if (loaded.has(code)) return;
    let active = true;
    void ensureLanguage(code).then(() => {
      if (active) force();
    });
    return () => {
      active = false;
    };
  }, [code]);
}

export function useT() {
  const lang = useAppStore((s) => s.settings.language);
  useLanguageReady(lang);
  setLocaleLanguage(lang);
  return (key: TranslationKey) => translate(lang, key);
}

export function formatPlural(lang: string | undefined, template: string, count: number): string {
  const locale = normalizeLanguage(lang);
  const intlLocale = locale === "zh" ? "zh-CN" : locale === "ru" ? "ru-RU" : locale === "es" ? "es-ES" : "en-US";
  const rule = new Intl.PluralRules(intlLocale).select(count);
  const countText = new Intl.NumberFormat(intlLocale).format(count);
  const marker = "{count, plural,";
  let result = "";
  let index = 0;
  while (index < template.length) {
    const start = template.indexOf(marker, index);
    if (start === -1) {
      result += template.slice(index).replace(/#/g, countText);
      break;
    }
    result += template.slice(index, start).replace(/#/g, countText);
    let pos = start + marker.length;
    const forms: Record<string, string> = {};
    while (pos < template.length) {
      while (pos < template.length && /[\s,]/.test(template[pos])) pos++;
      if (template[pos] === "}") {
        pos++;
        break;
      }
      const selectorStart = pos;
      while (pos < template.length && /[a-zA-Z]/.test(template[pos])) pos++;
      const selector = template.slice(selectorStart, pos);
      while (pos < template.length && /\s/.test(template[pos])) pos++;
      if (template[pos] !== "{") break;
      pos++;
      let depth = 1;
      const contentStart = pos;
      while (pos < template.length && depth > 0) {
        if (template[pos] === "{") depth++;
        else if (template[pos] === "}") depth--;
        if (depth > 0) pos++;
      }
      forms[selector] = template.slice(contentStart, pos);
      pos++;
    }
    result += (forms[rule] ?? forms.other ?? "").replace(/#/g, countText);
    index = pos;
  }
  return result;
}

export function usePlural() {
  const lang = useAppStore((s) => s.settings.language);
  useLanguageReady(lang);
  return (key: TranslationKey, count: number) => formatPlural(lang, translate(lang, key), count);
}
