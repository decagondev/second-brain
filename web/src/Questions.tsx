import { useCallback, useEffect, useId, useState } from "react";
import { MyDatesCard } from "./DatesRisks";
import { MyProposalsCard } from "./Decide";
import type { FormEvent } from "react";
import {
  AskError,
  addEvalCase,
  confirmActions,
  draftFix,
  discardThread,
  draftNote,
  listPins,
  pinReply,
  unpin,
  dueList,
  markReviewedMany,
  retireMany,
  claimQuestion,
  deleteTemplate,
  listQuestions,
  markReviewed,
  replyTemplates,
  restoreDocument,
  retireDocument,
  retiredList,
  uncitedList,
  saveTemplate,
  notifySettings,
  testNotification,
  publishNote,
  nameCaretaker,
  removeCaretaker,
  setNotifySettings,
  replyToQuestion,
  reviewList,
  sendToStewards,
  spaceName,
  stewardQueue,
} from "./api";
import type {
  AskResponse,
  BulkItem,
  DraftAction,
  Conflict,
  DefinedTerm,
  DueItem,
  Fetch,
  FoundNothing,
  Freshness,
  MyQuestion,
  NoteResult,
  NotifyPrefs,
  PinItem,
  QueueQuestion,
  ReplyTemplate,
  Retired,
  ReviewData,
  ReviewItem,
  SameNameGroup,
  SearchResult,
  SpaceUsage,
  StartItem,
  StewardFeedback,
  TeamRollup,
} from "./api";
import { placeOf } from "./Answer";
import { WaitForm } from "./Across";
import { AskForChanges, Suggestions } from "./Shape";
import { HowThisWasMade } from "./Further";
import { AgentValue, PauseHere, ShadowRuns } from "./Accountable";
import { MarkLine } from "./Marked";
import { RetrievalView } from "./Steer";
import { TestQuestions } from "./Sharper";
import { MyData } from "./Session";
import { HandoverAsk, StandupPost, when } from "./Team";
import {
  AboutMe,
  AgentCases,
  AgentRuns,
  CollectionsView,
  InboxView,
} from "./Inbox";
import { errorText, msg, t, tj, tn } from "./i18n";

const askable = new Set(["no_sources", "no_access", "most_uncited"]);

// A question's state, in words.
const states: Record<string, string> = {
  open: msg("open"),
  answered: msg("answered"),
};

// An agent draft's heading, by kind (SB-4005, SB-4006, SB-4102, SB-4204, SB-4207).
const draftKinds: Record<string, string> = {
  brief: msg("Weekly brief by {agent}"),
  decisions: msg("Decisions drafted by {agent}"),
  update: msg("Weekly update by {agent}"),
  incident: msg("Incident brief by {agent}"),
  review: msg("Incident review by {agent}"),
  checkin: msg("Goal check-in by {agent}"),
  "leader-week": msg("The leader's week by {agent}"),
};

const errMsg = (e: unknown, fallback: string) =>
  e instanceof AskError ? errorText(e.error).message : fallback;

// Ask the stewards (sb-ask(3), Questions to the stewards; SB-1704): offered only when
// nothing answered, and it shows exactly what will be sent before sending it.
export function AskStewards({
  question,
  answer,
  space,
  fetcher,
}: {
  question: string;
  answer: AskResponse;
  space?: string;
  fetcher?: Fetch;
}) {
  const [open, setOpen] = useState(false);
  const [status, setStatus] = useState<string>();
  if (!answer.notice || !askable.has(answer.notice)) return null;
  const who = space
    ? t("the stewards of {space}", {
        space: space.charAt(0).toUpperCase() + space.slice(1),
      })
    : t("the people who answer company-wide questions");

  async function send() {
    try {
      await sendToStewards(question, answer.trace, fetcher, space);
      setOpen(false);
      setStatus(
        t("Sent to {who}. Their reply will be in the Questions tab.", { who }),
      );
    } catch (e) {
      setStatus(errMsg(e, t("The question couldn't be sent.")));
    }
  }

  return (
    <div className="ask-stewards">
      {!open && !status && (
        <button type="button" onClick={() => setOpen(true)}>
          {t("Ask {who}", { who })}
        </button>
      )}
      {open && (
        <div role="group" aria-label={t("What will be sent")}>
          <p>
            {t(
              "Only this text will be sent to {who}, without your answer or its sources:",
              { who },
            )}
          </p>
          <blockquote className="snippet">{question}</blockquote>
          <button type="button" onClick={send}>
            {t("Send question")}
          </button>{" "}
          <button type="button" onClick={() => setOpen(false)}>
            {t("Cancel")}
          </button>
        </div>
      )}
      {status && (
        <p className="feedback-status" role="status">
          {status}
        </p>
      )}
    </div>
  );
}

// The Questions tab: the asker's own questions and the stewards' replies, each cite one
// they can open now.
export function QuestionsView({ fetcher }: { fetcher?: Fetch }) {
  const [items, setItems] = useState<MyQuestion[]>();
  const [error, setError] = useState<string>();
  useEffect(() => {
    listQuestions(fetcher).then(setItems, (e) =>
      setError(errMsg(e, t("Your questions are unavailable right now."))),
    );
  }, [fetcher]);
  return (
    <section aria-label={t("Questions to stewards")} className="questions">
      <InboxView fetcher={fetcher} />
      <AgentRuns fetcher={fetcher} />
      <AgentValue fetcher={fetcher} />
      <ShadowRuns fetcher={fetcher} />
      <AgentCases fetcher={fetcher} />
      <CollectionsView fetcher={fetcher} />
      <h2>{t("Your questions to stewards")}</h2>
      {error && (
        <p className="error" role="alert">
          {error}
        </p>
      )}
      {items && items.length === 0 && (
        <p className="notice">
          {t(
            "No questions yet. When nothing answers, you can ask the stewards.",
          )}
        </p>
      )}
      {items && items.length > 0 && (
        <ul className="saved-list">
          {items.map((q) => (
            <li key={q.id}>
              <p className="question">
                {q.question}{" "}
                <span className="meta">
                  (
                  {q.space.startsWith("person:")
                    ? t("to a document's owner")
                    : spaceName(q.space) || t("company-wide")}
                  , {t(states[q.state] ?? q.state)})
                </span>
              </p>
              {q.request && (
                <p className="meta">
                  {t("Request: {category}, due {due}", {
                    category: q.request.category,
                    due: q.request.due.slice(0, 10),
                  })}
                  {q.request.promised_by &&
                    ` · ${t("promised by {time}", { time: when(q.request.promised_by) })}`}
                </p>
              )}
              {q.reply && (
                <div className="reply">
                  <p>{q.reply.text}</p>
                  {q.reply.cites.length > 0 && (
                    <span className="chips">
                      {q.reply.cites.map((c) => {
                        const place = placeOf(c);
                        const name = c.title ?? c.cite;
                        return c.url ? (
                          <a
                            key={c.cite}
                            className="chip"
                            href={c.url}
                            target="_blank"
                            rel="noopener noreferrer"
                            aria-label={t(
                              "Source {cite}, {name}, opens in a new tab",
                              { cite: c.cite, name },
                            )}
                          >
                            {name}
                            {place && <span className="place"> {place}</span>}
                          </a>
                        ) : (
                          <span key={c.cite} className="chip">
                            {name}
                          </span>
                        );
                      })}
                    </span>
                  )}
                  {q.reply.dropped > 0 && (
                    <p className="refused">
                      {tn(
                        q.reply.dropped,
                        "{n} source was not shown because you can't open it.",
                        "{n} sources were not shown because you can't open them.",
                      )}
                    </p>
                  )}
                  {q.reply.note && (
                    <p className="meta">
                      {t(
                        "Published as a note, so the next person who asks gets this answer with its cite.",
                      )}
                    </p>
                  )}
                </div>
              )}
            </li>
          ))}
        </ul>
      )}
      <MyDatesCard fetcher={fetcher} />
      <MyProposalsCard fetcher={fetcher} />
      <StewardQuestions space="me" own fetcher={fetcher} />
      <NotifySettings fetcher={fetcher} />
      <AboutMe fetcher={fetcher} />
      <MyData fetcher={fetcher} />
    </section>
  );
}

const kinds: { id: string; name: string }[] = [
  { id: "replies", name: msg("Replies to my questions") },
  { id: "questions", name: msg("New questions for spaces I steward") },
  { id: "digest", name: msg("What changed in my spaces, weekly") },
  { id: "watch", name: msg("Changes to my watched questions' sources") },
  { id: "tokens", name: msg("My API tokens about to expire") },
  { id: "owned", name: msg("My often-cited documents past review, monthly") },
  { id: "welcome", name: msg("A welcome when I join a space") },
  { id: "policy", name: msg("A policy to read") },
  { id: "research", name: msg("My research reports when they're ready") },
  { id: "action", name: msg("Action items from meetings given to me") },
  { id: "incident", name: msg("Incident briefs for spaces I steward") },
  { id: "fix", name: msg("Edits suggested to my documents") },
  { id: "checkin", name: msg("My goals gone 3 weeks without a check-in") },
  { id: "agent", name: msg("Agents I own: pauses, discards and spend") },
];

