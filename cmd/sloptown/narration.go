// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"cmp"
	"fmt"
	"io"
	"maps"
	"os"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/dgang0404/slop-town/internal/simulation"
	"github.com/dgang0404/slop-town/internal/view"
)

type turnNarrator struct {
	notices    *walkNotices
	previous   simulation.Scene
	town       *simulation.Town // Live town for catalogued narration on new saves, if available.
	style      string
	bold       bool
	emojis     *emojiSetting                       // Text faces in the emojis' place, if set so (emojis.go).
	walking    bool                                // A live step of this command has already been narrated.
	known      map[string]bool                     // Who has been told as someone you know, this session.
	seen       map[string]bool                     // Everyone seen this session, for telling who's new.
	pretty     bool                                // The tidy layout (pretty.go).
	told       map[string]simulation.VisibleDetail // Each thing as last seen, for not retelling it unchanged.
	keyShown   bool                                // The map's key has been shown this session.
	crowdShown bool                                // How to see a whole crowd by name was told.
	lastTold   []string                            // The last step's lines, not repeated by the next (told_once.go).
	roomsTold  map[string]bool
	skyTold    string // The light and weather as last told.
	skyKind    string // The time of day and weather that was.
	gameShown  string // The game window as last drawn, or "" while it's closed (game_window.go).
	animate    bool   // Draw the game window in, a line at a time: a real terminal, animations on.
	inBlock    bool   // A planned part of the day is playing (day_blocks.go).
	block      blockTold
	autoplay   bool // Card games are played by the character (autoplay on), with no window.
}

func (n *turnNarrator) narrLine(id, fallback string, vars map[string]string) string {
	if n.town == nil {
		if vars == nil {
			return fallback
		}
		parts := make([]string, 0, len(vars)*2)
		for key, val := range vars {
			parts = append(parts, "{"+key+"}", val)
		}
		return strings.NewReplacer(parts...).Replace(fallback)
	}
	return n.town.FillPhrase(id, fallback, vars)
}

func validNarration(style string) bool {
	return style == "brief" || style == "story"
}

func terminalBold(out io.Writer) bool {
	file, ok := terminalFile(out)
	return ok && os.Getenv("NO_COLOR") == "" && os.Getenv("TERM") != "dumb" && supportsBold(file)
}

// dim softens a place in the tidy layout, on a terminal that can.
func (n *turnNarrator) dim(detail string) string {
	if n.bold {
		return "\x1b[2m" + detail + "\x1b[22m"
	}
	return detail
}

func (n *turnNarrator) mark(detail string) string {
	if n.bold {
		return "\x1b[1m" + detail + "\x1b[0m"
	}
	return detail
}

// The first step out of a shop has its own message, which we keep.
func homeStep(town *simulation.Town, action simulation.ActionKind, walking bool, message string) bool {
	return action == simulation.ActionGoHome && walking && town.WalksBriefly() &&
		message == town.FillPhrase("spatial-head-home-walking", "You head home.", nil)
}

