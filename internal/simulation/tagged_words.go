// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
	"strings"
)

// roughList is the word list of rough talk (rough_talk.go).
const roughList = "rough"

// TaggedWord adds one spelling to a slot. Forms are independent so a pack
// can offer just an interjection or an irregular participle.
type TaggedWord struct {
	Role string            `json:"role"`
	List string            `json:"list,omitempty"`
	Word string            `json:"word"`
	Tags map[string]string `json:"tags,omitempty"`
}

var roleSlot = regexp.MustCompile(`\{(verb(?:-ing|-past)?|adjective|adverb|noun|phrase|exclamation)(?::[a-z][a-z0-9_-]*)?\}`)

// A slot with the article before it, if any, so the article can follow the pick.
var articleSlot = regexp.MustCompile(`(?:\b[Aa]n? )?` + roleSlot.String())
var tagValue = regexp.MustCompile(`^[a-z][a-z0-9_-]*$`)

func (w TaggedWord) slot() string {
	if w.List == "" {
		return "{" + w.Role + "}"
	}
	return "{" + w.Role + ":" + w.List + "}"
}

func validateWords(words []TaggedWord) error {
	for _, w := range words {
		if roleSlot.FindString(w.slot()) != w.slot() || strings.Contains(w.Role, ":") || !plainText(w.Word, longestVoiceLine) || strings.ContainsAny(w.Word, "{}|") {
			return fmt.Errorf("invalid slot word %q for %s", w.Word, w.slot())
		}
		for k, v := range w.Tags {
			if !tagValue.MatchString(v) {
				return fmt.Errorf("invalid %s tag %q", k, v)
			}
			var values []string
			switch k {
			case "era":
				values = []string{eraHistorical, eraPresent, eraFuture}
			case "season":
				values = []string{"spring", "summer", "autumn", "winter"}
			case "climate":
				values = []string{climateCold, climateTemperate, climateHot, climateDry, climateWet}
			case "rarity":
				values = []string{rarityCommon, rarityUncommon, rarityRare, rarityVeryRare}
			case "weather":
				values = []string{"clear", "cloud", "rain", "wind", "fog", "snow", "frost"}
			case "mood":
				values = strings.Fields("grieving ashamed frustrated weary lonely anxious sad flat warm at-ease cheerful buoyant content neutral")
			case "nature":
				values = strings.Fields("introverted outgoing warm prickly")
			case "register":
				values = []string{registerSlang} // slang.go
			case "habit":
				values = []string{habitYeahNo} // region.go
			case "setting", "place", "region":
				continue // Host and pack IDs are open-ended; a pack may bring its own region (region.go).
			default:
				return fmt.Errorf("unknown word tag %q", k)
			}
			if !slices.Contains(values, v) {
				return fmt.Errorf("unknown %s tag %q", k, v)
			}
		}
	}
	return nil
}

// CheckWordLists lets packcheck check the very same slots as town creation.
func CheckWordLists(pattern func(string) (string, error), content *TownContent) error {
	b := Town{Content: content}
	return b.loadWords(pattern)
}

func (b *Town) loadWords(pattern func(string) (string, error)) error {
	raw, err := pattern("word-bank")
	if err != nil {
		return err
	}
	var words []TaggedWord
	if err = json.Unmarshal([]byte(raw), &words); err != nil {
		return fmt.Errorf("word bank: %w", err)
	}
	if err = validateWords(words); err != nil {
		return err
	}
	b.Words = map[string][]TaggedWord{}
	for _, w := range words {
		b.Words[w.slot()] = append(b.Words[w.slot()], w)
	}
	if b.Content != nil {
		if err := validateWords(b.Content.Words); err != nil {
			return err
		}
		standIns := map[string]bool{}
		for _, w := range b.Content.Words {
			if len(b.Words[w.slot()]) == 0 {
				return fmt.Errorf("no catalog slot %s", w.slot())
			}
			if w.List == roughList && !standIns[w.slot()] {
				// The base's rough words are mild stand-ins ("spoiled") until a
				// pack brings real oaths: then the oaths speak for themselves.
				standIns[w.slot()] = true
				b.Words[w.slot()] = nil
			}
			b.Words[w.slot()] = append(b.Words[w.slot()], w)
		}
	}
	return nil
}

// A moment may describe a speaker, a reader, or the place itself. Stable
// details omit the clock and the observer and use the object's ID as key.
type wordMoment struct {
	person, place, key string
	tick               int64
	stable             bool
}

func (b *Town) fitsWord(w TaggedWord, m wordMoment) bool {
	for tag, want := range w.Tags {
		var got string
		switch tag {
		case "era":
			got = b.Era
		case "setting":
			got = b.Setting
		case "climate":
			got = b.climate()
		case "region":
			got = b.grewUp(m.person) // The speaker's, or the town's for narration (region.go).
		case "habit":
			if want == habitYeahNo && b.saysYeahNo(m.person) { // region.go
				continue
			}
			return false
		case "rarity", "register":
			continue // How often, not whether (rarity.go); slang is chosen in wordsAt (slang.go).
		case "place":
			got = m.place
		case "mood":
			if m.person == "" {
				return false
			}
			got = b.moodState(m.person)
			if got == "" {
				got = "neutral"
			}
		case "nature":
			e, ok := b.Entities[m.person]
			if !ok {
				return false
			}
			if want == "introverted" && e.Outgoing <= introvertedLevel || want == "outgoing" && e.Outgoing >= outgoingLevel || want == "warm" && e.Warm >= outgoingLevel || want == "prickly" && e.Warm <= introvertedLevel {
				continue
			}
			return false
		case "season":
			if m.stable {
				return false
			}
			day, _ := minuteClockDay(m.tick)
			got = calendarDay(day).Season
		case "weather":
			if m.stable {
				return false
			}
			got = b.weatherAt(m.tick)
		default:
			return false
		}
		if want != got {
			return false
		}
	}
	return true
}

