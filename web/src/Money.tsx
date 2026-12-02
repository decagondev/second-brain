import { useEffect, useState } from "react";
import type { Fetch } from "./api";
import { call } from "./Steward";
import { t } from "./i18n";

// Run the money (SB-8802 to SB-8807): the close, cash ahead, variances and a department's
// spend, each only for a reader of the whole ledger (the cell answers EPERM otherwise, and
// the card shows nothing). Nothing here moves money; a person does, in the ledger.

const enc = encodeURIComponent;

interface Close {
  month: string;
  closed: boolean;
  steps: { pass: boolean }[];
}
interface Cash {
  lowest: number;
  lowest_week: string;
  floor?: number;
  below_floor?: boolean;
}
interface Spend {
  ledger: number;
  ai_staff_usd: number;
}

const money = (n: number) => n.toLocaleString("en", { minimumFractionDigits: 2, maximumFractionDigits: 2 });

export function MoneyCard({ space, fetcher = fetch }: { space: string; fetcher?: Fetch }) {
  const [close, setClose] = useState<Close>();
  const [cash, setCash] = useState<Cash>();
  const [variances, setVariances] = useState<number>();
  const [spend, setSpend] = useState<Spend>();
  useEffect(() => {
    let live = true;
    const base = `/v1/spaces/${enc(space)}`;
    call(fetcher, "GET", `${base}/close`)
      .then((x) => live && Array.isArray(x.steps) && setClose(x as unknown as Close))
      .catch(() => undefined);
    call(fetcher, "GET", `${base}/cash`)
      .then((x) => live && typeof x.lowest === "number" && setCash(x as unknown as Cash))
      .catch(() => undefined);
    call(fetcher, "GET", `${base}/variances`)
      .then((x) => live && Array.isArray(x.variances) && setVariances(x.variances.length))
      .catch(() => undefined);
    call(fetcher, "GET", `${base}/spend`)
      .then((x) => live && typeof x.ledger === "number" && setSpend(x as unknown as Spend))
      .catch(() => undefined);
    return () => {
      live = false;
    };
  }, [space, fetcher]);
  if (!close && !cash && variances === undefined && !spend) return null;
  return (
    <section aria-label={t("The money")} className="start">
      <h2>{t("The money")}</h2>
      <ul>
        {close && (
          <li>
            {t("{month} close: {n} of {total} checks pass", { month: close.month, n: close.steps.filter((s) => s.pass).length, total: close.steps.length })}
          </li>
        )}
        {cash && (
          <li>
            {t("Lowest cash ahead: {amount} in the week of {week}", { amount: money(cash.lowest), week: cash.lowest_week })}
            {cash.below_floor && cash.floor !== undefined && <strong> {t("Under the floor of {floor}.", { floor: money(cash.floor) })}</strong>}
          </li>
        )}
        {variances !== undefined && <li>{t("{n} variances over the threshold", { n: variances })}</li>}
        {spend && <li>{t("This quarter: {amount}, AI staff {ai}", { amount: money(spend.ledger), ai: money(spend.ai_staff_usd) })}</li>}
      </ul>
    </section>
  );
}