func (n *turnNarrator) write(out io.Writer, cmd townCommand, turn simulation.Turn) {
	if turn.Repeated {
		if !cmd.continuation {
			fmt.Fprintln(out, "This action was already completed.")
		}
		n.walking = false
		return
	}
	current := turn.Scene
	target := current.ActionTarget
	// Talking holds back who comes and goes and where people stand until the
	// talk pauses (quiet_talk.go). Faces and expressions are still told.
	talking := (cmd.Action == simulation.ActionSpeak || cmd.Action == simulation.ActionGreet) && n.town.HoldsSceneDuringTalk()
	prior := n.previous
	message := n.emojis.shown(turn.Result)
	var arrival simulation.ObservedTarget
	if cmd.Action == simulation.ActionApproach {
		message, arrival = turn.SplitWalkArrival()
	}
	message, news, _ := strings.Cut(message, "\n")
	continuing := cmd.continuation && n.walking
	// A long walk home announces itself on arrival. Suppress both the
	// opening and the otherwise empty turn's fallback to the same message.
	headingHome := homeStep(n.town, cmd.Action, turn.ContinueWalk, message)
	var lines []string
	if arrival.Ref != "" {
		lines = append(lines, n.narrLine("narr-walk-arrival", "You reach the "+n.mark(arrival.Name)+".",
			map[string]string{"object": n.mark(arrival.Name)}))
	} else if !continuing && !headingHome {
		if opening := n.actionOpening(cmd, target, current, message); opening != "" {
			lines = append(lines, opening)
		} else if cmd.Action == simulation.ActionWait && turn.ContinueWalk && n.town.OpensWaits() && strings.HasPrefix(message, "You wait") {
			// A long wait says it began, on its own line, and its first
			// minute's news follows as any later minute's would (told_once.go).
			fmt.Fprintln(out)
			fmt.Fprintln(out, message)
			continuing, n.lastTold = true, nil
		}
	} else if (cmd.Action == simulation.ActionSleep || cmd.Action == simulation.ActionNap || cmd.Action == simulation.ActionGoHome || cmd.Action == simulation.ActionTravel || cmd.Action == simulation.ActionHike || cmd.Action == simulation.ActionGoSpot || cmd.Action == simulation.ActionToilet || cmd.Action == simulation.ActionWash || cmd.Action == simulation.ActionMirror || cmd.Action == simulation.ActionBathe || cmd.Action == simulation.ActionPlaySong || cmd.Action == simulation.ActionPlayPiece || cmd.Action == simulation.ActionStopSong || cmd.Action == simulation.ActionTake || cmd.Action == simulation.ActionDiscreetTake || strings.HasPrefix(string(cmd.Action), "activity-")) && !turn.ContinueWalk && message != "" {
		lines = append(lines, n.mark(message)) // Waking up ends a night's sleep, going in ends a walk home, arriving ends a fast travel, and a pack's activity ends with its last minute.
	} else if cmd.Action == simulation.ActionSleep && strings.HasPrefix(message, "You lie down") || cmd.Action == simulation.ActionNap && message == n.town.NapBeginMessage() {
		lines = append(lines, n.mark(message)) // Having walked to bed, lying down.
	}
	if cmd.Action == simulation.ActionExamine {
		lines = append(lines, n.knownAndLooks(target, current)...)
	}
	// On a walk or a long wait, a ball game nearby is told once, when it ends.
	var ballByBall []string
	if n.notices != nil && (cmd.continuation || turn.ContinueWalk) && (walkingAction(cmd.Action) || cmd.Action == simulation.ActionWait) {
		for _, w := range current.Watched {
			ballByBall = append(ballByBall, w.Line)
		}
		n.notices.incoming = append(n.notices.incoming, current.Watched...)
	}
	// What stops the player is told last, with a label, on a line of its own.
	var stops []string
	if n.pretty || n.inBlock {
		for _, i := range current.Interrupted {
			if !n.pretty && !i.NeedsReply {
				continue
			}
			news = strings.Replace("\n"+news, "\n"+i.Line, "", 1)
			news = strings.TrimPrefix(news, "\n")
			line := i.Line
			if n.pretty {
				line = walkPhrase(stopLabels[i.By], nil) + " " + line
			}
			stops = append(stops, line)
		}
	}
	for line := range strings.SplitSeq(news, "\n") {
		if slices.Contains(ballByBall, line) {
			continue
		}
		// Name a lost destination once below, using its last visible description.
		if line != "" && !((line == "You lose sight of your destination." || n.town.SaidAs("spatial-lose-destination", line)) && prior.Details[target].Label != "") {
			lines = append(lines, n.mark(line))
		}
	}
	if !turn.ContinueWalk && !n.inBlock && !talking && cmd.Action != simulation.ActionAskTable && current.HeardGroup(n.town) {
		lines = append(lines, "To join in, choose Join the group or type “talk to the group”.")
	}
	if place := current.Self.Place; place != "" && place != prior.Self.Place {
		switch place {
		case simulation.InWorkplace:
			lines = append(lines, n.narrLine("narr-enter-place", "You enter {place}.",
				map[string]string{"place": n.mark("the " + n.town.Workplace())}))
		case simulation.InWorkplaceDoorway:
			// Entering passes the doorway on the way in, so name the arrival only;
			// reaching someone who stands in it already says where you are.
			if !(cmd.Action == simulation.ActionEnter && turn.ContinueWalk) && arrival.Ref == "" {
				lines = append(lines, n.narrLine("narr-reach-place", "You reach {place}.",
					map[string]string{"place": n.mark("the " + n.town.Workplace() + " doorway")}))
			}
		case simulation.OnStreet:
			if !strings.Contains(message, " onto ") { // “You go out onto the street.”, or onto the trail, says it already.
				lines = append(lines, n.narrLine("narr-step-onto", "You step onto {place}.",
					map[string]string{"place": n.mark("the street")}))
			}
		case simulation.InBusiness:
			if message != "" && cmd.Action != simulation.ActionWait && !slices.Contains(lines, message) && !slices.Contains(lines, n.mark(message)) {
				lines = append(lines, n.mark(message)) // “You go into the bookshop.”, once.
			}
		default:
			// A home is told as the scene tells it: yours, or someone else's.
			if first, _, _ := strings.Cut(current.Text, "\n"); strings.HasPrefix(first, "You are in ") {
				lines = append(lines, n.mark(first))
			} else {
				lines = append(lines, n.mark(place.Description()))
			}
		}
	}
	self := n.describeSelf(prior.Self, current.Self)
	if cmd.Action == simulation.ActionRest && strings.HasPrefix(message, "You ") { // The action says what they sat down on.
		if i := slices.Index(self, n.mark(n.narrLine("narr-sit-down", "You sit down.", nil))); i >= 0 {
			self[i] = n.mark(message)
		}
	}
	lines = append(lines, self...)
	own := len(lines) // What follows is what others are doing.

	// An observed act accounts for the matching change in appearance.
	explained := make(map[string]simulation.WitnessedAction)
	introduced := make(map[string]bool)
	moodsTold := 0 // A busy street tells a few moods a turn, not everyone's at once.
	switch cmd.Action {
	case simulation.ActionOpen, simulation.ActionClose, simulation.ActionPut, simulation.ActionDrop, simulation.ActionTake, simulation.ActionDiscreetTake, simulation.ActionWater:
		explained[target] = simulation.WitnessedAction{Action: cmd.Action}
	}
	doings := map[string]doing{} // What others are seen doing (doings.go).
	for _, event := range current.Witnessed {
		if kind := event.Action.Hobby(); kind != "" {
			lines = append(lines, n.narrLine("hobby-seen", "You see {who} practising {hobby}.", map[string]string{"who": personName(event.Actor.Name), "hobby": kind}))
			doings[lines[len(lines)-1]] = doing{kind: doingHobby, who: personName(event.Actor.Name), what: kind, line: lines[len(lines)-1]}
			continue
		}
		if event.Action == simulation.ActionStudy && n.town != nil {
			lines = append(lines, n.town.ReadingSightLine(event.Actor.Ref))
			continue
		}
		if event.Action == simulation.ActionWalkOut && n.town != nil {
			lines = append(lines, n.town.WalkOutSightLine(event.Actor.Ref, event.Target.Ref))
			continue
		}
		switch event.Action {
		case simulation.SightHandMovement:
			phrase := event.HandMovementPhrase()
			if n.town != nil {
				phrase = n.town.HandMovementPhrase(event)
			}
			lines = append(lines, n.narrLine("narr-see-hand", "You see {phrase}.", map[string]string{"phrase": phrase}))
		case simulation.ActionIntroduce:
			// The addressed greeting is already in the action's outcome.
			introduced[event.Actor.Ref] = true
		case simulation.ActionRest:
			lines = append(lines, n.narrLine("narr-actor-sits", "The {name} {verb}.",
				map[string]string{"name": event.Actor.Name, "verb": n.mark("sits down")}))
			doings[lines[len(lines)-1]] = doing{kind: doingSit, who: personName(event.Actor.Name), line: lines[len(lines)-1]}
			explained[event.Actor.Ref] = event
		case simulation.ActionHide:
			object := event.ObjectPhrase()
			if n.town != nil {
				object = n.town.ObjectPhrase(event)
			}
			lines = append(lines, n.narrLine("narr-actor-hides", "The {name} hides {object}.",
				map[string]string{"name": event.Actor.Name, "object": n.mark(object)}))
			explained[event.Actor.Ref] = event
		case simulation.ActionKnock:
			object := event.ObjectPhrase()
			if n.town != nil {
				object = n.town.ObjectPhrase(event)
			}
			lines = append(lines, n.narrLine("narr-actor-knocks", "The {name} knocks {object}.",
				map[string]string{"name": event.Actor.Name, "object": n.mark(object)}))
		case simulation.ActionEat:
			lines = append(lines, n.narrLine("narr-actor-eats", "The {name} {action}.",
				map[string]string{"name": event.Actor.Name, "action": n.mark("eats the " + event.Target.Name)})) // eating.go
			explained[event.Target.Ref] = event
		case simulation.ActionOpen, simulation.ActionClose, simulation.ActionTake, simulation.ActionDrop, simulation.ActionPut, simulation.ActionHarvest:
			object := event.ObjectPhrase()
			if n.town != nil {
				object = n.town.ObjectPhrase(event)
			}
			act := n.mark(string(event.Action) + "s " + object)
			lines = append(lines, n.narrLine("narr-actor-does", "The {name} {action}.",
				map[string]string{"name": event.Actor.Name, "action": act}))
			explained[event.Target.Ref] = event
		}
	}
	if line := current.Self.Atmosphere; line != "" && prior.Self.Atmosphere != line && !n.roomsTold[line] && cmd.Action != simulation.ActionWait {
		if n.roomsTold == nil {
			n.roomsTold = map[string]bool{}
		}
		n.roomsTold[line] = true
		lines = append(lines, n.mark(line))
	}
	if sky := current.Self.Sky; sky != "" && sky != n.skyTold && !(cmd.Action == simulation.ActionWait && turn.ContinueWalk) {
		// Each street words it its own way. On a walk that isn't news.
		kind := current.TimeOfDay + "/" + current.Self.Weather
		if onWalk := walkingAction(cmd.Action) && (cmd.continuation || turn.ContinueWalk); !onWalk || kind != n.skyKind {
			lines = append(lines, n.mark(sky)) // Stepping out, or the hour or weather turning, once a wait is over (weather.go).
		}
		n.skyTold, n.skyKind = sky, kind
	}
	if current.Self.Light != prior.Self.Light {
		if current.Self.Light != "" {
			lines = append(lines, n.mark(current.Self.Light.Description()))
		} else if current.Self.Place == simulation.InWorkplace {
			lines = append(lines, n.mark(n.narrLine("narr-daylight-doorway", "Daylight spills through the doorway again.", nil)))
		}
	}
	if prior.Self.Cover != "" && current.Self.Cover == "" && cmd.Action != simulation.ActionEmerge {
		lines = append(lines, n.mark(n.narrLine("narr-leave-cover", "You leave your cover.", nil)))
	}
	opened := ""
	if cmd.Action == simulation.ActionOpen {
		opened = target
	}
	var revealed []string
	// A long wait still going tells where people end up, not each step on the
	// way: their places are held back and told, if changed, when it ends.
	holding := cmd.Action == simulation.ActionWait && turn.ContinueWalk
	// On a walk through a town of several streets, the doors and people
	// passed on the way go untold: only who you notice for the first time,
	// and where you end up (long_wait.go). A look tells the rest.
	brief := n.town.WalksBriefly() && turn.ContinueWalk && cmd.Action != simulation.ActionWait && cmd.Action != simulation.ActionRest && !talking
	var held []string
	var shifts []shift // People drawing closer or moving away this turn.
	var noticed, attached map[string]bool
	// On a long wait, the people who pass are gathered like those passed on
	// a walk, so a busy street doesn't give each its own line (walk_notices.go).
	waitingOn := n.notices != nil && cmd.Action == simulation.ActionWait && (cmd.continuation || turn.ContinueWalk)
	// A walk's people are kept for one summary when it ends (walk_notices.go).
	gathering := n.notices != nil && walkingAction(cmd.Action) && (cmd.continuation || turn.ContinueWalk)
	names := map[string]string{} // Who each notice is about.
	faces := map[string]bool{}   // Faces seen on a walk or a long wait, and whether they're calm.
	arrivals := 0                // People new in view. In a crowd, who they are waits for a closer look (scene_text.go).
	for _, obj := range current.Targets {
		if _, seen := prior.Details[obj.Ref]; !seen && isPerson(current.Details[obj.Ref].State) {
			arrivals++
		}
	}
	for _, obj := range current.Targets {
		passing := -1 // Where this person's notice is in lines, if they're passing on a long wait.
		if cmd.Action == simulation.ActionHarvest && obj.Ref == turn.SelectedTarget {
			continue // The harvest sentence already introduces the sprig.
		}
		now := current.Details[obj.Ref]
		was, seen := prior.Details[obj.Ref]
		if !seen && opened != "" && now.Holder == opened {
			revealed = append(revealed, n.mark(indefiniteName(obj.Name)))
		} else if holding && seen && explained[obj.Ref].Action == "" {
			held = append(held, obj.Ref)
		} else if talking && explained[obj.Ref].Action == "" {
			if !seen {
				continue // Noticed once the talk pauses.
			}
		} else if detail := n.describeTarget(obj, current, explained[obj.Ref], obj.Ref == arrival.Ref || strings.Contains(turn.Message, obj.Name+" comes up to you") || cmd.Action == simulation.ActionWait && strings.Contains(news, obj.Name) || strings.Contains(turn.Message, obj.Name+" comes in")); detail != "" {
			if face, ok := familiarFace(now.Recognition); ok && strings.HasPrefix(detail, "You notice ") && !n.known[obj.Ref+now.Recognition] {
				// Noticed and known in one: “You notice Ravi Silva to the south, a familiar face.”
				detail = strings.TrimSuffix(detail, ".") + ", " + face + "."
				if n.known == nil {
					n.known = map[string]bool{}
				}
				n.known[obj.Ref+now.Recognition] = true
			}
			if now.Doing != "" && strings.HasPrefix(detail, "You notice ") {
				// And what they're busy with: “…, a familiar face, taking a look round.” (busy.go)
				detail = strings.TrimSuffix(detail, ".") + ", " + n.mark(now.Doing) + "."
			}
			if !brief || strings.HasPrefix(detail, "You notice ") || obj.Ref == arrival.Ref || explained[obj.Ref].Action != "" {
				lines = append(lines, detail)
				if carried, ok := strings.CutPrefix(now.State, "carrying "); ok && strings.Contains(ansi.ReplaceAllString(detail, ""), " "+now.State+" ") {
					doings[detail] = doing{kind: doingCarry, who: personName(obj.Name), what: carried, line: detail}
				}
				if isPerson(now.State) && (strings.Contains(detail, "draws closer") || strings.Contains(detail, "moves farther away")) {
					shifts = append(shifts, shift{line: len(lines) - 1, near: strings.Contains(detail, "draws closer") && squaredDistance(current.Self.Cell, now.Cell) <= crowdNear})
				}
				if n.notices != nil && isPerson(now.State) && (strings.HasPrefix(detail, "You notice ") && gathering || waitingOn && (strings.HasPrefix(detail, "You notice ") || strings.Contains(ansi.ReplaceAllString(detail, ""), " comes back into view, "))) {
					if noticed == nil {
						noticed = make(map[string]bool)
					}
					noticed[detail] = true
					names[detail] = personName(obj.Name)
					if now.First && !townsperson(obj.Name) {
						names[detail] = indefinite(obj.Name)
					}
					if waitingOn {
						passing = len(lines) - 1
					}
				}
			}
		}
		face := func(line string) {
			if (gathering || waitingOn) && (isPerson(now.State) || strings.HasPrefix(now.State, "carrying ")) && obj.Ref != target && obj.Ref != arrival.Ref {
				faces[line] = now.Calm
				if n.notices.looks == nil {
					n.notices.looks = map[string]string{}
				}
				n.notices.looks[line] = obj.Ref
			}
			if passing >= 0 { // Kept with the passer-by's notice if they're gathered in a list.
				if attached == nil {
					attached = map[string]bool{}
				}
				attached[line] = true
			}
		}
		crowded := !seen && arrivals >= crowdArrives
		if now.Recognition != "" && !crowded && now.Recognition != was.Recognition && !introduced[obj.Ref] && !n.known[obj.Ref+now.Recognition] {
			lines = append(lines, n.mark(now.Recognition))
			if waitingOn {
				faces[lines[len(lines)-1]] = true // Who they are, on a busy street, waits for the list or a look.
			}
			if n.known == nil {
				n.known = map[string]bool{}
			}
			n.known[obj.Ref+now.Recognition] = true // Said once, not each time they come back into view.
		}
		if moodKey := obj.Ref + "|mood|" + string(now.Mood); now.Expression == "" && now.MoodLook != "" && !(crowded && now.Calm) && !n.known[moodKey] && moodsTold < moodsATurn {
			moodsTold++
			// A mood is slow: told once, and again only if it swings the
			// other way, not each time someone sits down or stands up.
			lines = append(lines, n.mark(now.MoodLook))
			face(lines[len(lines)-1])
			if n.known == nil {
				n.known = map[string]bool{}
			}
			n.known[moodKey] = true
			delete(n.known, obj.Ref+"|mood|"+string(otherMood(now.Mood)))
		}
		if now.Expression != "" && now.Expression != was.Expression && !(crowded && now.Calm) && !slices.Contains(lines, n.mark(now.Expression)) &&
			!(strings.HasSuffix(now.Expression, " is smiling.") && strings.Contains(turn.Message, "The "+obj.Name+" smiles")) {
			// “The porter smiles and hands you the mirror” already shows the smile.
			lines = append(lines, n.mark(now.Expression))
			face(lines[len(lines)-1])
		}
	}
	if len(shifts) > crowdShifts {
		// In a crowd, only those coming near are told (look tells the rest).
		drop := map[int]bool{}
		for _, s := range shifts {
			drop[s.line] = !s.near
		}
		kept := lines[:0]
		for i, line := range lines {
			if !drop[i] {
				kept = append(kept, line)
			}
		}
		lines = kept
	}
	if len(revealed) > 0 {
		// Opening a container is a single action. Keep the discovery beside its cause.
		list := proseList(revealed)
		if n.style == "story" {
			open := strings.TrimSuffix(message, ".")
			lines[0] = n.narrLine("narr-open-find", open+" and find "+list+" inside.",
				map[string]string{"open": open, "list": list})
		} else if len(revealed) == 1 {
			lines = append(lines, n.narrLine("narr-inside-lies", "Inside lies "+revealed[0]+".",
				map[string]string{"item": revealed[0]}))
		} else {
			lines = append(lines, n.narrLine("narr-inside-lie", "Inside lie "+list+".",
				map[string]string{"list": list})) // One sentence, not one each.
		}
	}
	if current.Self.Cell.FloorID == prior.Self.Cell.FloorID && !talking && !brief && !(holding && n.town.WalksBriefly()) {
		// On a busy street a long wait doesn't tell each passer-by going out of sight.
		// Going home or out leaves the whole place behind, so there is nothing to lose sight of one by one.
		lines = append(lines, n.lostFromView(current, explained)...)
	}
	if len(lines) == 0 && !continuing && !headingHome {
		if cmd.Action == simulation.ActionMove {
			key, fallback := "narr-one-step", "One step {direction}."
			if current.Self.Cell.FloorID == prior.Self.Cell.FloorID && squaresBetween(prior.Self.Cell, current.Self.Cell) > 1 {
				key, fallback = "narr-running", "You run {direction}."
			}
			lines = append(lines, n.narrLine(key, fallback, map[string]string{"direction": n.mark(string(cmd.Args.Direction))}))
		} else {
			lines = append(lines, message)
		}
	}
	if n.inBlock {
		lines = n.goodBits(lines[:min(own, len(lines))]) // day_blocks.go
	}
	if n.town.TellsOnce() {
		told := lines
		if continuing {
			lines = slices.DeleteFunc(slices.Clone(lines), func(line string) bool { return slices.Contains(n.lastTold, line) })
		}
		if len(told) > 0 || !continuing {
			n.lastTold = told // A step that told nothing leaves the last one's lines as the last told.
		}
	}
	if (cmd.Action == simulation.ActionSport || cmd.Action == simulation.ActionCards || cmd.Action == simulation.ActionBridge || cmd.Action == simulation.ActionFootball || cmd.Action == simulation.ActionPoker || cmd.Action == simulation.ActionCricket || cmd.Action == simulation.ActionDominoes || cmd.Action == simulation.ActionBingo) && strings.TrimSpace(turn.Message) != "" {
		// A hand is a list, not one paragraph: the score, the trick, your
		// cards and the numbered lines each stay on their own line.
		if !continuing {
			fmt.Fprintln(out)
		}
		fmt.Fprintln(out, strings.TrimSpace(turn.Message))
		stops = nil // Told with the rest of the hand.
		said := map[string]bool{}
		for line := range strings.SplitSeq(turn.Message, "\n") {
			said[strings.TrimSpace(line)] = true
		}
		lines = slices.DeleteFunc(lines, func(line string) bool {
			return said[strings.TrimSpace(ansi.ReplaceAllString(line, ""))]
		})
	}
	if len(lines) != 0 {
		if !continuing {
			fmt.Fprintln(out)
		}
		if len(lines) == 1 && lines[0] == message && !continuing && cmd.Action != simulation.ActionWait && cmd.Action != simulation.ActionRest {
			// On an otherwise quiet turn the action itself can be the only change.
			if words, ok := strings.CutPrefix(message, "You "); ok {
				verb, rest, _ := strings.Cut(words, " ")
				lines[0] = "You " + n.mark(verb) + " " + rest
			}
		}
		lines = countAlike(view.FoldEggs(lines), n.town) // scene_text.go, counted.go
		if gathering {
			n.notices.walk(out, lines, noticed, names, faces, doings, !cmd.continuation, !turn.ContinueWalk, n.dim)
		} else if n.notices != nil {
			n.notices.write(out, lines, noticed, attached, names, faces, doings, waitingOn, n.dim)
		} else if n.pretty {
			fmt.Fprintln(out, tidy(lines, n.dim))
		} else {
			fmt.Fprintln(out, strings.Join(lines, " "))
		}
	}
	if len(lines) == 0 && gathering && !turn.ContinueWalk {
		n.notices.flush() // Nothing else to tell on arriving.
	}
	if len(stops) > 0 {
		if n.notices != nil {
			n.notices.flush() // What was noticed on the way comes first.
		}
		tellStops(out, stops)
	}
	n.rememberFaces(current)
	if n.told == nil {
		n.told = map[string]simulation.VisibleDetail{}
	}
	for ref, d := range current.Details {
		n.told[ref] = d
	}
	n.previous, n.walking = current, turn.ContinueWalk
	if talking {
		// The scene as last told, with faces as they are now: the pause tells the rest.
		n.previous.Targets, n.previous.Details = prior.Targets, maps.Clone(prior.Details)
		for ref, was := range n.previous.Details {
			if now, ok := current.Details[ref]; ok {
				was.Expression, was.Recognition = now.Expression, now.Recognition
				n.previous.Details[ref] = was
			}
		}
	}
	if len(held) > 0 {
		// Remember each held person as they were last told, so the end of the
		// wait tells only the change since then.
		n.previous.Details = maps.Clone(current.Details)
		for _, ref := range held {
			if was, ok := prior.Details[ref]; ok {
				now := current.Details[ref]
				was.Expression, was.Recognition = now.Expression, now.Recognition // Faces are told as they change.
				n.previous.Details[ref] = was
			}
		}
	}
}

