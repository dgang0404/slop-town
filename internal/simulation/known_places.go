// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

// From knownPlacesVersion someone who has lived in town a while isn't told a
// first visit to its workplace or shops: the townsfolk live here, and a player who
// starts known in town (“You've lived here a while, and know most faces.”)
// has been in them before. Seed 3's book read “I went to the bakeshop for
// the first time. … I went to the cobbler's for the first time.” for such a
// player (found reading a second ordinary day). A first time inside
// someone's home is still told, and a newcomer's firsts are unchanged. The
// visit is still a beat, so it still brings a play's first chapter.
//
// The Tempest's first chapter also gets a resident's title, as the comedies'
// did at residentFramingVersion: “Home shores”, not “A strange shore”.
const knownPlacesVersion = 241

// knownPlaceBeat reports whether a moment is a first visit to the workplace
// or a shop by someone who had been there before the story began.
func (b *Town) knownPlaceBeat(actor string, m StoryMoment) bool {
	return b.ContentVersion >= knownPlacesVersion && !m.Quiet && m.Beat.Kind == BeatPlace && b.homeOn(m.Beat.Place) == nil &&
		(actor != b.playerID() || b.startsAsResident())
}

// residentTitle is a stage's title for a player known in town, if it has
// one at this town's version: The Tempest's only from knownPlacesVersion.
func (b *Town) residentTitle(p Play, index int) string {
	if p.ID == "the-tempest" && index == 0 && b.ContentVersion < knownPlacesVersion && b.Content == nil {
		return ""
	}
	return p.Stages[index].ResidentTitle
}
