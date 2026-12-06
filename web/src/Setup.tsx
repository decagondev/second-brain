import { useEffect, useId, useState } from "react";
import type { Fetch } from "./api";
import { call } from "./Steward";
import { msg, t, tn } from "./i18n";
import { openHelp } from "./Help";
import { Empty } from "./Empty";

// Set up in an afternoon (sb-admin(3), Setting up; W94): the console's setup checklist, the
// go-live card, the guided connectors, the announcements and who got going. Every line is read
// from the cell's own records each time; nothing here is ticked by hand.

// Fix is a manual section to open in Help, or a runbook path to read as it is.
function Fix({ fix }: { fix?: string }) {
  if (!fix) return null;
  if (/^sb[\w.-]*\.md(#|$)/.test(fix)) {
    return (
      <button type="button" className="link" onClick={() => openHelp(fix)}>
        {t("How to fix it")}
      </button>
    );
  }
  return <span className="meta">{t("See {where}", { where: fix })}</span>;
}

const stateNames: Record<string, string> = {
  done: msg("Done"),
  todo: msg("To do"),
  failing: msg("Failing"),
};

interface Step {
  id: string;
  title: string;
  state: "done" | "todo" | "failing";
  evidence: string;
  fix?: string;
}

// SetupChecklist is the setup checklist (SB-9501): each step with what the cell read, and the
// manual's section for the next.
export function SetupChecklist({ fetcher }: { fetcher: Fetch }) {
  const [v, setV] = useState<{ steps: Step[]; done: number; live: boolean; next?: string }>();
  const [error, setError] = useState<string>();
  const head = useId();
  useEffect(() => {
    call(fetcher, "GET", "/v1/admin/setup").then(
      (x) => setV({ steps: (x.steps as Step[]) ?? [], done: Number(x.done ?? 0), live: !!x.live, next: x.next as string | undefined }),
      (e: Error) => setError(e.message),
    );
  }, [fetcher]);
  if (v?.live) return null;
  return (
    <section aria-labelledby={head} className="setup card">
      <h2 id={head}>{t("Setting up")}</h2>
      {error && <p className="error" role="alert">{error}</p>}
      {!v && !error && <Empty view="setup" />}
      {v && (
        <>
          <p className="meta">{t("{done} of {all} done", { done: v.done, all: v.steps.length })}</p>
          <ol className="checklist">
            {v.steps.map((s) => (
              <li key={s.id} className={s.state} aria-current={s.id === v.next ? "step" : undefined}>
                <span aria-hidden="true">{s.state === "done" ? "✓" : s.state === "failing" ? "✗" : "○"}</span>{" "}
                <strong>{s.title}</strong> <span className="meta">({t(stateNames[s.state] ?? s.state)})</span>
                <span className="meta"> {s.evidence}</span> {s.state !== "done" && <Fix fix={s.fix} />}
              </li>
            ))}
          </ol>
        </>
      )}
    </section>
  );
}

interface ReadyCheck {
  id: string;
  ok: boolean;
  evidence: string;
  fix?: string;
}

// GoLive is the go or no-go card (SB-9507): every check, and the command that goes live once
// they all pass. Going live is a command, on purpose: sb tenant live.
export function GoLive({ fetcher }: { fetcher: Fetch }) {
  const [v, setV] = useState<{ go: boolean; checks: ReadyCheck[] }>();
  const [error, setError] = useState<string>();
  const head = useId();
  useEffect(() => {
    call(fetcher, "GET", "/v1/admin/ready").then(
      (x) => setV({ go: !!x.go, checks: (x.checks as ReadyCheck[]) ?? [] }),
      (e: Error) => setError(e.message),
    );
  }, [fetcher]);
  const failing = v?.checks.filter((c) => !c.ok).length ?? 0;
  return (
    <section aria-labelledby={head} className="go-live card">
      <h2 id={head}>{t("Ready to go live?")}</h2>
      {error && <p className="error" role="alert">{error}</p>}
      {v && (
        <>
          <p>
            <strong>{v.go ? t("Go: every check passes.") : tn(failing, "No go yet: {n} check fails.", "No go yet: {n} checks fail.")}</strong>
          </p>
          <ul className="checklist">
            {v.checks.map((c) => (
              <li key={c.id} className={c.ok ? "done" : "failing"}>
                <span aria-hidden="true">{c.ok ? "✓" : "✗"}</span> <code>{c.id}</code>{" "}
                <span className="visually-hidden">{c.ok ? t("passes") : t("fails")}</span>
                <span className="meta">{c.evidence}</span> {!c.ok && <Fix fix={c.fix} />}
              </li>
            ))}
          </ul>
          {v.go && <p>{t("Run {command} to go live.", { command: ["sb", "tenant", "live"].join(" ") })}</p>}
        </>
      )}
    </section>
  );
}

interface Guide {
  vendor: string;
  kind: string;
  steps: string[];
  scopes: string[];
  vault: string;
  fields?: string[];
  manual: string;
  runbook?: string;
  checkable: boolean;
}
interface CheckLine {
  check: string;
  ok: boolean;
  warn?: boolean;
  fix?: string;
  what?: string;
}

// ConnectorGuide walks through each source the manifest names (SB-9504): the steps, the
// scopes, where the credential goes (the names of its fields, never a value) and, where the
// source has one, its setup check with the fix for each failure.
export function ConnectorGuide({ fetcher }: { fetcher: Fetch }) {
  const [guides, setGuides] = useState<Guide[]>();
  const [error, setError] = useState<string>();
  const [checks, setChecks] = useState<Record<string, CheckLine[] | string>>({});
  const [busy, setBusy] = useState<string>();
  const head = useId();
  useEffect(() => {
    call(fetcher, "GET", "/v1/admin/connectors/guide").then(
      (x) => setGuides((x.connectors as Guide[]) ?? []),
      (e: Error) => setError(e.message),
    );
  }, [fetcher]);
  async function check(kind: string) {
    setBusy(kind);
    try {
      const x = await call(fetcher, "POST", `/v1/admin/connectors/${encodeURIComponent(kind)}/check`);
      setChecks((c) => ({ ...c, [kind]: (x.checks as CheckLine[]) ?? [] }));
    } catch (e) {
      setChecks((c) => ({ ...c, [kind]: (e as Error).message }));
    } finally {
      setBusy(undefined);
    }
  }
  return (
    <section aria-labelledby={head} className="connector-guide card">
      <h2 id={head}>{t("Connect your sources")}</h2>
      {error && <p className="error" role="alert">{error}</p>}
      {guides && guides.length === 0 && <p>{t("The manifest names no sources yet.")}</p>}
      {guides?.map((g) => {
        const result = checks[g.kind];
        return (
          <article key={g.kind} aria-label={g.vendor}>
            <h3>{g.vendor}</h3>
            <ol>
              {g.steps.map((s) => (
                <li key={s}>{s}</li>
              ))}
            </ol>
            {g.scopes.length > 0 && <p>{t("Scopes: {scopes}", { scopes: g.scopes.join(", ") })}</p>}
            <p>{t("Credential: {vault}", { vault: g.vault })}{g.fields && g.fields.length > 0 ? ` (${g.fields.join(", ")})` : ""}</p>
            <button type="button" className="link" onClick={() => openHelp(g.manual)}>
              {t("Read the manual")}
            </button>{" "}
            {g.checkable && (
              <button type="button" disabled={busy === g.kind} onClick={() => void check(g.kind)} aria-label={t("Check {source}", { source: g.vendor })}>
                {t("Check")}
              </button>
            )}
            {typeof result === "string" && <p className="error" role="alert">{result}</p>}
            {Array.isArray(result) && (
              <ul className="checklist" aria-live="polite">
                {result.map((c) => (
                  <li key={c.check} className={c.ok ? "done" : c.warn ? "warn" : "failing"}>
                    <span aria-hidden="true">{c.ok ? "✓" : c.warn ? "!" : "✗"}</span> <code>{c.check}</code>{" "}
                    <span className="visually-hidden">{c.ok ? t("passes") : c.warn ? t("warns") : t("fails")}</span>
                    {c.what && <span className="meta">{c.what}</span>} {!c.ok && c.fix && <span>{c.fix}</span>}
                  </li>
                ))}
              </ul>
            )}
          </article>
        );
      })}
    </section>
  );
}

// Announcements previews and sends a built-in announcement to a group (SB-9505): Send is
// only offered with the count just read, so a group that grew sends nothing.
export function Announcements({ fetcher }: { fetcher: Fetch }) {
  const [names, setNames] = useState<string[]>();
  const [name, setName] = useState("");
  const [group, setGroup] = useState("");
  const [preview, setPreview] = useState<{ subject: string; text: string; count: number; group: string; name: string }>();
  const [status, setStatus] = useState<string>();
  const head = useId();
  const nameId = useId();
  const groupId = useId();
  useEffect(() => {
    call(fetcher, "GET", "/v1/admin/announcements").then(
      (x) => {
        const n = (x.announcements as string[]) ?? [];
        setNames(n);
        setName(n[0] ?? "");
      },
      (e: Error) => setStatus(e.message),
    );
  }, [fetcher]);
  async function show() {
    setStatus(undefined);
    setPreview(undefined);
    try {
      const x = await call(fetcher, "GET", `/v1/admin/announcements/${encodeURIComponent(name)}?group=${encodeURIComponent(group.trim())}`);
      setPreview({ subject: String(x.subject ?? ""), text: String(x.text ?? ""), count: Number(x.count ?? 0), group: String(x.group ?? group), name });
    } catch (e) {
      setStatus((e as Error).message);
    }
  }
  async function send() {
    if (!preview) return;
    try {
      const x = await call(fetcher, "POST", `/v1/admin/announcements/${encodeURIComponent(preview.name)}/send`, { group: preview.group, confirm: preview.count });
      setStatus(tn(Number(x.sent ?? 0), "Sent to {n} person.", "Sent to {n} people."));
      setPreview(undefined);
    } catch (e) {
      setStatus((e as Error).message);
    }
  }
  if (names && names.length === 0) return null;
  return (
    <section aria-labelledby={head} className="announcements card">
      <h2 id={head}>{t("Announce Second Brain")}</h2>
      {names && (
        <form onSubmit={(e) => (e.preventDefault(), void show())}>
          <label htmlFor={nameId}>{t("Announcement")}</label>
          <select id={nameId} value={name} onChange={(e) => setName(e.target.value)}>
            {names.map((n) => (
              <option key={n} value={n}>
                {n}
              </option>
            ))}
          </select>
          <label htmlFor={groupId}>{t("Group")}</label>
          <input id={groupId} value={group} onChange={(e) => setGroup(e.target.value)} />
          <button type="submit" disabled={!name || !group.trim()}>
            {t("Preview")}
          </button>
        </form>
      )}
      {preview && (
        <article aria-label={t("Preview")}>
          <h3>{preview.subject}</h3>
          <pre className="payload">{preview.text}</pre>
          {preview.count === 0 ? (
            <p>{t("Everyone in {group} has had it.", { group: preview.group })}</p>
          ) : (
            <button type="button" onClick={() => void send()}>
              {tn(preview.count, "Send to {n} person in {group}", "Send to {n} people in {group}", { group: preview.group })}
            </button>
          )}
        </article>
      )}
      {status && <p role="status">{status}</p>}
    </section>
  );
}

interface ActivationRow {
  space: string;
  members: number;
  signed_in: number;
  asked: number;
  opened_cite: number;
  saved: number;
  came_back: number;
  finished_guide: number;
  new_found_nothing: number;
}

const columns: [keyof ActivationRow, string][] = [
  ["members", msg("Members")],
  ["signed_in", msg("Signed in")],
  ["asked", msg("Asked")],
  ["opened_cite", msg("Opened a source")],
  ["saved", msg("Saved")],
  ["came_back", msg("Came back")],
  ["finished_guide", msg("Finished the guide")],
  ["new_found_nothing", msg("Found nothing")],
];

function ActivationTable({ rows, caption }: { rows: ActivationRow[]; caption: string }) {
  return (
    <table>
      <caption>{caption}</caption>
      <thead>
        <tr>
          <th scope="col">{t("Space")}</th>
          {columns.map(([k, name]) => (
            <th key={k} scope="col">
              {t(name)}
            </th>
          ))}
        </tr>
      </thead>
      <tbody>
        {rows.map((r) => (
          <tr key={r.space}>
            <th scope="row">{r.space === "other" ? t("Smaller spaces") : r.space}</th>
            {columns.map(([k]) => (
              <td key={k}>{r[k]}</td>
            ))}
          </tr>
        ))}
      </tbody>
    </table>
  );
}

// Activation is who got going, per space of five or more (SB-9506): counts only, never a name.
export function Activation({ fetcher }: { fetcher: Fetch }) {
  const [v, setV] = useState<{ days: number; min: number; rows: ActivationRow[] }>();
  const [error, setError] = useState<string>();
  const head = useId();
  useEffect(() => {
    call(fetcher, "GET", "/v1/admin/activation").then(
      (x) => setV({ days: Number(x.days ?? 30), min: Number(x.min_members ?? 5), rows: (x.spaces as ActivationRow[]) ?? [] }),
      (e: Error) => setError(e.message),
    );
  }, [fetcher]);
  return (
    <section aria-labelledby={head} className="activation card">
      <h2 id={head}>{t("Who got going")}</h2>
      {error && <p className="error" role="alert">{error}</p>}
      {v && v.rows.length === 0 && <p>{t("No space has {min} members yet, so nothing is counted.", { min: v.min })}</p>}
      {v && v.rows.length > 0 && <ActivationTable rows={v.rows} caption={t("People in the last {days} days", { days: v.days })} />}
    </section>
  );
}

// SpaceActivation is a space's own row, for its stewards (SB-9506).
export function SpaceActivation({ fetcher, space }: { fetcher: Fetch; space: string }) {
  const [row, setRow] = useState<ActivationRow | { min: number }>();
  const head = useId();
  useEffect(() => {
    call(fetcher, "GET", `/v1/spaces/${encodeURIComponent(space)}/activation`).then(
      (x) => setRow(x.too_small ? { min: Number(x.min_members ?? 5) } : (x as unknown as ActivationRow)),
      () => setRow(undefined),
    );
  }, [fetcher, space]);
  if (!row) return null;
  return (
    <section aria-labelledby={head} className="activation card">
      <h2 id={head}>{t("Who got going")}</h2>
      {"min" in row ? (
        <p>{t("Counts appear once the space has {min} members.", { min: row.min })}</p>
      ) : (
        <ActivationTable rows={[{ ...row, space }]} caption={t("People in the last {days} days", { days: 30 })} />
      )}
    </section>
  );
}
