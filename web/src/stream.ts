// Streaming an answer (sb-ask(3), Streaming; SB-6401, SB-6402): the steps of an ask as it
// goes, then the checked answer. A step carries no answer text (LAW-34).

export interface SourceCard {
  cite: string;
  title?: string;
  owner?: string;
  lines?: string;
  reviewed?: string;
  space?: string;
  ask_about?: string;
  read_by_model?: boolean;
}

export interface Step {
  step: "rewriting" | "searching" | "checking" | "reranking" | "sources" | "document" | "writing" | "checking_cites";
  count?: number;
  sources?: SourceCard[];
  document?: SourceCard;
}

// readEvents reads server-sent events from a response body, calling on for each.
export async function readEvents(body: ReadableStream<Uint8Array>, on: (event: string, data: unknown) => void): Promise<void> {
  const reader = body.getReader();
  const dec = new TextDecoder();
  let buf = "";
  for (;;) {
    const { value, done } = await reader.read();
    if (done) break;
    buf += dec.decode(value, { stream: true });
    let i: number;
    while ((i = buf.indexOf("\n\n")) >= 0) {
      const block = buf.slice(0, i);
      buf = buf.slice(i + 2);
      let event = "message";
      const data: string[] = [];
      for (const line of block.split("\n")) {
        if (line.startsWith("event: ")) event = line.slice(7);
        else if (line.startsWith("data: ")) data.push(line.slice(6));
      }
      if (data.length === 0) continue;
      try {
        on(event, JSON.parse(data.join("\n")));
      } catch {
        // a malformed event is skipped
      }
    }
  }
}