// crowdArrives is how many people coming into view at once are a crowd.
const crowdArrives = 3

// knownAndLooks is what examining someone tells besides the finding: who they
// are to you, and how they look. They may have walked off since.
func (n *turnNarrator) knownAndLooks(ref string, scene simulation.Scene) []string {
	d, ok := scene.Details[ref]
	if !ok {
		d = n.previous.Details[ref]
	}
	if !isPerson(d.State) {
		return nil
	}
	var lines []string
	for _, line := range []string{d.Recognition, cmp.Or(d.Expression, d.MoodLook)} {
		if line != "" {
			lines = append(lines, n.mark(n.town.AfterName(ref, line)))
		}
	}
	if n.known == nil {
		n.known = map[string]bool{}
	}
	n.known[ref+d.Recognition], n.known[ref+"|mood|"+string(d.Mood)] = true, true // Not told again below.
	return lines
}

func (n *turnNarrator) describeSelf(was, now simulation.ObserverDetail) []string {
	var lines []string
	if was.Condition == simulation.SittingDown && now.Condition != simulation.SittingDown && now.Cover == "" {
		lines = append(lines, n.mark(n.narrLine("narr-get-up", "You get back on your feet.", nil)))
	}
	if now.Condition == simulation.SittingDown && was.Condition != simulation.SittingDown {
		lines = append(lines, n.mark(n.narrLine("narr-sit-down", "You sit down.", nil)))
	} else if now.Condition != "" && now.Condition != was.Condition {
		lines = append(lines, n.mark(n.town.SelfLine(now.Condition)))
	}
	if now.Mood != was.Mood || now.MoodWords != was.MoodWords {
		switch {
		case now.MoodWords != "":
			lines = append(lines, n.mark(now.MoodWords)) // Worded by where it comes from (mood_words.go).
		case now.Mood != "":
			lines = append(lines, n.mark(n.town.SelfLine(now.Mood)))
		case was.Mood == simulation.GoodSpirits:
			lines = append(lines, n.mark(n.narrLine("narr-good-spirits-settle", "Your good spirits settle.", nil)))
		default:
			lines = append(lines, n.mark(n.narrLine("narr-not-low", "You don't feel so low any more.", nil)))
		}
	}
	if now.Social != was.Social {
		if now.Social != "" {
			lines = append(lines, n.mark(n.town.SelfLine(now.Social)))
		} else {
			lines = append(lines, n.mark(n.narrLine("narr-social-ready", "You feel ready for company again.", nil)))
		}
	}
	if now.Feeling != was.Feeling {
		feeling := n.town.SelfLine(now.Feeling)
		if feeling == "" {
			feeling = n.narrLine("narr-relief-passes", "The feeling of relief passes.", nil)
		}
		lines = append(lines, n.mark(feeling))
	}
	return lines
}

