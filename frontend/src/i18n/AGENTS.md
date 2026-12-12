# Locale and formatting

- Keep `LocaleProvider.tsx` fixed to `zh-CN` and responsible for `document.documentElement.lang`.
- Use `useLocale()` in components and `staticMessages.ts` outside hooks, including label matching and fallbacks; do not cache a separate bundle.
- Shared numeric/date/collation formatting belongs to `format.ts`.
- Keep entry, Model Target, final target and upstream identity [terms](../../../docs/glossary.md) distinct.
