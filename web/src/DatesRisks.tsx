import { useEffect, useState } from "react";
import type { Fetch } from "./api";
import { call } from "./Steward";
import { msg, t, tn } from "./i18n";

// Dates, risks and reports (SB-6801 to SB-6806): a space's calendar with Mark done, its
// vendors and risks, the person's contract dates to confirm, and the stewards' Draft an
// update for everyone on a published business review.

interface CalItem {
  date: string;
  kind: string;
  title: string;
  doc: string;
  owner?: string;
  auto_renew?: boolean;
  overdue?: boolean;
}

const kinds: Record<string, string> = { obligation: msg("due"), renewal: msg("renews"), notice_by: msg("notice by"), end: msg("ends"), start: msg("starts") };

// The next 90 days (SB-6802).
export function CalendarCard({ space, fetcher = fetch }: { space: string; fetcher?: Fetch }) {
  const [d, setD] = useState<{ items: CalItem[]; hidden: number }>();
  const [status, setStatus] = useState<string>();
  const base = `/v1/spaces/${encodeURIComponent(space)}/calendar`;
  async function load() {
    try {
      const x = await call(fetcher, "GET", base);
      setD(Array.isArray(x.items) ? { items: x.items as CalItem[], hidden: Number(x.hidden ?? 0) } : undefined);
    } catch {
      setD(undefined);
    }
  }
  useEffect(() => {
    void load();
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [base, fetcher]);
  async function done(it: CalItem) {
    try {
      await call(fetcher, "POST", `${base}/done`, { doc: it.doc });
      setStatus(t("Marked {title} done.", { title: it.title }));
      await load();
    } catch {
      setStatus(t("It couldn't be marked done."));
    }
  }
  if (!d || (d.items.length === 0 && d.hidden === 0)) return null;
  return (
    <section aria-label={t("Coming up")} className="start">
      <h2>{t("Coming up")}</h2>
      <ul>
        {d.items.map((it) => (
          <li key={`${it.doc}-${it.kind}-${it.date}`} className={it.overdue ? "overdue" : undefined}>
            {it.date} · {it.title} <span className="meta">· {t(kinds[it.kind] ?? it.kind)}{it.auto_renew && ` · ${t("renews by itself")}`}{it.overdue && ` · ${t("overdue")}`}</span>{" "}
            {it.kind === "obligation" && (
              <button type="button" onClick={() => void done(it)} aria-label={t("Mark {title} done", { title: it.title })}>
                {t("Done")}
              </button>
            )}
          </li>
        ))}
      </ul>
      {d.hidden > 0 && <p className="refused">{tn(d.hidden, "{n} date is not shown because you can't open it.", "{n} dates are not shown because you can't open them.")}</p>}
      <p>
        <a href={`${base}?format=ics`} download>
          {t("Add to my calendar")}
        </a>
      </p>
      {status && <p role="status">{status}</p>}
    </section>
  );
}

interface Vendor {
  cite: string;
  title: string;
  owner?: string;
  annual_cost?: number;
  dates?: { name: string; date: string }[];
  flag?: string;
}

// The vendor register (SB-6803).
export function VendorsCard({ space, fetcher = fetch }: { space: string; fetcher?: Fetch }) {
  const [vs, setVs] = useState<Vendor[]>([]);
  useEffect(() => {
    let live = true;
    call(fetcher, "GET", `/v1/spaces/${encodeURIComponent(space)}/vendors`)
      .then((x) => live && setVs(Array.isArray(x.vendors) ? (x.vendors as Vendor[]) : []))
      .catch(() => undefined);
    return () => {
      live = false;
    };
  }, [space, fetcher]);
  if (vs.length === 0) return null;
  return (
    <section aria-label={t("Vendors")} className="start">
      <h2>{t("Vendors")}</h2>
      <ul>
        {vs.map((v) => (
          <li key={v.cite}>
            {v.title}{" "}
            <span className="meta">
              {v.owner && `· ${v.owner}`}
              {v.annual_cost !== undefined && ` · ${t("{cost} a year", { cost: String(v.annual_cost) })}`}
              {v.dates?.find((d) => d.name === "renewal") && ` · ${t("renews {date}", { date: v.dates.find((d) => d.name === "renewal")!.date })}`}
            </span>
            {v.flag && <span className="meta overdue"> · {t("holds personal data with no contract named")}</span>}
          </li>
        ))}
      </ul>
    </section>
  );
}

interface Risk {
  cite: string;
  title: string;
  space: string;
  score: number;
  owner?: string;
  overdue?: boolean;
}

// The risk register, highest score first (SB-6804).
export function RisksCard({ space, fetcher = fetch }: { space: string; fetcher?: Fetch }) {
  const [d, setD] = useState<{ risks: Risk[]; hidden: number }>();
  useEffect(() => {
    let live = true;
    call(fetcher, "GET", `/v1/spaces/${encodeURIComponent(space)}/risks`)
      .then((x) => live && Array.isArray(x.risks) && setD({ risks: x.risks as Risk[], hidden: Number(x.hidden ?? 0) }))
      .catch(() => undefined);
    return () => {
      live = false;
    };
  }, [space, fetcher]);
  if (!d || (d.risks.length === 0 && d.hidden === 0)) return null;
  return (
    <section aria-label={t("Risks")} className="start">
      <h2>{t("Risks")}</h2>
      <ol>
        {d.risks.map((r) => (
          <li key={r.cite}>
            {r.title}{" "}
            <span className="meta">
              · {t("score {score} of 25", { score: r.score })}
              {r.space !== space && ` · ${r.space}`}
              {r.owner && ` · ${r.owner}`}
              {r.overdue && ` · ${t("review overdue")}`}
            </span>
          </li>
        ))}
      </ol>
      {d.hidden > 0 && <p className="refused">{tn(d.hidden, "{n} risk is not shown because you can't open it.", "{n} risks are not shown because you can't open them.")}</p>}
    </section>
  );
}

interface DatesItem {
  id: string;
  dates?: { title: string; fields: { name: string; date: string; passage?: string }[]; auto_renew?: boolean; confirmed?: string; superseded?: boolean };
}

// A contract's dates to confirm, in the owner's own questions (SB-6801).
export function MyDatesCard({ fetcher = fetch }: { fetcher?: Fetch }) {
  const [items, setItems] = useState<DatesItem[]>([]);
  const [status, setStatus] = useState<string>();
  async function load() {
    try {
      const q = await call(fetcher, "GET", "/v1/spaces/me/questions");
      setItems((Array.isArray(q.items) ? (q.items as DatesItem[]) : []).filter((x) => x.dates && Array.isArray(x.dates.fields) && !x.dates.confirmed && !x.dates.superseded));
    } catch {
      setItems([]);
    }
  }
  useEffect(() => {
    void load();
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [fetcher]);
  async function confirm(it: DatesItem) {
    try {
      await call(fetcher, "POST", `/v1/me/dates/${encodeURIComponent(it.id)}/confirm`, {});
      setStatus(t("Confirmed. Reminders will come before each date."));
      await load();
    } catch {
      setStatus(t("The dates couldn't be confirmed."));
    }
  }
  if (items.length === 0) return status ? <p role="status">{status}</p> : null;
  return (
    <section aria-label={t("Contract dates to confirm")} className="start">
      <h2>{t("Contract dates to confirm")}</h2>
      {items.map((it) => (
        <div key={it.id}>
          <h3>{it.dates!.title}</h3>
          <p className="meta">{t("Read from the contract by the brain, not by a person. Nothing reminds anyone until you confirm.")}</p>
          <ul>
            {it.dates!.fields.map((f) => (
              <li key={f.name}>
                {t(kinds[f.name] ?? f.name)}: {f.date}
                {f.passage && <q className="meta"> {f.passage}</q>}
              </li>
            ))}
          </ul>
          <button type="button" onClick={() => void confirm(it)}>
            {t("Confirm these dates")}
          </button>
        </div>
      ))}
      {status && <p role="status">{status}</p>}
    </section>
  );
}

interface QueueItem {
  id: string;
  question: string;
  reply?: { note?: string };
  thread?: { kind?: string };
}

// Draft an update for everyone from a published business review (SB-6806).
export function UpdateForEveryone({ space, fetcher = fetch }: { space: string; fetcher?: Fetch }) {
  const [reviews, setReviews] = useState<QueueItem[]>([]);
  const [status, setStatus] = useState<string>();
  const base = `/v1/spaces/${encodeURIComponent(space)}/questions`;
  useEffect(() => {
    let live = true;
    call(fetcher, "GET", base)
      .then((q) => live && setReviews((Array.isArray(q.items) ? (q.items as QueueItem[]) : []).filter((x) => x.thread?.kind === "business-review" && x.reply?.note)))
      .catch(() => undefined);
    return () => {
      live = false;
    };
  }, [base, fetcher]);
  async function draft(it: QueueItem) {
    try {
      const r = await call(fetcher, "POST", `${base}/${encodeURIComponent(it.id)}/update`);
      setStatus(tn(Number(r.left_out ?? 0), "Drafted. {n} line was left out because not everyone can open what it came from.", "Drafted. {n} lines were left out because not everyone can open what they came from."));
    } catch {
      setStatus(t("The update couldn't be drafted."));
    }
  }
  if (reviews.length === 0) return null;
  return (
    <section aria-label={t("Business reviews")} className="start">
      <h2>{t("Business reviews")}</h2>
      <ul>
        {reviews.map((it) => (
          <li key={it.id}>
            {it.question}{" "}
            <button type="button" onClick={() => void draft(it)} aria-label={t("Draft an update for everyone from {title}", { title: it.question })}>
              {t("Draft an update for everyone")}
            </button>
          </li>
        ))}
      </ul>
      {status && <p role="status">{status}</p>}
    </section>
  );
}
