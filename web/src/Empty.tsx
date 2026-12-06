import { msg, t } from "./i18n";
import { openHelp } from "./Help";

// Empty states that teach (sb-ask(3), Getting started; SB-9404): a view with nothing to show
// says what it is for, offers the one thing to do next and links the manual's section, so a
// new person can tell a feature from an absent one.

export interface EmptyState {
  sentence: string;
  action: string;
  manual: string;
}

export const emptyStates = {
  answer: {
    sentence: msg("Ask a question in plain words. Every answer shows the documents it came from, and only ones you can open."),
    action: msg("Go to the ask box"),
    manual: "sb-ask.3.md#getting-started",
  },
  documents: {
    sentence: msg("Search the documents you can open, by words, type or date, without asking for an answer."),
    action: msg("How search works"),
    manual: "sb-ask.3.md#search-exactly",
  },
  saved: {
    sentence: msg("No saved questions yet. Use Save question under an answer to ask it again later, or share it."),
    action: msg("How saving works"),
    manual: "sb-ask.3.md#saved-and-shared-questions-exactly",
  },
  legwork: {
    sentence: msg("No reports or briefs yet. Ask for research or a meeting brief above; you see the plan before anything runs."),
    action: msg("How legwork works"),
    manual: "sb-ask.3.md#research-meeting-prep-and-action-items",
  },
  questions: {
    sentence: msg("No questions yet. When nothing answers, you can ask the stewards, and their reply comes here."),
    action: msg("How questions to stewards work"),
    manual: "sb-ask.3.md#questions-to-the-stewards-exactly",
  },
  handover: {
    sentence: msg("No brief yet. Name a person above to see the documents they own that you can open."),
    action: msg("How handover works"),
    manual: "sb-ask.3.md#start-here-and-handover",
  },
  steward: {
    sentence: msg("Nothing waits for your space. Questions people send, documents due for review and drafts to approve appear here."),
    action: msg("How stewarding works"),
    manual: "sb-ask.3.md#questions-to-the-stewards-exactly",
  },
  setup: {
    sentence: msg("The setup steps load from the cell. Each is ticked from what the cell can check, not by hand."),
    action: msg("How setup works"),
    manual: "sb-admin.3.md#setting-up",
  },
} satisfies Record<string, EmptyState>;

export type EmptyView = keyof typeof emptyStates;

// Empty is a view's empty state. onAction does the view's own next step; without one the
// action opens the manual's section.
export function Empty({ view, onAction }: { view: EmptyView; onAction?: () => void }) {
  const e: EmptyState = emptyStates[view];
  return (
    <div className="empty" data-empty={view}>
      <p>{t(e.sentence)}</p>
      <button type="button" className="link" onClick={onAction ?? (() => openHelp(e.manual))}>
        {t(e.action)}
      </button>
      {onAction && (
        <>
          {" "}
          <button type="button" className="link" onClick={() => openHelp(e.manual)} aria-label={t("Learn more: {what}", { what: t(e.action) })}>
            {t("Learn more")}
          </button>
        </>
      )}
    </div>
  );
}
