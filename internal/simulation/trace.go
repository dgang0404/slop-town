package simulation

// TraceLine is one catalog line the simulation used: its ID, the text as the
// catalog gave it (slots still in braces), and whether the catalog had none
// so the code's own fallback was used.
type TraceLine struct {
	Values   string // Exact slot values, separated by NUL, in template order.
	ID       string
	Text     string
	Fallback bool
	Pack     string // The pack whose voice told it, or "" for the base game's own line.
}

// Trace, when set, is told of every catalog line the simulation uses. It's a
// developer tool, for the marked printouts (docs/plans/full-town-cleanup.md):
// nothing in play reads it, and leaving it nil changes nothing. Like
// ApplyBundledLexicon, it's set from outside the simulation.
var Trace func(TraceLine)

// TraceNote is something the marked copy lists under a turn that isn't words
// on the screen: a roll, a feeling changing, why a wait stopped.
type TraceNote struct {
	Kind string // "roll" and so on.
	Text string // As the developer reads it, with people by name.
}

// Note, when set, is told of each such thing as it happens. Like Trace, it's
// for the marked printouts only, and leaving it nil changes nothing.
var Note func(TraceNote)
