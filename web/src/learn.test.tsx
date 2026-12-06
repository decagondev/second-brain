import { act, cleanup, fireEvent, render, screen } from "@testing-library/react";
import axe from "axe-core";
import { afterEach, describe, expect, it } from "vitest";
import type { Fetch } from "./api";
import { FirstRunGuide, GettingStarted, WhatCanIAsk, WhatsNew } from "./Learn";
import type { Onboarding } from "./Learn";
import { Help, sections, slug } from "./Help";

// Learn it in minutes (sb-ask(3), Getting started; SB-9401 to SB-9407): the guide, the
// checklist, the starters, what's new and the help panel.
afterEach(cleanup);

async function violations(el: Element): Promise<string[]> {
  const r = await axe.run(el, { rules: { "color-contrast": { enabled: false } } });
  return r.violations.map((v) => `${v.id}: ${v.nodes.map((n) => n.html).join(" ")}`);
}

const state = (over: Partial<Onboarding> = {}): Onboarding => ({
  guide: { show: true, next: "check", done: ["ask"] },
  checklist: {
    role: "member",
    items: [
      { id: "ask", title: "Ask a question", done: true, manual: "sb-ask.3.md#getting-started" },
      { id: "source", title: "Open a source from an answer", done: false, manual: "sb-ask.3.md#getting-started" },
      { id: "save", title: "Save an answer", done: false, manual: "sb-ask.3.md#getting-started" },
    ],
    done: 1,
    hidden: false,
  },
  news: { latest: "W93", lines: [{ entry: "W93", audience: "member", text: "Help beside every screen.", manual: "sb-ask.3.md#help-beside-every-screen" }] },
  ...over,
});

function server(onboarding = state()) {
  const calls: { method: string; url: string; body?: unknown }[] = [];
  const fetcher: Fetch = async (url, init) => {
    const method = init?.method ?? "GET";
    const body = init?.body ? JSON.parse(String(init.body)) : undefined;
    calls.push({ method, url, body });
    if (url === "/v1/me/onboarding" && method === "PUT") {
      const next = structuredClone(onboarding);
      if (body.skip) next.guide.show = false;
      if (body.hide_checklist) next.checklist.hidden = true;
      if (body.news_seen) next.news.lines = [];
      return new Response(JSON.stringify(next));
    }
    if (url === "/v1/me/onboarding") return new Response(JSON.stringify(onboarding));
    if (url === "/v1/me/starters") {
      return new Response(JSON.stringify({ spaces: [{ space: "finance", starters: [{ question: "What is the refund limit?", from: "template" }] }, { space: "legal", starters: [] }] }));
    }
    if (url.endsWith("/starters/hidden")) return new Response(JSON.stringify({ hidden: true }));
    if (url === "/v1/manual/ask") {
      return new Response(JSON.stringify({ trace: "tr_h", release: "r", refused: 0, notice: "", answer: { claims: [{ text: "Press ? to open help.", cites: [{ cite: "help:sb-ask.3@1", section: "Help beside every screen (SB-9405) {#help-beside-every-screen}", span: [0, 1], flags: [] }] }] } }));
    }
    return new Response(JSON.stringify({}));
  };
  return { fetcher, calls };
}

describe("the first-run guide (SB-9401)", () => {
  it("shows the next step, ticks what was done, and Skip ends it", async () => {
    const s = server();
    let current: Onboarding | undefined = state();
    const shown: string[] = [];
    const { container, rerender } = render(<FirstRunGuide fetcher={s.fetcher} state={current} onState={(o) => (current = o)} onShow={(t) => shown.push(t)} />);
    expect(screen.getByRole("heading", { name: "Getting started in three steps" })).toBeTruthy();
    const steps = screen.getAllByRole("listitem");
    expect(steps[0]!.textContent).toContain("Done");
    expect(steps[1]!.getAttribute("aria-current")).toBe("step");
    expect(steps[1]!.textContent).toContain("Open one of the answer's sources");
    fireEvent.click(screen.getByRole("button", { name: "Show me" }));
    expect(shown).toEqual(["conversation"]);
    expect(await violations(container)).toEqual([]);
    await act(async () => {
      fireEvent.click(screen.getByRole("button", { name: "Skip the guide" }));
    });
    expect(s.calls.at(-1)).toEqual({ method: "PUT", url: "/v1/me/onboarding", body: { skip: true } });
    rerender(<FirstRunGuide fetcher={s.fetcher} state={current} onState={() => undefined} onShow={() => undefined} />);
    expect(screen.queryByRole("heading", { name: "Getting started in three steps" })).toBeNull();
  });
});

describe("getting started (SB-9402)", () => {
  it("lists the items by the person's records, opens help for each, and hides", async () => {
    const s = server();
    let current: Onboarding | undefined = state();
    const helped: string[] = [];
    const listen = (e: Event) => helped.push((e as CustomEvent<string>).detail);
    window.addEventListener("sb-help", listen);
    const { container } = render(<GettingStarted fetcher={s.fetcher} state={current} onState={(o) => (current = o)} />);
    expect(screen.getByText("1 of 3 done")).toBeTruthy();
    expect(screen.getByText("Open a source from an answer")).toBeTruthy();
    fireEvent.click(screen.getAllByRole("button", { name: "How" })[0]!);
    expect(helped).toEqual(["sb-ask.3.md#getting-started"]);
    window.removeEventListener("sb-help", listen);
    expect(await violations(container)).toEqual([]);
    await act(async () => {
      fireEvent.click(screen.getByRole("button", { name: "Hide this list" }));
    });
    expect(current?.checklist.hidden).toBe(true);
  });

  it("shows nothing once every item is done", () => {
    const s = server();
    const done = state();
    done.checklist.done = 3;
    const { container } = render(<GettingStarted fetcher={s.fetcher} state={done} onState={() => undefined} />);
    expect(container.textContent).toBe("");
  });
});

