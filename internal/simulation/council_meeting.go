// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
	"strings"
)

// The council's meetings (docs/plans/council-and-care.md, part 2). On a
// seeded weekday evening, every week or every other week, the council meets
// at its hall, and anyone can come, listen and speak. The chair raises a
// matter or two, a few voices speak for or against, the player among them if
// they choose, and the members present decide by a show of hands. Each
// decision changes the town: wages a step up or down, or another carrier for
// a supply chain that keeps breaking. Members vote by their own nature, by a
// lean of their own, and by who spoke, as far as they trust and like them.
// Nothing is decided for the player's convenience.

const (
	ActionCouncil ActionKind = "council"

	councilMeetingLength = 60 // Minutes a meeting lasts.
	councilMatterMinutes = 15 // Minutes each matter takes: raised, spoken to, voted on.
	councilMatters       = 2  // The most matters a meeting takes up.
	councilWageTenths    = 10 // A wage step is a tenth of the wage (money.go).
	councilWageSteps     = 2  // The most steps wages go up or down from where the seed set them.
	councilCarriersMost  = 2  // The most carriers the council adds to one business's chain.
	councilBreaksToRaise = 2  // Bad days in the past week that make a chain a matter.
)

var (
	councilStart    = seededNumber{"council start", 18*60 + 30, 19*60 + 30} // When a meeting opens, in minutes after midnight.
	councilHabit    = seededNumber{"council habit", 8, 24}                  // Out of a hundred: how likely someone is to go along and listen, before their nature.
	carrierSteadies = seededNumber{"carrier steadies", 3, 6}                // Out of a hundred: how much less likely a bad day is for each carrier the council adds.
)

// CouncilMatter is one thing put to a meeting.
type CouncilMatter struct {
	Kind    string // "wages", "taxes" (taxes.go), "help" (trouble.go), "carrier" or "seat" (council_seat.go).
	Subject string `json:",omitempty"` // For a carrier, the business's floor; for a seat, who holds it.
	// For a seat, who stands for it, and who took it.
	Candidates []string `json:",omitempty"`
	Winner     string   `json:",omitempty"`
	Up         bool     `json:",omitempty"` // For wages, a step up rather than down.
	Passed     bool     `json:",omitempty"`
	Settled    bool     `json:",omitempty"`
}

// CouncilVoice is someone speaking to a matter.
type CouncilVoice struct {
	ID  string
	For bool
}

// CouncilMeeting is one evening's meeting.
type CouncilMeeting struct {
	Day     int64
	Chair   string
	Matters []CouncilMatter
	At      int            // The matter being taken up.
	Voices  []CouncilVoice `json:",omitempty"` // On the matter being taken up.
	Over    bool           `json:",omitempty"`
}

func (m *CouncilMeeting) clone() *CouncilMeeting {
	if m == nil {
		return nil
	}
	next := *m
	next.Matters = slices.Clone(m.Matters)
	for i := range next.Matters {
		next.Matters[i].Candidates = slices.Clone(m.Matters[i].Candidates)
	}
	next.Voices = slices.Clone(m.Voices)
	return &next
}

func (b *Town) councilWeekday() int64 { return int64(seededSample(b.Seed, "council/day", 0) % 7) }

// councilFortnightly: some councils meet every other week.
func (b *Town) councilFortnightly() bool { return seededSample(b.Seed, "council/every", 0)%2 == 0 }

// meetingDay reports whether the council meets on this day.
func (b *Town) meetingDay(day int64) bool {
	if b.hall() == nil || b.shopDown(b.hall()) || (day-1)%7 != b.councilWeekday() {
		return false
	}
	return !b.councilFortnightly() || (day-1)/7%2 == 0
}

// meetingMinute is how far into the meeting this minute is, if it's on.
func (b *Town) meetingMinute(tick int64) (int64, bool) {
	if !b.MinuteClock || !b.meetingDay(townDay(tick)) {
		return 0, false
	}
	m := b.ClockMinute(tick) - int64(b.number(councilStart))
	return m, m >= 0 && m < councilMeetingLength
}

// atHall reports whether someone is inside the hall.
func (b *Town) atHall(id string) bool {
	h := b.hall()
	return h != nil && b.Entities[id].Placement.Cell.FloorID == h.FloorID
}

