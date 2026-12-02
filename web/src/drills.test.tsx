import { act, cleanup, fireEvent, render, screen } from "@testing-library/react";
import axe from "axe-core";
import { afterEach, describe, expect, it } from "vitest";
import { CoverCard, DemandCard, DrillsCard } from "./Drills";
import type { Fetch } from "./api";

afterEach(cleanup);

async function violations(container: HTMLElement) {
  const r = await axe.run(container, { rules: { "color-contrast": { enabled: false } } });
  return r.violations.map((v) => `${v.id}: ${v.nodes.map((n) => n.html).join(" ")}`);
}

const json = (x: unknown, status = 200) => new Response(JSON.stringify(x), { status });

// SB-8601 to SB-8606 in the web UI.
describe("drill the company", () => {
  it("runs a drill, keeps a drafted one, and shows cover and demand", async () => {
    const calls: string[] = [];
    const fetcher: Fetch = async (u, init) => {
      calls.push(`${init?.method ?? "GET"} ${u} ${init?.body ?? ""}`.trim());
      const p = String(u);
      if (p.endsWith("/run"))
        return json({
          scenario: { name: "holder-leaves", title: "The holder of ap-clerk leaves", from: "built-in" },
          result: { roles: [{ role: "ap-clerk", cases: 12, done: 0, stuck: 12, held: 0, promises_missed: 0, climbs_to: "controller", without_stuck: 0, without_missed: 0 }], findings: [{ role: "ap-clerk", what: "12 stuck", fix: "name a delegate for ap-clerk" }], method: "by code" },
        });
      if (init?.method === "POST") return json({ name: "handover-qs_1" });
      if (p.endsWith("/cover")) return json({ lines: [{ role: "ap-clerk", holders: 1, delegate: false, agent: false, reports_to: "controller", single: true }] });
      if (p.endsWith("/demand")) return json({ method: "arithmetic", lines: [{ role: "ap-clerk", weekly_mean: 6, month_end_rate: 2, forecast: [6, 12, 6, 6], capacity: 10, over_capacity: true }] });
      return json({ built_in: [{ name: "holder-leaves", title: "The holder of ap-clerk leaves", from: "built-in" }], drafted: [{ name: "handover-qs_1", title: "The holder of controller leaves again", from: "handover:qs_1" }], confirmed: [], runs: [] });
    };
    const { container } = render(
      <>
        <DrillsCard space="fin" fetcher={fetcher} />
        <CoverCard space="fin" fetcher={fetcher} />
        <DemandCard space="fin" fetcher={fetcher} />
      </>,
    );
    await act(async () => {});
    await act(async () => {
      fireEvent.click(screen.getByRole("button", { name: "Run the drill The holder of ap-clerk leaves" }));
    });
    expect(calls).toContain("POST /v1/spaces/fin/drills/holder-leaves/run");
    expect(container.textContent).toContain("12 stuck (0 without the drill)");
    expect(container.textContent).toContain("Proposed: name a delegate for ap-clerk.");
    await act(async () => {
      fireEvent.click(screen.getByRole("button", { name: "Keep the drill The holder of controller leaves again" }));
    });
    expect(calls).toContain(`POST /v1/spaces/fin/drills {"name":"handover-qs_1"}`);
    expect(container.textContent).toContain("One absence stops this role's work.");
    expect(container.textContent).toContain("More work is coming than this role has hands for.");
    expect(container.textContent).not.toContain("@");
    expect(await violations(container)).toEqual([]);
  });
});
