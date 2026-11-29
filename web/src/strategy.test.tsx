import { act, cleanup, render, screen } from "@testing-library/react";
import axe from "axe-core";
import { afterEach, describe, expect, it } from "vitest";
import { ScorecardCard } from "./RunWeek";
import { PlanCard } from "./Strategy";
import type { Fetch } from "./api";

afterEach(cleanup);

async function violations(container: HTMLElement) {
  const r = await axe.run(container, { rules: { "color-contrast": { enabled: false } } });
  return r.violations.map((v) => `${v.id}: ${v.nodes.map((n) => n.html).join(" ")}`);
}

const json = (x: unknown) => new Response(JSON.stringify(x), { status: 200 });

// SB-6903 to SB-6906 in the web UI.
describe("strategy you can trace", () => {
  it("shows the plan, the plan above it, what supports each target and the goals that support nothing", async () => {
    const plan = (space: string, title: string) => ({
      cite: `docs:${space}@1`,
      title,
      space,
      owner: "sam@acme.example",
      purpose: "Ship on time.",
      values: ["Safety first"],
      long_range: "Two docks by 2028.",
      items: [
        { name: "On time", text: "On time: 98% of parcels", section: "year", under: [], nothing: true },
        { name: "Second dock", text: "Second dock open", section: "quarter", under: [{ kind: "goal", title: "Open the second dock", space: "ops", status: "on track" }] },
      ],
    });
    const fetcher: Fetch = async () => json({ space: "ops", plan: plan("ops", "Ops plan"), above: [plan("hq", "Acme plan")], hidden: 2, unlinked: [{ kind: "goal", title: "Repaint the lobby", space: "ops" }] });
    const { container } = render(<PlanCard space="ops" fetcher={fetcher} />);
    await act(async () => {});
    const card = screen.getByRole("region", { name: "The plan on one page" });
    expect(card.textContent).toContain("This space: Ops plan");
    expect(card.textContent).toContain("Above it, hq: Acme plan");
    expect(card.textContent).toContain("Nothing supports it yet");
    expect(screen.getAllByRole("list", { name: "What supports Second dock" })[0]!.textContent).toContain("Open the second dock");
    expect(card.textContent).toContain("2 goals or metrics naming a target are not shown because you can't open them.");
    expect(card.textContent).toContain("Repaint the lobby");
    expect(await violations(container)).toEqual([]);
  });

  it("shows a metric's drivers, pace and usual range with the method, and the week's events as context", async () => {
    const fetcher: Fetch = async () =>
      json({
        space: "ops",
        metrics: [
          {
            cite: "docs:r@1", title: "revenue", space: "ops", owner: "sam@acme.example", unit: "currency", target: 1000,
            points: [{ period: "2026-W46", value: 1000 }, { period: "2026-W47", value: 720 }], latest: 720, green: false,
            formula: "customers * price", drivers: [{ name: "customers", from: 100, to: 80, share: 0.71 }], pace: 600, off_pace: true, usual: [950, 1010], out_of_range: true,
          },
        ],
        hidden: 0,
        problems: [],
        that_week: { note: "Happened at the same time; not shown to cause it.", items: [{ title: "dock", cite: "docs:d@1" }], hidden: 1 },
        methods: { drivers: "Each driver's share …", pace: "A straight line …", usual: "The middle 80% …" },
      });
    render(<ScorecardCard space="ops" fetcher={fetcher} />);
    await act(async () => {});
    const sc = screen.getByRole("region", { name: "Scorecard" });
    expect(sc.textContent).toContain("Moved most by customers (71%)");
    expect(sc.textContent).toContain("On pace for 600 by the quarter's end");
    expect(sc.textContent).toContain("Outside its usual range of 950 to 1010");
    expect(screen.getByText("Moved most by customers (71%)").getAttribute("title")).toBe("Each driver's share …");
    expect(sc.textContent).toContain("Happened at the same time; not shown to cause it.");
    expect(sc.textContent).toContain("and 1 you can't open");
  });
});