// atMeeting reports whether someone is at a meeting that's on.
func (b *Town) atMeeting(id string) bool {
	return b.Meeting != nil && !b.Meeting.Over && b.Meeting.Day == townDay(b.now) && b.atHall(id) && b.Entities[id].aware()
}

// meetingGoer reports whether someone goes along to listen this evening: a
// member always, anyone else by a habit of their own and how much they care
// to have a say.
func (b *Town) meetingGoer(id string, day int64) bool {
	if b.isChild(id) || b.Entities[id].Dead {
		return false
	}
	if b.onCouncil(id) {
		return true
	}
	e := b.Entities[id]
	chance := b.numberOf(id, councilHabit) + e.Outgoing + e.Warm/2
	return seededSample(b.Seed, "council/goes/"+id, uint64(day))%100 < uint64(chance)
}

// councilTurn walks a member or a regular to the hall before the meeting,
// and keeps them there while it's on.
func (b *Town) councilTurn(scope Scope, id string, tick int64, planned spatialEffect) spatialEffect {
	h := b.hall()
	m, on := b.meetingMinute(tick)
	if h == nil || b.isChild(id) || !b.meetingDay(townDay(tick)) || !b.meetingGoer(id, townDay(tick)) {
		return planned
	}
	lead := int64(20)
	if home := b.homeOf(id); home != nil {
		lead = max(lead, int64(b.streetSteps(home.Outside, h.Outside)+10)) // From the far end of town, sooner.
	}
	if m < -lead || !on && m >= 0 || b.Meeting != nil && b.Meeting.Over && b.Meeting.Day == townDay(tick) {
		return planned // Not yet time to set off, or it's over.
	}
	if b.Entities[id].WalkWith != nil || !b.footballFree(id, tick) {
		return planned
	}
	if b.atHall(id) {
		return spatialEffect{} // Sitting through it.
	}
	if step := b.walkToHall(scope, id, h); step.kind != "" { // council_kitchen.go
		return step
	}
	return planned
}

// councilChair is the member who has sat longest, the first seat.
func (b *Town) councilChair() string {
	if b.Council == nil || len(b.Council.Seats) == 0 {
		return ""
	}
	seats := slices.Clone(b.Council.Seats)
	slices.SortStableFunc(seats, func(x, y CouncilSeat) int { return int(x.Since - y.Since) })
	return seats[0].ID
}

// chainBreaks is how many bad days a business's supply had in the week
// before this day.
func (b *Town) chainBreaks(bz *Business, day int64) int {
	n := 0
	for d := max(1, day-7); d < day; d++ {
		if b.breakOn(bz, d) != "" {
			n++
		}
	}
	return n
}

// councilMattersFor are what a meeting takes up: a chain that keeps
// breaking, worst first, then wages, a step up or down as the seed has it.
func (b *Town) councilMattersFor(day int64) []CouncilMatter {
	var out []CouncilMatter
	if x, ok := b.seatMatter(day); ok { // A seat that's come up goes first (council_seat.go).
		out = append(out, x)
	}
	if x, ok := b.plotMatter(); ok { // Somebody wants to build (building_plots.go).
		out = append(out, x)
	}
	if x, ok := b.roomMatter(); ok { // Or to build on (building_room.go).
		out = append(out, x)
	}
	if x, ok := b.helpMatter(); ok { // A business that's asked for help (trouble.go).
		out = append(out, x)
	}
	worst, worstFloor := councilBreaksToRaise-1, ""
	for i := range b.Businesses {
		bz := &b.Businesses[i]
		if bz.Shut || b.townKept(bz) || b.isWorkplace(bz) || b.Council.Carriers[bz.FloorID] >= councilCarriersMost {
			continue
		}
		if _, _, ok := b.supplierOf(bz); !ok {
			continue
		}
		if n := b.chainBreaks(bz, day); n > worst {
			worst, worstFloor = n, bz.FloorID
		}
	}
	if worstFloor != "" {
		out = append(out, CouncilMatter{Kind: "carrier", Subject: worstFloor})
	}
	if x, ok := b.taxMatter(day); ok { // Some meetings take up taxes instead of wages (taxes.go).
		out = append(out, x)
		return out[:min(len(out), councilMatters)]
	}
	up := seededSample(b.Seed, "council/wages", uint64(day))%2 == 0
	if up && b.Council.WageStep >= councilWageSteps {
		up = false
	} else if !up && b.Council.WageStep <= -councilWageSteps {
		up = true
	}
	out = append(out, CouncilMatter{Kind: "wages", Up: up})
	return out[:min(len(out), councilMatters)]
}

