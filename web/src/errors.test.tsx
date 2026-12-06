import { cleanup, render, screen } from "@testing-library/react";
import axe from "axe-core";
import { afterEach, describe, expect, it } from "vitest";
import { ErrorBox } from "./ErrorBox";
import { catalog } from "./i18n/catalog";
import { errorCodes, setLang } from "./i18n";
import registry from "../../manual/sb-errors.7.md?raw";

// Errors people can act on (sb-errors(7); SB-9603): every code in the registry has a message
// and a remedy in every language, and an error the UI doesn't know never shows its body.
afterEach(() => {
  cleanup();
  setLang("en");
});

const codes = [...registry.matchAll(/^\| `(E[A-Z]+)` \|/gm)].map((m) => m[1]!);
const others = ["de", "fr", "es", "it", "nl"] as const;

describe("the error registry", () => {
  it("reads every code from the manual", () => {
    expect(codes.length).toBeGreaterThan(20);
    expect(codes).toContain("EPREFLIGHT");
  });

  for (const code of codes) {
    it(`${code}: a message and a remedy in every language`, async () => {
      const entry = errorCodes[code];
      expect(entry, code).toBeTruthy();
      for (const key of entry!) for (const l of others) expect(catalog[key]?.[l], `${key} in ${l}`).toBeTruthy();
      for (const l of others) {
        setLang(l);
        const { container, unmount } = render(<ErrorBox error={{ code, message: "the cell's own words", remedy: "", trace: "tr_1" }} />);
        const text = container.textContent ?? "";
        expect(text).not.toContain("the cell's own words");
        expect(text).toContain(catalog[entry![0]]![l].replace("{seconds}", "60").slice(0, 8));
        unmount();
      }
      setLang("en");
      const { container } = render(<ErrorBox error={{ code, message: "The cell's own words.", remedy: "", trace: "tr_1" }} />);
      expect(container.textContent).toContain("The cell's own words.");
      expect(screen.getByRole("button", { name: "Copy trace tr_1" })).toBeTruthy();
      expect(screen.getByRole("link", { name: "Is it me or the system?" }).getAttribute("href")).toBe("/status");
      const r = await axe.run(container, { rules: { "color-contrast": { enabled: false } } });
      expect(r.violations.map((v) => v.id)).toEqual([]);
    });
  }

  it("shows the generic remedy for an unknown code or a 500, never its body", () => {
    for (const error of [{ code: "EWHAT", message: "panic: nil map at db.go:42", trace: "tr_2" }, { message: "<html>502 Bad Gateway</html>" }]) {
      const { container, unmount } = render(<ErrorBox error={error} />);
      expect(container.textContent).toContain("Something went wrong.");
      expect(container.textContent).toContain("Try again.");
      expect(container.textContent).not.toMatch(/panic|Gateway/);
      unmount();
    }
  });
});
