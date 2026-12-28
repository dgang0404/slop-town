// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"net/url"
	"slices"
	"strconv"
	"strings"
)

// Quests (docs/plans/quests.md). A resident asks for help with something and
// gives something back. The first, in every new town, is the owner's mirror
// item (docs/plans/stats.md): a resident chosen by the seed keeps a pocket
// mirror and wants one thing from a short list. Anyone who asks the resident
// “Is there anything I can help you with?” hears what they want; bringing it
// and giving it to them earns the mirror.
//
// The same rules hold for everyone. Any character can ask, any character who
// was told can bring the thing, and anyone holding the mirror can use it.
// Residents don't go looking for work yet, so in practice it is the player's.
//
// Nothing announces a quest. The mirror stays in the resident's pocket, out of
// sight, until someone asks. A request is remembered by the person told, who
// can list the ones still open with the tasks command.
const (
	mirrorQuest = "mirror"
	helpIntent  = "ask_help"
)

// HelpLine asks someone if they need a hand.
var HelpLine = SpeechLine{Topic: "help", Intent: helpIntent, Tone: "warm"}

const helpWords = "Is there anything I can help you with?"

func (b *Town) helpIntentWords() string {
	return b.phrase("help-intent", helpWords)
}

// QuestWant is one thing a resident might ask for. Its ID is what a save
// records, and a content pack can add to the list (content.go). Every entry
// must be something the town can supply.
type QuestWant struct{ ID, Item string }

var questWants = []QuestWant{
	{"wooden-spoon", "wooden spoon"}, // In the crate by the workplace door.
	{"mint-sprig", "mint sprig"},     // Harvested from the planter outside.
}

// Keepsake is one thing that can show its owner themselves. The seed picks
// which a town has (owner request, 30 November 2026: everything is
// procedural). Its ID is what a save records, and a content pack can add its own.
type Keepsake struct{ ID, Name, Use string }

var keepsakes = []Keepsake{
	{"pocket-mirror", "pocket mirror", "You spend a minute looking yourself over in the pocket mirror."},
	{"brass-compass", "brass compass", "You spend a minute with the brass compass. Its needle swings round to point at you, and you see yourself plainly."},
	{"pocket-watch", "old pocket watch", "You spend a minute with the old pocket watch. Its hands show you yourself instead of the time."},
	{"silver-locket", "silver locket", "You spend a minute with the silver locket open. The portrait inside is you, true to the last detail."},
	{"kaleidoscope", "tin kaleidoscope", "You spend a minute turning the tin kaleidoscope. The pieces settle into a picture of you."},
}

// keepsakeOf is the kind of keepsake an item is. Towns from before
// keepsakeVersion always had the pocket mirror.
func (b *Town) keepsakeOf(e SpatialEntity) (Keepsake, bool) {
	kinds := b.keepsakeKinds()
	if e.Keepsake == "" {
		kinds = keepsakes
	}
	id := e.Keepsake
	if id == "" {
		id = "pocket-mirror"
	}
	i := slices.IndexFunc(kinds, func(k Keepsake) bool { return k.ID == id })
	if i < 0 {
		return Keepsake{}, false
	}
	return kinds[i], true
}

func (b *Town) keepsakeUseLine(k Keepsake) string {
	return b.phrase("keepsake-use-"+k.ID, k.Use)
}

// Quest is one resident's request and what they give back for it.
type Quest struct {
	ID      string
	Giver   string
	Want    string   // A questWants ID.
	Reward  string   // The entity given back.
	Told    []string `json:",omitempty"` // Who has heard the request, in the order they asked.
	DoneBy  string   `json:",omitempty"` // Who brought the thing and was given the reward.
	Day     int64    `json:",omitempty"` // The town day a request that comes and goes was made (changes.go).
	Dropped bool     `json:",omitempty"` // Nobody brought it in time, so it was dropped.
	Reason  string   `json:",omitempty"` // Why they ask someone else: work or home (needful_requests.go).
	From    string   `json:",omitempty"` // For a delivery that hasn't come, where it should come from (supply_chains.go).
}