// matterWords is how a matter is put: "another carrier for the bookshop".
func (b *Town) matterWords(x CouncilMatter) string {
	switch x.Kind {
	case "carrier":
		name := "a shop"
		if bz := b.businessOn(x.Subject); bz != nil {
			name = "the " + b.shopName(bz)
		}
		return b.fillPhrase("council-matter-carrier", "another carrier for "+name+", whose deliveries keep going wrong", map[string]string{"place": name})
	case "seat":
		return b.seatWords(x)
	case "plot":
		return b.plotMatterWords(x.Subject)
	case extraRoom:
		return b.roomMatterWords(x.Subject)
	case "help":
		name := "a shop"
		if bz := b.businessOn(x.Subject); bz != nil {
			name = "the " + b.shopName(bz)
		}
		return b.fillPhrase("council-matter-help", "help for "+name+", which is short of money to pay its staff", map[string]string{"place": name})
	case "taxes":
		if x.Up {
			return b.phrase("council-matter-taxes-up", "raising taxes a little, to fill the council's budget")
		}
		return b.phrase("council-matter-taxes-down", "lowering taxes a little, since the council's budget can manage")
	case "wages":
		if x.Up {
			return b.phrase("council-matter-wages-up", "raising the town's wages a step")
		}
		return b.phrase("council-matter-wages-down", "lowering the town's wages a step, to keep within the council's budget")
	}
	return ""
}

// matterLean is how a person leans on a matter by their nature and a lean of
// their own: above nothing for, below against.
func (b *Town) matterLean(id string, x CouncilMatter, day int64) int {
	e := b.Entities[id]
	lean := b.rangeFor(fmt.Sprintf("council/lean/%s/%s/%d", id, x.Kind, day), -3, 3)
	switch x.Kind {
	case "wages":
		if x.Up {
			lean += (e.Warm - 5) / 2
		} else {
			lean += (5 - e.Warm) / 2
		}
	case "carrier":
		lean += 1 + (e.Warm-5)/3 // Most want the shop's deliveries to come.
	case "help":
		lean += helpLean(e) // trouble.go
	case "plot", extraRoom:
		lean += b.plotLean(id, x.Subject)
	case "taxes": // The warm want the public things paid for; the careful, their own money kept.
		if x.Up {
			lean += (e.Warm - e.Careful) / 2
		} else {
			lean += (e.Careful - e.Warm) / 2
		}
	}
	return lean + e.Swayed[swayKey(x, day)] // Talked round today (debate.go).
}

// sways is how much a voice moves someone: trust in the speaker's word, and
// liking them.
func (b *Town) sways(id, speaker string) int {
	if id == speaker {
		return 0
	}
	n := 0
	if b.trusts(id, speaker) {
		n += 2
	}
	if b.Entities[id].Affection[speaker] >= 6 {
		n++
	}
	if b.distrusts(id, speaker) {
		n -= 2
	}
	return n
}

// votesFor is how a member present votes on the matter being taken up.
func (b *Town) votesFor(id string, g *CouncilMeeting) bool {
	x := g.Matters[g.At]
	score := b.matterLean(id, x, g.Day)
	for _, v := range g.Voices {
		if v.For {
			score += b.sways(id, v.ID)
		} else {
			score -= b.sways(id, v.ID)
		}
	}
	return score > 0
}

// meetingNow is the meeting as it stands, to change.
func (b *Town) meetingNow() *CouncilMeeting {
	if b.Meeting != nil && b.Meeting.Day == townDay(b.now) {
		return b.Meeting.clone()
	}
	return nil
}

// councilEffect carries the meeting and the council after this step.
func (b *Town) councilEffect(id string, g *CouncilMeeting, c *Council, line string) spatialEffect {
	return spatialEffect{kind: "council_met", payload: EventPayload{Meeting: g, Council: c, Body: line}, message: line, entityID: id, entity: b.Entities[id]}
}

