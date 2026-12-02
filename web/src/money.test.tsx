import { act, cleanup, render } from "@testing-library/react";
import axe from "axe-core";
import { afterEach, describe, expect, it } from "vitest";
import { MoneyCard } from "./Money";
import type { Fetch } from "./api";

afterEach(cleanup);

const json = (x: unknown, status = 200) => new Response(JSON.stringify(x), { status });

// SB-8802 to SB-8807 in the web UI.
describe("run the money", () => {
  it("shows the close, cash ahead, variances and spend to a reader of the ledger", async () => {
    const fetcher: Fetch = async (u) => {
      const p = String(u);
      if (p.endsWith("/close")) return json({ month: "2026-11", closed: false, steps: [{ pass: true }, { pass: false }, { pass: true }, { pass: true }, { pass: true }] });
      if (p.endsWith("/cash")) return json({ lowest: 84000, lowest_week: "2027-01-11", floor: 100000, below_floor: true });
      if (p.endsWith("/variances")) return json({ variances: [{ line: "Software" }] });
      return json({ ledger: 2400, ai_staff_usd: 41.5 });
    };
    const { container } = render(<MoneyCard space="finance" fetcher={fetcher} />);
    await act(async () => {});
    expect(container.textContent).toContain("2026-11 close: 4 of 5 checks pass");
    expect(container.textContent).toContain("Lowest cash ahead: 84,000.00 in the week of 2027-01-11");
    expect(container.textContent).toContain("Under the floor of 100,000.00.");
    expect(container.textContent).toContain("1 variances over the threshold");
    expect(container.textContent).toContain("This quarter: 2,400.00, AI staff 41.50");
    const r = await axe.run(container, { rules: { "color-contrast": { enabled: false } } });
    expect(r.violations).toEqual([]);
  });
  it("shows nothing to someone who can't open the ledger", async () => {
    const fetcher: Fetch = async () => json({ error: { code: "EPERM", message: "no" } }, 403);
    const { container } = render(<MoneyCard space="finance" fetcher={fetcher} />);
    await act(async () => {});
    expect(container.textContent).toBe("");
  });
});
