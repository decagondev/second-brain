import { useEffect, useId, useState } from "react";
import type { Fetch } from "./api";
import { t } from "./i18n";

// The model settings screen (sb-admin(3), Models; SB-9306): every route's model, where it
// runs, what its provider keeps, its gate, key source and age, price, and each provider's
// health and spend. Check asks the model now; a change is a proposal with the commands an
// operator runs, gated before the cell restarts on it. There is no key field: a key is set
// in the cell's environment, a file or the vault, never in the web.

export interface ModelRow {
  route: string;
  provider: string;
  model: string;
  where: string;
  region?: string;
  data: string;
  gate: string;
  key: string;
  key_days?: number;
  price: string;
}

export interface ProviderRow {
  provider: string;
  calls: number;
  errors: number;
  rate_limited: number;
  p50_ms: number;
  p95_ms: number;
  spent_usd: number;
  cap_usd?: number;
  capped?: boolean;
}

interface View {
  models: ModelRow[];
  routes: { feature: string; tier: string; served: string }[];
  providers: ProviderRow[] | null;
  month: string;
}

async function call<T>(fetcher: Fetch, url: string, init?: RequestInit): Promise<T> {
  const res = await fetcher(url, { credentials: "same-origin", ...init });
  const data = (await res.json().catch(() => null)) as (T & { error?: { message?: string } }) | null;
  if (!res.ok || !data) throw new Error(data?.error?.message ?? t("That didn't work."));
  return data;
}

export function AdminModels({ fetcher = fetch }: { fetcher?: Fetch }) {
  const [view, setView] = useState<View>();
  const [error, setError] = useState<string>();
  const [status, setStatus] = useState<string>();
  const [proposal, setProposal] = useState<{ change: string; commands: string[]; key?: string }>();
  const [route, setRoute] = useState("main");
  const [provider, setProvider] = useState("");
  const [model, setModel] = useState("");
  const ids = { route: useId(), provider: useId(), model: useId() };

  useEffect(() => {
    call<View>(fetcher, "/v1/admin/models")
      .then((v) => {
        if (!Array.isArray(v?.models)) throw new Error(t("The models can't be read right now."));
        setView(v);
        setError(undefined);
      })
      .catch((e: Error) => setError(e.message));
  }, [fetcher]);

  async function check(r: string) {
    setStatus(t("Checking {route}…", { route: r }));
    try {
      const c = await call<{ problems?: string[] }>(fetcher, "/v1/admin/models/check", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ route: r }),
      });
      setStatus(c.problems?.length ? c.problems.join("; ") : t("{route}: no problems found.", { route: r }));
    } catch (e) {
      setStatus((e as Error).message);
    }
  }

  async function propose() {
    try {
      const p = await call<{ change: string; commands: string[]; key?: string }>(fetcher, "/v1/admin/models/proposals", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ route, provider: provider.trim(), model: model.trim() }),
      });
      setProposal(p);
      setStatus(undefined);
    } catch (e) {
      setStatus((e as Error).message);
    }
  }

  return (
    <section aria-label={t("Models")}>
      <h2>{t("Models")}</h2>
      {error ? (
        <p role="alert">{error}</p>
      ) : !view ? null : (
        <>
          <ul>
            {view.models.map((m) => (
              <li key={m.route}>
                <strong>{m.route}</strong> {m.provider} {m.model} · {m.where}
                {m.region ? ` (${m.region})` : ""} · {m.data} · {m.gate} · {m.key}
                {m.key_days ? ` (${m.key_days}d)` : ""} · {m.price}{" "}
                <button type="button" onClick={() => check(m.route)}>
                  {t("Check {route}", { route: m.route })}
                </button>
              </li>
            ))}
          </ul>
          {(view.providers ?? []).length > 0 && (
            <ul aria-label={t("Providers this month")}>
              {(view.providers ?? []).map((p) => (
                <li key={p.provider}>
                  {t("{provider}: {calls} calls, {errors} errors, {limited} rate limits, {p50} to {p95} ms, {spent} dollars this month", {
                    provider: p.provider,
                    calls: String(p.calls),
                    errors: String(p.errors),
                    limited: String(p.rate_limited),
                    p50: String(p.p50_ms),
                    p95: String(p.p95_ms),
                    spent: String(p.spent_usd),
                  })}
                  {p.cap_usd ? ` / ${p.cap_usd}` : ""}
                  {p.capped ? ` · ${t("capped")}` : ""}
                </li>
              ))}
            </ul>
          )}
          <fieldset>
            <legend>{t("Propose another model")}</legend>
            <label htmlFor={ids.route}>{t("Route")}</label>
            <select id={ids.route} value={route} onChange={(e) => setRoute(e.target.value)}>
              {view.models.map((m) => (
                <option key={m.route} value={m.route}>
                  {m.route}
                </option>
              ))}
            </select>
            <label htmlFor={ids.provider}>{t("Provider")}</label>
            <input id={ids.provider} type="text" value={provider} onChange={(e) => setProvider(e.target.value)} />
            <label htmlFor={ids.model}>{t("Model")}</label>
            <input id={ids.model} type="text" value={model} onChange={(e) => setModel(e.target.value)} />
            <button type="button" onClick={propose} disabled={!provider.trim() || !model.trim()}>
              {t("Propose")}
            </button>
          </fieldset>
        </>
      )}
      {status && <p role="status">{status}</p>}
      {proposal && (
        <div aria-label={t("The proposal")}>
          <p>{proposal.change}</p>
          {proposal.key && <p>{proposal.key}</p>}
          <pre className="payload">{proposal.commands.join("\n")}</pre>
        </div>
      )}
    </section>
  );
}
