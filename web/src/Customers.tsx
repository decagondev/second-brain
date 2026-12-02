import { useEffect, useState } from "react";
import type { Fetch } from "./api";
import { call } from "./Steward";
import { t, tn } from "./i18n";

// Keep promises to customers (SB-8501 to SB-8507): a space's commitments to customers, to
// confirm, decline or mark kept, and an account at a glance. Nothing here sends anything to
// a customer; a person always does.

const enc = encodeURIComponent;

interface Commitment {
  id: string;
  account: string;
  account_name: string;
  doc: string;
  sentence?: string;
  due: string;
  role: string;
  state: string;
  evidence?: string;
  hidden?: boolean;
}

function stateText(s: string): string {
  switch (s) {
    case "proposed":
      return t("to confirm");
    case "confirmed":
      return t("open");
    case "kept":
      return t("kept");
    case "missed":
      return t("missed");
    default:
      return s;
  }
}

// CommitmentsCard is a space's commitments to customers for its members; a holder of the
// role (or a steward) confirms or declines one, and marks it kept (SB-8501, SB-8502).
export function CommitmentsCard({ space, fetcher = fetch }: { space: string; fetcher?: Fetch }) {
  const [items, setItems] = useState<Commitment[]>([]);
  const [open, setOpen] = useState<string>();
  const [status, setStatus] = useState<string>();
  const [n, setN] = useState(0);
  const base = `/v1/spaces/${enc(space)}/commitments`;
  useEffect(() => {
    let live = true;
    call(fetcher, "GET", base)
      .then((x) => live && setItems(Array.isArray(x.items) ? (x.items as Commitment[]) : []))
      .catch(() => undefined);
    return () => {
      live = false;
    };
  }, [base, fetcher, n]);
  if (items.length === 0) return null;
  async function decide(c: Commitment, body: Record<string, unknown>, done: string) {
    try {
      await call(fetcher, "POST", `${base}/${enc(c.id)}`, body);
      setStatus(done);
      setN((x) => x + 1);
    } catch {
      setStatus(t("Only a holder of {role} or a steward decides it.", { role: c.role }));
    }
  }
  return (
    <section aria-label={t("Commitments to customers")} className="start">
      <h2>{t("Commitments to customers")}</h2>
      <ul>
        {items.map((c) => (
          <li key={c.id}>
            <strong>{c.account_name}</strong>{" "}
            <span className="meta">
              · {t("due {due}", { due: c.due.slice(0, 10) })} · {c.role} · {stateText(c.state)}
              {c.evidence && ` · ${c.evidence}`}
            </span>
            {c.sentence ? <p>“{c.sentence}”</p> : c.hidden && <p className="refused">{t("Said in a document you can't open.")}</p>}
            {c.state === "proposed" && (
              <>
                <button type="button" onClick={() => void decide(c, { confirm: true }, t("Confirmed: it's tracked until it's kept."))}>
                  {t("Confirm")}
                </button>{" "}
                <button type="button" onClick={() => void decide(c, { confirm: true, tell: true }, t("Confirmed: the customer sees it behind their link."))}>
                  {t("Confirm and tell the customer")}
                </button>{" "}
                <button type="button" onClick={() => void decide(c, { confirm: false }, t("Declined: it won't be proposed again."))}>
                  {t("Decline")}
                </button>{" "}
              </>
            )}
            {(c.state === "confirmed" || c.state === "missed") && (
              <button type="button" onClick={() => void decide(c, { kept: true }, t("Marked kept."))}>
                {t("Mark kept")}
              </button>
            )}{" "}
            <button type="button" onClick={() => setOpen(open === c.account ? undefined : c.account)} aria-label={t("The account {name}", { name: c.account_name })}>
              {open === c.account ? t("Hide the account") : t("Show the account")}
            </button>
            {open === c.account && <AccountCard space={space} account={c.account} fetcher={fetcher} />}
          </li>
        ))}
      </ul>
      {status && <p role="status">{status}</p>}
    </section>
  );
}

