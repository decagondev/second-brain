import { describe, expect, it } from "vitest";
import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { ask, AskStopped } from "./api";
import type { Step } from "./api";
import { ShareOffer, StepsView, Typeahead } from "./Faster";

function sse(events: [string, unknown][]): Response {
  const body = events.map(([e, d]) => `event: ${e}\ndata: ${JSON.stringify(d)}\n\n`).join("");
  const enc = new TextEncoder().encode(body);
  const stream = new ReadableStream<Uint8Array>({
    start(c) {
      c.enqueue(enc.slice(0, 17)); // split mid-event, as a network would
      c.enqueue(enc.slice(17));
      c.close();
    },
  });
  return new Response(stream, { status: 200, headers: { "Content-Type": "text/event-stream" } });
}

describe("faster to an answer", () => {
  // SB-6401: the steps arrive in order, then the answer, whole.
  it("streams the steps, then the answer", async () => {
    let accept = "";
    const f = (async (_u: RequestInfo | URL, init?: RequestInit) => {
      accept = String((init?.headers as Record<string, string>)?.Accept);
      return sse([
        ["step", { step: "searching", count: 3 }],
        ["step", { step: "sources", count: 1, sources: [{ cite: "docs:a@1", title: "Rota" }] }],
        ["step", { step: "writing" }],
        ["answer", { trace: "tr_1", answer: { claims: [] }, conversation: "cv_1" }],
      ]);
    }) as typeof fetch;
    const steps: Step[] = [];
    const a = await ask("rota?", undefined, f, undefined, undefined, undefined, undefined, undefined, undefined, undefined, undefined, undefined, undefined, undefined, undefined, undefined, (s) => steps.push(s));
    expect(accept).toBe("text/event-stream");
    expect(steps.map((s) => s.step)).toEqual(["searching", "sources", "writing"]);
    expect(a.trace).toBe("tr_1");
  });

  // SB-6402: Stop aborts the ask.
  it("stops", async () => {
    const ctl = new AbortController();
    const f = (async (_u: RequestInfo | URL, init?: RequestInit) => {
      ctl.abort();
      if (init?.signal?.aborted) throw new DOMException("aborted", "AbortError");
      return sse([]);
    }) as typeof fetch;
    await expect(
      ask("rota?", undefined, f, undefined, undefined, undefined, undefined, undefined, undefined, undefined, undefined, undefined, undefined, undefined, undefined, undefined, () => undefined, ctl.signal),
    ).rejects.toBeInstanceOf(AskStopped);
  });

  it("shows the step, the allowed sources and Stop", () => {
    let stopped = false;
    render(<StepsView steps={[{ step: "searching", count: 2 }, { step: "sources", count: 1, sources: [{ cite: "docs:a@1", title: "Night rota", owner: "ann@acme-logistics.example" }] }, { step: "writing" }]} onStop={() => (stopped = true)} />);
    expect(screen.getByText(/Writing the answer/)).toBeTruthy();
    expect(screen.getByText("Night rota")).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Stop" }));
    expect(stopped).toBe(true);
  });

  // SB-6403: after three characters, titles and the person's own questions, by keyboard.
  it("suggests as you type", async () => {
    const f = (async () =>
      new Response(JSON.stringify({ items: [{ title: "Travel policy", cite: "docs:t@1", document: "docs:t" }] }), { status: 200, headers: { "Content-Type": "application/json" } })) as typeof fetch;
    let picked = "";
    render(<Typeahead question="trav" recent={["travel to Berlin?"]} suggested={[]} fetcher={f} onQuestion={(q) => (picked = q)} onDocument={(d) => (picked = d.document)} />);
    await waitFor(() => expect(screen.getAllByRole("option").length).toBe(2));
    const box = screen.getByRole("listbox");
    fireEvent.keyDown(box, { key: "ArrowDown" });
    fireEvent.keyDown(box, { key: "ArrowDown" });
    fireEvent.keyDown(box, { key: "Enter" });
    expect(picked).toBe("docs:t");
  });

  // SB-6405: a shared link is offered, never asked or saved on its own.
  it("offers a shared link", () => {
    let asked = false;
    render(<ShareOffer shared="https://drive.example/d/1" onAsk={() => (asked = true)} onSave={() => undefined} onDismiss={() => undefined} />);
    expect(asked).toBe(false);
    fireEvent.click(screen.getByRole("button", { name: "Ask about this" }));
    expect(asked).toBe(true);
  });
});
