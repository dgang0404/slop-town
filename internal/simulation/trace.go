package simulation

// TraceLine is one catalog line the simulation used: its ID, the text as the
// catalog gave it (slots still in braces), and whether the catalog had none
// so the code's own fallback was used.
type TraceLine struct {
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
