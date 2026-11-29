import { act, cleanup, fireEvent, render, screen } from "@testing-library/react";
import axe from "axe-core";
import { afterEach, describe, expect, it } from "vitest";
import { MyAgents, WorkCard } from "./Work";
import type { Fetch } from "./api";

afterEach(cleanup);

async function violations(container: HTMLElement) {
  const r = await axe.run(container, { rules: { "color-contrast": { enabled: false } } });
  return r.violations.map((v) => `${v.id}: ${v.nodes.map((n) => n.html).join(" ")}`);
}

const json = (x: unknown) => new Response(JSON.stringify(x), { status: 200 });

// SB-7203 to SB-7206 in the web UI.
describe("agents that follow the book", () => {
  it("shows the Work board and counts what can't be opened", async () => {
    const fetcher: Fetch = async () =>
      json({ space: "fin", queued: [], working: [], waiting: [{ id: "wk_1", space: "fin", head: "head-finance", from: "request", title: "Ledger totals", state: "waiting" }], done: [], hidden: 2 });
    const { container } = render(<WorkCard space="fin" fetcher={fetcher} />);
    await act(async () => {});
    const region = screen.getByRole("region", { name: "Work" });
    expect(region.textContent).toContain("Waiting on a person");
    expect(region.textContent).toContain("Ledger totals · head-finance · request");
    expect(region.textContent).toContain("2 items are not shown because you can't open their sources.");
    expect(await violations(container)).toEqual([]);
  });

  it("lets the holder's head work as them, and answers its question", async () => {
    const calls: string[] = [];
    const fetcher: Fetch = async (u, init) => {
      calls.push(`${init?.method} ${u} ${init?.body ?? ""}`);
      if (u === "/v1/me/agents") return json({ roles: [{ space: "fin", role: "controller", agent: "head-finance", working: false, single: true }] });
      if (u === "/v1/me/work") return json({ items: [{ id: "wk_1", space: "fin", head: "head-finance", from: "step", title: "Close", state: "waiting", question: { text: "Step 2 failed its check. How should I go on?", why: "check_failed" } }] });
      return json({});
    };
    const { container } = render(<MyAgents fetcher={fetcher} />);
    await act(async () => {});
    fireEvent.click(screen.getByRole("button", { name: "Let the agent work as me" }));
    fireEvent.change(screen.getByLabelText("Your answer"), { target: { value: "Go on." } });
    fireEvent.click(screen.getByRole("button", { name: "Answer" }));
    await act(async () => {});
    expect(calls).toContain("PUT /v1/me/agents/fin/controller ");
    expect(calls).toContain('POST /v1/me/work/wk_1/answer {"text":"Go on."}');
    expect(screen.getByRole("region", { name: "Your agents" }).textContent).toContain("Step 2 failed its check.");
    expect(await violations(container)).toEqual([]);
  });

  it("shows the head's acts with Do it on a proposed one and Undo on one that ran", async () => {
    const calls: string[] = [];
    const fetcher: Fetch = async (u, init) => {
      calls.push(`${init?.method} ${u} ${init?.body ?? ""}`);
      if (u === "/v1/me/acts")
        return json({ acts: [{ id: "aa_1", head: "head-support", tool: "linear-issue", state: "proposed", payload_sha256: "abc" }, { id: "aa_2", head: "head-support", tool: "note-reply", state: "ran", payload_sha256: "def", receipt: "reply:qs_1", undo_until: "2026-12-07T00:00:00Z" }] });
      if (u === "/v1/me/agents") return json({ roles: [] });
      return json({ items: [] });
    };
    const { container } = render(<MyAgents fetcher={fetcher} />);
    await act(async () => {});
    expect(screen.getByRole("region", { name: "Your agents" }).textContent).toContain("linear-issue · head-support · waiting for your tap");
    fireEvent.click(screen.getByRole("button", { name: "Do it" }));
    fireEvent.click(screen.getByRole("button", { name: "Undo" }));
    await act(async () => {});
    expect(calls).toContain('POST /v1/me/acts/aa_1/do {"payload_sha256":"abc"}');
    expect(calls).toContain("POST /v1/me/acts/aa_2/undo ");
    expect(await violations(container)).toEqual([]);
  });
});
