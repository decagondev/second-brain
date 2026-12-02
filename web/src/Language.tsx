import { useId, useState } from "react";
import type { ReactNode } from "react";
import { lang, langs, setLang, t } from "./i18n";
import type { Lang } from "./i18n";

// The language picker (SB-2301): the manifest's language is the default; a person's choice
// is kept in their browser. Switching re-renders the whole app in the new language.
export function LanguagePicker({ onChange }: { onChange: (l: Lang) => void }) {
  const id = useId();
  return (
    <header className="language">
      <ThemePicker />
      <span className="pick">
        <label htmlFor={id}>{t("Language")}</label>
        <select
          id={id}
          value={lang()}
          onChange={(e) => {
            setLang(e.target.value as Lang, true);
            onChange(e.target.value as Lang);
          }}
        >
          {langs.map((l) => (
            <option key={l.id} value={l.id} lang={l.id}>
              {l.name}
            </option>
          ))}
        </select>
      </span>
    </header>
  );
}

// The theme: the system's light or dark unless the person picks one, kept in their browser
// (data-theme on <html>; styles.css holds both palettes).
export type Theme = "auto" | "light" | "dark";
const themeKey = "sb.theme";
export function initialTheme(): Theme {
  try {
    const own = window.localStorage.getItem(themeKey);
    if (own === "light" || own === "dark") return own;
  } catch {
    // No storage (a private window): follow the system.
  }
  return "auto";
}

export function applyTheme(th: Theme, keep = false): void {
  if (th === "auto") document.documentElement.removeAttribute("data-theme");
  else document.documentElement.setAttribute("data-theme", th);
  if (!keep) return;
  try {
    if (th === "auto") window.localStorage.removeItem(themeKey);
    else window.localStorage.setItem(themeKey, th);
  } catch {
    // The choice holds for this page only.
  }
}

export function ThemePicker() {
  const id = useId();
  const [theme, setTheme] = useState<Theme>(initialTheme);
  return (
    <span className="pick">
      <label htmlFor={id}>{t("Theme")}</label>
      <select
        id={id}
        value={theme}
        onChange={(e) => {
          const th = e.target.value as Theme;
          setTheme(th);
          applyTheme(th, true);
        }}
      >
        <option value="auto">{t("Same as the system")}</option>
        <option value="light">{t("Light")}</option>
        <option value="dark">{t("Dark")}</option>
      </select>
    </span>
  );
}

// Localised renders a screen under the language picker; switching renders it again in
// place, keeping its state (a new element each time, so React doesn't skip it).
export function Localised({ render }: { render: () => ReactNode }) {
  const [, setShown] = useState(lang());
  return (
    <>
      <LanguagePicker onChange={setShown} />
      {render()}
    </>
  );
}
