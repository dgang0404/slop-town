// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
	"strings"
)

// Story shapes from Shakespeare's plays (docs/plans/narration-engine.md,
// step 4; the owner's decision of 1 December 2026 that the plays are the
// foundation). Each play is a few stages, each recognised from a beat
// (beats.go) that comes after the stage before it. The narrator notices which
// play a character's days resemble and how far into it they are. Nothing is
// scripted: a play that the days don't follow simply doesn't advance.
//   - Which play. The one the story has gone furthest into, by stages
//     reached; on a tie, the one the character's life goal names (goals.go),
//     then the list's order.
//   - Themes. A play can need themes a mod switches on (death.go): the
//     tragedies wake only in a town with death, so the murder mystery brings
//     Hamlet, Othello and Romeo and Juliet. A pack can add plays of its own,
//     or change these, as it changes any list: the grown-up mod can deepen
//     Romeo and Juliet.
//   - What it changes. The journal opens a chapter titled by each stage
//     reached. From the morning after a stage is reached, the day's line is
//     drawn on about half the days from the play's own lines for that stage.
//     They are the play's, so the base list's picks don't shift.
//
// A stage names the beats that can reach it: a kind, or a kept feeling as
// “felt:pleased”. A stage can ask for the same person as the stage before,
// as falling for someone you've met does.
const (
	maxStages = 8
)

// Seeded: each draws its own (seeded_number.go).
var (
	playShapeEvery = seededNumber{"play shape every", 2, 3} // The play gives the day's line on about one day in this many.
)

// Play is one of Shakespeare's plays, as a story shape.
type Play struct {
	ID     string
	Name   string
	Themes []string `json:",omitempty"` // Mod themes it needs, such as "death".
	Stages []Stage
}

// Stage is one stretch of a play's story.
type Stage struct {
	Title string // The chapter's plain title: “A stranger in town”.
	// ResidentTitle replaces Title when the player starts known in town
	//: “A familiar town”.
	ResidentTitle string     `json:",omitempty"`
	Beats         []string   // The beats that reach it: a kind, or "felt:FEELING".
	Same          bool       `json:",omitempty"` // It must be with the same person as the stage before.
	Lines         []Epigraph `json:",omitempty"` // Lines from the play for the days in this stage.
}

