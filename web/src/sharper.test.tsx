import { describe, expect, it } from "vitest";
import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { NotFound, TestQuestions } from "./Sharper";

// SB-6306: a steward lists the space's test questions and keeps or discards a pending one;
// SB-6305: an answer names the quoted phrases no source the asker can open says.
describe("sharper answers", () => {
  it("keeps and discards test questions", async () => {
    const calls: { url: string; body?: string }[] = [];
    const f = (async (u: RequestInfo | URL, init?: RequestInit) => {
      const url = String(u);
      calls.push({ url, body: init?.body ? String(init.body) : undefined });
      if (url === "/v1/spaces/ops/test-questions") {
        return new Response(
          JSON.stringify({
            items: [
              { id: "rq_1", question: "When does the night shift start?", expect: "docs:rota", pending: true, at: "2026-11-28T09:00:00Z" },
              { id: "rq_2", question: "Who signs off overtime?", expect: "docs:overtime", pending: true, at: "2026-11-28T09:00:00Z" },
            ],
          }),
          { status: 200, headers: { "Content-Type": "application/json" } },
        );
      }
      return new Response(JSON.stringify({ id: "x", kept: true }), { status: 200, headers: { "Content-Type": "application/json" } });
    }) as typeof fetch;
    render(<TestQuestions space="ops" fetcher={f} />);
    fireEvent.click(screen.getByRole("button", { name: "Show test questions" }));
    await screen.findByText(/When does the night shift start\?/);
    fireEvent.click(screen.getAllByRole("button", { name: "Keep" })[0]!);
    await waitFor(() => expect(calls.some((c) => c.url === "/v1/spaces/ops/test-questions/rq_1" && c.body === '{"keep":true}')).toBe(true));
    fireEvent.click(screen.getAllByRole("button", { name: "Discard" })[0]!);
    await waitFor(() => expect(screen.queryByText(/Who signs off overtime\?/)).toBeNull());
    expect(calls.some((c) => c.url === "/v1/spaces/ops/test-questions/rq_2" && c.body === '{"keep":false}')).toBe(true);
  });

  it("names the phrases nothing says", () => {
    render(<NotFound phrases={["export was fixed"]} />);
    expect(screen.getByRole("status").textContent).toContain("“export was fixed”");
  });
});
