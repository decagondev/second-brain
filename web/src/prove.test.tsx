import { act, cleanup, fireEvent, render, screen } from "@testing-library/react";
import axe from "axe-core";
import { afterEach, describe, expect, it } from "vitest";
import { AskRecords, ControlsCard, OperatingCard, SetupCard } from "./Prove";
import type { Fetch } from "./api";

afterEach(cleanup);

async function violations(container: HTMLElement) {
  const r = await axe.run(container, { rules: { "color-contrast": { enabled: false } } });
  return r.violations.map((v) => `${v.id}: ${v.nodes.map((n) => n.html).join(" ")}`);
}

const json = (x: unknown) => new Response(JSON.stringify(x), { status: 200 });

// SB-7101 to SB-7106 in the web UI.
describe("prove it runs", () => {
  it("shows controls and the operating view, with no names", async () => {
    const fetcher: Fetch = async (u) =>
      u.endsWith("/controls")
        ? json({ space: "ops", controls: [{ doc: "d", title: "Close", period: "2026-Q4", status: "missing", frameworks: ["SOC 2 CC6.1"], why: ["no completed run"] }], hidden: 1 })
        : json({ space: "ops", rows: [{ space: "ops", parts: [{ part: "roles filled", count: 1, total: 2, share: 50 }] }] });
    const { container } = render(
      <div>
        <ControlsCard space="ops" fetcher={fetcher} />
        <OperatingCard space="ops" fetcher={fetcher} />
      </div>,
    );
    await act(async () => {});
    expect(screen.getByRole("region", { name: "Controls" }).textContent).toContain("Close · missing · 2026-Q4 · SOC 2 CC6.1");
    expect(screen.getByRole("region", { name: "Controls" }).textContent).toContain("1 control is not shown because you can't open it.");
    expect(screen.getByRole("region", { name: "Is the system running?" }).textContent).toContain("1 of 2");
    expect(await violations(container)).toEqual([]);
  });

  it("asks the records and shows the filter it ran", async () => {
    const calls: string[] = [];
    const fetcher: Fetch = async (u, init) => {
      calls.push(`${init?.method} ${u} ${init?.body}`);
      return json({ filter: "vendors where annual_cost > 10000", columns: ["annual_cost", "owner"], rows: [{ cite: "c", title: "zoom", space: "ops", values: { annual_cost: "12000", owner: "sam@acme.example" } }], hidden: 1, by_code: "Every row is chosen by code." });
    };
    render(<AskRecords fetcher={fetcher} />);
    fireEvent.change(screen.getByLabelText("A question about vendors, risks, dates, roles or metrics"), { target: { value: "vendors over 10k" } });
    await act(async () => {
      fireEvent.click(screen.getByRole("button", { name: "Search the records" }));
    });
    const card = screen.getByRole("region", { name: "Ask the records" });
    expect(card.textContent).toContain("Filter: vendors where annual_cost > 10000");
    expect(card.textContent).toContain("zoom");
    expect(card.textContent).toContain("1 record you can't open is not shown.");
    expect(calls).toContain(`POST /v1/records/ask {"question":"vendors over 10k"}`);
  });

  it("lists what a space lacks and drafts a starter", async () => {
    const calls: string[] = [];
    const fetcher: Fetch = async (u, init) => {
      calls.push(`${init?.method ?? "GET"} ${u}`);
      return u.endsWith("/setup") ? json({ space: "new", parts: [{ part: "plan", has: true }, { part: "roles", has: false }], missing: 1 }) : json({ id: "qs_1", text: "type: role" });
    };
    render(<SetupCard space="new" fetcher={fetcher} />);
    await act(async () => {});
    await act(async () => {
      fireEvent.click(screen.getByRole("button", { name: "Draft roles" }));
    });
    expect(calls).toContain("POST /v1/spaces/new/setup/roles");
    expect(screen.getByRole("status").textContent).toContain("Drafted by the brain");
  });
});