// plays are the base game's: comedies and romances the town's own life can
// follow, and three tragedies for towns with death.
var plays = []Play{
	{ID: "twelfth-night", Name: "Twelfth Night", Stages: []Stage{
		{Title: "A stranger in town", ResidentTitle: "A familiar town", Beats: []string{BeatPlace}, Lines: []Epigraph{
			{"food-of-love", "If music be the food of love, play on.", "Twelfth Night, Act 1, Scene 1"}}},
		{Title: "A new face", Beats: []string{BeatMet}, Lines: []Epigraph{
			{"greatness", "Some are born great, some achieve greatness, and some have greatness thrust upon 'em.", "Twelfth Night, Act 2, Scene 5"}}},
		{Title: "Fond of someone", Beats: []string{"felt:" + feelPleased, BeatLetIn}, Same: true, Lines: []Epigraph{
			{"love-unsought", "Love sought is good, but given unsought is better.", "Twelfth Night, Act 3, Scene 1"}}},
		{Title: "An understanding", Beats: []string{BeatGoal}, Lines: []Epigraph{
			{"journeys-end", "Journeys end in lovers meeting.", "Twelfth Night, Act 2, Scene 3"}}},
	}},
	{ID: "as-you-like-it", Name: "As You Like It", Stages: []Stage{
		{Title: "A stranger in town", ResidentTitle: "A familiar town", Beats: []string{BeatPlace}, Lines: []Epigraph{
			{"worlds-a-stage", "All the world's a stage, and all the men and women merely players.", "As You Like It, Act 2, Scene 7"}}},
		{Title: "New faces", Beats: []string{BeatMet}, Lines: []Epigraph{
			{"uses-of-adversity", "Sweet are the uses of adversity.", "As You Like It, Act 2, Scene 1"}}},
		{Title: "A welcome", Beats: []string{BeatLetIn, "felt:" + feelPleased}, Lines: []Epigraph{
			{"wise-man", "The fool doth think he is wise, but the wise man knows himself to be a fool.", "As You Like It, Act 5, Scene 1"}}},
		{Title: "A place among them", Beats: []string{BeatGoal}, Lines: []Epigraph{
			{"mirth-in-heaven", "Then is there mirth in heaven, when earthly things made even atone together.", "As You Like It, Act 5, Scene 4"}}},
	}},
	{ID: "much-ado", Name: "Much Ado About Nothing", Stages: []Stage{
		{Title: "Idle talk", Beats: []string{BeatRumor}, Lines: []Epigraph{
			{"friendship-constant", "Friendship is constant in all other things save in the office and affairs of love.", "Much Ado About Nothing, Act 2, Scene 1"}}},
		{Title: "Found out", Beats: []string{BeatLieFound, BeatSlip}, Lines: []Epigraph{
			{"slanderous-tongues", "Done to death by slanderous tongues.", "Much Ado About Nothing, Act 5, Scene 3"}}},
		{Title: "Trust mended", Beats: []string{BeatGoal, "felt:" + feelPleased}, Lines: []Epigraph{
			{"silence-herald", "Silence is the perfectest herald of joy.", "Much Ado About Nothing, Act 2, Scene 1"}}},
	}},
	{ID: "the-tempest", Name: "The Tempest", Stages: []Stage{
		{Title: "A strange shore", ResidentTitle: "Home shores", Beats: []string{BeatPlace}, Lines: []Epigraph{
			{"brave-new-world", "O brave new world, that has such people in't!", "The Tempest, Act 5, Scene 1"}}},
		{Title: "Tales told", Beats: []string{BeatRumor, BeatMet}, Lines: []Epigraph{
			{"past-is-prologue", "What's past is prologue.", "The Tempest, Act 2, Scene 1"}}},
		{Title: "Wiser", Beats: []string{BeatGoal}, Lines: []Epigraph{
			{"such-stuff", "We are such stuff as dreams are made on, and our little life is rounded with a sleep.", "The Tempest, Act 4, Scene 1"}}},
	}},
	{ID: "hamlet", Name: "Hamlet", Themes: []string{ThemeDeath}, Stages: []Stage{
		{Title: "A death", Beats: []string{BeatDeath, BeatFoundDead, BeatSawFall, BeatCondoled, BeatCondoledBy}, Lines: []Epigraph{
			{"something-rotten", "Something is rotten in the state of Denmark.", "Hamlet, Act 1, Scene 4"}}},
		{Title: "Questions", Beats: []string{BeatRumor, BeatAlibi, BeatCaught, BeatOverheard, BeatConfided}, Lines: []Epigraph{
			{"method-in-madness", "Though this be madness, yet there is method in't.", "Hamlet, Act 2, Scene 2"}}},
		{Title: "The conscience caught", Beats: []string{BeatSlip, BeatLieFound, BeatConfront, BeatConfessed, BeatWeapon, BeatCaught, BeatOverheard, BeatConfided}, Lines: []Epigraph{
			{"plays-the-thing", "The play's the thing wherein I'll catch the conscience of the king.", "Hamlet, Act 2, Scene 2"}}},
		{Title: "The truth named", Beats: []string{BeatSolved}, Lines: []Epigraph{
			{"rest-is-silence", "The rest is silence.", "Hamlet, Act 5, Scene 2"}}},
	}},
	{ID: "othello", Name: "Othello", Themes: []string{ThemeDeath}, Stages: []Stage{
		{Title: "Trust given", Beats: []string{"felt:" + feelPleased, BeatLetIn}, Lines: []Epigraph{
			{"what-they-seem", "Men should be what they seem.", "Othello, Act 3, Scene 3"}}},
		{Title: "Poisoned words", Beats: []string{BeatRumor}, Lines: []Epigraph{
			{"green-eyed-monster", "O, beware, my lord, of jealousy; it is the green-eyed monster which doth mock the meat it feeds on.", "Othello, Act 3, Scene 3"}}},
		{Title: "Lies laid bare", Beats: []string{BeatLieFound, BeatConfront, BeatCalledOut}, Lines: []Epigraph{
			{"not-what-i-am", "I am not what I am.", "Othello, Act 1, Scene 1"}}},
		{Title: "A death", Beats: []string{BeatDeath, BeatFoundDead, BeatSawFall, BeatCondoled, BeatCondoledBy}, Lines: []Epigraph{
			{"loved-too-well", "One that loved not wisely but too well.", "Othello, Act 5, Scene 2"}}},
	}},
	// The lovers' tragedy: the one you grew fond of is the one who dies.
	{ID: "romeo-and-juliet", Name: "Romeo and Juliet", Themes: []string{ThemeDeath}, Stages: []Stage{
		{Title: "Two households", Beats: []string{BeatMet}, Lines: []Epigraph{
			{"two-households", "Two households, both alike in dignity, in fair Verona, where we lay our scene.", "Romeo and Juliet, Prologue"}}},
		{Title: "A secret bond", Beats: []string{"felt:" + feelPleased, BeatLetIn}, Same: true, Lines: []Epigraph{
			{"boundless-as-the-sea", "My bounty is as boundless as the sea, my love as deep.", "Romeo and Juliet, Act 2, Scene 2"}}},
		{Title: "Parted", Beats: []string{BeatDeath, BeatFoundDead}, Same: true, Lines: []Epigraph{
			{"story-of-more-woe", "For never was a story of more woe than this of Juliet and her Romeo.", "Romeo and Juliet, Act 5, Scene 3"}}},
	}},
	// More of the comedies, romances and problem plays (the owner, 14 December
	// 2026: all of Shakespeare's works, so a big town's parts can tell
	// different stories). Themes, not lines: they quote nothing.
	{ID: "comedy-of-errors", Name: "The Comedy of Errors", Stages: []Stage{
		{Title: "Strangers in the street", ResidentTitle: "A busy street", Beats: []string{BeatPlace}},
		{Title: "Taken for someone else", Beats: []string{BeatRumor}},
		{Title: "Words at cross purposes", Beats: []string{BeatConfront, BeatCalledOut, "felt:" + feelIrritated}},
		{Title: "All made plain", Beats: []string{BeatLieFound, "felt:" + feelPleased}},
	}},
	{ID: "taming-of-the-shrew", Name: "The Taming of the Shrew", Stages: []Stage{
		{Title: "A sharp first meeting", Beats: []string{BeatMet}},
		{Title: "Crossed words", Beats: []string{"felt:" + feelIrritated}, Same: true},
		{Title: "A kindness", Beats: []string{BeatHelped, BeatHelpedBy}, Same: true},
		{Title: "A match after all", Beats: []string{"felt:" + feelPleased, BeatLetIn}, Same: true},
	}},
	{ID: "two-gentlemen", Name: "The Two Gentlemen of Verona", Stages: []Stage{
		{Title: "Old friends", Beats: []string{BeatLetIn, BeatMet}},
		{Title: "A third between them", Beats: []string{BeatMet}},
		{Title: "Friendship strained", Beats: []string{BeatRumor, BeatCalledOut, "felt:" + feelIrritated}},
		{Title: "Friends again", Beats: []string{BeatConfessed, "felt:" + feelPleased}},
	}},
	{ID: "loves-labours-lost", Name: "Love's Labour's Lost", Stages: []Stage{
		{Title: "A resolution", Beats: []string{BeatHope}},
		{Title: "Company after all", Beats: []string{BeatMet}},
		{Title: "Welcomed in", Beats: []string{BeatLetIn, "felt:" + feelPleased}},
		{Title: "A year to wait", Beats: []string{"felt:" + feelLow}},
	}},
	{ID: "merry-wives", Name: "The Merry Wives of Windsor", Stages: []Stage{
		{Title: "Gossip", Beats: []string{BeatRumor}},
		{Title: "A face that slips", Beats: []string{BeatSlip}},
		{Title: "Neighbours compare notes", Beats: []string{BeatLieFound, BeatConfront}},
		{Title: "A laugh shared", Beats: []string{"felt:" + feelPleased, "felt:" + feelEmbarrassed}},
	}},
	{ID: "alls-well", Name: "All's Well That Ends Well", Stages: []Stage{
		{Title: "A hope", Beats: []string{BeatHope}},
		{Title: "Help given", Beats: []string{BeatHelped}},
		{Title: "Owed thanks", Beats: []string{BeatHelpedBy, "felt:" + feelPleased}},
		{Title: "Ends well", Beats: []string{BeatGoal}},
	}},
	{ID: "measure-for-measure", Name: "Measure for Measure", Stages: []Stage{
		{Title: "Someone taken in", Beats: []string{BeatSawTaken, BeatTaken}},
		{Title: "Talk of it", Beats: []string{BeatRumor}},
		{Title: "Words with the one in charge", Beats: []string{BeatConfront, BeatCalledOut}},
		{Title: "The truth owned", Beats: []string{BeatConfessed, BeatLieFound}},
	}},
	{ID: "pericles", Name: "Pericles", Stages: []Stage{
		{Title: "Far from home", ResidentTitle: "Out of one's way", Beats: []string{BeatPlace}},
		{Title: "Kindness from strangers", Beats: []string{BeatHelpedBy, BeatLetIn}},
		{Title: "Hard times", Beats: []string{"felt:" + feelLow}},
		{Title: "Found again", Beats: []string{"felt:" + feelPleased, BeatGoal}},
	}},
	{ID: "cymbeline", Name: "Cymbeline", Stages: []Stage{
		{Title: "A slander", Beats: []string{BeatRumor}},
		{Title: "Doubt", Beats: []string{"felt:" + feelLow, "felt:" + feelIrritated}},
		{Title: "The lie unpicked", Beats: []string{BeatLieFound, BeatSlip}},
		{Title: "Forgiven", Beats: []string{BeatConfessed, "felt:" + feelPleased}},
	}},
	{ID: "troilus-and-cressida", Name: "Troilus and Cressida", Stages: []Stage{
		{Title: "A promise", Beats: []string{"felt:" + feelPleased, BeatLetIn}},
		{Title: "Rumours from the other side", Beats: []string{BeatRumor}},
		{Title: "Broken faith", Beats: []string{BeatLieFound, BeatCalledOut}},
		{Title: "Bitter wisdom", Beats: []string{"felt:" + feelLow}},
	}},
	{ID: "two-noble-kinsmen", Name: "The Two Noble Kinsmen", Stages: []Stage{
		{Title: "Two friends", Beats: []string{BeatLetIn, BeatMet}},
		{Title: "Divided feelings", Beats: []string{BeatCrossed}},
		{Title: "Rivals", Beats: []string{"felt:" + feelIrritated, BeatConfront}},
		{Title: "A hard settling", Beats: []string{BeatGoal, "felt:" + feelLow}},
	}},
	{ID: "midsummer", Name: "A Midsummer Night's Dream", Stages: []Stage{
		{Title: "Out among strangers", Beats: []string{BeatPlace}},
		{Title: "Hearts at odds", Beats: []string{BeatCrossed}},
		{Title: "A tale goes round", Beats: []string{BeatRumor}},
		{Title: "The muddle untangled", Beats: []string{BeatLieFound, BeatConfessed}},
	}},
	{ID: "winters-tale", Name: "The Winter's Tale", Stages: []Stage{
		{Title: "Doubt sown", Beats: []string{BeatRumor}},
		{Title: "A parting", Beats: []string{BeatConfront, BeatCalledOut}},
		{Title: "The years between", Beats: []string{BeatTownPast}},
		{Title: "A door reopened", Beats: []string{BeatLetIn}},
	}},
	{ID: "merchant-of-venice", Name: "The Merchant of Venice", Stages: []Stage{
		{Title: "A debt of kindness", Beats: []string{BeatHelped, BeatHelpedBy}},
		{Title: "News of trouble", Beats: []string{BeatRumor}},
		{Title: "A debt called in", Beats: []string{BeatConfront, BeatAccusedBy}},
		{Title: "Mercy", Beats: []string{BeatHelped, BeatCondoled}},
	}},
	{ID: "king-john", Name: "King John", Stages: []Stage{
		{Title: "An old claim", Beats: []string{BeatTownPast}},
		{Title: "A rival account", Beats: []string{BeatRumor}},
		{Title: "A challenge", Beats: []string{BeatConfront, BeatCalledOut}},
		{Title: "A claim undone", Beats: []string{BeatLieFound, BeatConfessed}},
	}},
	{ID: "richard-ii", Name: "Richard II", Stages: []Stage{
		{Title: "At home among friends", Beats: []string{BeatLetIn}},
		{Title: "A quarrel", Beats: []string{BeatConfront}},
		{Title: "On unfamiliar ground", Beats: []string{BeatPlace}},
		{Title: "What was lost", Beats: []string{BeatTownPast, BeatUnseated}},
	}},
	{ID: "henry-iv-1", Name: "Henry IV, Part 1", Stages: []Stage{
		{Title: "Unlikely companions", Beats: []string{BeatMet}},
		{Title: "A reputation in doubt", Beats: []string{BeatRumor}},
		{Title: "Putting things right", Beats: []string{BeatHelped}},
		{Title: "Honour earned", Beats: []string{BeatGoal, BeatOffice}},
	}},
	{ID: "henry-iv-2", Name: "Henry IV, Part 2", Stages: []Stage{
		{Title: "Uneasy news", Beats: []string{BeatRumor}},
		{Title: "An old companion", Beats: []string{BeatTownPast}},
		{Title: "The reckoning", Beats: []string{BeatConfront, BeatCalledOut}},
		{Title: "A different path", Beats: []string{BeatPlace}},
	}},
	{ID: "henry-v", Name: "Henry V", Stages: []Stage{
		{Title: "New ground", Beats: []string{BeatPlace}},
		{Title: "An ally found", Beats: []string{BeatMet}},
		{Title: "Standing together", Beats: []string{BeatHelped, BeatHelpedBy}},
		{Title: "An accord", Beats: []string{BeatLetIn, BeatOffice}},
	}},
	{ID: "henry-vi-1", Name: "Henry VI, Part 1", Stages: []Stage{
		{Title: "Old loyalties", Beats: []string{BeatTownPast}},
		{Title: "New faces", Beats: []string{BeatMet}},
		{Title: "Factions form", Beats: []string{BeatRumor, BeatStood}},
		{Title: "The first breach", Beats: []string{BeatConfront}},
	}},
	{ID: "henry-vi-2", Name: "Henry VI, Part 2", Stages: []Stage{
		{Title: "A charge whispered", Beats: []string{BeatRumor}},
		{Title: "The story tested", Beats: []string{BeatLieFound}},
		{Title: "Open resistance", Beats: []string{BeatConfront}},
		{Title: "Led away", Beats: []string{BeatTaken, BeatSawTaken}},
	}},
	{ID: "henry-vi-3", Name: "Henry VI, Part 3", Stages: []Stage{
		{Title: "A broken alliance", Beats: []string{BeatConfront}},
		{Title: "Shelter", Beats: []string{BeatLetIn}},
		{Title: "A friend changes sides", Beats: []string{BeatConfessed, BeatCalledOut}},
		{Title: "An uncertain peace", Beats: []string{BeatHelped}},
	}},
	{ID: "richard-iii", Name: "Richard III", Stages: []Stage{
		{Title: "A friendly welcome", Beats: []string{BeatMet}},
		{Title: "A whisper against a friend", Beats: []string{BeatRumor}},
		{Title: "The mask slips", Beats: []string{BeatSlip, BeatLieFound}},
		{Title: "Called to account", Beats: []string{BeatConfront, BeatTaken, BeatUnseated}},
	}},
	{ID: "henry-viii", Name: "Henry VIII", Stages: []Stage{
		{Title: "A place at the table", Beats: []string{BeatLetIn}},
		{Title: "A name in doubt", Beats: []string{BeatRumor}},
		{Title: "The truth owned", Beats: []string{BeatConfessed}},
		{Title: "A new beginning", Beats: []string{BeatGoal, BeatPlace, BeatOffice}},
	}},
	{ID: "macbeth", Name: "Macbeth", Themes: []string{ThemeDeath}, Stages: []Stage{
		{Title: "A hand in blood", Beats: []string{BeatOwnDeed}},
		{Title: "The news breaks", Beats: []string{BeatDeath}},
		{Title: "Fear of discovery", Beats: []string{BeatRumor, BeatAlibi}},
		{Title: "The reckoning", Beats: []string{BeatTaken, BeatConfided, BeatAccusedBy}},
	}},
	{ID: "king-lear", Name: "King Lear", Themes: []string{ThemeDeath}, Stages: []Stage{
		{Title: "An open house", Beats: []string{BeatLetIn}},
		{Title: "Faith put to the test", Beats: []string{BeatConfront}},
		{Title: "Shelter elsewhere", Beats: []string{BeatPlace}},
		{Title: "Grief too late", Beats: []string{BeatDeath, BeatCondoled}},
	}},
	{ID: "julius-caesar", Name: "Julius Caesar", Themes: []string{ThemeDeath}, Stages: []Stage{
		{Title: "Friends confer", Beats: []string{BeatMet}},
		{Title: "An alliance in secret", Beats: []string{BeatRumor}},
		{Title: "A life cut short", Beats: []string{BeatDeath, BeatOwnDeed}},
		{Title: "The crowd turns", Beats: []string{BeatConfront, BeatTaken}},
	}},
	{ID: "titus-andronicus", Name: "Titus Andronicus", Themes: []string{ThemeDeath}, Stages: []Stage{
		{Title: "A loss in the family", Beats: []string{BeatDeath}},
		{Title: "Grief shared", Beats: []string{BeatCondoled, BeatCondoledBy}},
		{Title: "Blame", Beats: []string{BeatRumor, BeatAccusedBy}},
		{Title: "A bitter answer", Beats: []string{BeatConfront, BeatOwnDeed}},
	}},
	{ID: "timon-of-athens", Name: "Timon of Athens", Themes: []string{ThemeDeath}, Stages: []Stage{
		{Title: "An open hand", Beats: []string{BeatHelped}},
		{Title: "Many guests", Beats: []string{BeatLetIn}},
		{Title: "False friends", Beats: []string{BeatLieFound}},
		{Title: "Alone at the end", Beats: []string{BeatDeath}},
	}},
	{ID: "coriolanus", Name: "Coriolanus", Themes: []string{ThemeDeath}, Stages: []Stage{
		{Title: "A public service", Beats: []string{BeatHelped}},
		{Title: "The town takes sides", Beats: []string{BeatConfront}},
		{Title: "Exile", Beats: []string{BeatPlace}},
		{Title: "Word of a death", Beats: []string{BeatDeath}},
	}},
	{ID: "antony-and-cleopatra", Name: "Antony and Cleopatra", Themes: []string{ThemeDeath}, Stages: []Stage{
		{Title: "Two lives meet", Beats: []string{BeatMet}},
		{Title: "A divided heart", Beats: []string{BeatCrossed}},
		{Title: "News from afar", Beats: []string{BeatRumor}},
		{Title: "The final parting", Beats: []string{BeatDeath}},
	}},
}