// advanceCouncil runs the meeting a minute on.
func (b *Town) advanceCouncil(primary Event, events []Event, clock *Timeline) ([]Event, error) {
	t := clock.Tick()
	b.now = t
	m, on := b.meetingMinute(t)
	if !on || b.Council == nil {
		if b.Meeting != nil && !b.Meeting.Over && b.Meeting.Day == townDay(t) && m >= councilMeetingLength {
			g := b.meetingNow()
			g.Over = true
			return b.councilEvent(primary, events, clock, g, b.Council.clone(), b.phrase("council-close", "The meeting is closed."))
		}
		return events, nil
	}
	g := b.meetingNow()
	if g == nil {
		if m > 0 {
			return events, nil // Missed its start: no meeting tonight.
		}
		g = &CouncilMeeting{Day: townDay(t), Chair: b.councilChair(), Matters: b.councilMattersFor(townDay(t))}
		line := b.fillPhrase("council-open", "{chair} opens the meeting of {council}.", map[string]string{"chair": capitalize(b.theName(g.Chair)), "council": b.Council.Name})
		return b.councilEvent(primary, events, clock, g, nil, line)
	}
	if g.Over || g.At >= len(g.Matters) {
		return events, nil
	}
	into := m - 2 - int64(g.At)*councilMatterMinutes
	x := g.Matters[g.At]
	switch {
	case into == 0:
		g.Voices = nil
		line := b.fillPhrase("council-raise", "{chair} puts it to the meeting: {matter}.", map[string]string{"chair": capitalize(b.theName(g.Chair)), "matter": b.matterWords(x)})
		if x.Kind == "seat" {
			line = b.seatRaised(g.Chair, x) // council_seat.go
		}
		return b.councilEvent(primary, events, clock, g, nil, line)
	case into == 3 || into == 6 || into == 9:
		if x.Kind == "seat" {
			return b.candidateSpeaks(primary, events, clock, g, t) // council_seat.go
		}
		id, ok := b.nextVoice(g, t)
		if !ok {
			return events, nil
		}
		v := CouncilVoice{ID: id, For: b.matterLean(id, x, g.Day) > 0}
		g.Voices = append(g.Voices, v)
		return b.councilEvent(primary, events, clock, g, nil, b.voiceLine(id, v.For))
	case into == 11 && x.Kind == "seat":
		return b.seatVote(primary, events, clock, g) // council_seat.go
	case into == 11:
		return b.councilVote(primary, events, clock, g)
	}
	return events, nil
}

// nextVoice is someone at the meeting who wants to speak to this matter and
// hasn't: the outgoing first, by a seeded draw.
func (b *Town) nextVoice(g *CouncilMeeting, tick int64) (string, bool) {
	best, bestScore := "", -1
	for _, id := range b.sortedActors() {
		if id == b.playerID() || id == g.Chair || !b.atMeeting(id) || slices.ContainsFunc(g.Voices, func(v CouncilVoice) bool { return v.ID == id }) {
			continue
		}
		score := b.Entities[id].Outgoing + b.rangeFor(fmt.Sprintf("council/speak/%s/%d", id, tick), 0, 6)
		if score >= 8 && score > bestScore {
			best, bestScore = id, score
		}
	}
	return best, best != ""
}

func (b *Town) voiceLine(id string, isFor bool) string {
	vars := map[string]string{"name": capitalize(b.theName(id))}
	if isFor {
		return b.fillPhrase("council-voice-for", "{name} speaks for it.", vars)
	}
	return b.fillPhrase("council-voice-against", "{name} speaks against it.", vars)
}