func (b *Town) wordsAt(body, id string, vars map[string]string, m wordMoment) string {
	if !strings.Contains(body, "{") {
		return body
	}
	var picks map[string][]string
	var traced *string
	if tracing() {
		picks = map[string][]string{}
		template := body
		defer func() { b.traceWords(id, template, vars, picks) }()
		traced = &template
	}
	if strings.Contains(body, "{workplace}") && vars["workplace"] == "" {
		body = strings.ReplaceAll(body, "{workplace}", b.Workplace())
	}
	if !strings.Contains(body, "{~") && !roleSlot.MatchString(body) {
		return body
	}
	key := id + "/" + m.key
	if m.key == "" {
		key = id
	}
	if !m.stable {
		key = b.slotKey(key, vars)
	}
	if m.person != "" {
		e := b.Entities[m.person]
		key += fmt.Sprintf("/%s/%d/%d/%d/%d/%d", b.selfOf(m.person), e.Outgoing, e.Careful, e.Warm, e.Nerves, e.Curious)
		if !m.stable {
			key += "/" + b.moodState(m.person)
		}
		if m.place == "" {
			m.place = b.placeKind(e.Placement.Cell)
		}
	}
	body = b.fillSlotsRecording(body, key, picks)
	used := map[string]bool{}
	n := uint64(0)
	return articleSlot.ReplaceAllStringFunc(body, func(match string) string {
		at := strings.IndexByte(match, '{')
		article, slot := match[:at], match[at:]
		// Work and narration already use {verb} for a known action.
		if _, ok := vars[slot[1:len(slot)-1]]; ok || slot == "{phrase}" {
			return match
		}
		var choices, fresh, local []string
		slang := false // Slang that fits, and the speaker reaching for it now (slang.go).
		for _, w := range b.Words[slot] {
			if w.Tags["register"] == registerSlang && b.fitsWord(w, m) {
				slang = true
				break
			}
		}
		slang = slang && b.slangNow(m, slot)
		for _, w := range b.Words[slot] {
			if (w.Tags["register"] == registerSlang) == slang && b.fitsWord(w, m) && !slices.Contains(choices, w.Word) {
				choices = append(choices, w.Word)
				if m.stable && m.place != "" && w.Tags["place"] == m.place {
					local = append(local, w.Word)
				}
				if !used[w.Word] {
					fresh = append(fresh, w.Word)
				}
			}
		}
		if len(local) > 1 {
			choices = local
		} else if len(fresh) > 0 {
			choices = fresh
		}
		if len(choices) == 0 {
			_, plain, ok := strings.Cut(slot[1:len(slot)-1], ":")
			if !ok {
				plain = slot[1 : len(slot)-1]
			}
			plain = strings.ReplaceAll(plain, "_", " ")
			return agree(article, plain) + plain
		}
		choices = b.roughWeighted(slot, choices, m, n) // Their favourite swear words, most of the time (rough_habits.go).
		pick := b.pickByRarity(slot, choices, seededSample(b.Seed, "form/"+key+slot, n))
		if picks != nil {
			picks[slot] = append(picks[slot], pick)
		}
		used[pick] = true
		n++
		agreed := agree(article, pick)
		if traced != nil && agreed != article { // The marked copy finds the line by its template.
			*traced = strings.Replace(*traced, match, agreed+slot, 1)
		}
		return agreed + pick
	})
}

// agree fits the article before a slot to the word picked for it, so a list
// can hold an owl beside a wren. It goes by the spelling, and the few common
// words that sound otherwise.
func agree(article, word string) string {
	if article == "" {
		return ""
	}
	w := strings.ToLower(word)
	vowel := strings.ContainsRune("aeiou", rune(w[0]))
	for _, p := range []string{"one", "uni", "use", "usual", "eu"} {
		if strings.HasPrefix(w, p) && !strings.HasPrefix(w, "unin") {
			vowel = false
		}
	}
	for _, p := range []string{"hour", "honest", "heir", "honour"} {
		vowel = vowel || strings.HasPrefix(w, p)
	}
	if vowel {
		return article[:1] + "n "
	}
	return article[:1] + " "
}

func (b *Town) lineAt(id, fallback string, vars map[string]string, m wordMoment) string {
	return b.yeahNoNote(b.spelled(b.dropTheBeforeNames(fillVars(b.wordsAt(b.phraseBodyBy(id, fallback, m.person), id, vars, m), vars), vars), b.grewUp(m.person)), m.person) // region.go
}

var tracedSlot = regexp.MustCompile(`\{~?[a-zA-Z0-9_:-]+\}`)

// Record the actual picks while they are in hand. This also covers very
// short lines and complete utterances drawn from a single phrase slot.
func (b *Town) traceWords(id, body string, vars map[string]string, picks map[string][]string) {
	var values []string
	for _, slot := range tracedSlot.FindAllString(body, -1) {
		value := vars[slot[1:len(slot)-1]]
		if list := picks[slot]; len(list) > 0 {
			value, picks[slot] = list[0], list[1:]
		} else if slot == "{workplace}" && value == "" {
			value = b.Workplace()
		}
		if value == "" {
			return
		}
		values = append(values, value)
	}
	if len(values) == 0 {
		return
	}
	line := TraceLine{ID: id, Text: body, Values: strings.Join(values, "\x00"), Fallback: b.Phrases[id] == ""}
	if b.Content != nil {
		line.Pack = b.Content.VoiceFrom[id]
	}
	tellTrace(line)
}
