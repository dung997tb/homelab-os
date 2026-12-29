import { activateLang, readLangPreference, resolveLang } from "./index.ts";

/** Picks the language and loads its texts. Must finish before the app modules are imported. */
export async function bootLang(): Promise<void> {
  const next = resolveLang(readLangPreference(), navigator.languages ?? [navigator.language]);
  if (next === "zh") return;
  try {
    const [texts, serverTexts, { createServerTranslator }] =
      next === "vi"
        ? await Promise.all([
            import("./vi.ts").then((m) => m.VI),
            import("./server-vi.ts").then((m) => m.SERVER_VI),
            import("./server.ts"),
          ])
        : await Promise.all([
            import("./en.ts").then((m) => m.EN),
            import("./server-en.ts").then((m) => m.SERVER_EN),
            import("./server.ts"),
          ]);
    activateLang(next, texts, createServerTranslator(serverTexts));
    document.documentElement.lang = next;
    document.querySelector('link[rel="manifest"]')?.setAttribute("href", `/manifest-${next}.json`);
  } catch (err) {
    // The console must stay usable without its dictionary.
    console.warn(`[i18n] ${next} texts failed to load:`, err);
  }
}
