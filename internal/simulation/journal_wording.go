// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

// JournalWitnessLine is how a saved journal tells a witnessed action.
func JournalWitnessLine(b *Town, s WitnessedAction) string {
	if b == nil {
		b = &Town{}
	}
	return b.journalWitnessLine(s)
}

func (b *Town) journalWitnessLine(s WitnessedAction) string {
	who := "the " + s.Actor.Name
	if s.Actor.Ref != "" && b.Entities[s.Actor.Ref].Kind == Actor {
		who = b.theName(s.Actor.Ref) // report_names.go
	}
	if kind := performKind(s.Action); kind != "" {
		doing := showDoing(kind)
		if s.Target.Ref != "" {
			other := b.theName(s.Target.Ref)
			return b.fillPhrase("perform-saw-two", "I saw "+who+" and "+other+" "+doing+".", map[string]string{"who": who, "other": other, "doing": doing})
		}
		return b.fillPhrase("perform-saw", "I saw "+who+" "+doing+".", map[string]string{"who": who, "doing": doing})
	}
	if kind := s.Action.Hobby(); kind != "" {
		return b.fillPhrase("journal-saw-hobby", "I saw "+who+" practising "+kind+".", map[string]string{"who": who, "hobby": kind})
	}
	switch s.Action {
	case SightHandMovement:
		phrase := b.handMovementPhrase(s)
		return b.fillPhrase("journal-saw-hand", "I saw "+phrase+".", map[string]string{"phrase": phrase})
	case ActionIntroduce:
		self := b.pronounReflexive(s.Actor.Ref)
		if s.Actor.Ref != "" && b.Entities[s.Actor.Ref].Kind == Actor {
			return b.introducedWords(s.Actor.Ref, self, false, true) // report_names.go
		}
		return b.fillPhrase("journal-saw-intro", "The "+s.Actor.Name+" introduced "+self+" to me.",
			map[string]string{"name": s.Actor.Name, "self": self})
	case SightAttack:
		who, whom := b.personName(s.Actor.Ref), b.personName(s.Target.Ref) // fight.go
		if s.Target.Ref == b.playerID() {
			return b.fillPhrase("journal-hit-me", who+" hit me.", map[string]string{"who": who})
		}
		return b.fillPhrase("journal-saw-hit", "I saw "+who+" hit "+whom+".", map[string]string{"who": who, "whom": whom})
	case SightArrest:
		who, whom := b.personName(s.Actor.Ref), b.personName(s.Target.Ref) // arrest.go
		if s.Target.Ref == b.playerID() {
			return b.fillPhrase("journal-taken-me", who+" took me away to the cell.", map[string]string{"who": who})
		}
		return b.fillPhrase("journal-saw-taken", "I saw "+who+" take "+whom+" away.", map[string]string{"who": who, "whom": whom})
	case SightCarried:
		who, whom := b.personName(s.Actor.Ref), b.personName(s.Target.Ref) // laying_out.go
		return b.fillPhrase("journal-saw-carried", "I saw "+who+" carry "+whom+" home.", map[string]string{"who": who, "whom": whom})
	case SightBody:
		whom := b.personName(s.Actor.Ref) // body_found.go
		return b.fillPhrase("journal-saw-lying-still", "I found "+whom+" lying still.", map[string]string{"whom": whom})
	case SightBurial:
		whom := b.personName(s.Target.Ref) // funeral.go
		return b.fillPhrase("journal-saw-laid-to-rest", "I saw "+whom+" laid to rest.", map[string]string{"whom": whom})
	case SightForms:
		who := b.personName(s.Actor.Ref) // master.go
		return b.fillPhrase("journal-saw-forms", "I saw "+who+" practising forms in the street.", map[string]string{"who": who})
	case SightSwing:
		who := b.personName(s.Actor.Ref)
		return b.fillPhrase("journal-swung-at-me", who+" swung at me and missed.", map[string]string{"who": who})
	case SightKindness:
		who, whom := b.personName(s.Actor.Ref), b.personName(s.Target.Ref) // reputation.go
		return b.fillPhrase("journal-saw-help", "I saw "+who+" help "+whom+".", map[string]string{"who": who, "whom": whom})
	case ActionWalkOut:
		who, whom := b.personName(s.Actor.Ref), b.personName(s.Target.Ref)
		return b.fillPhrase("walk-out-journal", "I saw "+who+" and "+whom+" walking out together.", map[string]string{"who": who, "other": whom})
	case ActionStudy:
		who = b.personName(s.Actor.Ref) // reading.go
		return b.fillPhrase("journal-saw-reading", "I saw "+who+" reading.", map[string]string{"who": who})
	case ActionRest:
		return b.fillPhrase("journal-saw-rest", "I saw "+who+" sit down.", map[string]string{"who": who})
	case SightFall:
		if s.Target.Name == "" {
			return b.fillPhrase("journal-saw-fall", "I saw "+s.Actor.Name+" fall.",
				map[string]string{"who": s.Actor.Name})
		}
		object := b.pronounObject(s.Actor.Ref)
		fallback := "I saw " + s.Actor.Name + " fall, with " + s.Target.Name + " beside " + object + "."
		return b.fillPhrase("journal-saw-fall-with", fallback, map[string]string{
			"who": s.Actor.Name, "by": s.Target.Name, "object": object,
		})
	case ActionEat:
		object := "the " + s.Target.Name
		return b.fillPhrase("journal-saw-eat", "I saw "+who+" eat "+object+".", map[string]string{"who": who, "object": object})
	case ActionOpen, ActionClose, ActionKnock, ActionHarvest, ActionTake, ActionDrop, ActionPut, ActionHide:
		object := b.objectPhrase(s)
		action := string(s.Action)
		fallback := "I saw " + who + " " + action + " " + object + "."
		return b.fillPhrase("journal-saw-action", fallback,
			map[string]string{"who": who, "action": action, "object": object})
	}
	return ""
}
