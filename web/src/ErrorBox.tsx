import { useState } from "react";
import type { ApiError } from "./api";
import { errorText, t } from "./i18n";
import { openHelp } from "./Help";

// An error from the cell people can act on (sb-errors(7); SB-2301, SB-9603): what went wrong
// and what to do in the person's language, the trace to quote with Copy, the manual's page on
// errors and the status page. A code the UI doesn't know shows the generic remedy, never the
// body it came with.
export function ErrorBox({ error }: { error: Partial<ApiError> }) {
  const { message, remedy } = errorText(error);
  const [copied, setCopied] = useState(false);
  async function copy() {
    try {
      await navigator.clipboard.writeText(error.trace ?? "");
      setCopied(true);
    } catch {
      setCopied(false);
    }
  }
  return (
    <div className="error" role="alert">
      <p>{message}</p>
      {remedy && remedy.toLowerCase() !== message.toLowerCase() && <p>{remedy}</p>}
      {error.trace && (
        <p>
          {t("Quote trace {trace} to support.", { trace: error.trace })}{" "}
          <button type="button" className="link" onClick={() => void copy()} aria-label={t("Copy trace {trace}", { trace: error.trace })}>
            {copied ? t("Copied") : t("Copy")}
          </button>
        </p>
      )}
      <p className="meta">
        <button type="button" className="link" onClick={() => openHelp("sb-errors.7.md#registry")}>
          {t("What this error means")}
        </button>{" "}
        <a href="/status">{t("Is it me or the system?")}</a>
      </p>
    </div>
  );
}