// councilVote is the show of hands, and what it changes.
func (b *Town) councilVote(primary Event, events []Event, clock *Timeline, g *CouncilMeeting) ([]Event, error) {
	x := &g.Matters[g.At]
	yes, no := 0, 0
	for _, s := range b.Council.Seats {
		if !b.atMeeting(s.ID) {
			continue
		}
		if s.ID == b.playerID() { // The player's hand goes as they spoke, or stays down.
			at := slices.IndexFunc(g.Voices, func(v CouncilVoice) bool { return v.ID == s.ID })
			if at < 0 {
				continue
			}
			if g.Voices[at].For {
				yes++
			} else {
				no++
			}
			continue
		}
		if b.votesFor(s.ID, g) {
			yes++
		} else {
			no++
		}
	}
	x.Passed, x.Settled = yes > no, true
	if x.Kind == "help" {
		b.helpDecided(x.Subject, x.Passed, townDay(primary.Tick)) // trouble.go
	}
	c := b.Council.clone()
	if x.Kind == "plot" && yes+no > 0 {
		plotDecided(c, x.Subject, x.Passed, townDay(primary.Tick))
	}
	if x.Kind == extraRoom && yes+no > 0 {
		b.roomDecided(c, x.Subject, x.Passed, townDay(primary.Tick))
	}
	if x.Passed {
		switch x.Kind {
		case "wages":
			if x.Up {
				c.WageStep++
			} else {
				c.WageStep--
			}
		case "taxes":
			if x.Up {
				c.TaxRate += taxStep
			} else {
				c.TaxRate = max(taxFloor, c.TaxRate-taxStep)
			}
		case "carrier":
			if c.Carriers == nil {
				c.Carriers = map[string]int{}
			}
			c.Carriers[x.Subject]++
		}
		c.Decided = append(c.Decided, CouncilMatter{Kind: x.Kind, Subject: x.Subject, Up: x.Up, Passed: true, Settled: true})
	}
	vars := map[string]string{"yes": fmt.Sprint(yes), "no": fmt.Sprint(no)}
	line := b.fillPhrase("council-carried", "Hands go up, {yes} to {no}. It's carried.", vars)
	if !x.Passed {
		line = b.fillPhrase("council-lost", "Hands go up, {yes} to {no}. It falls.", vars)
	}
	if x.Kind == "plot" && yes+no > 0 {
		line += " " + b.plotVoted(x.Subject, x.Passed) // building_plots.go
	}
	if x.Kind == extraRoom && yes+no > 0 {
		line += " " + b.roomVoted(x.Subject, x.Passed) // building_room.go
	}
	if yes+no == 0 {
		line = b.phrase("council-no-hands", "Too few of the council are here to decide it. It waits.")
	}
	g.At++
	g.Voices = nil
	return b.councilEvent(primary, events, clock, g, c, line)
}

func (b *Town) councilEvent(primary Event, events []Event, clock *Timeline, g *CouncilMeeting, c *Council, line string) ([]Event, error) {
	who := g.Chair
	if who == "" {
		who = b.playerID()
	}
	effect := b.councilEffect(who, g, c, line)
	event := primary.child(primary.Sequence+uint64(len(events))+1, who, "spatial", effect.kind, effect.payload)
	if err := b.applySpatial(&event, effect, clock); err != nil {
		return nil, err
	}
	return append(events, event), nil
}

// installCouncil keeps the meeting and the council as the event left them.
func (b *Town) installCouncil(p EventPayload) {
	if p.Meeting != nil {
		b.Meeting = p.Meeting.clone()
	}
	if p.Council != nil {
		b.Council = p.Council.clone()
	}
}

// councilHeard is the meeting as someone there hears it.
func (b *Town) councilHeard(viewer string, e Event) string {
	if e.Kind != "council_met" || e.ActorID == viewer || e.Payload.Body == "" || !b.atHall(viewer) {
		return ""
	}
	return e.Payload.Body
}

// councilOffered reports whether the player can sit in, or speak.
func (b *Town) councilOffered(id string) bool {
	_, on := b.meetingMinute(b.now)
	return on && b.atHall(id) && !b.isChild(id)
}

// CouncilChoices are what someone at the meeting can do now: speak for or
// against the matter, once.
func (b *Town) councilChoices(id string) []euchreChoice {
	g := b.Meeting
	if g == nil || g.Over || g.Day != townDay(b.now) || g.At >= len(g.Matters) || !b.atMeeting(id) {
		return nil
	}
	m, _ := b.meetingMinute(b.now)
	into := m - 2 - int64(g.At)*councilMatterMinutes
	if into < 0 || into >= 11 || slices.ContainsFunc(g.Voices, func(v CouncilVoice) bool { return v.ID == id }) {
		return nil
	}
	if x := g.Matters[g.At]; x.Kind == "seat" {
		if !slices.Contains(x.Candidates, id) {
			return nil // A seat is spoken for by those who stand.
		}
		return []euchreChoice{{Token: "for", Label: b.phrase("council-say-self", "Say why the seat should be yours")}}
	}
	return []euchreChoice{
		{Token: "for", Label: b.phrase("council-say-for", "Speak for it")},
		{Token: "against", Label: b.phrase("council-say-against", "Speak against it")},
	}
}