func (b *Town) playList() []Play {
	if b.Content != nil && len(b.Content.Plays) > 0 {
		return b.Content.Plays
	}
	return plays
}

func validPlayEntry(p Play) bool {
	if !plainText(p.Name, 80) || strings.ContainsAny(p.Name, "{}") || len(p.Stages) == 0 || len(p.Stages) > maxStages {
		return false
	}
	for _, theme := range p.Themes {
		if !slices.Contains(knownThemes, theme) {
			return false
		}
	}
	for _, s := range p.Stages {
		if !plainText(s.Title, 80) || strings.ContainsAny(s.Title, "{}") || len(s.Beats) == 0 {
			return false
		}
		for _, spec := range s.Beats {
			if !validBeatSpec(spec) {
				return false
			}
		}
		for _, l := range s.Lines {
			if !validEpigraph(l) {
				return false
			}
		}
	}
	return true
}

// validBeatSpec reports whether a stage's beat is a known kind, or a kept feeling.
func validBeatSpec(spec string) bool {
	if feeling, ok := strings.CutPrefix(spec, BeatFelt+":"); ok {
		return slices.Contains([]string{feelPleased, feelIrritated, feelLow, feelEmbarrassed}, feeling)
	}
	_, ok := beatWeights[spec]
	return ok
}

