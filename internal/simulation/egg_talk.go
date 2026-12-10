// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "fmt"

// Talking about the eggs (docs/plans/food-and-sleep.md, step 4; the owner's
// decision of 9 December 2026: “the eggs are a bit silly, and people know
// it”). From eggTalkVersion, anyone who has seen the coop or an egg can
// remark on it: “Isn't it odd, a sheep laying a lamb stew egg?” The animal
// and dish are drawn from the town's own coop, afresh each day.
//
// Each person has their own take on the eggs, drawn once from the seed and
// their nature, so they answer the same way each time:
//   - a shrug (likelier for the easygoing and the set in their ways);
//   - relish (likelier for the warm);
//   - wonder (likelier for the curious);
//   - unease (likelier for the careful);
//   - a wink at the fourth wall: a hint that the town is somebody's story
//     (rare, a little likelier for the curious).
//
// Nobody is asked about eggs while they're grieving. The words come from
// the catalog.
const (
	eggTalkVersion = 250
	eggIntent      = "ask_eggs"
)

// EggLine remarks on the eggs.
var EggLine = SpeechLine{Topic: "eggs", Intent: eggIntent, Tone: "curious"}

var eggTakes = []string{"shrug", "relish", "wonder", "unease", "wink"}

var eggTalkFallback = map[string][2]string{
	"shrug":  {"What else would it lay?", "Eggs are eggs. I don't ask."},
	"relish": {"Odd or not, they're lovely. I could eat one now.", "I don't mind a bit. Saves on the cooking."},
	"wonder": {"I've wondered about that. Nobody's ever seen one laid, you know.", "I sat up one night to watch. I fell asleep in the straw."},
	"unease": {"I'd rather not think about it, honestly.", "Don't. I had a dream about that once."},
	"wink":   {"Odd? I think whoever dreamed this town up was hungry.", "Some days I feel like I'm in somebody's story. Then I have an egg, and it passes."},
}

var eggTalkPhraseIDs = []string{"egg-talk-ask"}

func init() {
	for _, take := range eggTakes {
		eggTalkPhraseIDs = append(eggTalkPhraseIDs, "egg-talk-"+take+"-1", "egg-talk-"+take+"-2")
	}
}

func (b *Town) eggTalk() bool { return b.ContentVersion >= eggTalkVersion && b.laysEggs() }

// knowsEggs reports whether someone has seen the coop or an egg.
func (b *Town) knowsEggs(id string) bool {
	for seen := range b.FirstSeen[id] {
		if seen == b.coopID() || b.Entities[seen].Egg != "" {
			return true
		}
	}
	return false
}

// eggWords is the remark: an animal and dish from the town's coop, drawn
// for the speaker today.
func (b *Town) eggWords(speaker string) string {
	kept := b.coopLayers()
	day := uint64(b.LaidDay) // The morning's laying: the same in the menu as when it's said.
	animal := kept[seededSample(b.Seed, "egg-talk/"+speaker, day)%uint64(len(kept))]
	dishes := dishesOf(animal)
	kind := animal + "/" + dishes[seededSample(b.Seed, "egg-talk-dish/"+speaker, day)%uint64(len(dishes))][0]
	name, egg := b.phrase("coop-animal-"+animal, animal), b.eggName(kind)
	fallback := "Isn't it odd, " + indefinite(name) + " " + name + " laying " + indefinite(egg) + " " + egg + "?"
	return b.fillPhrase("egg-talk-ask", fallback, map[string]string{"a": indefinite(name), "animal": name, "an": indefinite(egg), "egg": egg})
}

// eggTake is how someone sees the eggs, drawn once from the seed and their nature.
func (b *Town) eggTake(id string) string {
	weights := map[string]uint64{"shrug": 25, "relish": 25, "wonder": 15, "unease": 15, "wink": 8}
	if b.easygoing(id) || b.setInWays(id) {
		weights["shrug"] += 25
	}
	if b.warm(id) {
		weights["relish"] += 20
	}
	if b.curious(id) {
		weights["wonder"] += 20
		weights["wink"] += 6
	}
	if b.careful(id) {
		weights["unease"] += 20
	}
	total := uint64(0)
	for _, take := range eggTakes {
		total += weights[take]
	}
	draw := seededSample(b.Seed, "egg-take/"+id, 0) % total
	for _, take := range eggTakes {
		if draw < weights[take] {
			return take
		}
		draw -= weights[take]
	}
	return "shrug"
}

// eggReply is their answer, in their own take; which of its words varies by day.
func (b *Town) eggReply(id string) string {
	take := b.eggTake(id)
	n := seededSample(b.Seed, "egg-reply/"+id, uint64(b.LaidDay)) % 2
	return b.phrase(fmt.Sprintf("egg-talk-%s-%d", take, n+1), eggTalkFallback[take][n])
}