func (b *Town) wantFor(id string) (QuestWant, bool) {
	if id == streetFoodWant {
		return b.streetFoodWantFor() // Only the morning's requests ask for it (needful_requests.go).
	}
	if goods, ok := strings.CutPrefix(id, deliveryWant); ok && goods != "" {
		return QuestWant{id, goods}, true // A delivery that hasn't come (supply_chains.go).
	}
	wants := b.questWantList()
	i := slices.IndexFunc(wants, func(w QuestWant) bool { return w.ID == id })
	if i < 0 && id == "wooden-spoon" && b.SupplyHolder != "" {
		// An older request for the built-in utensil follows the generated
		// object; a town whose own list still names it keeps that want.
		i = slices.IndexFunc(wants, func(w QuestWant) bool { return w.ID == "starting-utensil" })
	}
	if i < 0 {
		return QuestWant{}, false
	}
	return wants[i], true
}

// addQuests gives a new town its mirror quest.
func (b *Town) addQuests() {
	prefix := url.PathEscape(b.WorldID) + "/"
	var givers []string
	for _, id := range b.residentIDs() {
		if b.Entities[id].aware() && b.canKeepReward(id) {
			givers = append(givers, id)
		}
	}
	if len(givers) == 0 {
		return
	}
	giver := givers[seededSample(b.Seed, "quest-giver", 0)%uint64(len(givers))]
	wants := b.suppliableWants()
	if len(wants) == 0 {
		return // Nothing in this town to ask for.
	}
	want := wants[seededSample(b.Seed, "quest-want", 0)%uint64(len(wants))]
	reward, kind := prefix+"mirror", keepsakes[0]
	if kinds := b.keepsakeKinds(); true {
		reward, kind = prefix+"keepsake", kinds[seededSample(b.Seed, "keepsake", 0)%uint64(len(kinds))]
	}
	item := SpatialEntity{Name: kind.Name, Kind: Item, Portable: true, ShowsSelf: true, Placement: Placement{HolderID: giver}}

	item.Keepsake = kind.ID

	b.Entities[reward] = item
	b.Quests = []Quest{{ID: mirrorQuest, Giver: giver, Want: want.ID, Reward: reward}}
}

// questBy is this person's request: the one they have out, or else their
// most recent that wasn't dropped.
func (b *Town) questBy(giver string) (int, bool) {
	if i, ok := b.openRequest(giver); ok {
		return i, true
	}
	for i := len(b.Quests) - 1; i >= 0; i-- {
		if b.Quests[i].Giver == giver && !b.Quests[i].Dropped {
			return i, true
		}
	}
	return -1, false
}

// helpReply is how listener answers someone asking if they can help, and the
// quest it tells them about, if any.
func (b *Town) helpReply(speaker, listener string) (reply, quest string) {
	if reply, quest := b.carryAsk(speaker, listener); reply != "" {
		return reply, quest // A supplier short of a carrier (trusted_carrier.go).
	}
	if reply, quest := b.yardAsk(speaker, listener); reply != "" {
		return reply, quest // A late round (goods_yard.go).
	}
	i, ok := b.questBy(listener)
	if !ok {
		return b.phrase("help-no", "Not right now, thanks."), ""
	}
	q := b.Quests[i]
	want, _ := b.wantFor(q.Want)
	reward := b.Entities[q.Reward]
	vars := map[string]string{"item": want.Item}
	switch {
	case q.DoneBy == speaker:
		return b.fillPhrase("help-done-speaker", "Not any more. Thank you again for the {item}.", vars), ""
	case q.DoneBy != "":
		return b.fillPhrase("help-done-other", "Not any more, thanks. Someone already brought me the {item}.", vars), ""
	case q.From != "" && b.coolToward(listener, speaker):
		vars["place"] = b.placeName(q.From)
		return b.fillPhrase("help-ask-chain-cool", "The {item} from {place} hasn't come. Fetch it, if you're offering.", vars), q.ID // At arm's length (everyday_voice.go).
	case q.isErrand() && b.coolToward(listener, speaker):
		return b.fillPhrase("help-ask-errand-cool", "If you're offering, a {item}.", vars) + b.reasonWords(q), q.ID
	case q.From != "":
		vars["place"] = b.placeName(q.From)
		return b.fillPhrase("help-ask-chain", "The {item} from {place} hasn't come. If you could fetch it, I'd be ever so grateful.", vars), q.ID
	case q.isErrand():
		return b.fillPhrase("help-ask-errand", "If you could bring me a {item}, I'd be ever so grateful.", vars) + b.reasonWords(q), q.ID
	case reward.Placement.HolderID != listener:
		return b.phrase("help-no", "Not right now, thanks."), ""
	}
	old := "old "
	if strings.HasPrefix(reward.Name, "old ") {
		old = ""
	}
	vars["old"], vars["reward"] = old, reward.Name
	return b.fillPhrase("help-ask-keepsake", "If you could bring me a {item}, I'd give you my {old}{reward}. I hardly use it.", vars), q.ID
}