// planCouncil is the player's action at the meeting: sitting in, or speaking.
func (b *Town) planCouncil(id, body string) (spatialEffect, *actionFailure) {
	body = strings.TrimSpace(strings.ToLower(body))
	if body == "stand" {
		return b.planStand(id) // council_seat.go
	}
	if what, _, _ := strings.Cut(body, " "); b.builds() && (what == "plot" || what == "plan") {
		return b.planPlot(id, body) // building_plots.go
	}
	if what, _, _ := strings.Cut(body, " "); b.builds() && what == extraRoom {
		return b.planExtraRoom(id, body) // building_room.go
	}
	if !b.councilOffered(id) {
		return spatialEffect{}, &actionFailure{code: "action_unavailable", message: b.phrase("fail-council", "There's no meeting here just now.")}
	}
	g := b.meetingNow()
	if body == "" {
		line := b.phrase("council-sit", "You find a seat and listen.")
		if g != nil && g.At < len(g.Matters) && !g.Over {
			line += " " + b.fillPhrase("council-now", "They're on {matter}.", map[string]string{"matter": b.matterWords(g.Matters[g.At])})
		}
		return b.councilEffect(id, g, nil, line), nil
	}
	if body != "for" && body != "against" || !slices.ContainsFunc(b.councilChoices(id), func(c euchreChoice) bool { return c.Token == body }) {
		return spatialEffect{}, &actionFailure{code: "line_unavailable", message: b.phrase("fail-council-speak", "It isn't the time to speak to that.")}
	}
	g.Voices = append(g.Voices, CouncilVoice{ID: id, For: body == "for"})
	line := b.phrase("council-you-for", "You stand and speak for it. Heads turn.")
	if g.Matters[g.At].Kind == "seat" {
		line = b.phrase("council-you-self", "You stand and say why the seat should be yours. Heads turn.")
	}
	if body == "against" {
		line = b.phrase("council-you-against", "You stand and speak against it. Heads turn.")
	}
	return b.councilEffect(id, g, nil, line), nil
}

// councilWage is a wage as the council's decisions have left it.
func (b *Town) councilWage(wage int64) int64 {
	if b.Council == nil || b.Council.WageStep == 0 {
		return wage
	}
	return max(1, wage+wage*int64(b.Council.WageStep)/councilWageTenths)
}

// councilSteadies is how much steadier the council's carriers make a chain.
func (b *Town) councilSteadies(bz *Business) int {
	if b.Council == nil {
		return 0
	}
	return b.Council.Carriers[bz.FloorID] * b.numberOf(bz.FloorID, carrierSteadies)
}

// validMeeting checks the meeting and the council's decisions.
func (b *Town) validMeeting() error {
	if c := b.Council; c != nil && (c.WageStep < -councilWageSteps || c.WageStep > councilWageSteps) {
		return fmt.Errorf("invalid council wages")
	}
	if !b.validTaxes() {
		return fmt.Errorf("invalid tax rate")
	}
	if c := b.Council; c != nil {
		for floor, n := range c.Carriers {
			if n < 0 || n > councilCarriersMost || b.businessOn(floor) == nil {
				return fmt.Errorf("invalid council carriers")
			}
		}
	}
	if !b.validBuilds() {
		return fmt.Errorf("invalid plot to build on")
	}
	g := b.Meeting
	if g == nil {
		return nil
	}
	if b.Council == nil || g.At < 0 || g.At > len(g.Matters) || len(g.Matters) > councilMatters {
		return fmt.Errorf("invalid meeting")
	}
	for _, x := range g.Matters {
		if x.Kind != "wages" && x.Kind != "taxes" && x.Kind != "help" && x.Kind != "carrier" && x.Kind != "seat" && x.Kind != "plot" && x.Kind != extraRoom {
			return fmt.Errorf("invalid matter %q", x.Kind)
		}
		for _, id := range x.Candidates {
			if b.Entities[id].Kind != Actor {
				return fmt.Errorf("invalid candidate %q", id)
			}
		}
	}
	return nil
}
