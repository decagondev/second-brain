import { act, cleanup, fireEvent, render, screen } from "@testing-library/react";
import axe from "axe-core";
import { afterEach, describe, expect, it } from "vitest";
import { CaptureCard } from "./WhoDoes";
import type { Fetch } from "./api";

afterEach(cleanup);

async function violations(container: HTMLElement) {
  const r = await axe.run(container, { rules: { "color-contrast": { enabled: false } } });
  return r.violations.map((v) => `${v.id}: ${v.nodes.map((n) => n.html).join(" ")}`);
}

const json = (x: unknown) => new Response(JSON.stringify(x), { status: 200 });

// SB-8206 in the web UI.
describe("capture before you leave", () => {
  const caps = { captures: [{ id: "qs_cap", space: "fin", role: "controller", questions: [{ n: 1, question: "How is the month closed?" }, { n: 2, question: "Which account pays Beta Freight?" }] }] };

  it("sends only the answers written", async () => {
    const calls: string[] = [];
    const fetcher: Fetch = async (u, init) => {
      calls.push(`${init?.method ?? "GET"} ${u} ${init?.body ?? ""}`.trim());
      return init?.method === "POST" ? json({ drafted: 1 }) : json(caps);
    };
    const { container } = render(<CaptureCard fetcher={fetcher} />);
    await act(async () => {});
    expect(await violations(container)).toEqual([]);
    fireEvent.change(screen.getByLabelText(/How is the month closed\?/), { target: { value: "On the third working day." } });
    await act(async () => {
      fireEvent.click(screen.getByRole("button", { name: "Send my answers" }));
    });
    expect(calls).toContain(`POST /v1/me/capture/qs_cap {"answers":[{"n":1,"text":"On the third working day."}]}`);
    expect(screen.getByRole("status").textContent).toBe("1 answer went to the stewards as a draft.");
  });

  it("declines", async () => {
    const calls: string[] = [];
    const fetcher: Fetch = async (u, init) => {
      calls.push(`${init?.method ?? "GET"} ${u} ${init?.body ?? ""}`.trim());
      return init?.method === "POST" ? json({ drafted: 0 }) : json(caps);
    };
    render(<CaptureCard fetcher={fetcher} />);
    await act(async () => {});
    await act(async () => {
      fireEvent.click(screen.getByRole("button", { name: "No, thanks" }));
    });
    expect(calls).toContain(`POST /v1/me/capture/qs_cap {"decline":true}`);
    expect(screen.getByRole("status").textContent).toBe("Nothing was sent.");
  });
});
