let currentLanguage = "en";

const INTL_LOCALES: Record<string, string> = {
  en: "en-US",
  ru: "ru-RU",
  es: "es-ES",
  zh: "zh-CN",
};

export function setLocaleLanguage(language: string | undefined): void {
  currentLanguage = language && language in INTL_LOCALES ? language : "en";
}

export function intlLocale(): string {
  return INTL_LOCALES[currentLanguage] ?? INTL_LOCALES.en;
}
