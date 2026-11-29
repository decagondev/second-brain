import { act, cleanup, fireEvent, render, screen } from "@testing-library/react";
import axe from "axe-core";
import { afterEach, describe, expect, it } from "vitest";
import { DecideCard, HealthCheckCard, MyProposalsCard } from "./Decide";
import type { Fetch } from "./api";

afterEach(cleanup);

async function violations(container: HTMLElement) {
  const r = await axe.run(container, { rules: { "color-contrast": { enabled: false } } });
  return r.violations.map((v) => `${v.id}: ${v.nodes.map((n) => n.html).join(" ")}`);
}

const json = (x: unknown) => new Response(JSON.stringify(x), { status: 200 });

// SB-7001 to SB-7007 in the web UI.
describe("decide and change", () => {
  it("shows who decides, from where, and the space's proposals", async () => {
    const fetcher: Fetch = async (u) =>
      u.endsWith("/decision-rights")
        ? json({ space: "sales", rows: [{ kind: "discounts", name: "Discounts over 20%", decides: "role:sales-lead", consulted: ["role:finance-lead"], space: "hq", inherited: true, holders: ["sam@acme.example"], consent: true }], hidden: 0 })
        : json({ space: "sales", proposals: [{ doc: "docs:p", title: "Move floors", decide_by: "2026-12-04", mode: "consent", inputs: [{ email: "kim@acme.example" }] }], hidden: 0 });
    const { container } = render(<DecideCard space="sales" fetcher={fetcher} />);
    await act(async () => {});
    const card = screen.getByRole("region", { name: "Who decides" });
    expect(card.textContent).toContain("Discounts over 20%");
    expect(card.textContent).toContain("from hq");
    expect(card.textContent).toContain("sam@acme.example");
    expect(card.textContent).toContain("Move floors · decided by 2026-12-04 · by consent · 1 input");
    expect(await violations(container)).toEqual([]);
  });

  it("gives input, objects and says Got it from the person's own questions", async () => {
    const calls: string[] = [];
    const fetcher: Fetch = async (u, init) => {
      calls.push(`${init?.method ?? "GET"} ${u} ${init?.body ?? ""}`);
      if (u === "/v1/spaces/me/questions")
        return json({
          items: [
            { id: "qs_1", question: "Your input on parking", proposal: { doc: "d", title: "parking", decide_by: "2026-12-04", mode: "consent", part: "input" } },
            { id: "qs_2", question: "For you to know: pricing", proposal: { doc: "d2", title: "pricing", decide_by: "", part: "informed" } },
          ],
        });
      return json({});
    };
    render(<MyProposalsCard fetcher={fetcher} />);
    await act(async () => {});
    fireEvent.change(screen.getByLabelText("Your words", { selector: "textarea" }), { target: { value: "We drive in daily" } });
    await act(async () => {
      fireEvent.click(screen.getByRole("button", { name: "Object, with a reason" }));
    });
    await act(async () => {
      fireEvent.click(screen.getByRole("button", { name: "Got it" }));
    });
    expect(calls).toContain(`POST /v1/me/proposals/qs_1/input {"objection":"We drive in daily"}`);
    expect(calls.some((c) => c.startsWith("POST /v1/me/proposals/qs_2/got-it"))).toBe(true);
  });

  it("asks the health check and shows totals only from enough answers", async () => {
    const statements = ["The work is clear", "We can ask each other for help"];
    const few: Fetch = async () => json({ space: "sales", statements, quarter: "2026-Q4", answered: true, rounds: [{ quarter: "2026-Q4", answers: 3, enough: false }] });
    render(<HealthCheckCard space="sales" fetcher={few} />);
    await act(async () => {});
    expect(screen.getByRole("region", { name: "Team health check" }).textContent).toContain("Not enough answers yet: the totals show from 5.");
    cleanup();
    const enough: Fetch = async () =>
      json({ space: "sales", statements, quarter: "2026-Q4", answered: false, rounds: [{ quarter: "2026-Q4", answers: 5, enough: true, counts: [[1, 0, 4], [5, 0, 0]] }] });
    const { container } = render(<HealthCheckCard space="sales" fetcher={enough} />);
    await act(async () => {});
    const card = screen.getByRole("region", { name: "Team health check" });
    expect(card.textContent).toContain("1 green, 0 amber, 4 red");
    expect(screen.getByRole("button", { name: "Send my answers" })).toHaveProperty("disabled", true);
    expect(await violations(container)).toEqual([]);
  });
});
