import { act, cleanup, fireEvent, render, screen } from "@testing-library/react";
import axe from "axe-core";
import { afterEach, describe, expect, it } from "vitest";
import { WorkforceCard } from "./Workforce";
import type { Fetch } from "./api";

afterEach(() => {
  cleanup();
  localStorage.clear();
});

const json = (x: unknown, status = 200) => new Response(JSON.stringify(x), { status });

// SB-8903 to SB-8905 in the web UI.
describe("one workforce", () => {
  it("counts seats, flags knowledge on one person, and keeps learning progress in the browser", async () => {
    const calls: string[] = [];
    const fetcher: Fetch = async (u, init) => {
      calls.push(`${init?.method ?? "GET"} ${u}`);
      const p = String(u);
      if (p.endsWith("/workforce"))
        return json({ people: 2, agents: 1, empty: 0, seats: [{ role: "accounts-payable", people: 1, empty: false, people_requested: 2, over_capacity: true }, { role: "controller", people: 1, agent: "head-finance", empty: false }] });
      if (p.endsWith("/knowledge-risk")) return json({ roles: [{ role: "accounts-payable", duties: 2, rests: 2, flag: true }] });
      if (p.endsWith("/learn/finished")) return json({ told: 1 });
      if (p.endsWith("/learn")) return json({ parts: [{ kind: "responsibility", title: "Pay supplier invoices on time" }] });
      return json({});
    };
    const { container } = render(<WorkforceCard space="finance" fetcher={fetcher} />);
    await act(async () => {});
    expect(container.textContent).toContain("2 people, 1 agents, 0 empty seats");
    expect(container.textContent).toContain("2 requested");
    expect(container.textContent).toContain("Knowledge rests on one person in: accounts-payable (2/2)");
    await act(async () => {
      fireEvent.click(screen.getByRole("button", { name: "Learn the role accounts-payable" }));
    });
    expect(container.textContent).toContain("Your progress stays in this browser.");
    await act(async () => {
      fireEvent.click(screen.getByRole("checkbox"));
    });
    expect(localStorage.getItem("sb-learn:finance/accounts-payable")).toContain("Pay supplier invoices on time");
    expect(calls.filter((c) => c.startsWith("POST"))).toEqual([]);
    await act(async () => {
      fireEvent.click(screen.getByRole("button", { name: "Tell my manager I finished" }));
    });
    expect(calls).toContain("POST /v1/spaces/finance/roles/accounts-payable/learn/finished");
    const r = await axe.run(container, { rules: { "color-contrast": { enabled: false } } });
    expect(r.violations).toEqual([]);
  });
});
