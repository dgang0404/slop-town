// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
	"strings"
)

// What happens in a grown-up's bed besides the steps: what each likes, how
// hard they like it, whether they can hold, and whether they can go again
// after coming. Likes are compatibility, not a score: holding, trying and
// coming when it comes are all fine, and what matters is whether the other
// wanted that. Holding and going again use earned strength, walking
// endurance, deft hands and how tired they are, so no one stat decides it.
// Stamina is not picked at the new game. The same for the player and the
// townsfolk. A child is left out.

const closeBedVersion = 282

var closeLikeKinds = []string{"slow", "kiss", "lead", "led", "words", "look", "hold", "try"}
var closePaceKinds = []string{"gentle", "even", "hard"}

func (b *Town) closeBed() bool {
	return b.closeCompany() && b.ContentVersion >= closeBedVersion
}

func closeLikeOK(like string) bool { return slices.Contains(closeLikeKinds, like) }
func closePaceOK(pace string) bool { return slices.Contains(closePaceKinds, pace) }
func closePlayOK(kind string) bool { return slices.Contains(playKinds, kind) }

// CloseLikeKinds, ClosePaceKinds and ClosePlayKinds are what a player can
// pick, in the order they're offered.
func CloseLikeKinds() []string { return slices.Clone(closeLikeKinds) }
func ClosePaceKinds() []string { return slices.Clone(closePaceKinds) }
func ClosePlayKinds() []string { return slices.Clone(playKinds) }

func (b *Town) closeLikeOf(id string) string {
	if !b.hasWordList("cl_likes") {
		return ""
	}
	if like := b.Entities[id].CloseLike; closeLikeOK(like) {
		return like
	}
	if id == b.playerID() {
		if like := b.asked().CloseLike; closeLikeOK(like) {
			return like
		}
	}
	return b.pickWord("cl_likes", "close/like/"+id)
}

func (b *Town) closePaceOf(id string) string {
	if !b.closeBed() {
		return ""
	}
	if pace := b.Entities[id].ClosePace; closePaceOK(pace) {
		return pace
	}
	if id == b.playerID() {
		if pace := b.asked().ClosePace; closePaceOK(pace) {
			return pace
		}
	}
	return closePaceKinds[b.rangeFor("close/pace/"+id, 0, len(closePaceKinds)-1)]
}

func (b *Town) closePlayOf(id string) string {
	if play := b.Entities[id].ClosePlay; closePlayOK(play) {
		return play
	}
	if id == b.playerID() {
		if play := b.asked().ClosePlay; closePlayOK(play) {
			return play
		}
	}
	return ""
}

// closeFit is how well these two's likes and pace match what happened. A
// match warms the evening; a miss is a different want, not a fault.
func (b *Town) closeFit(a, z string) int {
	if !b.closeBed() {
		return 0
	}
	s := b.closeOf(a, z)
	fit := 0
	if b.closeLikeOf(a) != "" && b.closeLikeOf(a) == b.closeLikeOf(z) {
		fit++
	}
	if b.closePaceOf(a) != "" && b.closePaceOf(a) == b.closePaceOf(z) {
		fit++
	}
	held := func(id string) bool { return s != nil && slices.Contains(s.Held, id) }
	tried := func(id string) bool { return s != nil && (slices.Contains(s.Held, id) || slices.Contains(s.Tried, id)) }
	for _, pair := range [][2]string{{a, z}, {z, a}} {
		switch b.closeLikeOf(pair[0]) {
		case "hold":
			if held(pair[1]) {
				fit++
			}
		case "try":
			if tried(pair[1]) {
				fit++
			}
		}
	}
	return fit
}

// closeBedMods are the earned and current modifiers for holding and going
// again. Strength, walking endurance, deft hands and tiredness all count,
// so one high stat is not enough on its own.
func (b *Town) closeBedMods(id string) []int {
	e := b.Entities[id]
	return []int{modifier(b.strengthNow(e)), e.EnduranceBouts, modifier(e.Coordination), -e.Fatigue}
}

func (b *Town) closeCanHold(id, other string, try int) bool {
	target := b.rangeFor("close/hold/"+id, 11, 15) - try
	mods := append(b.closeBedMods(id), try)
	return b.check(fmt.Sprintf("close/hold/%s/%s/%d", id, other, try), uint64(max(b.now, 1)), target, mods...)
}