// A person drawing closer or moving away, told on a turn. When more than
// crowdShifts move at once, as on a busy street, only those coming within
// crowdNear (squared squares, about three) are told.
type shift struct {
	line int
	near bool
}

const crowdShifts, crowdNear = 3, 9

func (n *turnNarrator) describeTarget(obj simulation.ObservedTarget, scene simulation.Scene, explained simulation.WitnessedAction, reached bool) string {
	now, told := scene.Details[obj.Ref]
	if !told {
		return "" // Near, but not told of at every step: a tree, a bush, flowers (scenery.go).
	}
	was, seen := n.previous.Details[obj.Ref]
	switch {
	case !seen && explained.Action == simulation.ActionPut && explained.Container.Ref != "" && now.Holder == explained.Container.Ref:
		return "" // The witnessed placement already names the item and its container.
	case !seen && now.Holder == scene.ObserverID:
		return n.narrLine("narr-carry", "You carry {name}.",
			map[string]string{"name": n.mark("the " + obj.Name)})
	case !seen && reached && isPerson(now.State):
		return "" // “They come up to you” already says they're here.
	case !seen && isPerson(now.State) && n.previous.Self.Cell.FloorID == scene.Self.Cell.FloorID && len(n.previous.Details) > 0 &&
		(scene.Self.Cell == n.previous.Self.Cell || !n.seen[obj.Ref]) && !(n.seen[obj.Ref] && !townsperson(obj.Name)):
		// Someone coming into view is told on its own line (owner request, 2
		// December 2026): seen for the first time, they're noticed; known
		// and coming back while you stay, they come back into view. Back in
		// view because you moved, or the workplace's own people pottering about,
		// they're only placed, below.
		if n.seen[obj.Ref] {
			return n.narrLine("narr-person-return", "{person} {verb}, {location}.", map[string]string{
				"person": capitalizeFirst(personName(obj.Name)), "verb": n.mark("comes back into view"), "location": now.Location,
			})
		}
		person := personName(obj.Name)
		if now.First {
			person = indefinite(obj.Name) // A first sight (first_sight.go).
		}
		return n.narrLine("narr-notice-person", "You notice {person} {location}.", map[string]string{
			"person": n.mark(person), "location": now.Location,
		})
	case seen && isPerson(now.State) && now.Doing != "" && now.Doing != was.Doing && now.Cell == was.Cell:
		// Someone in sight turns to something else: sits down to rest, gets
		// out a book (busy.go). Said once, when it starts.
		return n.narrLine("narr-person-doing", "{person} is now {doing}.", map[string]string{
			"person": capitalizeFirst(personName(obj.Name)), "doing": n.mark(now.Doing),
		})
	case !seen && n.town.QuietWalks() && n.toldUnchanged(obj.Ref, now) && !isPerson(now.State):
		return "" // Back in view as it was when last seen (connected_beats.go).
	case !seen:
		label := "the " + now.Label
		if now.First {
			label = indefinite(now.Label) // A first sight (first_sight.go).
		}
		return n.narrLine("narr-see-thing", "You see {label} {location}.", map[string]string{
			"label": n.mark(label), "location": now.Location,
		})
	case scene.Landmarks[obj.Ref] != "" && scene.Landmarks[obj.Ref] != n.previous.Landmarks[obj.Ref] &&
		!(n.town.ConnectsBeats() && scene.Self.Place != n.previous.Self.Place && now.Cell == was.Cell && now.Holder == was.Holder):
		// Going in or out, what stayed where it was isn't listed again (connected_beats.go).
		return n.narrLine("narr-subject-is", "The {name} is {detail}.",
			map[string]string{"name": obj.Name, "detail": n.mark(now.Location)})
	case explained.Action == "" && was.Holder != now.Holder:
		return n.narrLine("narr-subject-now", "The {name} is now {detail}.",
			map[string]string{"name": obj.Name, "detail": n.mark(now.Location)})
	case explained.Action == "" && was.State != now.State && now.State != "":
		return n.narrLine("narr-subject-now", "The {name} is now {detail}.",
			map[string]string{"name": obj.Name, "detail": n.mark(now.State)})
	case now.Holder == "" && was.Holder == "" && now.Cell != was.Cell:
		if now.Location != was.Location {
			return n.narrLine("narr-subject-now", "The {name} is now {detail}.",
				map[string]string{"name": obj.Name, "detail": n.mark(now.Location)})
		}
		// A resident can move closer while staying in the same compass direction.
		bearing := ""
		if direction, ok := strings.CutPrefix(now.Location, "to the "); n.style == "story" && ok {
			bearing = direction
		}
		before := squaredDistance(n.previous.Self.Cell, was.Cell)
		after := squaredDistance(scene.Self.Cell, now.Cell)
		switch {
		case after < before && reached:
			return "" // “You reach them”, or “they come up to you”, already says so.
		case after < before:
			if bearing != "" {
				return n.narrLine("narr-closer-bearing", "To the {direction}, the {name} {verb}.",
					map[string]string{"direction": bearing, "name": obj.Name, "verb": n.mark("draws closer")})
			}
			return n.narrLine("narr-closer", "The {name} {verb}.",
				map[string]string{"name": obj.Name, "verb": n.mark("draws closer")})
		case after > before:
			return n.narrLine("narr-farther", "The {name} {verb}.",
				map[string]string{"name": obj.Name, "verb": n.mark("moves farther away")})
		case scene.Self.Cell != n.previous.Self.Cell:
			// Keeping pace with a walking observer isn't news (owner, 7
			// December 2026): nothing is told on each leg of the walk.
			return ""
		default:
			return n.narrLine("narr-step", "The {name} {verb}.",
				map[string]string{"name": obj.Name, "verb": n.mark("takes a step")})
		}
	case !reached && n.style == "story" && now.Holder == "" && was.Holder == "" &&
		squaredDistance(n.previous.Self.Cell, was.Cell) > 1 && squaredDistance(scene.Self.Cell, now.Cell) == 1:
		// The observer has stepped alongside something they could already see.
		return n.narrLine("narr-beside-you", "The {label} is {detail}.",
			map[string]string{"label": now.Label, "detail": n.mark("beside you now")})
	}
	return ""
}

