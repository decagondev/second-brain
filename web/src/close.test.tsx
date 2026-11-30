import { act, cleanup, fireEvent, render, screen } from "@testing-library/react";
import axe from "axe-core";
import { afterEach, describe, expect, it } from "vitest";
import { DutiesCard, RolesCard, StaffingCard } from "./WhoDoes";
import { MyAgents } from "./Work";
import type { Fetch } from "./api";

afterEach(cleanup);

async function violations(container: HTMLElement) {
  const r = await axe.run(container, { rules: { "color-contrast": { enabled: false } } });
  return r.violations.map((v) => `${v.id}: ${v.nodes.map((n) => n.html).join(" ")}`);
}

const json = (x: unknown, status = 200) => new Response(JSON.stringify(x), { status });

// SB-8101 and SB-8107 in the web UI.
describe("closing the loops", () => {
  it("proposes a hire from the chart and from the staffing list", async () => {
    const calls: string[] = [];
    const fetcher: Fetch = async (u, init) => {
      calls.push(`${init?.method ?? "GET"} ${u} ${init?.body ?? ""}`.trim());
      if (init?.method === "POST") return json({ id: "hi_1" });
      if (String(u).endsWith("/staffing")) return json({ space: "fin", lines: [{ space: "fin", role: "payments", procedures_passed: ["pay-run"], minutes_declared: 30, open_items: 6, suggest: "job-accounts-payable" }] });
      return json({ space: "fin", hidden: 0, vacant: 0, roles: [{ cite: "docs:ap@1", name: "ap-clerk", title: "AP clerk", space: "fin", holders: ["ana@acme.example"], agent: { name: "job-accounts-payable", mark: "AI", status: "not_working", hirable: true } }] });
    };
    const { container } = render(
      <>
        <RolesCard space="fin" fetcher={fetcher} />
        <StaffingCard space="fin" fetcher={fetcher} />
      </>,
    );
    await act(async () => {});
    expect(await violations(container)).toEqual([]);
    await act(async () => {
      fireEvent.click(screen.getByRole("button", { name: "Propose the hire of job-accounts-payable for AP clerk" }));
    });
    expect(calls).toContain(`POST /v1/spaces/fin/roles/ap-clerk/hire {"agent":"job-accounts-payable"}`);
    expect(screen.getAllByRole("status")[0]?.textContent).toContain("is proposed");
    const staffing = screen.getByRole("region", { name: "Where an agent would help next" });
    expect(staffing.textContent).toContain("1 procedure passed its gate");
    expect(staffing.textContent).toContain("6 open items");
    await act(async () => {
      fireEvent.click(screen.getByRole("button", { name: "Propose the hire of job-accounts-payable for payments" }));
    });
    expect(calls).toContain(`POST /v1/spaces/fin/roles/payments/hire {"agent":"job-accounts-payable"}`);
  });

  it("shows no staffing list to someone who isn't a steward", async () => {
    const fetcher: Fetch = async () => json({ error: { code: "EPERM" } }, 403);
    const { container } = render(<StaffingCard space="fin" fetcher={fetcher} />);
    await act(async () => {});
    expect(container.textContent).toBe("");
  });

  it("names and clears a delegate, and taps for another holder", async () => {
    const calls: string[] = [];
    let delegate: string | undefined = undefined;
    const fetcher: Fetch = async (u, init) => {
      calls.push(`${init?.method ?? "GET"} ${u} ${init?.body ?? ""}`.trim());
      if (init?.method === "PUT") {
        delegate = (JSON.parse(String(init.body)) as { email: string }).email || undefined;
        return json({});
      }
      if (init?.method === "POST") return json({ state: "ran" });
      if (u === "/v1/me/agents") return json({ roles: [{ space: "fin", role: "ap-clerk", agent: "job-accounts-payable", working: true, single: true, delegate }] });
      if (u === "/v1/me/acts/delegated") return json({ acts: [{ id: "ac_1", tool: "linear-issue", head: "head-finance", space: "fin", payload_sha256: "abc" }] });
      return json({ acts: [], items: [] });
    };
    const { container } = render(<MyAgents fetcher={fetcher} />);
    await act(async () => {});
    expect(await violations(container)).toEqual([]);
    fireEvent.change(screen.getByLabelText("Who taps for you while you're away"), { target: { value: "kim@acme.example" } });
    await act(async () => {
      fireEvent.click(screen.getByRole("button", { name: "Name the delegate" }));
    });
    expect(calls).toContain(`PUT /v1/me/agents/fin/ap-clerk/delegate {"email":"kim@acme.example"}`);
    expect(screen.getByRole("status").textContent).toContain("kim@acme.example taps for you while you're away.");
    await act(async () => {
      fireEvent.click(screen.getByRole("button", { name: "Clear the delegate" }));
    });
    expect(calls).toContain(`PUT /v1/me/agents/fin/ap-clerk/delegate {"email":""}`);
    await act(async () => {
      fireEvent.click(screen.getByRole("button", { name: "Do linear-issue for its holder" }));
    });
    expect(calls).toContain(`POST /v1/me/acts/ac_1/do {"payload_sha256":"abc"}`);
  });

  it("publishes a holder's own duty", async () => {
    const calls: string[] = [];
    const fetcher: Fetch = async (u, init) => {
      calls.push(`${init?.method ?? "GET"} ${u} ${init?.body ?? ""}`.trim());
      if (String(u).endsWith("/note")) return json({ narrower: 0, state: "Ran" });
      if (init?.method === "POST") return json({ id: "qs_duty", state: "answered" });
      return json({ roles: [{ space: "fin", name: "ap-clerk", questions: [], duties: [{ id: "qs_duty", title: "Procedure for ap-clerk: Pay suppliers", text: "1. Pay." }] }] });
    };
    const { container } = render(<DutiesCard fetcher={fetcher} />);
    await act(async () => {});
    expect(await violations(container)).toEqual([]);
    fireEvent.change(screen.getByRole("textbox"), { target: { value: "1. Pay within thirty days." } });
    await act(async () => {
      fireEvent.click(screen.getByRole("button", { name: "Publish the procedure" }));
    });
    expect(calls).toContain(`POST /v1/spaces/fin/questions/qs_duty/reply {"text":"1. Pay within thirty days.","cites":[]}`);
    expect(calls).toContain(`POST /v1/spaces/fin/questions/qs_duty/note {"title":"ap-clerk: Pay suppliers","confirm":0}`);
    expect(screen.getByRole("status").textContent).toContain("Published.");
  });
});