func (b *Town) closeCanAgain(id, other string, try int) bool {
	target := b.rangeFor("close/again/"+id, 12, 16) - try
	mods := append(b.closeBedMods(id), try)
	return b.check(fmt.Sprintf("close/again/%s/%s/%d", id, other, try), uint64(max(b.now, 1)), target, mods...)
}

// closeTries is how many times someone may try to hold or go again. Each
// try is a little easier than the last.
func (b *Town) closeTries(id, what string) int {
	return b.rangeFor("close/"+what+"-tries/"+id, 2, 4)
}

func (b *Town) closeWantsHold(id string) bool {
	like := b.closeLikeOf(id)
	return like == "hold" || like == "try"
}

func (b *Town) closeResolveHold(s *CloseScene) {
	if s == nil || !b.closeBed() {
		return
	}
	s.Held, s.Tried, s.Came = nil, nil, nil
	for _, pair := range [][2]string{{s.A, s.Z}, {s.Z, s.A}} {
		id, other := pair[0], pair[1]
		if !b.closeWantsHold(id) && !b.closeWantsHold(other) {
			s.Came = append(s.Came, id)
			continue
		}
		s.Tried = append(s.Tried, id)
		held := false
		for try := 0; try < b.closeTries(id, "hold"); try++ {
			if b.closeCanHold(id, other, try) {
				held = true
				break
			}
		}
		if held {
			s.Held = append(s.Held, id)
		} else {
			s.Came = append(s.Came, id) // Couldn't hold: they come then, and the evening goes on.
		}
	}
}

func (b *Town) closeResolveAgain(s *CloseScene) {
	if s == nil || !b.closeBed() || s.Rounds > 0 {
		return
	}
	s.Ready = nil
	for _, pair := range [][2]string{{s.A, s.Z}, {s.Z, s.A}} {
		id, other := pair[0], pair[1]
		for try := 0; try < b.closeTries(id, "again"); try++ {
			if b.closeCanAgain(id, other, try) {
				s.Ready = append(s.Ready, id)
				break
			}
		}
	}
	s.Again = slices.Contains(s.Ready, s.A) && slices.Contains(s.Ready, s.Z)
}

func (b *Town) closeBedEnter(s *CloseScene) {
	if s == nil || !b.closeBed() || !s.Full {
		if s != nil && b.closeBed() && s.Step == 5 {
			b.closeResolveHold(s)
		}
		if s != nil && b.closeBed() && s.Step == 6 {
			b.closeResolveAgain(s)
		}
		return
	}
	switch s.Step {
	case 5:
		b.closeResolveHold(s)
		b.closeTire(s)
	case 6:
		b.closeResolveAgain(s)
	}
}

func (b *Town) closeTire(s *CloseScene) {
	for _, id := range []string{s.A, s.Z} {
		e := b.Entities[id]
		if e.Kind != Actor {
			continue
		}
		e.Fatigue = min(e.Fatigue+1, fatigueLimit)
		b.Entities[id] = e
	}
}

func (b *Town) closeBedTold(speaker, listener string, step int) string {
	s := b.closeOf(speaker, listener)
	if s == nil || !s.Full || !b.closeBed() {
		return ""
	}
	switch step {
	case 5:
		return b.closeHoldTold(s, speaker, listener)
	case 6:
		finish := b.closeHeldFinish(s, speaker, listener)
		again := b.closeAgainTold(s, speaker, listener)
		return strings.TrimSpace(finish + " " + again)
	}
	return ""
}

func (b *Town) closeHeldFinish(s *CloseScene, speaker, listener string) string {
	if len(s.Held) == 0 || s.Rounds > 0 {
		return ""
	}
	you, them := speaker, listener
	if you != b.playerID() {
		you, them = listener, speaker
	}
	list := ""
	switch {
	case slices.Contains(s.Held, you) && slices.Contains(s.Held, them) && b.hasWordList("cl_held_finish_both"):
		list = "cl_held_finish_both"
	case slices.Contains(s.Held, you) && b.hasWordList("cl_held_finish_you"):
		list = "cl_held_finish_you"
	case slices.Contains(s.Held, them) && b.hasWordList("cl_held_finish_them"):
		list = "cl_held_finish_them"
	}
	if list == "" {
		return ""
	}
	return b.closeWords(speaker, listener, b.pickWord(list, b.closeTalkKey(s, speaker, "finish")))
}

