// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strconv"
	"strings"
)

// Savings at the bank (owner, 24 December 2026, by the question tool: "anyone
// can put money in and take it out at the bank, a real place with a teller;
// careful natures save, others spend"). No interest. The same for the player
// as for anyone:
//   - At the bank while it's open and a teller is on, anyone grown can put
//     money in (`bank save 10`) and take it out (`bank take out 10`).
//   - Careful townsfolk go to the bank now and then to put away what they
//     don't need to carry, keeping back what they spend from day to day.
//     Anyone with savings who's run short goes to take some out.
//   - Counting money says what's saved.
//
// Money still only goes round: savings are counted in the town's total.

const ActionBank ActionKind = "bank"

const bankKind = "bank"

var bankPhraseIDs = []string{"bank-saved", "bank-taken", "fail-bank", "fail-bank-how", "fail-bank-too-much", "fail-bank-nothing-saved", "money-saved"}

var (
	bankSaverCareful = seededNumber{"bank saver careful", 6, 8} // How careful someone has to be to save, by the town.
	bankSaveEvery    = seededNumber{"bank save every", 3, 7}    // Days between a saver's trips to the bank.
	bankKeepTimes    = seededNumber{"bank keep times", 2, 3}    // A saver keeps this many times what a shopper keeps back on them.
)

// bankHere is the bank someone is in, if it's open with a teller on and they
// can use it.
func (b *Town) bankHere(id string) *Business {
	e := b.Entities[id]
	bz := b.businessAt(e.Placement.Cell)
	if bz == nil || bz.Kind != bankKind || bz.Shut || !b.hasMoney() || b.isChild(id) || !e.aware() || !b.shopOpen(bz, b.now) || !b.staffedNow(bz) {
		return nil
	}
	return bz
}

// bankOpen is an open bank in town, staffed, for a trip there.
func (b *Town) bankOpen(tick int64) *Business {
	for i := range b.Businesses {
		if bz := &b.Businesses[i]; bz.Kind == bankKind && !bz.Shut && b.shopOpen(bz, tick) && b.shopOpen(bz, tick+leastLeft) {
			return bz
		}
	}
	return nil
}

// bankSpare is what someone would put away: all they carry above what they
// keep on them.
func (b *Town) bankSpare(id string) int64 {
	keep := b.minutesOf(id, shopperKeeps) * int64(b.numberOf(id, bankKeepTimes))
	return max(0, b.Entities[id].Money-keep)
}

// bankOptions are the bank's choices for someone in it: what they'd save,
// and taking out what's saved.
func (b *Town) bankOptions(id string) []ActionArgs {
	if b.bankHere(id) == nil {
		return nil
	}
	var out []ActionArgs
	if spare := b.bankSpare(id); spare > 0 {
		out = append(out, ActionArgs{Body: "save " + strconv.FormatInt(spare, 10)})
	}
	if saved := b.Entities[id].Savings; saved > 0 {
		out = append(out, ActionArgs{Body: "take out " + strconv.FormatInt(saved, 10)})
	}
	return out
}

// planBank is putting money in or taking it out at the teller's counter.
func (b *Town) planBank(id, body string) (spatialEffect, *actionFailure) {
	bz := b.bankHere(id)
	if bz == nil {
		return spatialEffect{}, b.actionFail("action_unavailable", "fail-bank", "You can do that at the bank, while it's open.")
	}
	e := b.Entities[id]
	words := strings.Fields(strings.ToLower(body))
	if len(words) < 2 {
		return spatialEffect{}, b.actionFail("action_unavailable", "fail-bank-how", "Say how much: bank save 10, or bank take out 10.")
	}
	n, err := strconv.ParseInt(words[len(words)-1], 10, 64)
	what := strings.Join(words[:len(words)-1], " ")
	if err != nil || n <= 0 || what != "save" && what != "take out" && what != "withdraw" {
		return spatialEffect{}, b.actionFail("action_unavailable", "fail-bank-how", "Say how much: bank save 10, or bank take out 10.")
	}
	vars := map[string]string{"amount": b.amount(n)}
	if what == "save" {
		if n > e.Money {
			vars["amount"] = b.amount(e.Money)
			return spatialEffect{}, &actionFailure{"action_unavailable", b.fillPhrase("fail-bank-too-much", "You have only {amount} on you.", vars)}
		}
		vars["saved"] = b.amount(e.Savings + n)
		return spatialEffect{kind: "money_saved", payload: EventPayload{Delta: n, Shop: bz.FloorID}, entityID: id, entity: e,
			message: b.fillPhrase("bank-saved", "The teller counts out {amount} and writes it in your book. You've {saved} saved.", vars)}, nil
	}
	if e.Savings <= 0 {
		return spatialEffect{}, b.actionFail("action_unavailable", "fail-bank-nothing-saved", "You have nothing saved here.")
	}
	if n > e.Savings {
		vars["amount"] = b.amount(e.Savings)
		return spatialEffect{}, &actionFailure{"action_unavailable", b.fillPhrase("fail-bank-too-much", "You have only {amount} saved.", vars)}
	}
	vars["saved"] = b.amount(e.Savings - n)
	return spatialEffect{kind: "money_taken_out", payload: EventPayload{Delta: n, Shop: bz.FloorID}, entityID: id, entity: e,
		message: b.fillPhrase("bank-taken", "The teller counts {amount} into your hand. You've {saved} left saved.", vars)}, nil
}

