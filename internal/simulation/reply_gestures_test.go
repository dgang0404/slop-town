// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "testing"

// Replies in a voice come with a gesture, as often as the person's nature has it.
func TestReplyGestures(t *testing.T) {
	b := villageAt(t, Easy, 42).town
	porter := "town/" + b.staffPosts()[1].LocalID()
	count := func(outgoing int, voice string) int {
		withTraits(b, porter, func(e *SpatialEntity) { e.Outgoing = outgoing })
		n := 0
		for tick := range int64(200) {
			if b.replyGesture("reply-no-news", voice, porter, tick) != "" {
				n++
			}
		}
		return n
	}
	quiet, outgoing := count(1, "plain"), count(10, "plain")
	if quiet == 0 || outgoing <= quiet || outgoing == 200 {
		t.Fatal("gestures don't follow nature", quiet, outgoing)
	}
	if count(1, "curt") != 200 || b.replyGesture("reply-no-news", "curt", porter, 1) != "doesn't look up" {
		t.Fatal("an irritated reply didn't always show")
	}
	if got := b.gestureMessage("porter", "What's up?", "shrugs", "Not much."); got != "You ask, “What's up?”\nThe porter shrugs. “Not much.”" {
		t.Fatal(got)
	}
	delete(b.Phrases, "gesture-reply-no-news~curt")
	if b.replyGesture("reply-no-news", "curt", porter, 1) != "" {
		t.Fatal("a gesture without its row")
	}
	b.ContentVersion = connectedBeatsVersion
	if b.replyGesture("reply-no-news", "plain", porter, 1) != "" {
		t.Fatal("older town gestured")
	}
}