interface Account {
  name: string;
  renewal?: string;
  tickets: { cite: string; title: string; age_days: number }[];
  tickets_hidden: number;
  last_contact?: string;
  commitments: Commitment[];
  nothing_to_go_on: number;
}

// AccountCard is one account at a glance (SB-8503): cited lines, no score.
export function AccountCard({ space, account, fetcher = fetch }: { space: string; account: string; fetcher?: Fetch }) {
  const [a, setA] = useState<Account>();
  const [failed, setFailed] = useState(false);
  const [link, setLink] = useState<string>();
  // SB-8702: a signed link for the customer, to put in a reply a person sends.
  async function giveLink() {
    try {
      const v = await call(fetcher, "POST", `/v1/spaces/${enc(space)}/customer-links`, { account });
      setLink(t("Link for the customer, until {date}: {path}", { date: String(v.expires).slice(0, 10), path: String(v.path) }));
    } catch {
      setLink(t("No link: this cell has no help page, or you can't open the account."));
    }
  }
  useEffect(() => {
    let live = true;
    call(fetcher, "GET", `/v1/accounts/${account.replace(/^crm:/, "").split("/").map(enc).join("/")}?space=${enc(space)}`)
      .then((x) => live && setA(x as unknown as Account))
      .catch(() => live && setFailed(true));
    return () => {
      live = false;
    };
  }, [space, account, fetcher]);
  if (failed) return <p className="refused">{t("You can't open this account.")}</p>;
  if (!a) return null;
  return (
    <div role="group" aria-label={t("The account {name}", { name: a.name })}>
      <p className="meta">
        {a.renewal && `${t("renews {date}", { date: a.renewal })} · `}
        {a.last_contact && `${t("last contact {date}", { date: a.last_contact })} · `}
        {tn(a.tickets.length + a.tickets_hidden, "{n} open ticket", "{n} open tickets")}
        {a.nothing_to_go_on > 0 && ` · ${tn(a.nothing_to_go_on, "{n} question nothing cleared answered", "{n} questions nothing cleared answered")}`}
      </p>
      <ul>
        {a.tickets.map((x) => (
          <li key={x.cite}>
            {x.title} <span className="meta">· {tn(x.age_days, "{n} day open", "{n} days open")}</span>
          </li>
        ))}
      </ul>
      {a.tickets_hidden > 0 && <p className="refused">{tn(a.tickets_hidden, "{n} ticket you can't open is counted.", "{n} tickets you can't open are counted.")}</p>}
      <button type="button" onClick={() => void giveLink()}>
        {t("Give the customer a link")}
      </button>
      {link && <p role="status">{link}</p>}
    </div>
  );
}

interface Served {
  answered: number;
  nothing_cleared: number;
  handed_over: Record<string, number>;
  sent: number;
  held: number;
}

// ServedCard is how customers are served this month (SB-8707): counts only.
export function ServedCard({ space, fetcher = fetch }: { space: string; fetcher?: Fetch }) {
  const [v, setV] = useState<Served>();
  useEffect(() => {
    let live = true;
    call(fetcher, "GET", `/v1/spaces/${enc(space)}/customers/served`)
      .then((x) => live && typeof x.answered === "number" && setV(x as unknown as Served))
      .catch(() => undefined);
    return () => {
      live = false;
    };
  }, [space, fetcher]);
  if (!v) return null;
  const handed = Object.values(v.handed_over ?? {}).reduce((a, b) => a + b, 0);
  if (v.answered + v.nothing_cleared + handed + v.sent + v.held === 0) return null;
  return (
    <section aria-label={t("How customers are served")} className="start">
      <h2>{t("How customers are served")}</h2>
      <p className="meta">
        {t("{n} answered on the help page", { n: v.answered })} · {t("{n} with nothing cleared", { n: v.nothing_cleared })} · {t("{n} handed to a person", { n: handed })} ·{" "}
        {t("{n} replies sent by the agent, {held} held for a tap", { n: v.sent, held: v.held })}
      </p>
    </section>
  );
}
