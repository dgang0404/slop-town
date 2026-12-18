package main

import (
	"bytes"
	"fmt"
	"io"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/dgang0404/slop-town/internal/simulation"
)

// markedCopy writes everything the player sees, unchanged, and keeps a marked
// copy beside it for the developers: before each sentence the catalog line it
// came from (and the pack, if a pack told it), ⟨fallback ID⟩ where the code's
// own words stood in, ⟨go⟩ for prose that came from no catalog line, each
// filled slot in braces with its slot's name, {damp ← ~wet}, and each turn's
// number, time and how long it took. Nothing here changes play
// (docs/plans/full-town-cleanup.md, "marked printouts").
type markedCopy struct {
	mu      sync.Mutex
	out     io.Writer // What the player sees.
	file    io.Writer // The marked copy.
	pending bytes.Buffer
	used    []simulation.TraceLine
	seen    map[simulation.TraceLine]bool
	notes   []simulation.TraceNote // This turn's rolls and the like, once each.
	turns   int
	header  string
	slow    []string
}

// slowTurn is how long a turn may take before the marked copy lists it.
const slowTurn = 250 * time.Millisecond

func newMarkedCopy(out, file io.Writer) *markedCopy {
	return &markedCopy{out: out, file: file, seen: map[simulation.TraceLine]bool{}}
}

func (m *markedCopy) Write(p []byte) (int, error) {
	m.mu.Lock()
	m.pending.Write(p)
	m.mu.Unlock()
	return m.out.Write(p)
}

// record is the simulation's trace: a catalog line it used.
func (m *markedCopy) record(line simulation.TraceLine) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if !m.seen[line] {
		m.seen[line] = true
		m.used = append(m.used, line)
	}
}

// note is the simulation's other trace: a roll or the like, listed under the
// turn it happened in.
func (m *markedCopy) note(n simulation.TraceNote) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if !slices.Contains(m.notes, n) {
		m.notes = append(m.notes, n)
	}
}

// mostNotes is how many notes a turn lists; a long wait can roll hundreds.
const mostNotes = 30

// noteLines are a turn's notes as the marked copy shows them.
func (m *markedCopy) noteLines() string {
	var out strings.Builder
	for i, n := range m.notes {
		if i == mostNotes {
			fmt.Fprintf(&out, "⟦… and %d more⟧\n", len(m.notes)-mostNotes)
			break
		}
		fmt.Fprintf(&out, "⟦%s · %s⟧\n", n.Kind, n.Text)
	}
	return out.String()
}

// acted notes a turn taken, with the town's clock after it and how long it took.
// The request ID is the one the save files the turn under.
func (m *markedCopy) acted(request, clock, timeOfDay string, took time.Duration) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.turns++
	when := strings.TrimSpace(clock + " " + timeOfDay)
	m.header = fmt.Sprintf("⟦turn %d · request %s · %s · %d ms⟧", m.turns, request, cmpOr(when, "no clock"), took.Milliseconds())
	if took > slowTurn {
		m.slow = append(m.slow, fmt.Sprintf("turn %d (request %s): %d ms", m.turns, request, took.Milliseconds()))
	}
}

