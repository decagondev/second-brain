package onboard

// Facts are what the cell knows a person did, gathered as them now (SB-9402).
type Facts struct {
	Asked, OpenedSource, Saved, ChoseNotifications bool
	// ChatApp says the cell has a chat app, and AskedInChat that they asked from it.
	ChatApp, AskedInChat bool
	// MCP says the cell's MCP endpoint is on, and ConnectedAITool that they used it.
	MCP, ConnectedAITool bool
	// Steward says they steward at least one space, with what they did there.
	Steward                                        bool
	OpenedReview, SetStartHere, Suggested, Replied bool
}

// Item is one line of the getting-started checklist.
type Item struct {
	ID     string `json:"id"`
	Title  string `json:"title"`
	Done   bool   `json:"done"`
	Manual string `json:"manual"` // the manual section that teaches it
}

// Checklist is a person's getting-started checklist: three to six items for a member,
// then the steward's when they steward a space, ordered by the value each gives.
type Checklist struct {
	Role   string `json:"role"` // member or steward
	Items  []Item `json:"items"`
	Done   int    `json:"done"`
	Hidden bool   `json:"hidden"`
}

// ChecklistOf builds the checklist from facts; hidden is the person's choice.
func ChecklistOf(f Facts, hidden bool) Checklist {
	items := []Item{
		{"ask", "Ask a question", f.Asked, "sb-ask.3.md#getting-started"},
		{"source", "Open a source from an answer", f.OpenedSource, "sb-ask.3.md#getting-started"},
		{"save", "Save an answer", f.Saved, "sb-ask.3.md#getting-started"},
		{"notifications", "Choose your notifications", f.ChoseNotifications, "sb-ask.3.md#getting-started"},
	}
	if f.ChatApp {
		items = append(items, Item{"chat", "Ask from your chat app", f.AskedInChat, "sb-ask.3.md#getting-started"})
	}
	if f.MCP {
		items = append(items, Item{"ai-tool", "Connect an AI tool", f.ConnectedAITool, "sb-ask.3.md#getting-started"})
	}
	role := "member"
	if f.Steward {
		role = "steward"
		items = append(items,
			Item{"review", "Open your review queue", f.OpenedReview, "sb-ask.3.md#getting-started"},
			Item{"start-here", "Set your start-here list", f.SetStartHere, "sb-ask.3.md#getting-started"},
			Item{"suggested", "Add three suggested questions", f.Suggested, "sb-ask.3.md#getting-started"},
			Item{"reply", "Answer a question waiting for you", f.Replied, "sb-ask.3.md#getting-started"})
	}
	c := Checklist{Role: role, Items: items, Hidden: hidden}
	for _, it := range items {
		if it.Done {
			c.Done++
		}
	}
	return c
}

// Complete says every item is done.
func (c Checklist) Complete() bool { return c.Done == len(c.Items) }

// SpaceStarters are the starter questions one space offers a person (SB-9403).
type SpaceStarters struct {
	Space    string    `json:"space"`
	Starters []Starter `json:"starters"`
}

// Starter mirrors ask.Starter, so this package needs nothing of ask.
type Starter struct {
	Question string `json:"question"`
	From     string `json:"from"`
}