// noteRequest remembers that the speaker heard the request.
func (b *Town) noteRequest(event Event) {
	x := event.Payload.Dialogue
	if x.Request == "" {
		return
	}
	i, ok := b.questBy(event.Payload.Target)
	if j := slices.IndexFunc(b.Quests, func(q Quest) bool { return q.ID == x.Request }); j >= 0 {
		i, ok = j, true // Asked on another's behalf (trusted_carrier.go).
	}
	if !ok || slices.Contains(b.Quests[i].Told, event.ActorID) {
		return
	}
	b.Quests = slices.Clone(b.Quests) // A staged turn shares the slice with the committed state.
	b.Quests[i].Told = append(slices.Clip(b.Quests[i].Told), event.ActorID)
}

// give hands an item the actor carries to someone within reach. If they asked
// for it, they give back their reward.
func (b *Town) give(actorID string, actor SpatialEntity, itemID, recipient string) (spatialEffect, *actionFailure) {
	item, to := b.Entities[itemID], b.Entities[recipient]
	if item.Kind != Item || !item.Portable || item.Placement.HolderID != actorID {
		return spatialEffect{}, b.actionFail("target_unavailable", "fail-not-carrying", "You aren't carrying that.")
	}
	if !to.aware() || recipient == actorID || !inReach(actor.Placement.Cell, to.Placement.Cell) {
		return spatialEffect{}, b.actionFail("target_unavailable", "fail-give-reach", "You need someone within reach to give it to.")
	}
	if crop := b.flowerKind(item.Name); crop != "" {
		return b.flowerOffer(actorID, recipient, itemID, crop)
	}
	if failure := b.canCarryThing(recipient, itemID, item, false); failure != nil && !b.takesIn(recipient, itemID) {
		return spatialEffect{}, failure
	}
	item.Placement = Placement{HolderID: recipient}
	payload := EventPayload{Target: itemID, HolderID: recipient}
	recipientName := b.theName(recipient)
	message := b.fillPhrase("give-base", "You give the {item} to {recipient}.", map[string]string{
		"item": item.Name, "recipient": recipientName,
	}) + b.giveIceLine(actorID, recipient, item) // ice_cream.go
	if i, ok := b.questBy(recipient); ok {
		q := b.Quests[i]
		want, _ := b.wantFor(q.Want)
		speaker := capitalize(recipientName)
		switch {
		case q.DoneBy != "" || q.Dropped || !slices.Contains(q.Told, actorID) || item.Name != want.Item:
		case q.isErrand():
			payload.Errand = q.ID
			message += "\n" + b.fillPhrase("give-errand-thanks", speaker+" smiles. “Thank you, that's just what I needed.”", map[string]string{"speaker": speaker})
		case b.Entities[q.Reward].Placement.HolderID == recipient:
			payload.Reward = q.Reward
			reward := b.Entities[q.Reward].Name
			message += "\n" + b.fillPhrase("give-reward-thanks", speaker+" smiles and hands you the {reward}.", map[string]string{"speaker": speaker, "reward": reward})
		}
	}
	return spatialEffect{kind: "item_given", payload: payload, message: message, entityID: itemID, entity: item}, nil
}

// completeQuest hands over the reward once the thing asked for is given.
func (b *Town) completeQuest(event Event) {
	reward := event.Payload.Reward
	if reward == "" && event.Payload.Errand == "" {
		return
	}
	giver := event.Payload.HolderID
	i, ok := b.questBy(giver)
	if !ok {
		return
	}
	b.Quests = slices.Clone(b.Quests)
	b.Quests[i].DoneBy = event.ActorID
	if reward != "" {
		item := b.Entities[reward]
		item.Placement = Placement{HolderID: event.ActorID}
		b.Entities[reward] = item
	}
	person := b.Entities[giver]
	feel(&person.Pleased, &person.PleasedFade, &person.Embarrassed, &person.EmbarrassedFade, b.pleasedStepFor(giver), FeltPleased, FeltMorePleased, FeltEased)
	b.Entities[giver] = person
	b.warmTo(giver, event.ActorID)
}

