import { act, cleanup, fireEvent, render, screen } from "@testing-library/react";
import axe from "axe-core";
import { afterEach, describe, expect, it } from "vitest";
import { FrontDoor, HandoverAsk, HiresCard, PromisesCard, RoleReadiness, StandupPost, TeamPart, WhereWorkWaits } from "./Team";
import { MyAgents } from "./Work";
import type { Fetch } from "./api";

afterEach(cleanup);

async function violations(container: HTMLElement) {
  const r = await axe.run(container, { rules: { "color-contrast": { enabled: false } } });
  return r.violations.map((v) => `${v.id}: ${v.nodes.map((n) => n.html).join(" ")}`);
}

const json = (x: unknown, status = 200) => new Response(JSON.stringify(x), { status });

// SB-8401 to SB-8407 in the web UI.
describe("the team on one page", () => {
  it("posts the edited stand-up, and never one with a confidential item", async () => {
    const calls: string[] = [];
    const fetcher: Fetch = async (u, init) => {
      calls.push(`${init?.method ?? "GET"} ${u} ${init?.body ?? ""}`.trim());
      return json({ receipt: "rc_1" });
    };
    const { container } = render(<StandupPost dept="fin" text="# Stand-up" fetcher={fetcher} />);
    expect(await violations(container)).toEqual([]);
    fireEvent.change(screen.getByLabelText("Channel"), { target: { value: "#finance" } });
    await act(async () => {
      fireEvent.click(screen.getByRole("button", { name: "Post the stand-up" }));
    });
    expect(calls).toContain(`POST /v1/spaces/fin/messages {"channel":"#finance","text":"# Stand-up","cites":[]}`);
    expect(screen.getByRole("status").textContent).toBe("Posted to #finance.");
    cleanup();
    render(<StandupPost dept="fin" label="confidential" text="x" fetcher={fetcher} />);
    expect(screen.queryByRole("button", { name: "Post the stand-up" })).toBeNull();
  });

  it("says what a request is promised, and offers the roles to choose from", async () => {
    let n = 0;
    const fetcher: Fetch = async () =>
      json(
        n++ === 0
          ? { choices: [{ space: "fin", role: "controller", category: "Invoices" }, { space: "fin", role: "ap-clerk", category: "Invoices" }], why: "choose" }
          : { sent: { space: "fin", role: "controller", category: "Invoices" }, id: "qs_1", promised_hours: 8, choices: [] },
      );
    const { container } = render(<FrontDoor fetcher={fetcher} />);
    fireEvent.change(screen.getByLabelText("What do you need?"), { target: { value: "Pay INV-9" } });
    await act(async () => {
      fireEvent.click(screen.getByRole("button", { name: "Send request" }));
    });
    await act(async () => {
      fireEvent.click(screen.getByRole("button", { name: "controller in fin" }));
    });
    const text = screen.getAllByRole("status").map((s) => s.textContent).join(" ");
    expect(text).toContain("Sent to controller in fin.");
    expect(text).toContain("within 8 working hours");
    expect(await violations(container)).toEqual([]);
  });

  it("shows promises by role and where work waits, counts only where the reader can't open", async () => {
    const fetcher: Fetch = async (u) =>
      String(u).includes("promises")
        ? json({ lines: [{ role: "treasurer", promised: 10, kept: 9, missed: 1, open: 0 }] })
        : json({
            days: 30,
            method: "by code",
            lines: [{ space: "it", role: "helpdesk", from: "request", items: 4, median_hours: 6, p90_hours: 20, waiting_on_a_person: 2 }],
            steps: [
              { space: "it", step: 2, text: "Issue a laptop", runs: 3, open: 1, median_hours: 10, p90_hours: 30 },
              { space: "legal", step: 1, runs: 2, open: 0, median_hours: 1, p90_hours: 2, counts_only: true },
            ],
          });
    const { container } = render(
      <>
        <PromisesCard space="fin" fetcher={fetcher} />
        <WhereWorkWaits fetcher={fetcher} />
      </>,
    );
    await act(async () => {});
    expect(container.textContent).toContain("9 of 10 kept, 1 missed, 0 open");
    expect(container.textContent).toContain("it, step 2: Issue a laptop");
    expect(container.textContent).toContain("legal, step 1 ");
    expect(container.textContent).not.toContain("@");
    expect(await violations(container)).toEqual([]);
  });

  it("puts the team on the operator's morning as counts", async () => {
    const { container } = render(
      <TeamPart
        team={{
          standups: [{ space: "fin", done: 3, waiting: 2, late: 1, held: 0 }],
          promises: [{ space: "it", role: "helpdesk", near: 1, missed: 1 }],
          waits: [],
          steps: [],
          missing: [{ space: "people", role: "recruiting", total: 4 }],
        }}
      />,
    );
    expect(container.textContent).toContain("fin: 3 done, 2 waiting on a person, 1 past a promise");
    expect(container.textContent).toContain("helpdesk in it: 1 promises missed");
    expect(container.textContent).toContain("recruiting in people: nothing to go on 4 times");
    expect(await violations(container)).toEqual([]);
  });

  it("shows a hire's business case, decides a batch once and starts from the template", async () => {
    const calls: string[] = [];
    const fetcher: Fetch = async (u, init) => {
      calls.push(`${init?.method ?? "GET"} ${u} ${init?.body ?? ""}`.trim());
      if (String(u).endsWith("/hires/template"))
        return json({ space: "sup", template: "support", hires: [{ role: "triage", agent: "job-triage" }, { role: "kb", agent: "job-knowledge-base" }], why: ["tags tickets", "drafts help articles"], unused: ["job-escalations"] });
      if (init?.method === "POST" && String(u).endsWith("/decide")) return json({ batch: "hb_1", hires: [{ id: "hi_1" }], left_out: [{ role: "kb", why: "the knowledge check failed" }] });
      if (init?.method === "POST") return json({ batch: "hb_2", hires: [{ id: "hi_3" }], left_out: [] });
      return json({
        hires: [
          { id: "hi_1", role: "triage", agent: "job-triage", state: "proposed", checks: [{ name: "pack", ok: true }], batch: "hb_1", case: { items_a_month: 30, forecast_cost_usd: 42, forecast_minutes_saved: 600, evidence: ["30 requests in 30 days"] } },
          { id: "hi_2", role: "kb", agent: "job-knowledge-base", state: "proposed", checks: [{ name: "pack", ok: false }], batch: "hb_1" },
        ],
      });
    };
    const { container } = render(<HiresCard space="sup" fetcher={fetcher} />);
    await act(async () => {});
    expect(container.textContent).toContain("Forecast: $42.00 and 600 minutes saved a month");
    await act(async () => {
      fireEvent.click(screen.getByRole("button", { name: "Decide the batch of 2" }));
    });
    expect(calls).toContain("POST /v1/spaces/sup/hires/batch/hb_1/decide");
    expect(screen.getAllByRole("status").map((s) => s.textContent).join(" ")).toContain("Left out kb: the knowledge check failed");
    await act(async () => {
      fireEvent.click(screen.getByRole("button", { name: "Start from the department template" }));
    });
    expect(container.textContent).toContain("No role matched: job-escalations");
    fireEvent.click(screen.getByRole("checkbox", { name: /job-knowledge-base for kb/ }));
    await act(async () => {
      fireEvent.click(screen.getByRole("button", { name: "Propose these together" }));
    });
    expect(calls).toContain(`POST /v1/spaces/sup/hires/batch {"hires":[{"role":"triage","agent":"job-triage"}]}`);
    expect(await violations(container)).toEqual([]);
  });

  it("shows how ready a role is on request", async () => {
    const fetcher: Fetch = async () => json({ duties: 4, duties_covered: 3, procedures: 2, procedures_passed: 2, stale_sources: 1, missing_this_month: 0, evidence: ["Screen candidates: no procedure"] });
    const { container } = render(<RoleReadiness space="people" role="recruiting" title="Recruiting" fetcher={fetcher} />);
    await act(async () => {
      fireEvent.click(screen.getByRole("button", { name: "How ready is Recruiting" }));
    });
    expect(container.textContent).toContain("3 of 4 duties covered");
    expect(await violations(container)).toEqual([]);
  });

  it("picks a delegate from a list, and answers a handover ask", async () => {
    const calls: string[] = [];
    const fetcher: Fetch = async (u, init) => {
      calls.push(`${init?.method ?? "GET"} ${u} ${init?.body ?? ""}`.trim());
      const p = String(u);
      if (p.endsWith("/delegates")) return json({ people: ["ana@acme.example", "lee@acme.example"] });
      if (p === "/v1/me/agents") return json({ roles: [{ space: "fin", role: "controller", agent: "head-finance", working: true, single: true }] });
      if (p.startsWith("/v1/me/handover/")) return json({ answer: "agreed", claims_sent: 3, claims_hidden: 1 });
      if (init?.method === "PUT") return json({ id: "fin/controller" });
      return json({ acts: [], items: [] });
    };
    const { container } = render(<MyAgents fetcher={fetcher} />);
    await act(async () => {});
    await act(async () => {});
    fireEvent.change(screen.getByRole("combobox"), { target: { value: "ana@acme.example" } });
    await act(async () => {
      fireEvent.click(screen.getByRole("button", { name: "Name the delegate" }));
    });
    expect(calls).toContain(`PUT /v1/me/agents/fin/controller/delegate {"email":"ana@acme.example"}`);
    expect(await violations(container)).toEqual([]);
    cleanup();
    render(<HandoverAsk id="qs_9" forEmail="kim@acme.example" role="controller" fetcher={fetcher} />);
    await act(async () => {
      fireEvent.click(screen.getByRole("button", { name: "Agree" }));
    });
    expect(calls).toContain(`POST /v1/me/handover/qs_9 {"yes":true}`);
    expect(screen.getByRole("status").textContent).toBe("Sent to kim@acme.example: 3 claims they can open.");
  });
});
