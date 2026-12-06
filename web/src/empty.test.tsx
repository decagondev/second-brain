import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it } from "vitest";
import { Empty, emptyStates } from "./Empty";
import type { EmptyView } from "./Empty";
import { sections } from "./Help";
import { catalog } from "./i18n/catalog";

// Empty states that teach (sb-ask(3), Getting started; SB-9404): every view's empty state says
// what it is for, offers the next step and links a manual section that exists.
afterEach(cleanup);

const manual = import.meta.glob("../../manual/sb-*.md", { query: "?raw", import: "default", eager: true }) as Record<string, string>;
const anchors = new Set(
  Object.entries(manual).flatMap(([p, md]) => {
    const page = p.replace(/^.*\//, "").replace(/\.md$/, "");
    return sections(page, md).map((s) => `${page}.md#${s.id}`);
  }),
);

describe("empty states", () => {
  for (const view of Object.keys(emptyStates) as EmptyView[]) {
    it(`${view}: says what it is for, offers a step and links a real section`, () => {
      const e = emptyStates[view];
      expect(anchors.has(e.manual), `${view} links ${e.manual}`).toBe(true);
      expect(catalog[e.sentence], e.sentence).toBeTruthy();
      expect(catalog[e.action], e.action).toBeTruthy();
      const { container } = render(<Empty view={view} />);
      expect(container.textContent?.trim()).not.toBe("");
      const opened: string[] = [];
      const listen = (ev: Event) => opened.push((ev as CustomEvent<string>).detail);
      window.addEventListener("sb-help", listen);
      fireEvent.click(screen.getByRole("button", { name: e.action }));
      window.removeEventListener("sb-help", listen);
      expect(opened).toEqual([e.manual]);
    });
  }

  it("does the view's own step when it has one, and still links the manual", () => {
    let done = 0;
    render(<Empty view="answer" onAction={() => done++} />);
    fireEvent.click(screen.getByRole("button", { name: "Go to the ask box" }));
    expect(done).toBe(1);
    expect(screen.getByRole("button", { name: "Learn more: Go to the ask box" })).toBeTruthy();
  });
});
