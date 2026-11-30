import { act, cleanup, fireEvent, render, screen } from "@testing-library/react";
import axe from "axe-core";
import { afterEach, describe, expect, it } from "vitest";
import { ProceduresCard, RolesCard } from "./WhoDoes";
import type { Fetch } from "./api";

afterEach(cleanup);

async function violations(container: HTMLElement) {
  const r = await axe.run(container, { rules: { "color-contrast": { enabled: false } } });
  return r.violations.map((v) => `${v.id}: ${v.nodes.map((n) => n.html).join(" ")}`);
}

const json = (x: unknown) => new Response(JSON.stringify(x), { status: 200 });

// SB-6701 to SB-6703 in the web UI.
describe("who does what", () => {
  it("shows the chart and sends a question to a role", async () => {
    const calls: string[] = [];
    const fetcher: Fetch = async (u, init) => {
      calls.push(`${init?.method ?? "GET"} ${u} ${init?.body ?? ""}`.trim());
      if (init?.method === "POST") return json({ id: "qs_1" });
      return json({ space: "ops", hidden: 0, vacant: 1, roles: [{ cite: "docs:lead@1", name: "ops-lead", title: "Ops lead", space: "ops", holders: ["kim@acme.example"], under: [{ cite: "docs:pay@1", name: "payroll-owner", title: "Payroll owner", space: "ops", holders: ["sam@acme.example"], responsibilities: ["Run payroll"] }] }, { cite: "docs:s@1", name: "safety", title: "Safety", space: "ops", holders: [], unknown: 1, vacant: true }] });
    };
    const { container } = render(<RolesCard space="ops" fetcher={fetcher} />);
    await act(async () => {});
    const c = screen.getByRole("region", { name: "Who does what" });
    expect(c.textContent).toContain("Payroll owner");
    expect(c.textContent).toContain("1 role has no holder; its work goes to the stewards.");
    expect(screen.getByRole("list", { name: "What Payroll owner is responsible for" }).textContent).toContain("Run payroll");
    expect(await violations(container)).toEqual([]);
    fireEvent.click(screen.getByRole("button", { name: "Ask Payroll owner" }));
    fireEvent.change(screen.getByLabelText("Your question for Payroll owner"), { target: { value: "When is payday?" } });
    await act(async () => {
      fireEvent.click(screen.getByRole("button", { name: "Send" }));
    });
    expect(calls).toContain(`POST /v1/spaces/ops/roles/payroll-owner/questions {"text":"When is payday?"}`);
  });

  it("marks a role's agent as AI and covers a vacant seat", async () => {
    // SB-7505, SB-7506 in the web UI.
    const calls: string[] = [];
    const fetcher: Fetch = async (u, init) => {
      calls.push(`${init?.method ?? "GET"} ${u}`);
      if (init?.method === "PUT") return json({ space: "fin", role: "ap-clerk", covering: true });
      return json({ space: "fin", hidden: 0, vacant: 1, roles: [{ cite: "docs:c@1", name: "controller", title: "Controller", space: "fin", holders: ["kim@acme.example"], agent: { name: "head-finance", mark: "AI", status: "working", stands_in: "kim@acme.example" }, under: [{ cite: "docs:ap@1", name: "ap-clerk", title: "AP clerk", space: "fin", holders: [], vacant: true, agent: { name: "job-accounts-payable", mark: "AI", status: "not_working", does: "matches invoices" } }] }] });
    };
    const { container } = render(<RolesCard space="fin" fetcher={fetcher} />);
    await act(async () => {});
    const head = screen.getByLabelText("The agent for Controller");
    expect(head.textContent).toContain("AI");
    expect(head.textContent).toContain("works as kim@acme.example");
    expect(screen.getByLabelText("The agent for AP clerk").textContent).toContain("not working");
    expect(await violations(container)).toEqual([]);
    await act(async () => {
      fireEvent.click(screen.getByRole("button", { name: "Cover the seat of AP clerk" }));
    });
    expect(calls).toContain("PUT /v1/me/agents/fin/ap-clerk/cover");
    expect(screen.getByRole("status").textContent).toContain("You cover AP clerk for 30 days");
  });

  it("starts a procedure", async () => {
    const calls: string[] = [];
    const fetcher: Fetch = async (u, init) => {
      calls.push(`${init?.method ?? "GET"} ${u} ${init?.body ?? ""}`.trim());
      if (init?.method === "POST") return json({ id: "run_1", steps: [{}, {}, {}] });
      return json({ procedures: [{ doc: "docs:Ops/close.md", title: "Month-end close", schedule: "monthly", steps: 3 }], hidden: 0 });
    };
    const { container } = render(<ProceduresCard space="ops" fetcher={fetcher} />);
    await act(async () => {});
    expect(await violations(container)).toEqual([]);
    await act(async () => {
      fireEvent.click(screen.getByRole("button", { name: "Start Month-end close" }));
    });
    expect(calls).toContain(`POST /v1/spaces/ops/runs {"doc":"docs:Ops/close.md"}`);
    expect(screen.getByRole("status").textContent).toBe("Started Month-end close: 3 steps were given to their owners.");
  });
});
