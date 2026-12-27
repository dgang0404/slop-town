// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "slices"

// Open company belongs to a pack that switches on the theme. Two grown-ups
// may stay together even when other grown-ups are nearby. A child is kept
// far: within earshot, or close enough to be on the screen, the two stop
// and don't feel comfortable. Nothing of it is shown to the child, and
// nobody is told why. The same for enjoying the show. When a grown-up
// catches them, nature decides among looking away, telling people, and
// calling the law. The same for the player and the townsfolk.

const ThemeOpenCompany = "open-company"

const (
	publicNightUntil = 8 * 60 // Night desk and beat, from closing until morning.
	publicSeveral    = 3      // After this many offences, community service as well.
	childFar         = shoutReach
)

var (
	publicSmallFine      = seededNumber{"public small fine", 5, 10}
	publicMediumFine     = seededNumber{"public medium fine", 15, 30}
	publicServiceMinutes = seededNumber{"public service", 60, 120}
)

func (b *Town) publicCompany() bool {
	return b.allows(ThemeOpenCompany) && b.closeCompany() && b.ContentVersion >= 283
}

// closeClear is whether two may start or carry an evening: no child near,
// and without the open pack, nobody else within earshot.
func (b *Town) closeClear(a, z string) bool {
	if b.closeChildNear(a, z) {
		return false
	}
	if b.publicCompany() {
		return true
	}
	return b.closePrivate(a, z)
}

// closeChildNear is a child within earshot, or close enough to be on the
// screen, of either of the two. Trying to be quiet does not change it.
func (b *Town) closeChildNear(a, z string) bool {
	here, there := b.Entities[a].Placement.Cell, b.Entities[z].Placement.Cell
	for id, e := range b.Entities {
		if id == a || id == z || e.Kind != Actor || e.Dead || !e.aware() || !b.isChild(id) {
			continue
		}
		if b.withinEarshot(id, here, childFar) || b.withinEarshot(id, there, childFar) {
			return true
		}
	}
	return false
}

func (b *Town) publicUneasy() string {
	return b.packLine("public-uneasy", "You both don't feel comfortable. That's the end of it.")
}

// publicWatchPair ends an evening a child has come near, with no sex shown.
// A grown-up nearby is judged by their nature. The line is for the player.
func (b *Town) publicWatchPair(a, z string) string {
	if !b.closeCompany() || b.closeOf(a, z) == nil {
		return ""
	}
	player := a == b.playerID() || z == b.playerID()
	if b.closeChildNear(a, z) || !b.publicCompany() && !b.closePrivate(a, z) {
		b.endClose(a, z, "uneasy")
		if player {
			return b.publicUneasy()
		}
		return ""
	}
	if !b.publicCompany() {
		return ""
	}
	return b.publicCatch(a, z)
}

func (b *Town) publicCatch(a, z string) string {
	s := b.closeOf(a, z)
	if s == nil {
		return ""
	}
	here, there := b.Entities[a].Placement.Cell, b.Entities[z].Placement.Cell
	told := ""
	for _, id := range b.sortedActors() {
		if id == a || id == z || b.isChild(id) || !b.Entities[id].aware() {
			continue
		}
		if !b.withinEarshot(id, here, conversationReach) && !b.withinEarshot(id, there, conversationReach) {
			continue
		}
		if slices.Contains(s.Seen, id) {
			continue
		}
		b.Closes = slices.Clone(b.Closes)
		s = b.closeOf(a, z)
		if s == nil {
			return told
		}
		s.Seen = append(slices.Clone(s.Seen), id)
		how := b.publicWitness(id, a, z)
		if id == b.playerID() || a == b.playerID() || z == b.playerID() {
			if line := b.publicWitnessLine(id, how); line != "" {
				if told != "" {
					told += " "
				}
				told += line
			}
		}
		switch how {
		case "tell":
			b.publicTell(id, a, z)
		case "call":
			if words := b.publicCallLaw(id, a, z); words != "" {
				if told != "" {
					told += " "
				}
				told += words
			}
		}
	}
	return told
}

// publicWitness is look, tell or call, from the witness's nature.
func (b *Town) publicWitness(id, a, z string) string {
	if b.isOfficer(id) {
		return "call"
	}
	e := b.Entities[id]
	look := (11 - e.Careful) + e.Warm
	tell := e.Outgoing + e.Curious
	call := e.Careful * 2
	n := int(seededSample(b.Seed, "public/witness/"+id+"/"+a+"/"+z, uint64(max(b.now, 1))) % 3)
	score := []int{look, tell, call}
	best, pick := score[n], n
	for i, v := range score {
		if v > best {
			best, pick = v, i
		}
	}
	return []string{"look", "tell", "call"}[pick]
}

func (b *Town) publicWitnessLine(id, how string) string {
	name := capitalize(b.theName(id))
	if id == b.playerID() {
		return "" // The player decides for themselves.
	}
	switch how {
	case "tell":
		return fillVars(b.packLine("public-tell", "{name} tells someone what they saw."), map[string]string{"name": name})
	case "call":
		return fillVars(b.packLine("public-call", "{name} calls the law."), map[string]string{"name": name})
	default:
		return fillVars(b.packLine("public-look", "{name} looks away."), map[string]string{"name": name})
	}
}

