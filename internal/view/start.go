// SPDX-License-Identifier: GPL-3.0-or-later
package view

import (
	"encoding/json"
	"net/http"
)

// StartForm is what's being asked before there's a town: which game, the
// choices for a new one, or a look at what the seed made. The page and the
// terminal draw the same form (docs/plans/release-and-tools.md, G1), and
// everything on it is a command that can be typed too.
type StartForm struct {
	Page    string        `json:"page"` // It changes when the form asks something else.
	Title   string        `json:"title"`
	Lines   []string      `json:"lines,omitempty"` // To read before choosing.
	Note    string        `json:"note,omitempty"`  // What the last choice came to, when it needs saying.
	Fields  []StartField  `json:"fields,omitempty"`
	Buttons []StartOption `json:"buttons"`
}

// StartField is one choice: boxes to tick, and perhaps a slider or a number.
type StartField struct {
	Group   string        `json:"group,omitempty"` // The heading it goes under.
	Title   string        `json:"title"`
	Says    string        `json:"says"`           // The present pick, in words.
	Note    string        `json:"note,omitempty"` // What it means in play.
	Many    bool          `json:"many,omitempty"` // Any number of boxes, not just one.
	Options []StartOption `json:"options,omitempty"`
	Number  *StartNumber  `json:"number,omitempty"`
	Text    *StartText    `json:"text,omitempty"`
	Fields  []StartField  `json:"fields,omitempty"` // Choices of its own, folded away until they're wanted.
}

// StartText is a word or two of the player's own, such as a name.
type StartText struct {
	Command string `json:"command"` // Sent with the words after it.
	Label   string `json:"label"`
	Now     string `json:"now"`
}

// StartOption is a box or a button, and the command it sends.
type StartOption struct {
	Label  string `json:"label"`
	Value  string `json:"value"`
	Ticked bool   `json:"ticked,omitempty"`
	Action bool   `json:"action,omitempty"` // A button among the boxes, never ticked.
	Main   bool   `json:"main,omitempty"`   // The button that goes on.
	Hear   string `json:"hear,omitempty"`   // A piece of music to hear before choosing: where it is.
	Image  string `json:"image,omitempty"`  // A picture beside the words, such as a figure on the map.
	// The words in a ticked line that can be flipped for another, each with
	// a row of its own under it.
	Slots []StartSlot `json:"slots,omitempty"`
}

// StartSlot is a word in a line that can be flipped: Back and On are the
// commands for the word before it and after it in its list.
type StartSlot struct {
	Word string `json:"word"`
	Back string `json:"back"`
	On   string `json:"on"`
	Of   int    `json:"of"` // How many words it can be.
}

// StartNumber is a number to slide to, or to type when there's no Max.
type StartNumber struct {
	Command string `json:"command"` // Sent with the number after it.
	Label   string `json:"label"`
	Unit    string `json:"unit,omitempty"`
	Min     int64  `json:"min"`
	Max     int64  `json:"max,omitempty"`
	Now     int64  `json:"now"`
	On      bool   `json:"on,omitempty"` // The number is the present pick.
}

// startForm answers with the form the game is asking now, or null. It's read
// on the game's input loop, which is also what changes it.
func (t *Terminal) startForm(w http.ResponseWriter, r *http.Request) {
	var form *StartForm
	done := make(chan struct{})
	select {
	case t.Input <- TerminalInput{Serve: func() {
		defer close(done)
		if t.Form != nil {
			form = t.Form()
		}
	}}:
		<-done
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(form)
	case <-r.Context().Done():
	case <-t.Done:
		http.Error(w, "The game has ended.", http.StatusGone)
	}
}
