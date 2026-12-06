import { act, cleanup, fireEvent, render, screen } from "@testing-library/react";
import axe from "axe-core";
import { afterEach, describe, expect, it } from "vitest";
import type { Fetch } from "./api";
import { Activation, Announcements, ConnectorGuide, GoLive, SetupChecklist, SpaceActivation } from "./Setup";
import { StatusPage } from "./Status";

// Set up in an afternoon (sb-admin(3), Setting up; SB-9501, SB-9504 to SB-9507) and the status
// page (sb-ask(3), Is it me or the system?; SB-9605).
afterEach(cleanup);

async function violations(el: Element): Promise<string[]> {
  const r = await axe.run(el, { rules: { "color-contrast": { enabled: false } } });
  return r.violations.map((v) => `${v.id}: ${v.nodes.map((n) => n.html).join(" ")}`);
}

function server(routes: Record<string, unknown>) {
  const calls: { method: string; url: string; body?: unknown }[] = [];
  const fetcher: Fetch = async (url, init) => {
    const method = init?.method ?? "GET";
    calls.push({ method, url, body: init?.body ? JSON.parse(String(init.body)) : undefined });
    const v = routes[`${method} ${url}`];
    if (v === undefined) return new Response(JSON.stringify({ error: { code: "ENOTSUP", message: "Not here.", trace: "tr_x", remedy: "" } }), { status: 501 });
    return new Response(JSON.stringify(v));
  };
  return { fetcher, calls };
}

describe("the setup checklist and go-live card (SB-9501, SB-9507)", () => {
  it("shows each step with its evidence and fix, and the go-live checks", async () => {
    const s = server({
      "GET /v1/admin/setup": {
        steps: [
          { id: "model", title: "A model that passed the gate", state: "done", evidence: "1 model gated" },
          { id: "connectors", title: "Connect gdrive", state: "failing", evidence: "the last sync failed: auth", fix: "docs/runbooks/connectors.md#auth" },
          { id: "pilot", title: "Add the pilot group", state: "todo", evidence: "no pilot_group in the manifest", fix: "sb-onboarding.7.md#days-1-14-pilot" },
        ],
        done: 1,
        live: false,
        next: "connectors",
      },
      "GET /v1/admin/ready": { go: false, checks: [{ id: "verify", ok: true, evidence: "passed today" }, { id: "drill", ok: false, evidence: "no drill in 30 days", fix: "sb-admin.3.md#staying-up" }], blockers: ["drill"] },
    });
    const { container } = render(
      <>
        <SetupChecklist fetcher={s.fetcher} />
        <GoLive fetcher={s.fetcher} />
      </>,
    );
    await act(async () => {});
    expect(screen.getByText("1 of 3 done")).toBeTruthy();
    expect(screen.getByText("Connect gdrive").closest("li")?.getAttribute("aria-current")).toBe("step");
    expect(screen.getByText("See docs/runbooks/connectors.md#auth")).toBeTruthy();
    expect(screen.getByText("No go yet: 1 check fails.")).toBeTruthy();
    const opened: string[] = [];
    const listen = (e: Event) => opened.push((e as CustomEvent<string>).detail);
    window.addEventListener("sb-help", listen);
    fireEvent.click(screen.getAllByRole("button", { name: "How to fix it" })[1]!);
    window.removeEventListener("sb-help", listen);
    expect(opened).toEqual(["sb-admin.3.md#staying-up"]);
    expect(await violations(container)).toEqual([]);
  });

  it("is gone once the cell is live", async () => {
    const s = server({ "GET /v1/admin/setup": { steps: [], done: 0, live: true } });
    const { container } = render(<SetupChecklist fetcher={s.fetcher} />);
    await act(async () => {});
    expect(container.textContent).toBe("");
  });
});