func (b *Town) publicTell(witness, a, z string) {
	key := min(a, z) + "+" + max(a, z)
	told := false
	for _, other := range b.sortedActors() {
		if other == witness || other == a || other == z || b.isChild(other) || !b.Entities[other].aware() {
			continue
		}
		if !inReach(b.Entities[witness].Placement.Cell, b.Entities[other].Placement.Cell) {
			continue
		}
		e := b.Entities[other]
		if slices.Contains(e.PublicHeard, key) {
			continue
		}
		e.PublicHeard = append(slices.Clone(e.PublicHeard), key)
		b.Entities[other] = e
		told = true
		break
	}
	w := b.Entities[witness]
	if !slices.Contains(w.PublicHeard, key) {
		w.PublicHeard = append(slices.Clone(w.PublicHeard), key)
		b.Entities[witness] = w
	}
	_ = told
}

func (b *Town) publicCallLaw(witness, a, z string) string {
	if b.Law == nil || b.publicLawTakes() == "" {
		return ""
	}
	b.publicJudge(a)
	b.publicJudge(z)
	if a == b.playerID() {
		return b.publicFineWords(a)
	}
	if z == b.playerID() {
		return b.publicFineWords(z)
	}
	_ = witness
	return ""
}

// publicLawTakes is who can take a call: by day, an officer at the desk;
// after closing, the night desk or an officer on the beat.
func (b *Town) publicLawTakes() string {
	bz := b.station()
	if bz == nil {
		return ""
	}
	phone := b.Entities[b.stationPhoneID()].Placement.Cell
	for _, id := range staffOf(bz) {
		o := b.Entities[id]
		if o.aware() && o.Placement.Cell.FloorID == phone.FloorID && inReach(o.Placement.Cell, phone) {
			return id
		}
	}
	if !b.publicCompany() || !b.publicNight() {
		return ""
	}
	if o := b.Entities[bz.Worker]; o.aware() {
		return bz.Worker
	}
	for _, id := range bz.Helpers {
		if b.Entities[id].aware() {
			return id
		}
	}
	return ""
}

func (b *Town) publicNight() bool {
	m := b.ClockMinute(b.now)
	return m >= 18*60 || m < publicNightUntil
}

func (b *Town) publicJudge(id string) {
	e := b.Entities[id]
	e.PublicOffences++
	n := e.PublicOffences
	fine := b.coins(int64(b.number(publicSmallFine)))
	if n > 1 {
		fine = b.coins(int64(b.number(publicMediumFine)))
	}
	pay := min(fine, e.Money)
	e.Money -= pay
	b.Entities[id] = e
	b.publicFineToTown(pay)
	if n > publicSeveral {
		e = b.Entities[id]
		e.ServiceUntil = b.now + int64(b.numberOf(id, publicServiceMinutes))
		b.Entities[id] = e
	}
}

func (b *Town) publicFineToTown(pay int64) {
	if pay <= 0 {
		return
	}
	if budget := b.budget(); budget != nil {
		*budget += pay
		return
	}
	if bz := b.station(); bz != nil {
		bz.Money += pay
	}
}

func (b *Town) publicFineWords(id string) string {
	e := b.Entities[id]
	n := b.number(publicSmallFine)
	if e.PublicOffences > 1 {
		n = b.number(publicMediumFine)
	}
	fine := b.amount(b.coins(int64(n)))
	if e.PublicOffences > publicSeveral {
		return fillVars(b.packLine("public-service", "The law comes. After several times, it's a fine of {fine} and community service."), map[string]string{"fine": fine})
	}
	return fillVars(b.packLine("public-fine", "The law comes. A fine of {fine}."), map[string]string{"fine": fine})
}

// publicRounds watches evenings under way, after people have moved.
func (b *Town) publicRounds(tick int64) {
	if !b.closeCompany() {
		return
	}
	saved := b.now
	b.now = tick
	defer func() { b.now = saved }()
	for _, s := range slices.Clone(b.Closes) {
		b.publicWatchPair(s.A, s.Z)
	}
	b.publicShowWatch()
}

func (b *Town) publicShowWatch() {
	if !b.stageShow() || b.StageDay != townDay(b.now) {
		return
	}
	if b.showChildNear() {
		b.StageWell = false
	}
}

func (b *Town) showChildNear() bool {
	bz := b.stagePlace()
	if bz == nil {
		return false
	}
	stage, ok := b.Entities[stageID(bz)]
	if !ok {
		return false
	}
	for id, e := range b.Entities {
		if e.Kind != Actor || e.Dead || !e.aware() || !b.isChild(id) {
			continue
		}
		if e.Placement.Cell.FloorID == bz.FloorID || b.withinEarshot(id, stage.Placement.Cell, childFar) {
			return true
		}
	}
	return false
}

func (b *Town) showChildStop() string {
	return b.packLine("show-child", "A child is near. You don't feel comfortable. The show stops.")
}

// publicServiceTurn takes someone serving community hours to the hall.
func (b *Town) publicServiceTurn(id string, e SpatialEntity, tick int64, act func(Proposal) spatialEffect) (spatialEffect, bool) {
	if e.ServiceUntil <= tick || !e.aware() || b.isChild(id) || id == b.playerID() {
		return spatialEffect{}, false
	}
	place := b.hall()
	if place == nil {
		place = b.station()
	}
	if place == nil {
		return spatialEffect{}, false
	}
	at := e.Placement.Cell
	if at.FloorID == place.FloorID {
		return spatialEffect{kind: "actor_waited", entityID: id, entity: e}, true
	}
	if b.businessAt(at) != nil || b.atHome(at) {
		return act(Proposal{Action: ActionGoOut}), true
	}
	next, dir, ok := b.routeStep(at, func(c CellPosition) bool { return c == place.Outside || c.FloorID == place.FloorID })
	if !ok {
		return spatialEffect{}, true
	}
	effect, failure := b.walkTowards(id, e, next, dir, "", "", false)
	if failure != nil {
		return spatialEffect{}, true
	}
	return effect, true
}
