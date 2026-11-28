import { act, cleanup, fireEvent, render, screen } from "@testing-library/react";
import axe from "axe-core";
import { afterEach, describe, expect, it } from "vitest";
import { CalendarCard, MyDatesCard, RisksCard, UpdateForEveryone, VendorsCard } from "./DatesRisks";
import type { Fetch } from "./api";

afterEach(cleanup);

async function violations(container: HTMLElement) {
  const r = await axe.run(container, { rules: { "color-contrast": { enabled: false } } });
  return r.violations.map((v) => `${v.id}: ${v.nodes.map((n) => n.html).join(" ")}`);
}

const json = (x: unknown) => new Response(JSON.stringify(x), { status: 200 });

// SB-6801 to SB-6806 in the web UI.
describe("dates, risks and reports", () => {
  it("shows the calendar, the vendors and the risks, and marks an obligation done", async () => {
    const calls: string[] = [];
    const fetcher: Fetch = async (u, init) => {
      calls.push(`${init?.method ?? "GET"} ${u} ${init?.body ?? ""}`.trim());
      if (init?.method === "POST") return json({ done: "2026-12-08" });
      if (u.endsWith("/calendar")) return json({ items: [{ date: "2026-12-08", kind: "obligation", title: "VAT return", doc: "docs:vat.md" }, { date: "2027-01-01", kind: "notice_by", title: "Carrier", doc: "docs:c.md", auto_renew: true }], hidden: 1 });
      if (u.endsWith("/vendors")) return json({ vendors: [{ cite: "docs:v@1", title: "Chatly", owner: "sam@acme.example", annual_cost: 1200, flag: "holds personal data with no contract named" }] });
      return json({ risks: [{ cite: "docs:r@1", title: "Flooded yard", space: "ops", score: 16 }], hidden: 0 });
    };
    const { container } = render(
      <>
        <CalendarCard space="ops" fetcher={fetcher} />
        <VendorsCard space="ops" fetcher={fetcher} />
        <RisksCard space="ops" fetcher={fetcher} />
      </>,
    );
    await act(async () => {});
    expect(screen.getByRole("region", { name: "Coming up" }).textContent).toContain("notice by");
    expect(screen.getByRole("region", { name: "Vendors" }).textContent).toContain("holds personal data with no contract named");
    expect(screen.getByRole("region", { name: "Risks" }).textContent).toContain("score 16 of 25");
    expect(await violations(container)).toEqual([]);
    await act(async () => {
      fireEvent.click(screen.getByRole("button", { name: "Mark VAT return done" }));
    });
    expect(calls).toContain(`POST /v1/spaces/ops/calendar/done {"doc":"docs:vat.md"}`);
  });

  it("confirms a contract's dates and drafts an update for everyone", async () => {
    const calls: string[] = [];
    const fetcher: Fetch = async (u, init) => {
      calls.push(`${init?.method ?? "GET"} ${u} ${init?.body ?? ""}`.trim());
      if (init?.method === "POST") return json({ left_out: 2 });
      if (u === "/v1/spaces/me/questions") return json({ items: [{ id: "qs_d", dates: { title: "Carrier", fields: [{ name: "renewal", date: "2027-01-31", passage: "It renews on 2027-01-31." }] } }] });
      return json({ items: [{ id: "qs_r", question: "Business review: hq, 2026-11", thread: { kind: "business-review" }, reply: { note: "notes/hq/reviews/qs_r.md@sha256:x" } }] });
    };
    const { container } = render(
      <>
        <MyDatesCard fetcher={fetcher} />
        <UpdateForEveryone space="hq" fetcher={fetcher} />
      </>,
    );
    await act(async () => {});
    expect(await violations(container)).toEqual([]);
    await act(async () => {
      fireEvent.click(screen.getByRole("button", { name: "Confirm these dates" }));
    });
    expect(calls).toContain(`POST /v1/me/dates/qs_d/confirm {}`);
    await act(async () => {
      fireEvent.click(screen.getByRole("button", { name: "Draft an update for everyone from Business review: hq, 2026-11" }));
    });
    expect(calls).toContain(`POST /v1/spaces/hq/questions/qs_r/update`);
    expect(screen.getAllByRole("status").some((s) => s.textContent === "Drafted. 2 lines were left out because not everyone can open what they came from.")).toBe(true);
  });
});