// matches reports whether a beat can reach a stage.
func (s Stage) matches(beat Beat) bool {
	for _, spec := range s.Beats {
		if spec == beat.Kind || beat.Kind == BeatFelt && spec == BeatFelt+":"+beat.Feeling {
			return true
		}
	}
	return false
}

// PlayProgress is how far a character's story has gone into a play.
type PlayProgress struct {
	Play    Play
	Reached []int64 // The tick each stage was reached, in order.
}

// progressIn follows a character's beats through one play.
func progressIn(play Play, beats []Beat) PlayProgress {
	p := PlayProgress{Play: play}
	next, with := 0, ""
	for _, stage := range play.Stages {
		found := false
		for i := next; i < len(beats); i++ {
			beat := beats[i]
			if !stage.matches(beat) || stage.Same && with != "" && beat.With != with {
				continue
			}
			p.Reached = append(p.Reached, beat.Tick)
			next, found = i+1, true
			if beat.With != "" {
				with = beat.With
			}
			break
		}
		if !found {
			break
		}
	}
	return p
}

// playOf is the play a character's story resembles most, if any: the one
// gone furthest into; then their goal's; then the list's order.
func (b *Town) playOf(actor string, beats []Beat) (PlayProgress, bool) {
	goal, _ := b.goalOf(actor)
	var best PlayProgress
	found := false
	better := func(p PlayProgress) bool {
		if !found {
			return true
		}
		if len(p.Reached) != len(best.Reached) {
			return len(p.Reached) > len(best.Reached)
		}
		return p.Play.ID == goal.Play && best.Play.ID != goal.Play
	}
	for _, play := range b.playList() {
		if !slices.ContainsFunc(play.Themes, func(t string) bool { return !b.allows(t) }) {
			if p := progressIn(play, beats); len(p.Reached) > 0 && better(p) {
				best, found = p, true
			}
		}
	}
	return best, found
}

