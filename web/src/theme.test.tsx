import { describe, expect, it } from "vitest";
import { fireEvent, render, screen } from "@testing-library/react";
import { ThemePicker, applyTheme, initialTheme } from "./Language";
import { setLang } from "./i18n";

// The theme: the system's light or dark unless the person picks one, kept in their browser.
describe("choosing the theme", () => {
  it("follows the system until the person picks, then keeps their choice", () => {
    setLang("en");
    window.localStorage.removeItem("sb.theme");
    applyTheme(initialTheme());
    expect(document.documentElement.hasAttribute("data-theme")).toBe(false);
    render(<ThemePicker />);
    const pick = screen.getByLabelText("Theme") as HTMLSelectElement;
    expect(pick.value).toBe("auto");
    fireEvent.change(pick, { target: { value: "dark" } });
    expect(document.documentElement.getAttribute("data-theme")).toBe("dark");
    expect(window.localStorage.getItem("sb.theme")).toBe("dark");
    expect(initialTheme()).toBe("dark");
    fireEvent.change(pick, { target: { value: "auto" } });
    expect(document.documentElement.hasAttribute("data-theme")).toBe(false);
    expect(window.localStorage.getItem("sb.theme")).toBeNull();
  });
});