// What the person is told about (sb-ask(3), Notifications; SB-2101, SB-2102).
export function NotifySettings({ fetcher }: { fetcher?: Fetch }) {
  const [prefs, setPrefs] = useState<NotifyPrefs>();
  const [days, setDays] = useState("7");
  const [status, setStatus] = useState<string>();
  const base = useId();
  useEffect(() => {
    notifySettings(fetcher).then(setPrefs, () => setPrefs(undefined));
  }, [fetcher]);
  if (!prefs) return null;
  const off = prefs.off;
  async function save(
    next: string[],
    pauseDays?: number,
    digest?: "daily" | "weekly",
    prep?: boolean,
  ) {
    try {
      setPrefs(await setNotifySettings(next, fetcher, pauseDays, digest, prep));
      setStatus(t("Saved."));
    } catch (e) {
      setStatus(errMsg(e, t("Your settings couldn't be saved.")));
    }
  }
  async function test() {
    try {
      const r = await testNotification(fetcher);
      setStatus(
        r.sent
          ? t("Sent by {via}. If nothing arrives, tell your administrator.", {
              via: r.via,
            })
          : t(
              "{via} doesn't know you by your email. Tell your administrator.",
              { via: r.via },
            ),
      );
    } catch (e) {
      setStatus(errMsg(e, t("The test couldn't be sent.")));
    }
  }
  const paused =
    prefs.paused_until && new Date(prefs.paused_until) > new Date()
      ? new Date(prefs.paused_until)
      : undefined;
  return (
    <fieldset className="notify-settings">
      <legend>{t("Tell me in chat about")}</legend>
      {kinds.map((k) => (
        <div key={k.id}>
          <input
            type="checkbox"
            id={`${base}-${k.id}`}
            checked={!off.includes(k.id)}
            onChange={(e) =>
              save(
                e.target.checked
                  ? off.filter((x) => x !== k.id)
                  : [...off, k.id],
              )
            }
          />{" "}
          <label htmlFor={`${base}-${k.id}`}>{t(k.name)}</label>
          {k.id === "digest" && !off.includes("digest") && (
            <>
              {" "}
              <input
                type="checkbox"
                id={`${base}-daily`}
                checked={prefs.digest === "daily"}
                onChange={(e) =>
                  save(off, undefined, e.target.checked ? "daily" : "weekly")
                }
              />{" "}
              <label htmlFor={`${base}-daily`}>
                {t("Daily, each working morning")}
              </label>
            </>
          )}
        </div>
      ))}
      <div>
        <input
          type="checkbox"
          id={`${base}-prep`}
          checked={prefs.prep === true}
          onChange={(e) => save(off, undefined, undefined, e.target.checked)}
        />{" "}
        <label htmlFor={`${base}-prep`}>
          {t("A brief before each meeting with an agenda")}
        </label>
      </div>
      {paused ? (
        <p>
          {t(
            "Paused until {date}: you're told nothing, and the other stewards still are.",
            { date: paused.toLocaleDateString() },
          )}{" "}
          <button type="button" onClick={() => save(off, 0)}>
            {t("Resume")}
          </button>
        </p>
      ) : (
        <p>
          <label htmlFor={`${base}-pause`}>{t("Pause for (days)")}</label>{" "}
          <input
            id={`${base}-pause`}
            type="number"
            min={1}
            max={30}
            value={days}
            onChange={(e) => setDays(e.target.value)}
          />{" "}
          <button
            type="button"
            disabled={!(Number(days) >= 1 && Number(days) <= 30)}
            onClick={() => save(off, Math.floor(Number(days)))}
          >
            {t("Pause")}
          </button>
        </p>
      )}
      <p>
        <button type="button" onClick={test}>
          {t("Send me a test")}
        </button>
      </p>
      {status && (
        <p className="feedback-status" role="status">
          {status}
        </p>
      )}
    </fieldset>
  );
}

// Count is a heading's count of what waits (SB-2504): a number to see, words to hear.
function Count({ n }: { n: number }) {
  return (
    <>
      {" "}
      <span className="count" aria-hidden="true">
        ({n})
      </span>
      <span className="visually-hidden">
        {tn(n, "{n} waiting", "{n} waiting")}
      </span>
    </>
  );
}

// Every five minutes, while the screen is open (SB-2504).
const Refresh = 5 * 60 * 1000;