// stageOn is the stage a play had reached before a town day began, or -1.
func (p PlayProgress) stageOn(day int64) int {
	stage := -1
	for i, tick := range p.Reached {
		if townDay(tick) < day {
			stage = i
		}
	}
	return stage
}

// playOpening is the day's line from the character's play, on the days the
// play gives it, or "".
func (b *Town) playOpening(p PlayProgress, tick int64) string {
	day := townDay(tick)
	stage := p.stageOn(day)
	if !quoteShakespeare || stage < 0 || seededSample(b.Seed, "play/line", uint64(day))%uint64(b.number(playShapeEvery)) != 0 {
		return ""
	}
	lines := p.Play.Stages[stage].Lines
	if len(lines) == 0 {
		return ""
	}
	e := lines[seededSample(b.Seed, "play/line/pick", uint64(day))%uint64(len(lines))]
	return b.playStageLineQuoted(e)
}

// PlayLine describes a character's play for developer tools: “Hamlet, 3 of 4
// stages: A death; Questions; The conscience caught”.
func (b *Town) PlayLine(actor string, visit func(func(Event) error) error) (string, error) {
	beats, err := b.Beats(actor, visit)
	if err != nil {
		return "", err
	}
	p, ok := b.playOf(actor, beats)
	if !ok {
		return "", nil
	}
	var titles []string
	for i := range p.Reached {
		titles = append(titles, b.playStageTitle(p.Play, i))
	}
	return fmt.Sprintf("%s, %d of %d stages: %s", p.Play.Name, len(p.Reached), len(p.Play.Stages), strings.Join(titles, "; ")), nil
}
