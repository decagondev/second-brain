import { Fragment, useEffect, useId, useRef, useState } from "react";
import type { FormEvent, ReactNode } from "react";
import type { AskResponse, Fetch } from "./api";
import { call } from "./Steward";
import { lang, msg, t } from "./i18n";
import { WhatCanIAsk } from "./Learn";

// Help beside every screen (sb-ask(3), Help beside every screen; SB-9405): "?" or the Help
// button opens a side panel with the manual's section for the screen, a search over the
// manual, the shortcuts, What can I ask?, Ask about Second Brain and Restart the guide. The
// manual is the release's own, bundled into the app, so help works offline and matches what
// runs. Operators' pages are shown to operators only.

const loaders = import.meta.glob("../../manual/sb-*.md", { query: "?raw", import: "default" }) as Record<string, () => Promise<string>>;

// The pages written for people who ask and steward (helpdocs.MemberPages); every other page is
// an operator's.
export const memberPages = new Set([
  "sb-ask.3", "sb-citations.7", "sb-spaces.7", "sb-space.5", "sb-space.1", "sb-departments.7",
  "sb-agents.7", "sb-actions.3", "sb-approvals.7", "sb-permissions.7", "sb-errors.7", "sb-tour.7",
]);

const pageOf = (path: string) => path.replace(/^.*\//, "").replace(/\.md$/, "");

// openHelp opens the panel at a manual section, "sb-ask.3.md#getting-started" or
// "sb-ask.3#getting-started", from anywhere in the app.
export function openHelp(where: string): void {
  window.dispatchEvent(new CustomEvent("sb-help", { detail: where }));
}

// slug is a heading's anchor: its {#id}, else its words in lower case joined by dashes, with
// the ticket numbers left out.
export function slug(heading: string): string {
  const id = /\{#([\w-]+)\}\s*$/.exec(heading)?.[1];
  if (id) return id;
  return heading
    .replace(/\((SB|BUG|PT)-[^)]*\)/g, "")
    .toLowerCase()
    .replace(/[^a-z0-9]+/g, "-")
    .replace(/^-+|-+$/g, "");
}

export interface Section {
  page: string;
  id: string;
  title: string;
  text: string;
}

// sections cuts a page into its headed sections; each runs to the next heading of its level
// or higher.
export function sections(page: string, md: string): Section[] {
  const body = md.replace(/^---\n[\s\S]*?\n---\n/, "");
  const lines = body.split("\n");
  const heads: { at: number; level: number; title: string }[] = [];
  let fenced = false;
  lines.forEach((l, i) => {
    if (l.startsWith("```")) fenced = !fenced;
    const m = !fenced && /^(#{1,4})\s+(.*)$/.exec(l);
    if (m) heads.push({ at: i, level: m[1]!.length, title: m[2]!.trim() });
  });
  return heads.map((h, k) => {
    const end = heads.slice(k + 1).find((n) => n.level <= h.level)?.at ?? lines.length;
    return {
      page,
      id: slug(h.title),
      title: h.title.replace(/\s*\{#[\w-]+\}\s*$/, "").replace(/\s*\((SB|BUG|PT)-[^)]*\)/g, "").replace(/`/g, ""),
      text: lines.slice(h.at + 1, end).join("\n").trim(),
    };
  });
}

const cache = new Map<string, Section[]>();
async function load(page: string): Promise<Section[]> {
  const hit = cache.get(page);
  if (hit) return hit;
  const loader = Object.entries(loaders).find(([p]) => pageOf(p) === page)?.[1];
  if (!loader) return [];
  const s = sections(page, await loader());
  cache.set(page, s);
  return s;
}

export function pagesFor(admin: boolean): string[] {
  return Object.keys(loaders).map(pageOf).filter((p) => admin || memberPages.has(p)).sort();
}

function parse(where: string): { page: string; id: string } {
  const [p, id] = where.split("#");
  return { page: (p ?? "").replace(/\.md$/, ""), id: id ?? "" };
}

// The manual's inline marks: **bold**, *italic*, `code` and [text](link) shown as its text.
function inline(s: string): ReactNode[] {
  const out: ReactNode[] = [];
  const re = /\*\*([^*]+)\*\*|\*([^*]+)\*|`([^`]+)`|\[([^\]]+)\]\([^)]*\)/g;
  let last = 0;
  for (const m of s.matchAll(re)) {
    out.push(s.slice(last, m.index));
    const k = String(m.index);
    if (m[1] !== undefined) out.push(<strong key={k}>{m[1]}</strong>);
    else if (m[2] !== undefined) out.push(<em key={k}>{m[2]}</em>);
    else if (m[3] !== undefined) out.push(<code key={k}>{m[3]}</code>);
    else out.push(<Fragment key={k}>{m[4]}</Fragment>);
    last = m.index! + m[0].length;
  }
  out.push(s.slice(last));
  return out;
}

const cells = (row: string) => row.replace(/^\||\|$/g, "").split("|").map((c) => c.trim());

// Markdown is enough of the manual's markdown to read: headings, paragraphs, lists, tables
// and code blocks, as elements (never as HTML).
export function Markdown({ text }: { text: string }) {
  const blocks: ReactNode[] = [];
  const lines = text.split("\n");
  for (let i = 0; i < lines.length; ) {
    const l = lines[i]!;
    if (!l.trim()) {
      i++;
    } else if (l.startsWith("```")) {
      const j = lines.findIndex((x, n) => n > i && x.startsWith("```"));
      const end = j < 0 ? lines.length : j;
      blocks.push(<pre key={i}>{lines.slice(i + 1, end).join("\n")}</pre>);
      i = end + 1;
    } else if (/^#{1,6}\s/.test(l)) {
      blocks.push(<h4 key={i}>{inline(l.replace(/^#+\s*/, "").replace(/\s*\{#[\w-]+\}\s*$/, ""))}</h4>);
      i++;
    } else if (l.startsWith("|")) {
      const rows: string[] = [];
      while (i < lines.length && lines[i]!.startsWith("|")) rows.push(lines[i++]!);
      const body = rows.filter((r) => !/^\|[\s:|-]+\|$/.test(r));
      const [head, ...rest] = body;
      blocks.push(
        <table key={i}>
          <thead>
            <tr>{cells(head ?? "").map((c, k) => <th key={k} scope="col">{inline(c)}</th>)}</tr>
          </thead>
          <tbody>
            {rest.map((r, n) => (
              <tr key={n}>{cells(r).map((c, k) => <td key={k}>{inline(c)}</td>)}</tr>
            ))}
          </tbody>
        </table>,
      );
    } else if (/^\s*([-*]|\d+\.)\s/.test(l)) {
      const items: string[] = [];
      while (i < lines.length && /^\s*([-*]|\d+\.)\s/.test(lines[i]!)) items.push(lines[i++]!.replace(/^\s*([-*]|\d+\.)\s+/, ""));
      blocks.push(<ul key={i}>{items.map((x, n) => <li key={n}>{inline(x)}</li>)}</ul>);
    } else {
      const para: string[] = [];
      while (i < lines.length && lines[i]!.trim() && !/^(```|#|\||\s*([-*]|\d+\.)\s)/.test(lines[i]!)) para.push(lines[i++]!);
      if (para.length === 0) para.push(lines[i++]!);
      blocks.push(<p key={i}>{inline(para.join(" "))}</p>);
    }
  }
  return <div className="manual">{blocks}</div>;
}

// The app's keyboard shortcuts (SB-2403, SB-9405).
const shortcuts: [string, string][] = [
  ["/", msg("Go to the ask box")],
  ["?", msg("Open this help")],
  [msg("Esc"), msg("Close a panel")],
  ["← →", msg("Move between the tabs")],
];

export function Help({ fetcher, section, admin = false, onTry, onRestart }: {
  fetcher: Fetch;
  section: string;
  admin?: boolean;
  onTry?: (q: string, space: string) => void;
  onRestart?: () => void;
}) {
  const [open, setOpen] = useState(false);
  const [at, setAt] = useState(section);
  const [shownSection, setShownSection] = useState<Section | null>();
  const [query, setQuery] = useState("");
  const [found, setFound] = useState<Section[]>([]);
  const [question, setQuestion] = useState("");
  const [answer, setAnswer] = useState<AskResponse>();
  const [busy, setBusy] = useState(false);
  const [status, setStatus] = useState<string>();
  const button = useRef<HTMLButtonElement>(null);
  const panel = useRef<HTMLElement>(null);
  const head = useId();
  const searchId = useId();
  const askId = useId();

  useEffect(() => {
    if (!open) setAt(section);
  }, [section, open]);

  useEffect(() => {
    function show(e: Event) {
      const where = (e as CustomEvent<string>).detail;
      if (typeof where === "string" && where) setAt(where);
      setOpen(true);
    }
    function onKey(e: globalThis.KeyboardEvent) {
      const el = e.target as HTMLElement | null;
      const typing = !!el && (el.isContentEditable || ["INPUT", "TEXTAREA", "SELECT"].includes(el.tagName));
      if (e.key === "?" && !typing && !e.ctrlKey && !e.metaKey && !e.altKey) {
        e.preventDefault();
        setOpen(true);
      } else if (e.key === "Escape" && open) {
        setOpen(false);
        button.current?.focus();
      }
    }
    window.addEventListener("sb-help", show);
    document.addEventListener("keydown", onKey);
    return () => {
      window.removeEventListener("sb-help", show);
      document.removeEventListener("keydown", onKey);
    };
  }, [open]);

  useEffect(() => {
    if (open) panel.current?.focus();
  }, [open]);

  useEffect(() => {
    if (!open) return;
    let live = true;
    const { page, id } = parse(at);
    if (!admin && !memberPages.has(page)) {
      setShownSection(null);
      return;
    }
    load(page).then((all) => live && setShownSection(all.find((s) => s.id === id) ?? all[0] ?? null), () => live && setShownSection(null));
    return () => {
      live = false;
    };
  }, [at, open, admin]);

  useEffect(() => {
    let live = true;
    const words = query.toLowerCase().split(/\s+/).filter((w) => w.length > 1);
    if (words.length === 0) {
      setFound([]);
      return;
    }
    Promise.all(pagesFor(admin).map(load)).then((all) => {
      if (!live) return;
      const hits = all.flat().filter((s) => {
        const hay = (s.title + " " + s.text).toLowerCase();
        return words.every((w) => hay.includes(w));
      });
      hits.sort((a, b) => Number(words.every((w) => b.title.toLowerCase().includes(w))) - Number(words.every((w) => a.title.toLowerCase().includes(w))));
      setFound(hits.slice(0, 8));
    }, () => undefined);
    return () => {
      live = false;
    };
  }, [query, admin]);

  async function askAbout(e: FormEvent) {
    e.preventDefault();
    if (!question.trim()) return;
    setBusy(true);
    setStatus(undefined);
    try {
      setAnswer((await call(fetcher, "POST", "/v1/manual/ask", { question: question.trim(), language: lang() })) as unknown as AskResponse);
    } catch (err) {
      setStatus((err as Error).message);
    } finally {
      setBusy(false);
    }
  }

  async function restart() {
    try {
      await call(fetcher, "PUT", "/v1/me/onboarding", { restart: true });
      setStatus(t("The guide starts again on the Answer tab."));
      onRestart?.();
    } catch (err) {
      setStatus((err as Error).message);
    }
  }

  return (
    <>
      <button type="button" ref={button} className="help-button" aria-expanded={open} onClick={() => setOpen(!open)}>
        {t("Help")}
      </button>
      {open && (
        <aside ref={panel} tabIndex={-1} className="help-panel card" aria-labelledby={head}>
          <h2 id={head}>{t("Help")}</h2>
          <button type="button" className="link help-close" onClick={() => { setOpen(false); button.current?.focus(); }}>
            {t("Close help")}
          </button>
          <section aria-label={t("This screen")}>
            {shownSection ? (
              <>
                <h3>{shownSection.title}</h3>
                <Markdown text={shownSection.text} />
              </>
            ) : shownSection === null ? (
              <p className="meta">{t("This part of the manual is for administrators.")}</p>
            ) : null}
          </section>
          <section>
            <label htmlFor={searchId}>{t("Search the manual")}</label>
            <input id={searchId} type="search" value={query} onChange={(e) => setQuery(e.target.value)} />
            {query.trim().length > 1 && found.length === 0 && <p className="meta">{t("Nothing in the manual matches.")}</p>}
            {found.length > 0 && (
              <ul>
                {found.map((s) => (
                  <li key={s.page + s.id}>
                    <button type="button" className="link" onClick={() => setAt(`${s.page}#${s.id}`)}>
                      {s.title}
                    </button>{" "}
                    <span className="meta">{s.page}</span>
                  </li>
                ))}
              </ul>
            )}
          </section>
          <section aria-label={t("Keyboard shortcuts")}>
            <h3>{t("Keyboard shortcuts")}</h3>
            <dl className="shortcuts">
              {shortcuts.map(([k, what]) => (
                <Fragment key={k}>
                  <dt>
                    <kbd>{t(k)}</kbd>
                  </dt>
                  <dd>{t(what)}</dd>
                </Fragment>
              ))}
            </dl>
          </section>
          <WhatCanIAsk fetcher={fetcher} onTry={onTry && ((q, sp) => { setOpen(false); onTry(q, sp); })} />
          <section aria-label={t("Ask about Second Brain")}>
            <h3>{t("Ask about Second Brain")}</h3>
            <form onSubmit={askAbout}>
              <label htmlFor={askId}>{t("Your question about Second Brain")}</label>
              <textarea id={askId} rows={2} value={question} onChange={(e) => setQuestion(e.target.value)} />
              <button type="submit" disabled={busy || !question.trim()}>
                {t("Ask")}
              </button>
            </form>
            {answer && (
              <div className="answer" aria-live="polite">
                {(answer.answer?.claims ?? []).map((c, i) => (
                  <p key={i}>
                    {c.text}{" "}
                    {c.cites.map((x) => {
                      const page = /^help:([\w.-]+)@/.exec(x.cite)?.[1];
                      return (
                        <button key={x.cite + (x.section ?? "")} type="button" className="chip" onClick={() => page && setAt(`${page}#${slug(x.section ?? "")}`)}>
                          {x.section ? `${page ?? x.cite} › ${x.section}` : (page ?? x.cite)}
                        </button>
                      );
                    })}
                  </p>
                ))}
                {(answer.answer?.claims ?? []).length === 0 && (answer.passages ?? []).map((p) => (
                  <p key={p.cite}>
                    {p.snippet} <span className="meta">{p.title ?? p.cite}</span>
                  </p>
                ))}
              </div>
            )}
          </section>
          <button type="button" onClick={() => void restart()}>
            {t("Restart the guide")}
          </button>{" "}
          <a href="/status">{t("Is it me or the system?")}</a>
          {status && <p role="status">{status}</p>}
        </aside>
      )}
    </>
  );
}