func (n *turnNarrator) lostFromView(scene simulation.Scene, explained map[string]simulation.WitnessedAction) []string {
	var lines, names []string
	takingCover := scene.Self.Cover != "" && n.previous.Self.Cover != scene.Self.Cover
	moved := scene.Self.Cell != n.previous.Self.Cell
	for _, obj := range n.previous.Targets {
		if _, visible := scene.Details[obj.Ref]; visible || explained[obj.Ref].Action == simulation.ActionTake || explained[obj.Ref].Action == simulation.ActionHide {
			continue
		}
		if takingCover {
			// From cover, what you can no longer see is what you hid from.
			name := "the " + obj.Name
			if len(n.previous.MatchingTargets(obj.Name)) > 1 || len(scene.MatchingTargets(obj.Name)) > 0 {
				name += " " + n.previous.Details[obj.Ref].Location
			}
			names = append(names, n.mark(name))
			continue
		}
		// Only what you can see is told (owner request, 2 December 2026):
		// nothing about what your own steps left behind, and of what leaves
		// your sight while you stay, only people.
		if !moved && isPerson(n.previous.Details[obj.Ref].State) && townsperson(obj.Name) {
			lines = append(lines, n.narrLine("narr-out-of-sight", "{person} {verb}.", map[string]string{
				"person": capitalizeFirst(personName(obj.Name)), "verb": n.mark("goes out of sight"),
			}))
		}
	}
	if len(names) > 0 {
		return []string{n.narrLine("narr-no-longer-see", "From here you can no longer see {list}.",
			map[string]string{"list": proseList(names)})}
	}
	return lines
}