// The steward's queue on their screen (sb-spaces(7); SB-1704, SB-1705).
// With own, it is the caller's own queue (space "me"): questions sent to them as a
// document's owner (SB-3706), hidden while empty, with no pins, templates or notes.
export function StewardQuestions({
  space,
  fetcher,
  own,
}: {
  space: string;
  fetcher?: Fetch;
  own?: boolean;
}) {
  const [items, setItems] = useState<QueueQuestion[]>([]);
  const [status, setStatus] = useState<string>();
  const [text, setText] = useState<Record<string, string>>({});
  const [cites, setCites] = useState<Record<string, string>>({});
  const [title, setTitle] = useState<Record<string, string>>({});
  const [preview, setPreview] = useState<Record<string, NoteResult>>({});
  const [pinsBump, setPinsBump] = useState(0);
  const [keep, setKeep] = useState<Record<string, boolean>>({});
  const [supersede, setSupersede] = useState<Record<string, string>>({});
  const [templates, setTemplates] = useState<ReplyTemplate[]>([]);
  const [steward, setSteward] = useState(false);
  const ids = useId();

  async function load() {
    if (!own) setTemplates(await replyTemplates(space, fetcher));
    try {
      setItems(await stewardQueue(space, fetcher));
      setSteward(true);
    } catch {
      setSteward(false);
      setItems([]); // not a steward here, or an older cell: the section stays empty
    }
  }
  useEffect(() => {
    void load();
    const timer = window.setInterval(() => void load(), Refresh);
    return () => window.clearInterval(timer);
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [space]);

  async function reply(id: string, both = false) {
    try {
      const cs = (cites[id] ?? "").split(/[\s,]+/).filter(Boolean);
      await replyToQuestion(
        space,
        id,
        text[id] ?? items.find((q) => q.id === id)?.thread?.text ?? "",
        cs,
        fetcher,
        both,
      );
      setStatus(
        t("Replied. The asker sees each cite only if they can open it."),
      );
      await load();
    } catch (e) {
      setStatus(errMsg(e, t("The reply couldn't be sent.")));
    }
  }

  async function discard(id: string) {
    try {
      await discardThread(space, id, fetcher);
      setStatus(t("Discarded."));
      await load();
    } catch (e) {
      setStatus(errMsg(e, t("The thread couldn't be discarded.")));
    }
  }

  async function claim(id: string, release: boolean) {
    try {
      const c = await claimQuestion(space, id, release, fetcher);
      setItems((xs) =>
        xs.map((q) => (q.id === id ? { ...q, claim: c ?? undefined } : q)),
      );
      if (c && !c.mine)
        setStatus(t("{who} is already answering this.", { who: c.by }));
    } catch (e) {
      setStatus(errMsg(e, t("The question couldn't be claimed.")));
    }
  }

  async function note(id: string) {
    try {
      const p = preview[id];
      const r = await publishNote(
        space,
        id,
        title[id] ?? "",
        p?.narrower,
        fetcher,
        keep[id] ?? false,
        supersede[id] ?? "",
      );
      if (!p) {
        setPreview((x) => ({ ...x, [id]: r }));
        setStatus(
          t(
            "The note will have {readers} readers. {narrower} of its cites some of them can't open. Publish to confirm.",
            { readers: r.readers, narrower: r.narrower },
          ),
        );
      } else {
        setPreview((x) => {
          const y = { ...x };
          delete y[id];
          return y;
        });
        setStatus(
          r.state === "Ran"
            ? t("Published as {path}.", { path: r.path ?? "" })
            : t("The note didn't run ({state}).", { state: r.state ?? "" }),
        );
        await load();
      }
    } catch (e) {
      setStatus(errMsg(e, t("The note couldn't be published.")));
    }
  }

  if (own && items.length === 0) return null;
  return (
    <section aria-label={own ? t("Questions to you") : t("Questions")}>
      <h2>
        {own ? t("Questions to you") : t("Questions")}
        {steward && (
          <Count n={items.filter((q) => q.state === "open").length} />
        )}
      </h2>
      {items.length === 0 ? (
        <p>{t("No questions for this space.")}</p>
      ) : (
        <ul className="saved-list">
          {items.map((q, i) => (
            <li key={q.id}>
              <p className="question">{q.question}</p>
              {q.request && (
                <p className="meta">
                  {t("Request: {category}, due {due}", {
                    category: q.request.category,
                    due: q.request.due.slice(0, 10),
                  })}
                  {q.request.promised_by &&
                    ` · ${t("promised by {time}", { time: when(q.request.promised_by) })}`}
                </p>
              )}
              {q.handover_ask && !q.handover_ask.answered && q.state === "open" && (
                <HandoverAsk
                  id={q.id}
                  forEmail={q.handover_ask.for_email}
                  role={q.handover_ask.role}
                  fetcher={fetcher}
                  onDone={() => void load()}
                />
              )}
              {q.waiting && (
                <p className="meta">
                  {t("Waiting on {space} until {until}: {reason}", {
                    space: q.waiting.on,
                    until: q.waiting.until,
                    reason: q.waiting.reason,
                  })}
                </p>
              )}
              {q.request && q.state === "open" && !own && (
                <WaitForm
                  space={space}
                  kind="request"
                  id={q.id}
                  fetcher={fetcher}
                />
              )}
              {q.shared && q.shared.length > 0 && (
                <ul className="meta" aria-label={t("Shared sources")}>
                  {q.shared.map((c) => (
                    <li key={c.cite}>{c.title ?? c.cite}</li>
                  ))}
                </ul>
              )}
              {!!q.shared_hidden && (
                <p className="meta">
                  {tn(
                    q.shared_hidden,
                    "{n} shared source you can't open.",
                    "{n} shared sources you can't open.",
                  )}
                </p>
              )}
              {q.from_space && (
                <p className="meta">
                  {q.waited
                    ? t("{space} hasn't answered this in {n} working days", {
                        space: q.from_space,
                        n: q.waited,
                      })
                    : t("{space} has no active steward", {
                        space: q.from_space,
                      })}
                </p>
              )}
              {q.state === "open" && q.overdue && (
                <p className="meta overdue">{t("Overdue")}</p>
              )}
              {q.like && (
                <p className="meta">{t("Looks like {id}", { id: q.like })}</p>
              )}
              {q.report && <ReportedAnswer r={q.report} />}
              {q.report && q.trace && <RetrievalView space={space} trace={q.trace} fetcher={fetcher} />}
              {q.draft && (
                <p className="meta">
                  <strong>{t("Draft")}</strong> · {q.draft.comment}
                </p>
              )}
              {q.thread?.agent && (
                <div
                  className="report"
                  role="group"
                  aria-label={t("Drafted by an agent")}
                >
                  <p className="meta">
                    <strong>
                      {t(draftKinds[q.thread.kind ?? ""] ?? draftKinds.brief!, {
                        agent: q.thread.agent,
                      })}
                    </strong>{" "}
                    · {t("Ran as {who}", { who: q.thread.by })}
                  </p>
                  {q.thread.customer && (
                    <p className="meta overdue">
                      {q.thread.nothing_cleared
                        ? t("Nothing cleared for customers covers this. Write the answer they may be given as a note for customers.")
                        : t("For a customer: send only what comes before Internal: don't send. It cites only what's cleared for customers.")}
                    </p>
                  )}
                  {q.thread.mark && (
                    <MarkLine
                      agent={q.thread.mark.agent}
                      version={q.thread.mark.version}
                    />
                  )}
                  {q.thread.hidden && (
                    <p>
                      {t("Only {who} sees its text: it was checked as them.", {
                        who: q.thread.by,
                      })}
                    </p>
                  )}
                  {q.thread.kind === "decisions" &&
                    (q.thread.supersede?.length ?? 0) > 0 && (
                      <fieldset>
                        <legend>
                          {t("Does this replace an earlier decision?")}
                        </legend>
                        {[
                          { cite: "", title: t("No") },
                          ...q.thread.supersede!,
                        ].map((d) => (
                          <label key={d.cite || "none"}>
                            <input
                              type="radio"
                              name={`${ids}-sup${i}`}
                              checked={(supersede[q.id] ?? "") === d.cite}
                              onChange={() =>
                                setSupersede((x) => ({ ...x, [q.id]: d.cite }))
                              }
                            />{" "}
                            {d.title ?? d.cite}
                          </label>
                        ))}
                      </fieldset>
                    )}
                  {q.state === "open" &&
                    (q.thread.kind === "decisions" ||
                      q.thread.kind === "review") &&
                    (q.thread.actions?.length ?? 0) > 0 && (
                      <ConfirmActions
                        space={space}
                        draft={q.id}
                        items={q.thread.actions!}
                        fetcher={fetcher}
                      />
                    )}
                  {q.thread.changed && q.thread.changed.length > 0 && (
                    <p>
                      {t("Redrafted because these sources changed:")}{" "}
                      {q.thread.changed.join(", ")}
                    </p>
                  )}
                  {q.thread.trace && (
                    <HowThisWasMade trace={q.thread.trace} fetcher={fetcher} />
                  )}
                  {q.state === "open" && !q.thread.hidden && (
                    <Suggestions
                      space={space}
                      id={q.id}
                      items={q.thread.suggestions}
                      fetcher={fetcher}
                      onDone={(next) => {
                        setText((x) => ({ ...x, [q.id]: next }));
                        void load();
                      }}
                    />
                  )}
                  {q.state === "open" && !q.thread.hidden && (
                    <AskForChanges
                      space={space}
                      id={q.id}
                      rounds={q.thread.rounds}
                      diff={q.thread.diff}
                      fetcher={fetcher}
                      onDone={(next) => {
                        setText((x) => ({ ...x, [q.id]: next }));
                        void load();
                      }}
                    />
                  )}
                  {q.state === "open" && (
                    <button type="button" onClick={() => discard(q.id)}>
                      {t("Discard")}
                    </button>
                  )}
                  {q.state === "open" && space !== "me" && (
                    <PauseHere
                      space={space}
                      agent={q.thread.agent}
                      fetcher={fetcher}
                    />
                  )}
                </div>
              )}
              {q.thread &&
                !q.thread.agent &&
                (q.thread.kind === "standup" ||
                  q.thread.kind === "successor" ||
                  q.thread.kind === "renewal" ||
                  q.thread.kind === "customer-answer") && (
                  <div
                    className="report"
                    role="group"
                    aria-label={
                      q.thread.kind === "standup"
                        ? t("Today's stand-up")
                        : q.thread.kind === "successor"
                          ? t("Your handover brief")
                          : q.thread.kind === "renewal"
                            ? t("A renewal brief")
                            : t("A cleared answer to write")
                    }
                  >
                    <p className="meta">
                      <strong>
                        {q.thread.kind === "standup"
                          ? t("Today's stand-up, drafted by code. Edit it below, then post it if you want to.")
                          : q.thread.kind === "successor"
                            ? t("Your handover brief, written with the last holder's agreement.")
                            : q.thread.kind === "renewal"
                              ? t("A renewal brief, drafted by code from what you can open.")
                              : t("Customers keep asking this. Write the answer below; published, it is cleared for customers.")}
                      </strong>
                    </p>
                    {q.thread.kind === "standup" &&
                      q.state === "open" &&
                      q.thread.dept && (
                        <StandupPost
                          dept={q.thread.dept}
                          label={q.thread.label}
                          text={text[q.id] ?? q.thread.text}
                          fetcher={fetcher}
                        />
                      )}
                    {q.state === "open" && (
                      <button type="button" onClick={() => discard(q.id)}>
                        {t("Discard")}
                      </button>
                    )}
                  </div>
                )}
              {q.thread &&
                !q.thread.agent &&
                q.thread.kind !== "standup" &&
                q.thread.kind !== "successor" &&
                q.thread.kind !== "renewal" &&
                q.thread.kind !== "customer-answer" && (
                <div
                  className="report"
                  role="group"
                  aria-label={t("Saved from chat")}
                >
                  <p className="meta">
                    <strong>{t("Saved from chat")}</strong> ·{" "}
                    {t("Sent by {who}", { who: q.thread.by })} ·{" "}
                    <a
                      href={q.thread.link}
                      target="_blank"
                      rel="noopener noreferrer"
                    >
                      {t("Open the thread")}
                    </a>
                  </p>
                  {q.state === "open" && (
                    <button type="button" onClick={() => discard(q.id)}>
                      {t("Discard")}
                    </button>
                  )}
                </div>
              )}
              {q.state === "open" ? (
                <div className="decide">
                  <p className="meta">
                    {q.claim && !q.claim.mine
                      ? t("{who} is answering this, until {time}.", {
                          who: q.claim.by,
                          time: new Date(q.claim.until).toLocaleTimeString([], {
                            hour: "2-digit",
                            minute: "2-digit",
                          }),
                        })
                      : q.claim?.mine
                        ? t("You said you'd answer this.")
                        : ""}{" "}
                    {q.claim?.mine ? (
                      <button type="button" onClick={() => claim(q.id, true)}>
                        {t("Let it go")}
                      </button>
                    ) : (
                      !q.claim && (
                        <button
                          type="button"
                          onClick={() => claim(q.id, false)}
                        >
                          {t("I'll answer this")}
                        </button>
                      )
                    )}
                  </p>
                  {templates.length > 0 && (
                    <>
                      <label htmlFor={`${ids}-u${i}`}>
                        {t("Use a template")}
                      </label>
                      <select
                        id={`${ids}-u${i}`}
                        value=""
                        onChange={(e) => {
                          const tm = templates.find(
                            (x) => x.id === e.target.value,
                          );
                          if (tm) setText((x) => ({ ...x, [q.id]: tm.text }));
                        }}
                      >
                        <option value="">{t("Choose one")}</option>
                        {templates.map((tm) => (
                          <option key={tm.id} value={tm.id}>
                            {tm.name}
                          </option>
                        ))}
                      </select>
                    </>
                  )}
                  <label htmlFor={`${ids}-r${i}`}>
                    {t("Reply to: {question}", { question: q.question })}
                  </label>
                  <textarea
                    id={`${ids}-r${i}`}
                    rows={3}
                    maxLength={4000}
                    value={text[q.id] ?? q.thread?.text ?? ""}
                    onChange={(e) =>
                      setText((x) => ({ ...x, [q.id]: e.target.value }))
                    }
                  />
                  <label htmlFor={`${ids}-c${i}`}>
                    {t("Cites, from your own search (optional)")}
                  </label>
                  <input
                    id={`${ids}-c${i}`}
                    type="text"
                    value={cites[q.id] ?? ""}
                    onChange={(e) =>
                      setCites((x) => ({ ...x, [q.id]: e.target.value }))
                    }
                  />
                  <button type="button" onClick={() => reply(q.id)}>
                    {t("Send reply")}
                  </button>
                  {q.like &&
                    items.some(
                      (o) => o.id === q.like && o.state === "open",
                    ) && (
                      <button type="button" onClick={() => reply(q.id, true)}>
                        {t("Answer both")}
                      </button>
                    )}
                </div>
              ) : (
                <div className="decide">
                  <p>{q.reply?.text}</p>
                  {own ? null : q.reply?.note ? (
                    <p className="meta">{t("Published as a note.")}</p>
                  ) : (
                    <>
                      <label htmlFor={`${ids}-t${i}`}>
                        {t("Note title for: {question}", {
                          question: q.question,
                        })}
                      </label>
                      <input
                        id={`${ids}-t${i}`}
                        type="text"
                        maxLength={200}
                        value={title[q.id] ?? q.draft?.title ?? ""}
                        onChange={(e) =>
                          setTitle((x) => ({ ...x, [q.id]: e.target.value }))
                        }
                      />
                      <label>
                        <input
                          type="checkbox"
                          checked={keep[q.id] ?? false}
                          onChange={(e) =>
                            setKeep((x) => ({ ...x, [q.id]: e.target.checked }))
                          }
                        />{" "}
                        {t("Keep the question in the note")}
                      </label>
                      <button type="button" onClick={() => note(q.id)}>
                        {preview[q.id]
                          ? t("Publish, accepting {n} narrower cites", {
                              n: preview[q.id]!.narrower,
                            })
                          : t("Publish as note")}
                      </button>
                      {(preview[q.id]?.similar?.length ?? 0) > 0 && (
                        <div role="note" aria-label={t("Already written?")}>
                          <p className="meta">
                            {t(
                              "Already written? These documents read the same:",
                            )}
                          </p>
                          <ul>
                            {preview[q.id]!.similar!.map((d) => (
                              <li key={d.cite}>
                                <DocName d={d} />
                              </li>
                            ))}
                          </ul>
                        </div>
                      )}
                    </>
                  )}
                  {!own && (q.reply?.cites?.length ?? 0) > 0 && (
                    <PinButton
                      space={space}
                      id={q.id}
                      question={q.question}
                      onDone={() => setPinsBump((n) => n + 1)}
                      fetcher={fetcher}
                    />
                  )}
                </div>
              )}
            </li>
          ))}
        </ul>
      )}
      {steward && !own && (
        <Pins space={space} bump={pinsBump} fetcher={fetcher} />
      )}
      {steward && !own && (
        <Templates
          space={space}
          items={templates}
          onChange={setTemplates}
          fetcher={fetcher}
        />
      )}
      {status && <p role="status">{status}</p>}
    </section>
  );
}

// Pin as the verified answer (SB-3601): the question as askers will see it, then the pin.
function PinButton({
  space,
  id,
  question,
  onDone,
  fetcher,
}: {
  space: string;
  id: string;
  question: string;
  onDone: () => void;
  fetcher?: Fetch;
}) {
  const fid = useId();
  const [open, setOpen] = useState(false);
  const [text, setText] = useState(question);
  const [msg, setMsg] = useState("");
  async function pin(e: FormEvent) {
    e.preventDefault();
    setMsg("");
    try {
      await pinReply(space, id, text.trim(), fetcher);
      setOpen(false);
      setMsg(t("Pinned as the verified answer."));
      onDone();
    } catch (err) {
      setMsg(errMsg(err, t("The answer couldn't be pinned.")));
    }
  }
  if (!open)
    return (
      <>
        <button type="button" onClick={() => setOpen(true)}>
          {t("Pin as the verified answer")}
        </button>
        {msg && <span role="status"> {msg}</span>}
      </>
    );
  return (
    <form onSubmit={pin}>
      <label htmlFor={fid}>{t("The question as askers will see it")}</label>
      <input
        id={fid}
        type="text"
        maxLength={300}
        value={text}
        onChange={(e) => setText(e.target.value)}
      />
      <button type="submit" disabled={text.trim() === ""}>
        {t("Pin")}
      </button>
      {msg && <span role="alert"> {msg}</span>}
    </form>
  );
}

// The space's verified answers (SB-3601), with Remove.
function Pins({
  space,
  bump,
  fetcher,
}: {
  space: string;
  bump: number;
  fetcher?: Fetch;
}) {
  const [items, setItems] = useState<PinItem[]>([]);
  const [error, setError] = useState("");
  const load = useCallback(async () => {
    try {
      setItems(await listPins(space, fetcher));
    } catch {
      setItems([]);
    }
  }, [space, fetcher]);
  useEffect(() => {
    void load();
  }, [load, bump]);
  if (items.length === 0) return null;
  return (
    <section aria-label={t("Verified answers")}>
      <h3>{t("Verified answers")}</h3>
      <ul>
        {items.map((p) => (
          <li key={p.id}>
            <strong>{p.question}</strong>{" "}
            {p.due && (
              <span className="meta">
                {t("due for review, no longer shown")}
              </span>
            )}
            <p>{p.text}</p>
            <button
              type="button"
              aria-label={t("Remove the verified answer: {question}", {
                question: p.question,
              })}
              onClick={async () => {
                setError("");
                try {
                  await unpin(space, p.id, fetcher);
                  await load();
                } catch (err) {
                  setError(
                    errMsg(err, t("The verified answer couldn't be removed.")),
                  );
                }
              }}
            >
              {t("Remove")}
            </button>
          </li>
        ))}
      </ul>
      {error && <p role="alert">{error}</p>}
    </section>
  );
}

// ReviewAgain is the choice of how long a mark lasts (SB-3603): 0 is the space's default.
export function ReviewAgain({
  days,
  onChange,
  name,
}: {
  days: number;
  onChange: (d: number) => void;
  name: string;
}) {
  const id = useId();
  return (
    <>
      {" "}
      <label htmlFor={id} className="visually-hidden">
        {t("Review again in, for {name}", { name })}
      </label>
      <select
        id={id}
        value={days}
        onChange={(e) => onChange(Number(e.target.value))}
      >
        <option value={0}>{t("the space's default")}</option>
        {[30, 90, 180, 365].map((d) => (
          <option key={d} value={d}>
            {t("{n} days", { n: d })}
          </option>
        ))}
      </select>
    </>
  );
}

// A space's reply templates (SB-2503): add, edit and delete, for its stewards only.
function Templates({
  space,
  items,
  onChange,
  fetcher,
}: {
  space: string;
  items: ReplyTemplate[];
  onChange: (ts: ReplyTemplate[]) => void;
  fetcher?: Fetch;
}) {
  const ids = useId();
  const [editing, setEditing] = useState<ReplyTemplate>({
    id: "",
    name: "",
    text: "",
  });
  const [error, setError] = useState("");
  async function save(e: FormEvent) {
    e.preventDefault();
    setError("");
    try {
      await saveTemplate(
        space,
        editing.id,
        editing.name,
        editing.text,
        fetcher,
      );
      onChange(await replyTemplates(space, fetcher));
      setEditing({ id: "", name: "", text: "" });
    } catch (err) {
      setError(errMsg(err, t("The template couldn't be saved.")));
    }
  }
  async function remove(id: string) {
    setError("");
    try {
      await deleteTemplate(space, id, fetcher);
      onChange(items.filter((x) => x.id !== id));
    } catch (err) {
      setError(errMsg(err, t("The template couldn't be deleted.")));
    }
  }
  return (
    <details className="templates">
      <summary>{t("Reply templates")}</summary>
      {items.length > 0 && (
        <ul>
          {items.map((tm) => (
            <li key={tm.id}>
              <span>{tm.name}</span>{" "}
              <button
                type="button"
                aria-label={t("Edit {name}", { name: tm.name })}
                onClick={() => setEditing(tm)}
              >
                {t("Edit")}
              </button>{" "}
              <button
                type="button"
                aria-label={t("Delete {name}", { name: tm.name })}
                onClick={() => remove(tm.id)}
              >
                {t("Delete")}
              </button>
            </li>
          ))}
        </ul>
      )}
      <form onSubmit={save}>
        <label htmlFor={`${ids}-n`}>{t("Template name")}</label>
        <input
          id={`${ids}-n`}
          maxLength={60}
          value={editing.name}
          onChange={(e) => setEditing({ ...editing, name: e.target.value })}
        />
        <label htmlFor={`${ids}-x`}>{t("Template text")}</label>
        <textarea
          id={`${ids}-x`}
          rows={3}
          maxLength={2000}
          value={editing.text}
          onChange={(e) => setEditing({ ...editing, text: e.target.value })}
        />
        <button
          type="submit"
          disabled={editing.name.trim() === "" || editing.text.trim() === ""}
        >
          {editing.id ? t("Save template") : t("Add template")}
        </button>
      </form>
      {error && <p role="alert">{error}</p>}
    </details>
  );
}

// Reviewed, still right (SB-2501): off the list until a new version, its age or a new report.
function MarkReviewed({
  space,
  item,
  onDone,
  fetcher,
}: {
  space: string;
  item: ReviewItem;
  onDone: () => void;
  fetcher?: Fetch;
}) {
  const [error, setError] = useState("");
  const [days, setDays] = useState(0);
  async function mark() {
    setError("");
    try {
      await markReviewed(space, item.cite, fetcher, days);
      onDone();
    } catch (err) {
      setError(errMsg(err, t("The document couldn't be marked.")));
    }
  }
  return (
    <>
      {" "}
      <ReviewAgain
        days={days}
        onChange={setDays}
        name={item.title ?? item.cite}
      />{" "}
      <button
        type="button"
        aria-label={t("Reviewed, still right: {name}", {
          name: item.title ?? item.cite,
        })}
        onClick={mark}
      >
        {t("Reviewed, still right")}
      </button>
      {error && <span role="alert"> {error}</span>}
    </>
  );
}

// Caretaker (SB-3405): on a document whose owner is gone, a steward names an active member
// of the space to look after it, or removes them.
function Caretaker({
  space,
  item,
  onDone,
  fetcher,
}: {
  space: string;
  item: ReviewItem;
  onDone: () => void;
  fetcher?: Fetch;
}) {
  const id = useId();
  const [email, setEmail] = useState("");
  const [error, setError] = useState("");
  const doc = item.cite.replace(/@\d+$/, "");
  const name = item.title ?? item.cite;
  async function act(remove: boolean) {
    setError("");
    try {
      if (remove) await removeCaretaker(space, doc, fetcher);
      else await nameCaretaker(space, doc, email.trim(), fetcher);
      setEmail("");
      onDone();
    } catch (err) {
      setError(errMsg(err, t("The caretaker couldn't be saved.")));
    }
  }
  if (item.owner?.caretaker)
    return (
      <span>
        {" "}
        {t("Caretaker {person}", { person: item.owner.email })}{" "}
        <button
          type="button"
          aria-label={t("Remove the caretaker of {name}", { name })}
          onClick={() => act(true)}
        >
          {t("Remove")}
        </button>
        {error && <span role="alert"> {error}</span>}
      </span>
    );
  return (
    <span>
      {" "}
      <label htmlFor={id}>{t("Caretaker's email for {name}", { name })}</label>
      <input
        id={id}
        type="email"
        value={email}
        onChange={(e) => setEmail(e.target.value)}
      />
      <button
        type="button"
        disabled={email.trim() === ""}
        onClick={() => act(false)}
      >
        {t("Name a caretaker")}
      </button>
      {error && <span role="alert"> {error}</span>}
    </span>
  );
}

// Terms the documents define (SB-3407): suggestions only; Suggest fills the Glossary form.
function DefinedTerms({
  terms,
  onSuggest,
}: {
  terms: DefinedTerm[];
  onSuggest?: (term: DefinedTerm) => void;
}) {
  if (terms.length === 0 || !onSuggest) return null;
  return (
    <details>
      <summary>{t("Terms the documents define")}</summary>
      <ul>
        {terms.map((d) => (
          <li key={d.term + d.meaning}>
            {d.term}: {d.meaning}{" "}
            <span className="meta">
              · {tn(d.docs, "in {n} document", "in {n} documents")}
            </span>{" "}
            <button
              type="button"
              aria-label={t("Suggest {term}", { term: d.term })}
              onClick={() => onSuggest(d)}
            >
              {t("Suggest")}
            </button>
          </li>
        ))}
      </ul>
    </details>
  );
}

// Retire from answers (SB-2801): a reason, and the document that replaces it if any.
function Retire({
  space,
  cite,
  name,
  onDone,
  fetcher,
}: {
  space: string;
  cite: string;
  name: string;
  onDone: () => void;
  fetcher?: Fetch;
}) {
  const reasonId = useId();
  const byId = useId();
  const [open, setOpen] = useState(false);
  const [reason, setReason] = useState("");
  const [by, setBy] = useState("");
  const [error, setError] = useState("");
  if (!open)
    return (
      <>
        {" "}
        <button
          type="button"
          aria-label={t("Retire from answers: {name}", { name })}
          onClick={() => setOpen(true)}
        >
          {t("Retire from answers")}
        </button>
      </>
    );
  const send = async (e: FormEvent) => {
    e.preventDefault();
    setError("");
    try {
      await retireDocument(space, cite, reason.trim(), by.trim(), fetcher);
      onDone();
    } catch (err) {
      setError(errMsg(err, t("The document couldn't be retired.")));
    }
  };
  return (
    <form onSubmit={send} className="retire">
      <label htmlFor={reasonId}>
        {t("Why it should leave this space's answers")}
      </label>
      <input
        id={reasonId}
        value={reason}
        maxLength={200}
        onChange={(e) => setReason(e.target.value)}
      />
      <label htmlFor={byId}>
        {t("Replaced by ({form}, optional)", { form: "KIND:ID" })}
      </label>
      <input
        id={byId}
        value={by}
        onChange={(e) => setBy(e.target.value)}
        placeholder="docs:Ops/right.md"
      />
      <button type="submit" disabled={reason.trim() === ""}>
        {t("Retire")}
      </button>
      <button type="button" onClick={() => setOpen(false)}>
        {t("Cancel")}
      </button>
      {error && <p role="alert">{error}</p>}
    </form>
  );
}

// The space's retired documents (SB-2801), each one brought back with a click.
function RetiredDocs({
  space,
  fetcher,
  bump,
}: {
  space: string;
  fetcher?: Fetch;
  bump: number;
}) {
  const [list, setList] = useState<{ items: Retired[]; hidden: number }>({
    items: [],
    hidden: 0,
  });
  const [error, setError] = useState("");
  useEffect(() => {
    void retiredList(space, fetcher).then(setList);
  }, [space, fetcher, bump]);
  if (list.items.length === 0 && list.hidden === 0) return null;
  const restore = async (doc: string) => {
    setError("");
    try {
      await restoreDocument(space, doc, fetcher);
      setList((l) => ({
        ...l,
        items: l.items.filter((x) => x.document !== doc),
      }));
    } catch (err) {
      setError(errMsg(err, t("The document couldn't be brought back.")));
    }
  };
  return (
    <section aria-label={t("Retired from answers")}>
      <h3>
        {t("Retired from answers")}
        <Count n={list.items.length + list.hidden} />
      </h3>
      <ul className="saved-list">
        {list.items.map((r) => (
          <li key={r.document}>
            <span>{r.title ?? r.document}</span>
            <span className="meta">
              {" "}
              · {r.reason}
              {r.replaced_by
                ? ` · ${t("replaced by {cite}", { cite: r.replaced_by })}`
                : ""}{" "}
              · {r.by} · {r.at.slice(0, 10)}
            </span>{" "}
            <button
              type="button"
              aria-label={t("Bring back: {name}", {
                name: r.title ?? r.document,
              })}
              onClick={() => void restore(r.document)}
            >
              {t("Bring back")}
            </button>
          </li>
        ))}
      </ul>
      {list.hidden > 0 && (
        <p className="refused">
          {tn(
            list.hidden,
            "{n} more retired document you can't open",
            "{n} more retired documents you can't open",
          )}
        </p>
      )}
      {error && <p role="alert">{error}</p>}
    </section>
  );
}

function DocLink({ r }: { r: SearchResult }) {
  return r.url ? (
    <a
      href={r.url}
      target="_blank"
      rel="noopener noreferrer"
      aria-label={t("{name}, source {cite}, opens in a new tab", {
        name: r.title ?? r.cite,
        cite: r.cite,
      })}
    >
      {r.title ?? r.cite}
    </a>
  ) : (
    <span>{r.title ?? r.cite}</span>
  );
}

// Same name, different text (SB-2802): one group per title, each text once.
function SameNames({ groups }: { groups: SameNameGroup[] }) {
  if (groups.length === 0) return null;
  return (
    <section aria-label={t("Same name, different text")}>
      <h3>{t("Same name, different text")}</h3>
      <ul className="saved-list">
        {groups.map((g) => (
          <li key={g.title}>
            <strong>{g.title}</strong>:{" "}
            {g.items.map((r, i) => (
              <span key={r.cite}>
                {i > 0 ? ", " : ""}
                <DocLink r={r} />
              </span>
            ))}
            {g.hidden > 0
              ? ` · ${tn(g.hidden, "{n} more you can't open", "{n} more you can't open")}`
              : ""}
          </li>
        ))}
      </ul>
    </section>
  );
}

// Never cited (SB-2803): loaded only when the steward asks.
function NeverCited({
  space,
  fetcher,
  onRetired,
}: {
  space: string;
  fetcher?: Fetch;
  onRetired: () => void;
}) {
  const [list, setList] = useState<{
    items: SearchResult[];
    hidden: { owner?: string }[];
    unused_terms?: string[];
  }>();
  if (!list)
    return (
      <button
        type="button"
        onClick={() => void uncitedList(space, fetcher).then(setList)}
      >
        {t("Show never cited")}
      </button>
    );
  return (
    <section aria-label={t("Never cited")}>
      <h3>
        {t("Never cited")}
        <Count n={list.items.length + list.hidden.length} />
      </h3>
      {list.items.length === 0 && list.hidden.length === 0 && (
        <p>
          {t(
            "Every document here older than 90 days was cited in the last 180 days.",
          )}
        </p>
      )}
      <ul className="saved-list">
        {list.items.map((r) => (
          <li key={r.cite}>
            <DocLink r={r} />
            {r.age_days !== undefined ? (
              <span className="meta">
                {" "}
                · {tn(r.age_days, "{n} day old", "{n} days old")}
              </span>
            ) : null}
            <Retire
              space={space}
              cite={r.cite}
              name={r.title ?? r.cite}
              fetcher={fetcher}
              onDone={() => {
                setList(
                  (l) =>
                    l && {
                      ...l,
                      items: l.items.filter((x) => x.cite !== r.cite),
                    },
                );
                onRetired();
              }}
            />
          </li>
        ))}
      </ul>
      {list.hidden.length > 0 && (
        <p className="refused">
          {tn(
            list.hidden.length,
            "{n} more document you can't open was never cited",
            "{n} more documents you can't open were never cited",
          )}
          {list.hidden.some((h) => h.owner)
            ? `; ${t("ask their owners: {owners}", { owners: Array.from(new Set(list.hidden.flatMap((h) => (h.owner ? [h.owner] : [])))).join(", ") })}`
            : ""}
          .
        </p>
      )}
      {list.unused_terms && list.unused_terms.length > 0 && (
        <p>
          {t(
            "No question here used these glossary terms in 180 days: {terms}. Propose removing them if nobody needs them.",
            { terms: list.unused_terms.join(", ") },
          )}
        </p>
      )}
    </section>
  );
}

// Coming due (SB-3105): soonest first, each with Reviewed, still right; loaded on request.
function ComingDue({ space, fetcher }: { space: string; fetcher?: Fetch }) {
  const [list, setList] = useState<{
    items: DueItem[];
    hidden: { owner?: string }[];
  }>();
  const [error, setError] = useState("");
  const load = () =>
    void dueList(space, fetcher)
      .then((l) => {
        setList(l);
        setError("");
      })
      .catch((e) => setError(errMsg(e, t("That didn't work. Try again."))));
  if (!list)
    return (
      <>
        <button type="button" onClick={load}>
          {t("Show coming due")}
        </button>
        {error && <p role="alert">{error}</p>}
      </>
    );
  return (
    <section aria-label={t("Coming due")}>
      <h3>
        {t("Coming due")}
        <Count n={list.items.length + list.hidden.length} />
      </h3>
      {list.items.length === 0 && list.hidden.length === 0 && (
        <p>{t("Nothing answers rely on falls due in the next 14 days.")}</p>
      )}
      <ul className="saved-list">
        {list.items.map((r) => (
          <li key={r.cite}>
            <DocLink r={r} />
            <span className="meta">
              {" "}
              · {tn(r.due_in_days, "due in {n} day", "due in {n} days")}
            </span>
            <MarkReviewed
              space={space}
              item={{ ...r, cited: 0, flagged: 0 }}
              fetcher={fetcher}
              onDone={() =>
                setList(
                  (l) =>
                    l && {
                      ...l,
                      items: l.items.filter((x) => x.cite !== r.cite),
                    },
                )
              }
            />
          </li>
        ))}
      </ul>
      {list.hidden.length > 0 && (
        <p className="refused">
          {tn(
            list.hidden.length,
            "{n} more document you can't open falls due",
            "{n} more documents you can't open fall due",
          )}
        </p>
      )}
    </section>
  );
}

const startWhy: Record<string, string> = {
  gone: msg("gone from the index"),
  stale: msg("stale"),
  unreadable: msg("many members can't open it"),
};

// Start here items gone stale (SB-2907): each with why; ones the steward can't open counted.
function StartHereStale({
  items,
  hidden,
}: {
  items: StartItem[];
  hidden: number;
}) {
  if (items.length === 0 && hidden === 0) return null;
  return (
    <section aria-label={t("Start here needs a look")}>
      <h3>{t("Start here needs a look")}</h3>
      <ul className="saved-list">
        {items.map((it) => (
          <li key={it.item}>
            {it.result ? <DocLink r={it.result} /> : <span>{it.item}</span>}
            <span className="meta">
              {" "}
              · {it.why.map((w) => t(startWhy[w] ?? w)).join(", ")}
              {it.why.includes("unreadable")
                ? ` (${t("{n} of {m} members", { n: it.members_without, m: it.members })})`
                : ""}
            </span>
          </li>
        ))}
      </ul>
      {hidden > 0 && (
        <p className="refused">
          {tn(
            hidden,
            "{n} more item you can't open needs a look",
            "{n} more items you can't open need a look",
          )}
        </p>
      )}
    </section>
  );
}

// Questions that found nothing (SB-3101): counts and the space's own terms, never a question.
function FoundNothingLine({
  f,
  space,
  fetcher,
}: {
  f: FoundNothing;
  space: string;
  fetcher?: Fetch;
}) {
  const [status, setStatus] = useState<string>();
  if (f.this_week === 0 && f.last_week === 0) return null;
  const drafts = f.terms.filter((term) => (f.counts?.[term] ?? 0) > 0);
  async function draft(term: string) {
    try {
      await draftNote(space, term, f.counts?.[term] ?? 1, fetcher);
      setStatus(
        t(
          "Added a draft for {term} to the space's questions. Write the text as the reply, then publish it as a note.",
          { term },
        ),
      );
    } catch (e) {
      setStatus(errMsg(e, t("The draft couldn't be added.")));
    }
  }
  return (
    <>
      <p className="meta">
        {t(
          "Questions that found nothing: {now} this week, {last} the week before.",
          { now: f.this_week, last: f.last_week },
        )}
        {f.terms.length > 0
          ? ` ${t("Glossary terms they used: {terms}.", { terms: f.terms.join(", ") })}`
          : ""}
      </p>
      {drafts.length > 0 && (
        <ul className="saved-list">
          {drafts.map((term) => (
            <li key={term}>
              {term}{" "}
              <button
                type="button"
                aria-label={t("Draft a note for {term}", { term })}
                onClick={() => draft(term)}
              >
                {t("Draft a note")}
              </button>
            </li>
          ))}
        </ul>
      )}
      {status && <p role="status">{status}</p>}
    </>
  );
}

// The space's feedback this month and last, and what unhelpful answers cited (SB-3104).
function DocName({ d }: { d: SearchResult }) {
  return d.url ? (
    <a
      href={d.url}
      target="_blank"
      rel="noopener noreferrer"
      aria-label={t("{name}, source {cite}, opens in a new tab", {
        name: d.title ?? d.cite,
        cite: d.cite,
      })}
    >
      {d.title ?? d.cite}
    </a>
  ) : (
    <span>{d.title ?? d.cite}</span>
  );
}

// A reported answer on the queue (SB-3606): only the claims and documents the steward can open.
function ReportedAnswer({ r }: { r: NonNullable<QueueQuestion["report"]> }) {
  return (
    <div className="report" role="group" aria-label={t("Report")}>
      <p className="meta">
        <strong>{t("Report")}</strong> · {t("Sent by {who}", { who: r.by })}
      </p>
      {r.note && <p>{r.note}</p>}
      {r.claims.length > 0 && (
        <ul>
          {r.claims.map((c, i) => (
            <li key={i}>{c}</li>
          ))}
        </ul>
      )}
      {r.documents.length > 0 && (
        <p className="meta">
          {r.documents.map((d, i) => (
            <span key={d.cite}>
              {i > 0 && ", "}
              <DocName d={d} />
            </span>
          ))}
        </p>
      )}
      {r.hidden > 0 && (
        <p className="meta">
          {tn(r.hidden, "{n} more you can't open", "{n} more you can't open")}
        </p>
      )}
    </div>
  );
}

// Pairs of documents that disagreed in answers this month (SB-3605).
function ConflictsLine({
  items,
  hidden,
}: {
  items: Conflict[];
  hidden: number;
}) {
  if (items.length === 0 && hidden === 0) return null;
  return (
    <section aria-label={t("Conflicts")}>
      <h3>{t("Conflicts")}</h3>
      <ul className="saved-list">
        {items.map((c) => (
          <li key={c.a.cite + " " + c.b.cite}>
            {c.answers === 1
              ? tj(
                  "{a} and {b} disagreed in {n} answer",
                  { a: <DocName d={c.a} />, b: <DocName d={c.b} /> },
                  { n: c.answers },
                )
              : tj(
                  "{a} and {b} disagreed in {n} answers",
                  { a: <DocName d={c.a} />, b: <DocName d={c.b} /> },
                  { n: c.answers },
                )}
          </li>
        ))}
      </ul>
      {hidden > 0 && (
        <p className="meta">
          {tn(
            hidden,
            "{n} more pair you can't open",
            "{n} more pairs you can't open",
          )}
        </p>
      )}
    </section>
  );
}

function FeedbackLine({ f }: { f: StewardFeedback }) {
  const any =
    f.this_month.helpful +
      f.this_month.not_helpful +
      f.last_month.helpful +
      f.last_month.not_helpful >
    0;
  if (!any) return null;
  return (
    <section aria-label={t("Feedback")}>
      <h3>{t("Feedback")}</h3>
      <p className="meta">
        {t(
          "This month: {up} helpful, {down} not helpful. Last month: {upBefore} helpful, {downBefore} not helpful.",
          {
            up: f.this_month.helpful,
            down: f.this_month.not_helpful,
            upBefore: f.last_month.helpful,
            downBefore: f.last_month.not_helpful,
          },
        )}
      </p>
      {(f.documents.length > 0 || f.documents_hidden > 0) && (
        <>
          <p>{t("Cited most in answers rated not helpful:")}</p>
          <ul className="saved-list">
            {f.documents.map((d) => (
              <li key={d.cite}>
                {d.url ? (
                  <a
                    href={d.url}
                    target="_blank"
                    rel="noopener noreferrer"
                    aria-label={t("{name}, source {cite}, opens in a new tab", {
                      name: d.title ?? d.cite,
                      cite: d.cite,
                    })}
                  >
                    {d.title ?? d.cite}
                  </a>
                ) : (
                  <span>{d.title ?? d.cite}</span>
                )}
              </li>
            ))}
          </ul>
          {f.documents_hidden > 0 && (
            <p className="refused">
              {tn(
                f.documents_hidden,
                "and {n} document you can't open",
                "and {n} documents you can't open",
              )}
            </p>
          )}
        </>
      )}
    </section>
  );
}

// Several at once (SB-3103): each document is decided on its own; failures are listed.
function BulkActions({
  space,
  cites,
  onDone,
  fetcher,
}: {
  space: string;
  cites: string[];
  onDone: (ok: string[]) => void;
  fetcher?: Fetch;
}) {
  const [reason, setReason] = useState("");
  const [failed, setFailed] = useState<BulkItem[]>([]);
  const [busy, setBusy] = useState(false);
  const id = useId();
  if (cites.length === 0 && failed.length === 0) return null;
  async function run(f: () => Promise<BulkItem[]>) {
    setBusy(true);
    try {
      const items = await f();
      setFailed(items.filter((x) => !x.ok));
      onDone(items.filter((x) => x.ok).map((x) => x.cite));
    } catch (e) {
      setFailed(
        cites.map((c) => ({
          cite: c,
          error: {
            code: "EUNAVAIL",
            message: errMsg(e, t("That didn't work. Try again.")),
          },
        })),
      );
    } finally {
      setBusy(false);
    }
  }
  return (
    <div className="bulk" role="group" aria-label={t("Selected documents")}>
      {cites.length > 0 && (
        <>
          <span>{tn(cites.length, "{n} selected", "{n} selected")}</span>{" "}
          <button
            type="button"
            disabled={busy}
            onClick={() =>
              void run(() => markReviewedMany(space, cites, fetcher))
            }
          >
            {t("Mark reviewed")}
          </button>{" "}
          <label htmlFor={id}>{t("Reason")}</label>{" "}
          <input
            id={id}
            value={reason}
            maxLength={200}
            onChange={(e) => setReason(e.target.value)}
          />{" "}
          <button
            type="button"
            disabled={busy || reason.trim() === ""}
            onClick={() =>
              void run(() => retireMany(space, cites, reason, fetcher))
            }
          >
            {t("Retire")}
          </button>
        </>
      )}
      {failed.length > 0 && (
        <ul className="refused">
          {failed.map((x) => (
            <li key={x.cite}>
              {t("{cite}: {message}", {
                cite: x.cite,
                message: x.error?.message ?? "",
              })}
            </li>
          ))}
        </ul>
      )}
    </div>
  );
}

// The share of the month's cited answers resting mostly on stale cites (SB-2807).
function FreshnessLine({ f }: { f: Freshness }) {
  const pct = (c: { answers: number; stale: number }) =>
    c.answers > 0 ? Math.round((100 * c.stale) / c.answers) : 0;
  if (f.this_month.answers === 0 && f.last_month.answers === 0) return null;
  return (
    <p className="meta">
      {t(
        "Answers resting on stale sources: {now}% this month ({stale} of {answers}), {last}% last month.",
        {
          now: pct(f.this_month),
          stale: f.this_month.stale,
          answers: f.this_month.answers,
          last: pct(f.last_month),
        },
      )}
    </p>
  );
}

// A department's teams (SB-3905): counts only, never what they count.
export function TeamsTable({ teams }: { teams: TeamRollup[] }) {
  return (
    <section aria-label={t("Teams")}>
      <h3>{t("Teams")}</h3>
      <table>
        <thead>
          <tr>
            <th scope="col">{t("Team")}</th>
            <th scope="col">{t("To review")}</th>
            <th scope="col">{t("Open questions")}</th>
            <th scope="col">{t("Overdue")}</th>
            <th scope="col">{t("Waiting on others")}</th>
            <th scope="col">{t("Asks this week")}</th>
          </tr>
        </thead>
        <tbody>
          {teams.map((x) => (
            <tr key={x.space}>
              <th scope="row">{x.space}</th>
              <td>{x.to_review}</td>
              <td>{x.open_questions}</td>
              <td>{x.overdue}</td>
              <td>{x.waiting ?? 0}</td>
              <td>
                {x.fewer_than_5 || x.asks === undefined
                  ? t("fewer than 5")
                  : t("{asks}, {none} found nothing", {
                      asks: x.asks,
                      none: x.found_nothing ?? 0,
                    })}
              </td>
            </tr>
          ))}
        </tbody>
      </table>
    </section>
  );
}

// The space's own usage this week (SB-3506): counts and shares, or too few to say.
function UsageLine({ u }: { u: SpaceUsage }) {
  if (u.fewer_than_5 || u.asks === undefined)
    return (
      <p className="meta">
        {t("Fewer than 5 questions were asked here in the last 7 days.")}
      </p>
    );
  const pct = (x?: number) => Math.round(100 * (x ?? 0));
  return (
    <p className="meta">
      {t(
        "Last 7 days: {asks} questions, {none}% found nothing, {up}% rated helpful.",
        {
          asks: u.asks,
          none: pct(u.found_nothing_share),
          up: pct(u.helpful_share),
        },
      )}
    </p>
  );
}

// Documents to review on the steward's screen (SB-1709): relied-on documents gone stale, or
// marked as wrong citations, each one the steward can open; the rest counted with an owner.
// A note whose readers are wider than its space now (SB-2004): the count, never who, and a
// republish to the members who can still read it, confirmed like any note.
function Narrow({
  space,
  item,
  fetcher,
}: {
  space: string;
  item: ReviewItem;
  fetcher?: Fetch;
}) {
  const [preview, setPreview] = useState<NoteResult>();
  const [done, setDone] = useState(false);
  const [error, setError] = useState<string>();
  const [busy, setBusy] = useState(false);
  const id = item.question!;
  async function step(confirm?: number) {
    setBusy(true);
    setError(undefined);
    try {
      const r = await publishNote(space, id, "", confirm, fetcher);
      if (confirm === undefined) setPreview(r);
      else setDone(true);
    } catch (e) {
      setError(errMsg(e, t("The note wasn't republished. Try again.")));
    } finally {
      setBusy(false);
    }
  }
  const n = item.wider!;
  return (
    <div className="narrow">
      <p className="refused">
        {tn(
          n,
          "{n} of this note's readers is no longer a member of the space.",
          "{n} of this note's readers are no longer a member of the space.",
        )}
      </p>
      {done ? (
        <p role="status">
          {t("Republished. It leaves this list once the share is next read.")}
        </p>
      ) : preview ? (
        <p>
          {preview.narrower > 0
            ? tn(
                preview.readers,
                "Republish to {n} reader; {narrower} of its sources some of them can't open.",
                "Republish to {n} readers; {narrower} of its sources some of them can't open.",
                {
                  narrower: preview.narrower,
                },
              )
            : tn(
                preview.readers,
                "Republish to {n} reader.",
                "Republish to {n} readers.",
              )}{" "}
          <button
            type="button"
            disabled={busy}
            onClick={() => step(preview.narrower)}
          >
            {t("Confirm republish")}
          </button>
        </p>
      ) : (
        <button type="button" disabled={busy} onClick={() => step()}>
          {t("Republish to members only")}
        </button>
      )}
      {error && (
        <p className="error" role="alert">
          {error}
        </p>
      )}
    </div>
  );
}

// Add to evals (SB-2204): the steward names the document the reported answer should cite.
// Draft a fix (SB-4206): the fix-draft agent's suggested edit goes to the document's owner;
// nothing is written to the source.
function DraftFix({
  space,
  cite,
  fetcher,
}: {
  space: string;
  cite: string;
  fetcher?: Fetch;
}) {
  const [done, setDone] = useState("");
  const draft = async () => {
    try {
      const r = await draftFix(space, cite.split("@")[0]!, fetcher);
      setDone(
        r.told
          ? t("Sent {n} suggested changes to {owner}.", {
              n: r.changes,
              owner: r.owner,
            })
          : t("Kept {n} suggested changes for {owner}.", {
              n: r.changes,
              owner: r.owner,
            }),
      );
    } catch (e) {
      setDone(errMsg(e, t("No fix could be drafted.")));
    }
  };
  if (done) return <p role="status">{done}</p>;
  return (
    <button type="button" onClick={draft}>
      {t("Draft a fix")}
    </button>
  );
}

// A decisions draft's action items (SB-4203): the steward edits and confirms them, and only
// then is each owner told.
function ConfirmActions({
  space,
  draft,
  items: first,
  fetcher,
}: {
  space: string;
  draft: string;
  items: DraftAction[];
  fetcher?: Fetch;
}) {
  const base = useId();
  const [items, setItems] = useState<DraftAction[]>(first);
  const [done, setDone] = useState("");
  const [error, setError] = useState("");
  const edit = (i: number, f: Partial<DraftAction>) =>
    setItems((xs) => xs.map((x, j) => (j === i ? { ...x, ...f } : x)));
  const confirm = async (e: FormEvent) => {
    e.preventDefault();
    setError("");
    try {
      const as = await confirmActions(
        space,
        draft,
        items.filter((x) => x.text.trim() !== ""),
        fetcher,
      );
      const told = as.filter((a) => a.email).length;
      setDone(
        tn(
          as.length,
          "Confirmed {n} action item. {told} of them went to an owner we know.",
          "Confirmed {n} action items. {told} of them went to an owner we know.",
          { told },
        ),
      );
    } catch (err) {
      setError(errMsg(err, t("The action items couldn't be confirmed.")));
    }
  };
  if (done) return <p role="status">{done}</p>;
  return (
    <form
      onSubmit={confirm}
      className="confirm-actions"
      aria-label={t("Action items")}
    >
      <p className="meta">
        {t("Action items. No one is told until you confirm them.")}
      </p>
      {items.map((it, i) => (
        <div key={i}>
          <label htmlFor={`${base}-t${i}`}>
            {t("Action item {n}", { n: i + 1 })}
          </label>
          <input
            id={`${base}-t${i}`}
            value={it.text}
            maxLength={300}
            onChange={(e) => edit(i, { text: e.target.value })}
          />{" "}
          <label htmlFor={`${base}-o${i}`}>{t("Owner")}</label>
          <input
            id={`${base}-o${i}`}
            value={it.owner}
            maxLength={120}
            onChange={(e) => edit(i, { owner: e.target.value })}
          />{" "}
          <label htmlFor={`${base}-d${i}`}>{t("Due")}</label>
          <input
            id={`${base}-d${i}`}
            type="date"
            value={it.due ?? ""}
            onChange={(e) => edit(i, { due: e.target.value || undefined })}
          />
        </div>
      ))}
      <button type="submit" disabled={items.every((x) => x.text.trim() === "")}>
        {t("Confirm action items")}
      </button>
      {error && <p role="alert">{error}</p>}
    </form>
  );
}

function AddToEvals({
  space,
  item,
  fetcher,
}: {
  space: string;
  item: ReviewItem;
  fetcher?: Fetch;
}) {
  const id = useId();
  const [expect, setExpect] = useState("");
  const [done, setDone] = useState("");
  const [error, setError] = useState("");
  const report = item.reports?.[0] ?? "";
  const add = async (e: FormEvent) => {
    e.preventDefault();
    setError("");
    try {
      const c = await addEvalCase(space, report, expect.trim(), fetcher);
      setDone(
        t(
          "Added as eval case {id}: every release now has to cite it for this question.",
          { id: c.id },
        ),
      );
    } catch (err) {
      setError(errMsg(err, t("The case couldn't be added.")));
    }
  };
  if (done) return <p role="status">{done}</p>;
  return (
    <form onSubmit={add} className="add-eval">
      <label htmlFor={id}>
        {t("Should have cited ({form})", { form: "KIND:ID" })}
      </label>
      <input
        id={id}
        value={expect}
        onChange={(e) => setExpect(e.target.value)}
        placeholder="docs:Ops/right.md"
      />
      <button type="submit" disabled={expect.trim() === ""}>
        {t("Add to evals")}
      </button>
      {error && <p role="alert">{error}</p>}
    </form>
  );
}

// csvCell quotes a cell, and makes one a spreadsheet would run as a formula plain text.
export function csvCell(v: string | number | boolean): string {
  let s = String(v);
  if (/^[=+\-@\t\r]/.test(s)) s = "'" + s;
  return `"${s.replace(/"/g, '""')}"`;
}

// reviewCSV is the review list exactly as shown (SB-2505): a row per document the steward
// can open, and those they can't only as a count with their owners, never a title.
export function reviewCSV(list: Pick<ReviewData, "items" | "hidden">): string {
  const rows: (string | number | boolean)[][] = [
    [
      "title",
      "cite",
      "cited_30_days",
      "age_days",
      "marked_wrong",
      "reported_outdated",
      "owner_gone",
      "owners",
    ],
  ];
  for (const r of list.items)
    rows.push([
      r.title ?? r.cite,
      r.cite,
      r.cited,
      r.age_days ?? "",
      r.flagged,
      r.outdated ?? 0,
      r.owner_gone === true,
      "",
    ]);
  if (list.hidden.length > 0) {
    const owners = Array.from(
      new Set(list.hidden.flatMap((h) => (h.owner ? [h.owner] : []))),
    ).join("; ");
    rows.push([
      tn(
        list.hidden.length,
        "{n} more document you can't open",
        "{n} more documents you can't open",
      ),
      "",
      "",
      "",
      "",
      "",
      "",
      owners,
    ]);
  }
  return rows.map((r) => r.map(csvCell).join(",")).join("\r\n") + "\r\n";
}

export function ReviewList({
  space,
  fetcher,
  onSuggestTerm,
}: {
  space: string;
  fetcher?: Fetch;
  onSuggestTerm?: (term: DefinedTerm) => void;
}) {
  const [list, setList] = useState<ReviewData>({ items: [], hidden: [] });
  const [bump, setBump] = useState(0);
  const [picked, setPicked] = useState<string[]>([]);
  const retired = (cite: string) => {
    setList((l) => ({ ...l, items: l.items.filter((x) => x.cite !== cite) }));
    setBump((b) => b + 1);
  };
  const [reload, setReload] = useState(0);
  useEffect(() => {
    const load = () => void reviewList(space, fetcher).then(setList);
    load();
    const timer = window.setInterval(load, Refresh);
    return () => window.clearInterval(timer);
  }, [space, fetcher, reload]);
  const download = () => {
    const url = URL.createObjectURL(
      new Blob([reviewCSV(list)], { type: "text/csv;charset=utf-8" }),
    );
    const a = document.createElement("a");
    a.href = url;
    a.download = `review-${space}.csv`;
    a.click();
    URL.revokeObjectURL(url);
  };
  return (
    <section aria-label={t("Documents to review")}>
      <h2>
        {t("Documents to review")}
        <Count n={list.items.length + list.hidden.length} />
      </h2>
      {(list.items.length > 0 || list.hidden.length > 0) && (
        <button type="button" onClick={download}>
          {t("Download CSV")}
        </button>
      )}
      {list.usage && <UsageLine u={list.usage} />}
      {list.teams && list.teams.length > 0 && <TeamsTable teams={list.teams} />}
      {list.freshness && <FreshnessLine f={list.freshness} />}
      <DefinedTerms terms={list.terms ?? []} onSuggest={onSuggestTerm} />
      {list.found_nothing && (
        <FoundNothingLine
          f={list.found_nothing}
          space={space}
          fetcher={fetcher}
        />
      )}
      <BulkActions
        space={space}
        cites={picked}
        fetcher={fetcher}
        onDone={(ok) => {
          setList((l) => ({
            ...l,
            items: l.items.filter((x) => !ok.includes(x.cite)),
          }));
          setPicked((p) => p.filter((c) => !ok.includes(c)));
          setBump((b) => b + 1);
        }}
      />
      {list.items.length === 0 && list.hidden.length === 0 && (
        <p>
          {t(
            "Nothing to review: no relied-on document here is stale or marked wrong.",
          )}
        </p>
      )}
      {list.items.length > 0 && (
        <ul className="saved-list">
          {list.items.map((r) => (
            <li key={r.cite}>
              {!r.question && (
                <input
                  type="checkbox"
                  aria-label={t("Select {name}", { name: r.title ?? r.cite })}
                  checked={picked.includes(r.cite)}
                  onChange={(e) =>
                    setPicked((p) =>
                      e.target.checked
                        ? [...p, r.cite]
                        : p.filter((c) => c !== r.cite),
                    )
                  }
                />
              )}{" "}
              {r.url ? (
                <a
                  href={r.url}
                  target="_blank"
                  rel="noopener noreferrer"
                  aria-label={t("{name}, source {cite}, opens in a new tab", {
                    name: r.title ?? r.cite,
                    cite: r.cite,
                  })}
                >
                  {r.title ?? r.cite}
                </a>
              ) : (
                <span>{r.title ?? r.cite}</span>
              )}
              <span className="meta">
                {" "}
                ·{" "}
                {tn(
                  r.cited,
                  "cited {n} time in 30 days",
                  "cited {n} times in 30 days",
                )}
                {r.age_days !== undefined
                  ? ` · ${tn(r.age_days, "{n} day old", "{n} days old")}`
                  : ""}
                {r.flagged > 0
                  ? ` · ${tn(r.flagged, "marked wrong {n} time", "marked wrong {n} times")}`
                  : ""}
                {r.outdated
                  ? ` · ${tn(r.outdated, "reported out of date {n} time", "reported out of date {n} times")}`
                  : ""}
                {r.unhelpful
                  ? ` · ${tn(r.unhelpful, "rated unhelpful {n} time since its review", "rated unhelpful {n} times since its review")}`
                  : ""}
                {r.owner_gone
                  ? ` · ${t("owner gone: find it a new owner")}`
                  : ""}
                {r.sources_moved
                  ? ` · ${tn(r.sources_moved, "{n} of its sources changed or is gone", "{n} of its sources changed or are gone")}`
                  : ""}
              </span>
              {r.copies && r.copies.length > 0 && (
                <span className="meta">
                  {" "}
                  · {t("the same text is also at:")}{" "}
                  {r.copies.map((c, i) => (
                    <span key={c.cite}>
                      {i > 0 ? ", " : ""}
                      {c.url ? (
                        <a
                          href={c.url}
                          target="_blank"
                          rel="noopener noreferrer"
                          aria-label={t(
                            "Copy: {name}, source {cite}, opens in a new tab",
                            { name: c.title ?? c.cite, cite: c.cite },
                          )}
                        >
                          {c.title ?? c.cite}
                        </a>
                      ) : (
                        <span>{c.title ?? c.cite}</span>
                      )}
                    </span>
                  ))}
                </span>
              )}
              {r.owner_gone && (
                <Caretaker
                  space={space}
                  item={r}
                  fetcher={fetcher}
                  onDone={() => setReload((n) => n + 1)}
                />
              )}
              {r.wider !== undefined && r.wider > 0 && r.question && (
                <Narrow space={space} item={r} fetcher={fetcher} />
              )}
              {!r.owner_gone &&
                !(r.wider !== undefined && r.wider > 0) &&
                !(r.copies && r.copies.length > 0) && (
                  <MarkReviewed
                    space={space}
                    item={r}
                    fetcher={fetcher}
                    onDone={() =>
                      setList((l) => ({
                        ...l,
                        items: l.items.filter((x) => x.cite !== r.cite),
                      }))
                    }
                  />
                )}
              {!r.question && (
                <Retire
                  space={space}
                  cite={r.cite}
                  name={r.title ?? r.cite}
                  fetcher={fetcher}
                  onDone={() => retired(r.cite)}
                />
              )}
              {!r.question && (
                <DraftFix space={space} cite={r.cite} fetcher={fetcher} />
              )}
              {r.reports && r.reports.length > 0 && (
                <AddToEvals space={space} item={r} fetcher={fetcher} />
              )}
            </li>
          ))}
        </ul>
      )}
      {list.hidden.length > 0 && (
        <p className="refused">
          {tn(
            list.hidden.length,
            "{n} more document you can't open needs review",
            "{n} more documents you can't open need review",
          )}
          {list.hidden.some((h) => h.owner_gone)
            ? `, ${t("{n} of them with no owner", { n: list.hidden.filter((h) => h.owner_gone).length })}`
            : ""}
          {list.hidden.some((h) => h.owner)
            ? `; ${t("ask their owners: {owners}", { owners: Array.from(new Set(list.hidden.flatMap((h) => (h.owner ? [h.owner] : [])))).join(", ") })}`
            : ""}
          .
        </p>
      )}
      {list.glossary_flagged && list.glossary_flagged.length > 0 && (
        <p className="refused">
          {t(
            "These glossary terms read like instructions to the model, so they aren't used: {terms}. Propose a plain meaning for each.",
            {
              terms: list.glossary_flagged.join(", "),
            },
          )}
        </p>
      )}
      {list.feedback && <FeedbackLine f={list.feedback} />}
      <ConflictsLine
        items={list.conflicts ?? []}
        hidden={list.conflicts_hidden ?? 0}
      />
      <StartHereStale
        items={list.start_here ?? []}
        hidden={list.start_here_hidden ?? 0}
      />
      {list.evals_to_check && list.evals_to_check.length > 0 && (
        <section aria-label={t("Eval cases to check")}>
          <h3>{t("Eval cases to check")}</h3>
          <ul className="saved-list">
            {list.evals_to_check.map((c) => (
              <li key={c.id}>
                {c.question}
                <span className="meta">
                  {" "}
                  ·{" "}
                  {c.check === "gone"
                    ? t("the document it expects is gone")
                    : t("the document it expects has a new version")}
                </span>
              </li>
            ))}
          </ul>
        </section>
      )}
      <SameNames groups={list.same_name ?? []} />
      <ComingDue space={space} fetcher={fetcher} />
      <TestQuestions space={space} fetcher={fetcher} />
      <NeverCited
        space={space}
        fetcher={fetcher}
        onRetired={() => setBump((b) => b + 1)}
      />
      <RetiredDocs space={space} fetcher={fetcher} bump={bump} />
      {list.personal_data !== undefined && list.personal_data > 0 && (
        <p className="personal">
          {tn(
            list.personal_data,
            "{n} document in this space holds personal data (an IBAN, a card number or a national ID number). Answers and snippets show only the last four characters; check that the space is the right place for it.",
            "{n} documents in this space hold personal data (an IBAN, a card number or a national ID number). Answers and snippets show only the last four characters; check that the space is the right place for them.",
          )}
        </p>
      )}
    </section>
  );
}