func (b *Town) closeHoldTold(s *CloseScene, speaker, listener string) string {
	you, them := speaker, listener
	if you != b.playerID() {
		you, them = listener, speaker
	}
	heldYou := slices.Contains(s.Held, you)
	heldThem := slices.Contains(s.Held, them)
	list := ""
	switch {
	case heldYou && heldThem && b.hasWordList("cl_hold_both"):
		list = "cl_hold_both"
	case heldYou && b.hasWordList("cl_hold_you"):
		list = "cl_hold_you"
	case heldThem && b.hasWordList("cl_hold_them"):
		list = "cl_hold_them"
	case (slices.Contains(s.Tried, speaker) || slices.Contains(s.Tried, listener)) && b.hasWordList("cl_hold_miss"):
		list = "cl_hold_miss"
	}
	if list == "cl_hold_you" && slices.Contains(s.Came, them) && b.hasWordList("cl_hold_you_they_come") {
		list = "cl_hold_you_they_come"
	}
	if list == "cl_hold_them" && slices.Contains(s.Came, you) && b.hasWordList("cl_hold_them_you_come") {
		list = "cl_hold_them_you_come"
	}
	if list == "" {
		return ""
	}
	return b.closeWords(speaker, listener, b.pickWord(list, b.closeTalkKey(s, speaker, "hold")))
}

func (b *Town) closeAgainTold(s *CloseScene, speaker, listener string) string {
	if s.Rounds > 0 {
		return ""
	}
	list := "cl_again_no"
	if s.Again {
		list = "cl_again_yes"
	} else if len(s.Ready) == 1 {
		list = "cl_again_one"
	}
	if !b.hasWordList(list) {
		return ""
	}
	return b.closeWords(speaker, listener, b.pickWord(list, b.closeTalkKey(s, speaker, "again")))
}

func (b *Town) closeAgainLines(speaker, listener string) []DialogueChoice {
	s := b.closeOf(speaker, listener)
	if s == nil || !b.closeBed() || !s.Again || s.Rounds > 0 || s.Step < 6 {
		return nil
	}
	words := b.closeLine("close-again", "Again?")
	if s.Full {
		if step := b.closeStepLine("close-again", speaker, listener, ""); step != "" {
			words = step
		}
	}
	return []DialogueChoice{{Line: SpeechLine{Topic: "again", Intent: closeIntent, Tone: "plain"}, Words: words}}
}

func (b *Town) closeTakeAgain(a, z string) {
	if b.closeOf(a, z) == nil {
		return
	}
	b.Closes = slices.Clone(b.Closes)
	s := b.closeOf(a, z)
	if !s.Again || s.Rounds > 0 {
		return
	}
	s.Rounds++
	s.Again = false
	s.Held, s.Tried, s.Came, s.Ready = nil, nil, nil, nil
	s.Step = 4 // Back to the harder step, once.
}

func (b *Town) validCloseBed(id string, e SpatialEntity) error {
	if e.CloseLike != "" && (!closeLikeOK(e.CloseLike) || e.Kind != Actor || b.isChild(id)) {
		return fmt.Errorf("invalid bed like for %q", id)
	}
	if e.ClosePace != "" && (!closePaceOK(e.ClosePace) || e.Kind != Actor || b.isChild(id)) {
		return fmt.Errorf("invalid bed pace for %q", id)
	}
	if e.ClosePlay != "" && (!closePlayOK(e.ClosePlay) || e.Kind != Actor || b.isChild(id)) {
		return fmt.Errorf("invalid play kind for %q", id)
	}
	return nil
}

func validSelfClose(s *Self) error {
	if s == nil {
		return nil
	}
	if s.CloseLike != "" && !closeLikeOK(s.CloseLike) {
		return fmt.Errorf("unknown bed like %q", s.CloseLike)
	}
	if s.ClosePace != "" && !closePaceOK(s.ClosePace) {
		return fmt.Errorf("unknown bed pace %q", s.ClosePace)
	}
	if s.ClosePlay != "" && !closePlayOK(s.ClosePlay) {
		return fmt.Errorf("unknown play kind %q", s.ClosePlay)
	}
	return nil
}