func indefiniteName(name string) string {
	first, _ := utf8.DecodeRuneInString(name)
	if strings.ContainsRune("aeiou", unicode.ToLower(first)) {
		return "an " + name
	}
	return "a " + name
}

func proseList(items []string) string {
	switch len(items) {
	case 0:
		return ""
	case 1:
		return items[0]
	case 2:
		return items[0] + " and " + items[1]
	default:
		return strings.Join(items[:len(items)-1], ", ") + ", and " + items[len(items)-1]
	}
}

// Movement and waiting need a separate acknowledgement only on a quiet turn.
func (n *turnNarrator) actionOpening(cmd townCommand, target string, scene simulation.Scene, outcome string) string {
	switch cmd.Action {
	case simulation.ActionMove, simulation.ActionWait:
		return ""
	case simulation.ActionEnter:
		if scene.Self.Place == simulation.InWorkplace {
			return "" // The arrival line says it.
		}
	case simulation.ActionListen:
		if len(scene.Heard) != 0 {
			return n.mark(outcome)
		}
	case simulation.ActionRest:
		if scene.Self.Condition == simulation.SittingDown && n.previous.Self.Condition != simulation.SittingDown {
			return ""
		}
	case simulation.ActionTake:
		was := n.previous.Details[target]
		now := scene.Details[target]
		if n.style == "story" && now.Holder == scene.ObserverID && was.Holder != "" && was.Holder != scene.ObserverID {
			return n.narrLine("narr-pick-up-saw", "You {verb} the {label} you saw {location}.", map[string]string{
				"verb": n.mark("pick up"), "label": now.Label, "location": was.Location,
			})
		}
	}
	return outcome
}