describe("what can I ask? (SB-9403)", () => {
  it("offers the cell's starters to try, and a steward hides one", async () => {
    const s = server();
    const tried: string[] = [];
    const { container } = render(<WhatCanIAsk fetcher={s.fetcher} onTry={(q, sp) => tried.push(`${sp}: ${q}`)} steward />);
    await act(async () => {});
    expect(screen.queryByRole("group", { name: "legal" })).toBeNull(); // no starter, no group
    fireEvent.click(screen.getByRole("button", { name: "Try it: What is the refund limit?" }));
    expect(tried).toEqual(["finance: What is the refund limit?"]);
    expect(await violations(container)).toEqual([]);
    await act(async () => {
      fireEvent.click(screen.getByRole("button", { name: "Hide: What is the refund limit?" }));
    });
    expect(s.calls.at(-1)).toEqual({ method: "PUT", url: "/v1/spaces/finance/starters/hidden", body: { question: "What is the refund limit?", hide: true } });
    expect(screen.getByRole("status").textContent).toContain("People in finance no longer see it.");
  });
});

describe("what's new (SB-9407)", () => {
  it("shows the release's lines once, until Got it", async () => {
    const s = server();
    let current: Onboarding | undefined = state();
    render(<WhatsNew fetcher={s.fetcher} state={current} onState={(o) => (current = o)} />);
    expect(screen.getByText("Help beside every screen.")).toBeTruthy();
    await act(async () => {
      fireEvent.click(screen.getByRole("button", { name: "Got it" }));
    });
    expect(s.calls.at(-1)?.body).toEqual({ news_seen: "W93" });
    expect(current?.news.lines).toEqual([]);
  });
});

describe("help beside every screen (SB-9405, SB-9406)", () => {
  it("finds a section by its anchor, as the manual writes it", () => {
    expect(slug("Getting started (SB-9401, SB-9402) {#getting-started}")).toBe("getting-started");
    expect(slug("Search, exactly (SB-1701)")).toBe("search-exactly");
    expect(slug("Start here and handover (SB-1706, SB-1707)")).toBe("start-here-and-handover");
    const s = sections("sb-x.1", "---\ntitle: x\n---\n# x\n## A\none\n### B (SB-1)\ntwo\n## C\nthree\n");
    expect(s.map((x) => [x.id, x.text])).toEqual([
      ["x", "## A\none\n### B (SB-1)\ntwo\n## C\nthree"],
      ["a", "one\n### B (SB-1)\ntwo"],
      ["b", "two"],
      ["c", "three"],
    ]);
  });

  it("opens on ?, shows the screen's section, searches, answers about itself and restarts the guide", async () => {
    const s = server();
    let restarted = 0;
    const { container } = render(<Help fetcher={s.fetcher} section="sb-ask.3.md#help-beside-every-screen" onRestart={() => restarted++} />);
    await act(async () => {
      fireEvent.keyDown(document.body, { key: "?" });
    });
    await screen.findByRole("heading", { name: "Help beside every screen" });
    expect(screen.getByRole("heading", { name: "Keyboard shortcuts" })).toBeTruthy();
    fireEvent.change(screen.getByLabelText("Search the manual"), { target: { value: "handover" } });
    await act(async () => {});
    await screen.findByRole("button", { name: "Start here and handover" });
    fireEvent.change(screen.getByLabelText("Your question about Second Brain"), { target: { value: "How do I open help?" } });
    await act(async () => {
      fireEvent.click(screen.getByRole("button", { name: "Ask" }));
    });
    expect(s.calls.find((c) => c.url === "/v1/manual/ask")?.body).toEqual({ question: "How do I open help?", language: "en" });
    expect(screen.getByText("Press ? to open help.")).toBeTruthy();
    await act(async () => {
      fireEvent.click(screen.getByRole("button", { name: "Restart the guide" }));
    });
    expect(s.calls.at(-1)).toEqual({ method: "PUT", url: "/v1/me/onboarding", body: { restart: true } });
    expect(restarted).toBe(1);
    expect(await violations(container)).toEqual([]);
    fireEvent.keyDown(document.body, { key: "Escape" });
    expect(screen.queryByRole("heading", { name: "Keyboard shortcuts" })).toBeNull();
  });

  it("keeps operators' pages from members, and opens at a section from anywhere", async () => {
    const s = server();
    render(<Help fetcher={s.fetcher} section="sb-ask.3.md#getting-started" />);
    await act(async () => {
      window.dispatchEvent(new CustomEvent("sb-help", { detail: "sb-admin.3.md#setting-up" }));
    });
    await screen.findByText("This part of the manual is for administrators.");
    fireEvent.change(screen.getByLabelText("Search the manual"), { target: { value: "preflight" } });
    await act(async () => {
      await new Promise((r) => setTimeout(r, 50));
    });
    expect(screen.queryByText("sb-admin.3")).toBeNull();
    cleanup();
    render(<Help fetcher={s.fetcher} section="sb-admin.3.md#setting-up" admin />);
    await act(async () => {
      fireEvent.click(screen.getByRole("button", { name: "Help" }));
    });
    await screen.findByRole("heading", { name: "Setting up" });
  });
});