func cmpOr(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

// flush marks what was written since the last flush and adds it to the copy.
func (m *markedCopy) flush() {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.pending.Len() == 0 {
		return
	}
	text := m.pending.String()
	marked := markText(text, m.used)
	if m.header != "" { // After the command it belongs to, if it was echoed.
		header := m.header + "\n" + m.noteLines() // Rolls before the first turn are the town being made.
		if rest, ok := strings.CutPrefix(marked, "\n> "); ok {
			command, after, _ := strings.Cut(rest, "\n")
			marked = "\n> " + command + "\n" + header + after
		} else {
			marked = header + marked
		}
	}
	io.WriteString(m.file, marked)
	m.pending.Reset()
	m.used, m.header, m.notes = nil, "", nil
	clear(m.seen)
}

// close flushes the last turn and lists the slow ones.
func (m *markedCopy) close() {
	m.flush()
	m.mu.Lock()
	defer m.mu.Unlock()
	if len(m.slow) > 0 {
		fmt.Fprintf(m.file, "\n⟦slow turns, over %d ms⟧\n", slowTurn.Milliseconds())
		for _, s := range m.slow {
			fmt.Fprintln(m.file, "⟦"+s+"⟧")
		}
	}
}

var slotPattern = regexp.MustCompile(`\{~?[a-zA-Z0-9_:-]+\}`)

type lineMatch struct {
	start, end int
	tag        string
	slots      []slotMatch
	weight     int // Letters in the line's own words: longer wins an overlap.
}

// slotMatch is where a filled slot shows, and the slot's name: a word
// list's with its ~, as in {~wet}, or a value's, as in {street}.
type slotMatch struct {
	start, end int
	name       string
}

// markText puts each used line's tag before where it shows in text, and
// braces round its slots. Lines that are prose but came from no catalog line
// get ⟨go⟩.
func markText(text string, used []simulation.TraceLine) string {
	var matches []lineMatch
	for _, line := range used {
		re, weight := linePattern(line.Text)
		if line.Values != "" {
			parts := slotPattern.Split(strings.TrimSpace(line.Text), -1)
			values := strings.Split(line.Values, "\x00")
			if len(parts) == len(values)+1 {
				var pat strings.Builder
				pat.WriteString("(?i)")
				for i, v := range values {
					lit := regexp.QuoteMeta(parts[i])
					if strings.HasSuffix(lit, "the ") || strings.HasSuffix(lit, "The ") {
						lit = lit[:len(lit)-4] + "(?:the )?"
					}
					pat.WriteString(lit + "(" + regexp.QuoteMeta(v) + ")")
				}
				pat.WriteString(regexp.QuoteMeta(parts[len(values)]))
				re = regexp.MustCompile(pat.String())
				weight = len(pat.String()) + len(text) // Exact fillings beat guesses.
			}
		}
		if re == nil {
			continue
		}
		tag := line.ID
		if line.Fallback {
			tag = "fallback " + line.ID
		}
		if line.Pack != "" {
			tag += " · " + line.Pack // Whose words won, when packs stack.
		}
		tag = "⟨" + tag + "⟩"
		names := slotPattern.FindAllString(strings.TrimSpace(line.Text), -1)
		for _, loc := range re.FindAllStringSubmatchIndex(text, -1) {
			lm := lineMatch{start: loc[0], end: loc[1], tag: tag, weight: weight}
			for i := 2; i+1 < len(loc); i += 2 {
				if loc[i] >= 0 && loc[i+1] > loc[i] && (i-2)/2 < len(names) {
					name := strings.Trim(names[(i-2)/2], "{}")
					lm.slots = append(lm.slots, slotMatch{loc[i], loc[i+1], name})
				}
			}
			matches = append(matches, lm)
		}
	}
	slices.SortStableFunc(matches, func(a, b lineMatch) int { return b.weight - a.weight })
	var kept []lineMatch
	for _, lm := range matches {
		if !slices.ContainsFunc(kept, func(k lineMatch) bool { return lm.start < k.end && k.start < lm.end }) {
			kept = append(kept, lm)
		}
	}
	type insert struct {
		at   int
		text string
		rank int // At one place: closing braces, then tags, then opening braces.
	}
	var inserts []insert
	for _, k := range kept {
		inserts = append(inserts, insert{k.start, k.tag, 1})
		for _, s := range k.slots {
			inserts = append(inserts, insert{s.start, "{", 2}, insert{s.end, " ← " + s.name + "}", 0})
		}
	}
	slices.SortStableFunc(inserts, func(a, b insert) int {
		if a.at != b.at {
			return a.at - b.at
		}
		return a.rank - b.rank
	})
	var out strings.Builder
	at := 0
	for _, in := range inserts {
		out.WriteString(text[at:in.at])
		out.WriteString(in.text)
		at = in.at
	}
	out.WriteString(text[at:])
	lines := strings.Split(out.String(), "\n")
	for i, l := range lines {
		if !strings.Contains(l, "⟨") && !strings.HasPrefix(l, "⟦") && isProse(l) {
			lines[i] = "⟨go⟩" + l
		}
	}
	return strings.Join(lines, "\n")
}

// linePattern turns a catalog line into a pattern for the text it makes: its
// slots match anything on the line, a "the " before a slot may have gone (a
// person's own name takes none), and its first letter may have been
// capitalised. A line with too few words of its own matches nothing.
func linePattern(body string) (*regexp.Regexp, int) {
	body = strings.TrimSpace(body)
	parts := slotPattern.Split(body, -1)
	weight := 0
	for _, p := range parts {
		for _, r := range p {
			if unicode.IsLetter(r) {
				weight++
			}
		}
	}
	if weight < 8 {
		return nil, 0
	}
	var pat strings.Builder
	for i, p := range parts {
		beforeSlot := i < len(parts)-1
		the := ""
		if beforeSlot && (strings.HasSuffix(p, "the ") || strings.HasSuffix(p, "The ")) {
			p, the = p[:len(p)-4], "(?:[Tt]he )?"
		}
		lit := regexp.QuoteMeta(p)
		if r, size := utf8.DecodeRuneInString(p); i == 0 && unicode.IsLetter(r) {
			lit = "[" + string(unicode.ToUpper(r)) + string(unicode.ToLower(r)) + "]" + regexp.QuoteMeta(p[size:])
		}
		if i == 0 && p == "" && the != "" {
			the = "(?:[Tt]he )?"
		}
		pat.WriteString(lit + the)
		// A slot never starts with a space. One that ends the line runs to the
		// end of its sentence, and one that starts it stops at a colon or a
		// dot, so it doesn't reach back over a label.
		switch {
		case !beforeSlot:
		case i == len(parts)-2 && parts[len(parts)-1] == "":
			pat.WriteString(`([^\s.!?”][^\n.!?”]*)`)
		case i == 0 && p == "":
			pat.WriteString(`([^\s:·.!?][^\n:·.!?]*?)`)
		default:
			pat.WriteString(`([^\s][^\n]*?)`)
		}
	}
	re, err := regexp.Compile(pat.String())
	if err != nil {
		return nil, 0
	}
	return re, weight
}

// isProse reports whether a line reads as words rather than a map, a menu's
// key hint or a typed command.
func isProse(line string) bool {
	trimmed := strings.TrimSpace(line)
	if trimmed == "" || strings.HasPrefix(trimmed, "> ") {
		return false
	}
	words := 0
	for _, w := range strings.Fields(trimmed) {
		letters := 0
		for _, r := range w {
			if unicode.IsLetter(r) {
				letters++
			}
		}
		if letters >= 2 {
			words++
		}
	}
	return words >= 2
}

// unmark takes the marks out of a marked copy, which gives back what the
// player saw.
func unmark(marked string) string {
	var lines []string
	for _, l := range strings.Split(marked, "\n") {
		if strings.HasPrefix(l, "⟦") {
			continue
		}
		lines = append(lines, l)
	}
	s := strings.Join(lines, "\n")
	s = regexp.MustCompile(`⟨[^⟩]*⟩`).ReplaceAllString(s, "")
	s = regexp.MustCompile(` ← [^{}]*\}`).ReplaceAllString(s, "}")
	return strings.NewReplacer("{", "", "}", "").Replace(s)
}