func squaredDistance(a, b simulation.CellPosition) int {
	dx, dy := a.X-b.X, a.Y-b.Y
	return dx*dx + dy*dy
}

// isPerson reports whether a seen thing's state is a person's.
func isPerson(state string) bool {
	return slices.Contains([]string{"standing", "sitting", "sitting at the table", "crouching", "lying still", "laid out"}, state)
}

// personName is how a person is named in a sentence: a townsperson by
// their name, anyone else by their role.
func personName(name string) string {
	if theName.MatchString("the " + name) {
		return name
	}
	return "the " + name
}

// familiarFace is a recognition as a phrase: “a familiar face (the florist
// at the florist's)”.
func familiarFace(recognition string) (string, bool) {
	m := knowPattern.FindStringSubmatch(recognition)
	if m == nil {
		return "", false
	}
	if m[2] != "" {
		return "a familiar face (" + m[2] + ")", true
	}
	return "a familiar face", true
}

// rememberFaces marks every recognition in a scene as told, so a familiar
// face is named once, not each time they come back into view.
func (n *turnNarrator) rememberFaces(scene simulation.Scene) {
	for ref, detail := range scene.Details {
		if n.seen == nil {
			n.seen = map[string]bool{}
		}
		n.seen[ref] = true
		if detail.Recognition == "" {
			continue
		}
		if n.known == nil {
			n.known = map[string]bool{}
		}
		n.known[ref+detail.Recognition] = true
	}
}

// townsperson reports whether someone is named, not known by their role
// like the workplace's own people, whose comings and goings are background.
func townsperson(name string) bool { return personName(name) == name }

// toldUnchanged reports whether a thing coming back into view is as it was
// when last seen: in the same spot, held by the same thing, looking the same.
func (n *turnNarrator) toldUnchanged(ref string, now simulation.VisibleDetail) bool {
	was, ok := n.told[ref]
	return ok && was.Cell == now.Cell && was.Holder == now.Holder && was.Label == now.Label && was.State == now.State
}

// otherMood is the mood on the other side of even.
func otherMood(k simulation.PerceptionKind) simulation.PerceptionKind {
	if k == simulation.FeelingLow {
		return simulation.GoodSpirits
	}
	return simulation.FeelingLow
}

// moodsATurn is how many people's moods one turn tells; the rest wait for a
// later turn, and look tells them all.
const moodsATurn = 2

func squaresBetween(a, b simulation.CellPosition) int {
	return max(a.X-b.X, b.X-a.X) + max(a.Y-b.Y, b.Y-a.Y)
}
