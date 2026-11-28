import { act, cleanup, fireEvent, render, screen } from "@testing-library/react";
import axe from "axe-core";
import { afterEach, describe, expect, it } from "vitest";
import { Goals } from "./Company";
import { IssuesCard, RaiseIssue, ScorecardCard } from "./RunWeek";
import type { Fetch } from "./api";

afterEach(cleanup);

async function violations(container: HTMLElement) {
  const r = await axe.run(container, { rules: { "color-contrast": { enabled: false } } });
  return r.violations.map((v) => `${v.id}: ${v.nodes.map((n) => n.html).join(" ")}`);
}

const json = (x: unknown) => new Response(JSON.stringify(x), { status: 200 });

// SB-6603 to SB-6605 in the web UI.
describe("run the week", () => {
  it("shows the scorecard, counts what the person can't open, and the owner's problems", async () => {
    const fetcher: Fetch = async () =>
      json({ space: "ops", metrics: [{ cite: "docs:s@1", title: "Shipments", space: "ops", owner: "sam@acme.example", unit: "count", target: 500, points: [{ period: "2026-W49", value: 280 }], latest: 280, green: false, red_twice: true }], hidden: 1, problems: [{ cite: "docs:b@1", title: "Broken", reasons: ["target must be a number"] }] });
    const { container } = render(<ScorecardCard space="ops" fetcher={fetcher} />);
    await act(async () => {});
    const sc = screen.getByRole("region", { name: "Scorecard" });
    expect(sc.textContent).toContain("280 count");
    expect(sc.textContent).toContain("Off target two periods running");
    expect(sc.textContent).toContain("1 metric is not shown because you can't open it or what it is counted from.");
    expect(sc.textContent).toContain("Broken: target must be a number");
    expect(await violations(container)).toEqual([]);
  });

  it("shows a goal's key results", async () => {
    const fetcher: Fetch = async () =>
      json({ quarters: [{ quarter: "2026-Q4", goals: [{ cite: "docs:g@1", title: "Ship more", space: "ops", at_risk: true, key_results: [{ metric: "Shipments", target: 500, latest: 280, met: false }, { metric: "Costs", target: 9, met: false, hidden: true }] }] }], hidden: 0 });
    render(<Goals space="ops" fetcher={fetcher} />);
    await act(async () => {});
    const kr = screen.getByRole("list", { name: "Key results of Ship more" });
    expect(kr.textContent).toContain("Shipments: 280 of 500");
    expect(kr.textContent).toContain("Costs: no value you can see");
  });

  it("raises an issue, and a steward solves one with a decision", async () => {
    const calls: string[] = [];
    const fetcher: Fetch = async (u, init) => {
      calls.push(`${init?.method ?? "GET"} ${u} ${init?.body ?? ""}`.trim());
      if (u.endsWith("/issues") && (init?.method ?? "GET") === "GET") return json({ open: [{ id: "qs_1", text: "The scanner jams", raised: true, proposed: { decision: "docs:t.md" } }], solved: [] });
      return json({ id: "qs_1" });
    };
    const { container } = render(
      <>
        <RaiseIssue space="ops" fetcher={fetcher} />
        <IssuesCard space="ops" fetcher={fetcher} />
      </>,
    );
    await act(async () => {});
    expect(await violations(container)).toEqual([]);
    fireEvent.change(screen.getByLabelText("What's in the way?"), { target: { value: "Dock door sticks" } });
    await act(async () => {
      fireEvent.click(screen.getByRole("button", { name: "Raise issue" }));
    });
    expect(calls).toContain(`POST /v1/spaces/ops/issues {"text":"Dock door sticks"}`);
    await act(async () => {
      fireEvent.click(screen.getByRole("button", { name: "Mark solved" }));
    });
    expect(calls).toContain(`PUT /v1/spaces/ops/issues/qs_1 {"solved":true,"decision":"docs:t.md"}`);
  });
});