describe("the guided connectors (SB-9504)", () => {
  it("shows the steps and field names, and runs a source's check with its fixes", async () => {
    const s = server({
      "GET /v1/admin/connectors/guide": {
        connectors: [
          { vendor: "Box", kind: "box", steps: ["Create a Box app", "Grant it read access"], scopes: ["root_readonly"], vault: "vault://acme-logistics/box", fields: ["client_id", "client_secret"], manual: "sb-connector.3.md", checkable: true },
          { vendor: "Slack", kind: "slack", steps: ["Install the app"], scopes: [], vault: "vault://acme-logistics/slack", manual: "sb-connector.3.md", checkable: false },
        ],
      },
      "POST /v1/admin/connectors/box/check": { kind: "box", checks: [{ check: "token", ok: true }, { check: "folders", ok: false, fix: "Share a folder with the app.", what: "0 folders" }] },
    });
    const { container } = render(<ConnectorGuide fetcher={s.fetcher} />);
    await act(async () => {});
    expect(container.textContent).toContain("(client_id, client_secret)");
    expect(container.textContent).not.toContain("secret-value");
    expect(screen.queryByRole("button", { name: "Check Slack" })).toBeNull();
    await act(async () => {
      fireEvent.click(screen.getByRole("button", { name: "Check Box" }));
    });
    expect(screen.getByText("Share a folder with the app.")).toBeTruthy();
    expect(await violations(container)).toEqual([]);
  });
});

describe("announcements (SB-9505)", () => {
  it("previews to a group and sends with the count it just read", async () => {
    const s = server({
      "GET /v1/admin/announcements": { announcements: ["welcome"] },
      "GET /v1/admin/announcements/welcome?group=pilot": { name: "welcome", subject: "Meet Second Brain", text: "Ask in plain words.", group: "pilot", count: 12 },
      "POST /v1/admin/announcements/welcome/send": { name: "welcome", group: "pilot", sent: 12 },
    });
    const { container } = render(<Announcements fetcher={s.fetcher} />);
    await act(async () => {});
    fireEvent.change(screen.getByLabelText("Group"), { target: { value: "pilot" } });
    await act(async () => {
      fireEvent.click(screen.getByRole("button", { name: "Preview" }));
    });
    expect(screen.getByRole("heading", { name: "Meet Second Brain" })).toBeTruthy();
    expect(await violations(container)).toEqual([]);
    await act(async () => {
      fireEvent.click(screen.getByRole("button", { name: "Send to 12 people in pilot" }));
    });
    expect(s.calls.at(-1)).toEqual({ method: "POST", url: "/v1/admin/announcements/welcome/send", body: { group: "pilot", confirm: 12 } });
    expect(screen.getByRole("status").textContent).toBe("Sent to 12 people.");
  });
});

describe("who got going (SB-9506)", () => {
  const row = { space: "finance", members: 9, signed_in: 8, asked: 6, opened_cite: 4, saved: 2, came_back: 5, finished_guide: 3, new_found_nothing: 1 };
  it("shows counts per space and never a name", async () => {
    const s = server({ "GET /v1/admin/activation": { days: 30, min_members: 5, spaces: [row, { ...row, space: "other", members: 6 }] } });
    const { container } = render(<Activation fetcher={s.fetcher} />);
    await act(async () => {});
    expect(screen.getByRole("rowheader", { name: "finance" })).toBeTruthy();
    expect(screen.getByRole("rowheader", { name: "Smaller spaces" })).toBeTruthy();
    expect(await violations(container)).toEqual([]);
  });

  it("shows a steward their space's row, or why it has none", async () => {
    const s = server({ "GET /v1/spaces/finance/activation": row, "GET /v1/spaces/legal/activation": { too_small: true, min_members: 5 } });
    render(<SpaceActivation fetcher={s.fetcher} space="finance" />);
    await act(async () => {});
    expect(screen.getByRole("columnheader", { name: "Opened a source" })).toBeTruthy();
    cleanup();
    render(<SpaceActivation fetcher={s.fetcher} space="legal" />);
    await act(async () => {});
    expect(screen.getByText("Counts appear once the space has 5 members.")).toBeTruthy();
  });
});

describe("the status page (SB-9605)", () => {
  it("says in plain words whether things work for everyone", async () => {
    const s = server({
      "GET /v1/status": {
        at: "2026-12-06T09:00:00Z",
        asking: { name: "Asking", state: "slow", words: "Answers come from the backup model." },
        search: { name: "Search", state: "working", words: "" },
        chat: [{ name: "Slack", state: "working", words: "" }],
        sources: [{ name: "Documents", state: "down", words: "Last read 3 days ago." }],
        notice: "Maintenance tonight at 22:00.",
      },
    });
    const { container } = render(<StatusPage fetcher={s.fetcher} />);
    await act(async () => {});
    expect(screen.getByText("Something is wrong for everyone, not just you.")).toBeTruthy();
    expect(screen.getByText("Maintenance tonight at 22:00.")).toBeTruthy();
    expect(screen.getByRole("region", { name: "Your sources" }).textContent).toContain("Documents: Down");
    expect(await violations(container)).toEqual([]);
  });
});
