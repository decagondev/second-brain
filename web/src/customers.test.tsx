import { act, cleanup, fireEvent, render, screen } from "@testing-library/react";
import axe from "axe-core";
import { afterEach, describe, expect, it } from "vitest";
import { CommitmentsCard, ServedCard } from "./Customers";
import type { Fetch } from "./api";

afterEach(cleanup);

async function violations(container: HTMLElement) {
  const r = await axe.run(container, { rules: { "color-contrast": { enabled: false } } });
  return r.violations.map((v) => `${v.id}: ${v.nodes.map((n) => n.html).join(" ")}`);
}

const json = (x: unknown, status = 200) => new Response(JSON.stringify(x), { status });

// SB-8501 to SB-8503 in the web UI.
describe("keep promises to customers", () => {
  it("confirms a commitment and shows its account, counting what the reader can't open", async () => {
    const calls: string[] = [];
    const fetcher: Fetch = async (u, init) => {
      calls.push(`${init?.method ?? "GET"} ${u} ${init?.body ?? ""}`.trim());
      const p = String(u);
      if (p.startsWith("/v1/accounts/"))
        return json({ name: "Gamma Parts", renewal: "2027-01-15", tickets: [{ cite: "tickets:i2@1", title: "Export broken", age_days: 3 }], tickets_hidden: 1, last_contact: "2026-12-01", commitments: [], nothing_to_go_on: 0 });
      if (init?.method === "POST") return json({ id: "qs_1", state: "confirmed" });
      return json({
        items: [
          { id: "qs_1", account: "crm:companies/c1", account_name: "Gamma Parts", doc: "tickets:i2", sentence: "We'll have the export fixed by 2026-12-12", due: "2026-12-12T17:00:00Z", role: "support-lead", state: "proposed" },
          { id: "qs_2", account: "crm:companies/c2", account_name: "Beta Freight", doc: "mail:m1", due: "2026-12-20T17:00:00Z", role: "support-lead", state: "confirmed", hidden: true },
        ],
      });
    };
    const { container } = render(<CommitmentsCard space="support" fetcher={fetcher} />);
    await act(async () => {});
    expect(container.textContent).toContain("We'll have the export fixed by 2026-12-12");
    expect(container.textContent).toContain("Said in a document you can't open.");
    await act(async () => {
      fireEvent.click(screen.getByRole("button", { name: "Confirm" }));
    });
    expect(calls).toContain(`POST /v1/spaces/support/commitments/qs_1 {"confirm":true}`);
    await act(async () => {
      fireEvent.click(screen.getByRole("button", { name: "The account Gamma Parts" }));
    });
    expect(calls).toContain("GET /v1/accounts/companies/c1?space=support");
    expect(container.textContent).toContain("renews 2027-01-15");
    expect(container.textContent).toContain("2 open tickets");
    expect(container.textContent).toContain("1 ticket you can't open is counted.");
    expect(await violations(container)).toEqual([]);
  });

  it("gives the customer a link and counts how customers are served (SB-8702, SB-8707)", async () => {
    const calls: string[] = [];
    const fetcher: Fetch = async (u, init) => {
      calls.push(`${init?.method ?? "GET"} ${u} ${init?.body ?? ""}`.trim());
      const p = String(u);
      if (p.endsWith("/customers/served")) return json({ answered: 120, nothing_cleared: 6, handed_over: { nothing_cleared: 6, upset: 8 }, sent: 30, held: 3 });
      if (p.endsWith("/customer-links")) return json({ id: "cl_1", path: "/help?k=cl_1.sig", expires: "2026-12-09T12:00:00Z" });
      if (p.startsWith("/v1/accounts/")) return json({ name: "Gamma Parts", tickets: [], tickets_hidden: 0, commitments: [], nothing_to_go_on: 0 });
      return json({ items: [{ id: "qs_1", account: "crm:companies/c1", account_name: "Gamma Parts", doc: "tickets:i2", sentence: "We'll fix it by 2026-12-12", due: "2026-12-12T17:00:00Z", role: "support-lead", state: "proposed" }] });
    };
    const served = render(<ServedCard space="support" fetcher={fetcher} />);
    await act(async () => {});
    expect(served.container.textContent).toContain("120 answered on the help page");
    expect(served.container.textContent).toContain("14 handed to a person");
    expect(served.container.textContent).toContain("30 replies sent by the agent, 3 held for a tap");
    expect(await violations(served.container)).toEqual([]);
    cleanup();
    const { container } = render(<CommitmentsCard space="support" fetcher={fetcher} />);
    await act(async () => {});
    await act(async () => {
      fireEvent.click(screen.getByRole("button", { name: "Confirm and tell the customer" }));
    });
    expect(calls).toContain(`POST /v1/spaces/support/commitments/qs_1 {"confirm":true,"tell":true}`);
    await act(async () => {
      fireEvent.click(screen.getByRole("button", { name: "The account Gamma Parts" }));
    });
    await act(async () => {
      fireEvent.click(screen.getByRole("button", { name: "Give the customer a link" }));
    });
    expect(calls).toContain(`POST /v1/spaces/support/customer-links {"account":"crm:companies/c1"}`);
    expect(container.textContent).toContain("Link for the customer, until 2026-12-09: /help?k=cl_1.sig");
    expect(await violations(container)).toEqual([]);
  });
});