func (b *Town) formatOpenTask(q Quest) string {
	want, _ := b.wantFor(q.Want)
	vars := map[string]string{"giver": b.theName(q.Giver), "item": want.Item}
	if q.From != "" {
		vars["place"] = b.placeName(q.From)
		return b.fillPhrase("task-open-chain", "Fetch the {item} from {place} for {giver}.", vars)
	}
	if q.isErrand() {
		return b.fillPhrase("task-open-errand", "Bring {giver} a {item}.", vars)
	}
	vars["reward"] = b.Entities[q.Reward].Name
	return b.fillPhrase("task-open-keepsake", "Bring {giver} a {item} for their {reward}.", vars)
}

func (b *Town) formatDoneTask(q Quest) string {
	want, _ := b.wantFor(q.Want)
	vars := map[string]string{"giver": b.theName(q.Giver), "item": want.Item}
	if q.From != "" {
		vars["place"] = b.placeName(q.From)
		return b.fillPhrase("task-done-chain", "Fetched the {item} from {place} for {giver}.", vars)
	}
	if q.isErrand() {
		return b.fillPhrase("task-done-errand", "Brought {giver} a {item}.", vars)
	}
	vars["reward"] = b.Entities[q.Reward].Name
	return b.fillPhrase("task-done-keepsake", "Brought {giver} a {item} for their {reward}.", vars)
}

// OpenTasks are the requests this character has heard and not yet done, in
// their own words. It is what they remember, not what the town knows.
func (b *Town) OpenTasks(actor string) []string {
	var tasks []string
	for _, q := range b.Quests {
		if q.DoneBy != "" || q.Dropped || !slices.Contains(q.Told, actor) {
			continue
		}
		tasks = append(tasks, b.formatOpenTask(q))
	}
	return tasks
}

// MirrorReading is everything hidden about the person looking in the mirror:
// the same numbers as the developer profile.
type MirrorReading struct {
	Strength           int     `json:",omitempty"`
	Walking            int     `json:",omitempty"`
	Intellect          int     `json:",omitempty"`
	Charm              int     `json:",omitempty"`
	Coordination       int     `json:",omitempty"`
	Perception         int     `json:",omitempty"`
	Traits             []Trait `json:",omitempty"`
	EmotionalEndurance int     `json:",omitempty"`
	Strain             int     `json:",omitempty"`
	Embarrassed        int     `json:",omitempty"`
	Irritated          int     `json:",omitempty"`
	Pleased            int     `json:",omitempty"`
	Mood               int     `json:",omitempty"`
}

func (b *Town) mirrorReading(id string) MirrorReading {
	e := b.Entities[id]
	return MirrorReading{Strength: e.Strength, Walking: e.Walking, Intellect: e.Intellect, Charm: e.Charm, Coordination: e.Coordination, Perception: e.Perception, Traits: b.Traits(id), EmotionalEndurance: e.EmotionalEndurance, Strain: e.SocialWear,
		Embarrassed: e.Embarrassed, Irritated: e.Irritated, Pleased: e.Pleased, Mood: e.Mood}
}

// Lines are the reading as the terminal shows it, matching the profile.
func (r MirrorReading) Lines() []string {
	var lines []string
	if r.Strength > 0 {
		lines = append(lines, fmt.Sprintf("Strength: %d of 10.", r.Strength))
	}
	if r.Walking > 0 {
		lines = append(lines, fmt.Sprintf("Walking: %d of 10.", r.Walking))
	}
	if r.Intellect > 0 {
		lines = append(lines, fmt.Sprintf("Intellect: %d of 10.", r.Intellect))
	}
	if r.Charm > 0 {
		lines = append(lines, fmt.Sprintf("Charm: %d of 10.", r.Charm))
	}
	if r.Coordination > 0 {
		lines = append(lines, fmt.Sprintf("Coordination: %d of 10.", r.Coordination))
	}
	if r.Perception > 0 {
		lines = append(lines, fmt.Sprintf("Perception: %d of 10.", r.Perception))
	}
	if len(r.Traits) > 0 {
		var parts []string
		for _, t := range r.Traits {
			parts = append(parts, t.Name+" "+strconv.Itoa(t.Level))
		}
		lines = append(lines, "Personality: "+strings.Join(parts, ", ")+" (out of 10).")
	}
	if r.EmotionalEndurance > 0 {
		lines = append(lines, fmt.Sprintf("Emotional endurance: %d of 10, with %d spent.", r.EmotionalEndurance, r.Strain))
	}
	lines = append(lines, fmt.Sprintf("Feelings: embarrassed %d, irritated %d, pleased %d (out of %d).", r.Embarrassed, r.Irritated, r.Pleased, maxFeeling))
	lines = append(lines, fmt.Sprintf("Mood: %+d (from -3 to +3).", r.Mood))
	return lines
}

