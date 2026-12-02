import { act, cleanup, fireEvent, render, screen } from "@testing-library/react";
import axe from "axe-core";
import { afterEach, describe, expect, it } from "vitest";
import { AdminModels } from "./Models";
import type { Fetch } from "./api";

afterEach(cleanup);

const json = (v: unknown, status = 200) => new Response(JSON.stringify(v), { status });
const flush = () => act(async () => {});

const view = {
  models: [
    { route: "main", provider: "ollama", model: "glm-5.2:cloud", where: "Ollama's servers (through the local Ollama)", data: "not stated", gate: "passed for rel_1", key: "none", price: "free" },
  ],
  routes: [],
  providers: [{ provider: "ollama", calls: 3, errors: 0, rate_limited: 0, p50_ms: 900, p95_ms: 1500, spent_usd: 0 }],
  month: "2026-12",
};

describe("the model settings screen (SB-9306)", () => {
  it("shows each model and where it runs, checks one, and proposes a change with no key field", async () => {
    const calls: string[] = [];
    const fetcher: Fetch = async (u, init) => {
      calls.push(`${init?.method ?? "GET"} ${u}`);
      if (u === "/v1/admin/models") return json(view);
      if (u === "/v1/admin/models/check") return json({ problems: [] });
      return json({ change: "In the cell's configuration, set model to …", commands: ["sb model gate --config NEW.json --route main"] });
    };
    const { container } = render(<AdminModels fetcher={fetcher} />);
    await flush();
    expect(screen.getByText(/Ollama's servers/)).toBeTruthy();
    expect(container.querySelector('input[type="password"]')).toBeNull();
    expect(container.textContent).not.toMatch(/api key/i);
    fireEvent.click(screen.getByRole("button", { name: "Check main" }));
    await flush();
    expect(screen.getByRole("status").textContent).toBe("main: no problems found.");
    fireEvent.change(screen.getByLabelText("Provider"), { target: { value: "anthropic" } });
    fireEvent.change(screen.getByLabelText("Model"), { target: { value: "claude-sonnet-5-5" } });
    fireEvent.click(screen.getByRole("button", { name: "Propose" }));
    await flush();
    expect(container.querySelector("pre")?.textContent).toContain("sb model gate");
    expect(calls).toEqual(["GET /v1/admin/models", "POST /v1/admin/models/check", "POST /v1/admin/models/proposals"]);
    const r = await axe.run(container);
    expect(r.violations).toEqual([]);
  });
});