// banked moves money between someone's pocket and their savings once it's
// done (notebook.go).
func (b *Town) banked(event Event, e *SpatialEntity) {
	n := event.Payload.Delta
	switch {
	case n <= 0:
	case event.Kind == "money_saved" && e.Money >= n:
		e.Money -= n
		e.Savings += n
		b.keepPokerPurse(event.ActorID, -n)
	case event.Kind == "money_taken_out" && e.Savings >= n:
		e.Savings -= n
		e.Money += n
		b.keepPokerPurse(event.ActorID, n)
	}
}

// saver reports whether someone is careful enough to save.
func (b *Town) saver(id string) bool {
	return b.Entities[id].Careful >= b.number(bankSaverCareful)
}

// bankNeed is what takes a townsperson to the bank today: to save, or to
// take some out. "" if nothing does.
func (b *Town) bankNeed(id string, day int64) string {
	e := b.Entities[id]
	if id == b.playerID() || b.isChild(id) || e.Dead || !b.hasMoney() {
		return ""
	}
	if e.Savings > 0 && e.Money < b.minutesOf(id, shopperKeeps) {
		return "take out"
	}
	every := int64(b.numberOf(id, bankSaveEvery))
	if b.saver(id) && b.bankSpare(id) > 0 && (day+int64(seededSample(b.Seed, "bank/day/"+id, 0)%uint64(every)))%every == 0 {
		return "save"
	}
	return ""
}

// bankErrand is the bank, as where someone goes today, when they need it.
func (b *Town) bankErrand(id string, tick int64) string {
	if b.bankNeed(id, townDay(tick)) == "" {
		return ""
	}
	if bz := b.bankOpen(tick); bz != nil {
		own, _, _, _, _ := b.workShiftOf(id)
		if own != bz.FloorID {
			return bz.FloorID
		}
	}
	return ""
}

// bankTurn is a townsperson at the bank on an errand there: saving what
// they'd put away, or taking out enough to be going on with.
func (b *Town) bankTurn(id string, e SpatialEntity, place string, tick int64, act func(Proposal) spatialEffect) (spatialEffect, bool) {
	if bz := b.bankHere(id); bz == nil || bz.FloorID != place {
		return spatialEffect{}, false
	}
	body := ""
	switch b.bankNeed(id, townDay(tick)) {
	case "save":
		body = "save " + strconv.FormatInt(b.bankSpare(id), 10)
	case "take out":
		want := b.minutesOf(id, shopperKeeps) * int64(b.numberOf(id, bankKeepTimes))
		body = "take out " + strconv.FormatInt(max(1, min(e.Savings, want-e.Money)), 10)
	default:
		return spatialEffect{}, false
	}
	effect := act(Proposal{Action: ActionBank, Args: ActionArgs{Body: body}})
	return effect, effect.kind != ""
}

// savingsWords is what someone knows they have saved, for counting money.
func (b *Town) savingsWords(id string) []string {
	if s := b.Entities[id].Savings; s > 0 {
		return []string{b.fillPhrase("money-saved", "You've {amount} saved at the bank.", map[string]string{"amount": b.amount(s)})}
	}
	return nil
}

func (b *Town) validSavings() bool {
	for _, e := range b.Entities {
		if e.Savings < 0 {
			return false
		}
	}
	return true
}