// useItem uses something the actor carries. For now only a mirror has a use:
// a minute looking yourself over.
func (b *Town) useItem(actorID string, actor SpatialEntity, itemID string) (spatialEffect, *actionFailure) {
	item := b.Entities[itemID]
	if item.Placement.HolderID != actorID {
		return spatialEffect{}, b.actionFail("target_unavailable", "fail-not-carrying", "You aren't carrying that.")
	}
	if !item.ShowsSelf {
		return spatialEffect{}, b.namedActionFail("action_unavailable", "fail-use-nothing", "There's nothing to do with the "+item.Name+".", map[string]string{"name": item.Name})
	}
	reading := b.mirrorReading(actorID)
	kind, _ := b.keepsakeOf(item)
	message := b.keepsakeUseLine(kind) + "\n" + strings.Join(reading.Lines(), "\n")
	return spatialEffect{kind: "mirror_used", payload: EventPayload{Target: itemID, Reading: &reading}, message: message,
		entityID: actorID, entity: actor}, nil
}

// validQuests checks each quest's people and things. Like traits, quests do
// nothing before questVersion, so a test town moved to an older version keeps them.
func (b *Town) validQuests() error {
	seen, open, ids := make(map[string]bool), make(map[string]bool), make(map[string]bool)
	for _, q := range b.Quests {
		_, wanted := b.wantFor(q.Want)
		reward := b.Entities[q.Reward]
		if ids[q.ID] || b.Entities[q.Giver].Kind != Actor || !wanted ||
			(q.Giver == b.playerID() || !(b.isTownsperson(q.Giver) || b.isTownsfolk(q.Giver))) {
			return fmt.Errorf("invalid quest %q", q.ID)
		}
		ids[q.ID] = true
		if q.isErrand() {
			if err := b.validErrand(q); err != nil {
				return err
			}
			if q.DoneBy == "" && !q.Dropped {
				if open[q.Giver] {
					return fmt.Errorf("%q has two requests out", q.Giver)
				}
				open[q.Giver] = true
			}
		} else if q.ID != mirrorQuest || seen[q.Giver] || reward.Kind != Item || !reward.ShowsSelf || q.Day != 0 || q.Dropped {
			return fmt.Errorf("invalid quest %q", q.ID)
		} else {
			seen[q.Giver] = true
		}
		for i, id := range q.Told {
			if b.Entities[id].Kind != Actor || id == q.Giver || slices.Contains(q.Told[:i], id) {
				return fmt.Errorf("invalid quest %q", q.ID)
			}
		}
		if q.DoneBy != "" && !slices.Contains(q.Told, q.DoneBy) {
			return fmt.Errorf("invalid quest %q", q.ID)
		}
		if !q.isErrand() && q.DoneBy == "" && reward.Placement.HolderID != q.Giver {
			return fmt.Errorf("invalid quest %q: the giver lost the reward", q.ID)
		}
	}
	for id, e := range b.Entities {
		if _, known := b.keepsakeOf(e); (e.ShowsSelf || e.Keepsake != "") && (e.Kind != Item || !e.ShowsSelf || !known) {
			return fmt.Errorf("invalid mirror %q", id)
		}
	}
	return nil
}

// askedFor reports whether someone has an open request, told to this actor,
// for an item like this one.
func (b *Town) askedFor(giver, actorID, itemID string) bool {
	i, ok := b.questBy(giver)
	if !ok {
		return false
	}
	q := b.Quests[i]
	want, _ := b.wantFor(q.Want)
	return q.DoneBy == "" && !q.Dropped && slices.Contains(q.Told, actorID) && b.Entities[itemID].Name == want.Item
}
