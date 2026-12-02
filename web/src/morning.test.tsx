import { act, cleanup, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it } from "vitest";
import { MorningBrief } from "./Chief";
import type { Fetch } from "./api";

afterEach(cleanup);

const json = (x: unknown, status = 200) => new Response(JSON.stringify(x), { status });

// SB-9004: the stand-up and where work waits are on the operator's morning page (SB-8403),
// and stay there.
describe("the operator's morning", () => {
  it("shows each department's stand-up and the longest wait", async () => {
    const fetcher: Fetch = async (u) => {
      if (u === "/v1/orchestrator/brief")
        return json({
          done: [],
          waiting: [],
          blocked: [],
          past_due: [],
          hidden: 0,
          team: {
            standups: [{ space: "fin", done: 3, waiting: 2, late: 1, held: 0 }],
            promises: [],
            waits: [{ space: "it", role: "helpdesk", items: 4, median_hours: 9, p90_hours: 30, waiting_on_a_person: 2 }],
            steps: [],
            missing: [],
          },
        });
      return json({});
    };
    render(<MorningBrief fetcher={fetcher} />);
    await act(async () => {});
    const region = screen.getByRole("region", { name: "Your morning" });
    expect(region.textContent).toContain("fin: 3 done, 2 waiting on a person, 1 past a promise, 0 waiting for a tap");
    expect(region.textContent).toContain("Waits longest:");
    expect(region.textContent).toContain("it · helpdesk");
  });
});
