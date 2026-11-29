import { useEffect, useState } from "react";
import type { Fetch } from "./api";
import { call } from "./Steward";
import { msg, t, tn } from "./i18n";

const kinds: Record<string, string> = { goal: msg("goal"), metric: msg("metric"), project: msg("project") };

// The plan on one page (SB-6903, SB-6904): the space's plan first on its home, the plans
// above it, each target with the goals, metrics and projects that support it, and, for its
// stewards, the goals that support nothing.

interface Supporter {
  kind: string;
  cite?: string;
  title: string;
  space: string;
  status?: string;
}

interface PlanItem {
  name: string;
  text: string;
  metric?: string;
  section: "year" | "quarter";
  under: Supporter[];
  nothing?: boolean;
  metric_on_target?: boolean;
}

export interface PlanView {
  cite: string;
  title: string;
  url?: string;
  space: string;
  owner: string;
  purpose: string;
  values: string[];
  long_range: string;
  items: PlanItem[];
  problems?: string[];
}

interface Plan {
  plan?: PlanView;
  above: PlanView[];
  hidden: number;
  unlinked?: Supporter[];
  older?: string[];
}

function Items({ items, section }: { items: PlanItem[]; section: "year" | "quarter" }) {
  const xs = items.filter((i) => i.section === section);
  if (xs.length === 0) return null;
  return (
    <div>
      <h4>{section === "year" ? t("This year's targets") : t("This quarter's priorities")}</h4>
      <ul>
        {xs.map((i) => (
          <li key={i.name}>
            {i.text}
            {i.metric_on_target === false && <span className="meta"> · {t("Off target")}</span>}
            {i.metric_on_target === true && <span className="meta"> · {t("On target")}</span>}
            {i.nothing ? (
              <span className="meta"> · {t("Nothing supports it yet")}</span>
            ) : (
              <ul aria-label={t("What supports {target}", { target: i.name })}>
                {i.under.map((s) => (
                  <li key={s.kind + s.title + s.space}>
                    {s.title} <span className="meta">· {t(kinds[s.kind] ?? s.kind)}{s.status ? ` · ${s.status}` : ""}</span>
                  </li>
                ))}
              </ul>
            )}
          </li>
        ))}
      </ul>
    </div>
  );
}

function OnePage({ p, heading }: { p: PlanView; heading: string }) {
  return (
    <div>
      <h3>
        {heading}:{" "}
        {p.url ? (
          <a href={p.url} target="_blank" rel="noopener noreferrer">
            {p.title}
          </a>
        ) : (
          p.title
        )}
      </h3>
      {p.purpose && <p>{p.purpose}</p>}
      {p.values.length > 0 && <p className="meta">{t("Values")}: {p.values.join(" · ")}</p>}
      {p.long_range && <p className="meta">{t("Long-range target")}: {p.long_range}</p>}
      <Items items={p.items} section="year" />
      <Items items={p.items} section="quarter" />
      {p.problems && p.problems.length > 0 && <p className="refused">{t("Your plan needs fixing")}: {p.problems.join("; ")}</p>}
    </div>
  );
}

export function PlanCard({ space, fetcher = fetch }: { space: string; fetcher?: Fetch }) {
  const [d, setD] = useState<Plan>();
  useEffect(() => {
    let live = true;
    call(fetcher, "GET", `/v1/spaces/${encodeURIComponent(space)}/plan`)
      .then((x) => live && Array.isArray(x.above) && setD(x as unknown as Plan))
      .catch(() => undefined);
    return () => {
      live = false;
    };
  }, [space, fetcher]);
  if (!d || (!d.plan && d.above.length === 0)) return null;
  return (
    <section aria-label={t("The plan on one page")} className="start">
      <h2>{t("The plan on one page")}</h2>
      {d.plan && <OnePage p={d.plan} heading={t("This space")} />}
      {d.above.map((p) => (
        <OnePage key={p.cite} p={p} heading={t("Above it, {space}", { space: p.space })} />
      ))}
      {d.hidden > 0 && <p className="refused">{tn(d.hidden, "{n} goal or metric naming a target is not shown because you can't open it.", "{n} goals or metrics naming a target are not shown because you can't open them.")}</p>}
      {d.unlinked && d.unlinked.length > 0 && (
        <div>
          <h3>{t("Goals that support nothing in the plan")}</h3>
          <ul>
            {d.unlinked.map((g) => (
              <li key={g.title + g.space}>
                {g.title} <span className="meta">· {g.space}</span>
              </li>
            ))}
          </ul>
        </div>
      )}
    </section>
  );
}
