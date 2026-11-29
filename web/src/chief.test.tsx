import { act, cleanup, fireEvent, render, screen } from "@testing-library/react";
import axe from "axe-core";
import { afterEach, describe, expect, it } from "vitest";
import { ChiefReply, ControlRoom, MorningBrief } from "./Chief";
import type { Fetch } from "./api";

afterEach(cleanup);

async function violations(container: HTMLElement) {
  const r = await axe.run(container, { rules: { "color-contrast": { enabled: false } } });
  return r.violations.map((v) => `${v.id}: ${v.nodes.map((n) => n.html).join(" ")}`);
}

const json = (x: unknown) => new Response(JSON.stringify(x), { status: 200 });

// SB-7301 to SB-7306 in the web UI.
describe("one orchestrator", () => {
  it("shows a plan, runs it only on Run, and counts what the operator can't open", async () => {
    const calls: string[] = [];
    let ran = false;
    const plan = {
      plan: { id: "op_1", state: "planned", instruction: "Close November", items: [{ n: 1, space: "finance", objective: "Close November", due: "2026-12-02" }, { n: 2, space: "legal", objective: "Close November", due: "2026-12-02" }] },
      items: [{ n: 1, space: "finance", head: "head-finance", state: "not run" }, { n: 2, space: "legal", head: "head-legal", state: "not run" }],
      cost_usd: 0,
    };
    const fetcher: Fetch = async (u, init) => {
      calls.push(`${init?.method} ${u}`);
      if (u.endsWith("/run")) {
        ran = true;
        return json({ ...plan, plan: { ...plan.plan, state: "running" }, items: [{ n: 1, space: "finance", head: "head-finance", state: "done", result: { text: "Variance: freight accruals", cites: ["c"] } }, { n: 2, space: "legal", head: "head-legal", state: "done", hidden: 2 }] });
      }
      return json(plan);
    };
    const { container } = render(<ChiefReply reply={{ kind: "plan", plan: "op_1", lines: ["A plan of 2 items is ready. Nothing runs until you press Run."] }} fetcher={fetcher} />);
    await act(async () => {});
    expect(ran).toBe(false);
    fireEvent.click(screen.getByRole("button", { name: "Run" }));
    await act(async () => {});
    expect(calls).toContain("POST /v1/orchestrator/plans/op_1/run");
    const region = screen.getByRole("region", { name: "The orchestrator" });
    expect(region.textContent).toContain("Variance: freight accruals");
    expect(region.textContent).toContain("legal finished; you can't open its 2 sources.");
    expect(await violations(container)).toEqual([]);
  });

  it("shows the morning with a one-tap answer, and the control room with Pause", async () => {
    const calls: string[] = [];
    const fetcher: Fetch = async (u, init) => {
      calls.push(`${init?.method} ${u} ${init?.body ?? ""}`);
      if (u === "/v1/orchestrator/brief")
        return json({ done: [{ id: "a", space: "fin", head: "head-finance" }], waiting: [{ id: "wk_2", space: "fin", head: "head-finance", title: "Close", age_days: 2, mine: true, question: { text: "Go on?" } }], blocked: [], past_due: [], hidden: 1 });
      if (u === "/v1/admin/work") return json({ heads: [{ space: "fin", head: "head-finance", states: { done: 3 }, usd: 0.5 }], waiting: [], minutes_saved: { minutes: 90, items: 3, method: "items done and accepted without an edit" } });
      return json({});
    };
    const { container } = render(
      <div>
        <MorningBrief fetcher={fetcher} />
        <ControlRoom fetcher={fetcher} />
      </div>,
    );
    await act(async () => {});
    expect(screen.getByRole("region", { name: "Your morning" }).textContent).toContain("1 done, 1 waiting on a person, 0 blocked by a rule, 0 past due.");
    fireEvent.click(screen.getByRole("button", { name: "Go on" }));
    fireEvent.click(screen.getByRole("button", { name: "Pause" }));
    await act(async () => {});
    expect(calls).toContain('POST /v1/me/work/wk_2/answer {"text":"Go on"}');
    expect(calls).toContain('POST /v1/spaces/fin/agents/head-finance/pause {"reason":"From the control room"}');
    expect(screen.getByRole("region", { name: "The control room" }).textContent).toContain("Minutes saved: 90 over 3 items.");
    expect(await violations(container)).toEqual([]);
  });
});
