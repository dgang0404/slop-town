// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"net/url"
	"slices"
	"strconv"
	"strings"
)

// Paid time off (docs/plans/town-calendar.md; owner, 28 December 2026: "let's give
// everyone 6 weeks of vacation … so townsfolk aren't working all the time. You can't take
// more than 5 business days off in a row"). Everyone who works has 30 working days a year,
// on their usual pay, and fewer in a shorter year. Five working days in a row is the most,
// and the free days either side don't count. A place's only worker waits until somebody
// else can cover.
//
// Townsfolk's own days come from the seed and their nature, so they aren't saved: a few
// long breaks or many short ones, spread over the year, one of them round their birthday.
// The player says which days, as they like.
const (
	ActionTimeOff ActionKind = "time_off" // Body is the days, as they were said; Stream is "cancel" to work them after all.
	timeOffKind              = "time_off_booked"
	timeOffCancel            = "cancel"

	timeOffYear  = 30 // Working days in a year of 365: six weeks.
	timeOffInRow = 5
	backLately   = 3 // Days somebody's still just back for.
	timeOffTalk  = 3 // One thread in this many, from somebody with time off to talk of.

	threadOffSoon = "offsoon" // Time off that's coming,
	threadOffBack = "offback" // and time off that's just been.
)

// TimeOff is the days somebody has asked for, by town day, and what they've had of a year's.
type TimeOff struct {
	Year  int64 // Counted from the town's first day.
	Taken int
	Days  []int64 `json:",omitempty"`
}

var timeOffPhraseIDs = []string{"time-off-booked", "time-off-back-to-work", "time-off-none", "time-off-today",
	"fail-time-off-job", "fail-time-off-when", "fail-time-off-past", "fail-time-off-left", "fail-time-off-row", "fail-time-off-cover", "fail-time-off-free", "fail-time-off-had", "fail-time-off-notyet", "fail-time-off-next-year"}

// timeOffDays is how many working days off a year has, by its length.
func (b *Town) timeOffDays() int {
	const inLife = 365
	return max(1, int((b.daysPerYear()*timeOffYear+inLife/2)/inLife))
}

func (b *Town) workYear(day int64) (year, into int64) {
	length := b.daysPerYear()
	return (day - 1) / length, (day - 1) % length
}

// workmates are the others who work where somebody does.
func (b *Town) workmates(id string) (others []string) {
	bz := b.workplaceOf(id)
	if j := b.Entities[id].Contract; bz == nil && j != nil {
		if at := b.businessOn(j.Floor); at != nil && !b.isWorkplace(at) {
			bz = at
		}
	}
	switch {
	case bz != nil:
		others = append([]string{bz.Worker}, bz.Helpers...)
	default:
		for _, post := range b.staffPosts() {
			others = append(others, url.PathEscape(b.WorldID)+"/"+post.LocalID())
		}
		for _, h := range b.hands {
			others = append(others, h.ID)
		}
	}
	return slices.DeleteFunc(others, func(other string) bool { return other == id || other == "" || b.Entities[other].Dead })
}

// coverFor is whether somebody else is working where they do on a day.
func (b *Town) coverFor(id string, day int64) bool {
	return slices.ContainsFunc(b.workmates(id), func(other string) bool { return !b.dayOff(other, day) && !b.wantsOff(other, day) })
}

// onTimeOff is whether a working day of theirs is one of their paid days off.
func (b *Town) onTimeOff(id string, day int64) bool {
	return b.wantsOff(id, day) && b.coverFor(id, day)
}

// wantsOff is whether a day's one they've asked for: the player's own, or by the seed.
func (b *Town) wantsOff(id string, day int64) bool {
	e := b.Entities[id]
	if e.TimeOff != nil && slices.Contains(e.TimeOff.Days, day) {
		return true
	}
	if id == b.playerID() || day < 1 || b.SeasonDays == 0 {
		return false // A town from before there was any.
	}
	total, year := b.timeOffDays(), b.daysPerYear()
	size := min(total, max(1, min(timeOffInRow, b.rangeFor("time off/size/"+id, 1, timeOffInRow)+modifier(e.Curious)))) // The curious go off for longer.
	breaks := (total + size - 1) / size
	every := year / int64(breaks)
	y, into := b.workYear(day)
	n := into / every
	if n >= int64(breaks) {
		return false
	}
	if n == int64(breaks)-1 {
		size = total - size*(breaks-1)
	}
	room := max(1, every-int64(size)-weekLength) // So there's work between one and the next.
	starts := int64(seededSample(b.Seed, "time off/"+id, uint64(y*year+n)) % uint64(room))
	if born, ok := b.Birthday(id); ok && born.Day > 0 {
		if on := b.birthdayOn(id) - n*every; on >= 0 && on < every {
			starts = max(0, min(room-1, on-int64(size)/2))
		}
	}
	first := y*year + n*every + starts + 1
	if day < first || b.dayOff(id, day) {
		return false
	}
	worked := 0
	for d := first; d < day; d++ {
		if !b.dayOff(id, d) {
			if worked++; worked >= size {
				return false
			}
		}
	}
	return true
}

// timeOffRow is how many working days off in a row there'd be, with these.
func (b *Town) timeOffRow(id string, days []int64) (longest int) {
	row := 0
	for d := days[0]; d <= days[len(days)-1]; d++ {
		switch {
		case slices.Contains(days, d):
			row++
			longest = max(longest, row)
		case !b.dayOff(id, d):
			row = 0
		}
	}
	return longest
}

// dayWords is a day as somebody would say it: today, tomorrow, Thursday, or
// Thursday 14 July once it's over a week off.
func (b *Town) dayWords(day int64) string {
	d := b.calendarDay(day - 1)
	switch off := day - townDay(b.now); {
	case off == 0:
		return "today"
	case off == 1:
		return "tomorrow"
	case off > 1 && off < weekLength:
		return d.Weekday
	}
	return d.Weekday + " " + d.DayMonth()
}

// dayNamed reads a day as it's said, the next there is of it, or 0.
func (b *Town) dayNamed(said string) int64 {
	today := townDay(b.now)
	said = strings.TrimPrefix(strings.ToLower(strings.TrimSpace(said)), "on ")
	switch said {
	case "", "tomorrow":
		return today + 1
	case "today":
		return today
	}
	for d := today + 1; d <= today+b.daysPerYear(); d++ {
		on := b.calendarDay(d - 1)
		if d <= today+weekLength && said == strings.ToLower(on.Weekday) || said == strings.ToLower(on.DayMonth()) ||
			said == strings.ToLower(on.Weekday+" "+on.DayMonth()) || said == strings.ToLower(fmt.Sprintf("%s %d", on.Month, on.Day)) {
			return d
		}
	}
	return 0
}

// daysAsked reads “3 days from Thursday”, “tomorrow” or “a week from 14 July”: so many
// working days of theirs, from a day.
func (b *Town) daysAsked(id, said string) (days []int64, ok bool) {
	n, from := 1, said
	if count, rest, found := strings.Cut(said, " from "); found {
		from = rest
		many, unit, _ := strings.Cut(strings.TrimSpace(count), " ")
		switch {
		case unit == "week" && (many == "a" || many == "1" || many == "one"):
			n = timeOffInRow
		case unit == "day" || unit == "days":
			var err error
			if n, err = strconv.Atoi(many); err != nil {
				if n = slices.Index([]string{"no", "one", "two", "three", "four", "five", "six", "seven"}, many); many == "a" {
					n = 1
				}
			}
		default:
			n = 0
		}
	} else if rest, week := strings.CutPrefix(said, "a week"); week && rest == "" {
		n, from = timeOffInRow, ""
	}
	first := b.dayNamed(from)
	if first == 0 || n < 1 || n > b.timeOffDays()+1 { // One over, to be told so.
		return nil, false
	}
	if n == 1 {
		return []int64{first}, true
	}
	for d := first; len(days) < n && d < first+b.daysPerYear(); d++ {
		if !b.dayOff(id, d) {
			days = append(days, d)
		}
	}
	return days, len(days) == n
}

// timeOffLeft is how many days somebody has left of the year a day's in.
func (b *Town) timeOffLeft(id string, day int64) int {
	left := b.timeOffDays()
	if off := b.Entities[id].TimeOff; off != nil {
		if year, _ := b.workYear(day); off.Year == year {
			left -= off.Taken
		}
	}
	return max(0, left)
}

func (b *Town) planTimeOff(id string, actor SpatialEntity, args ActionArgs) (spatialEffect, *actionFailure) {
	no := func(line, fallback string, words map[string]string) (spatialEffect, *actionFailure) {
		return spatialEffect{}, &actionFailure{"action_unavailable", b.fillPhrase(line, fallback, words)}
	}
	if actor.Contract == nil && !b.isStaffMember(id) && b.workplaceOf(id) == nil {
		return no("fail-time-off-job", "You haven't a job to take time off from.", nil)
	}
	today := townDay(b.now)
	days, ok := b.daysAsked(id, args.Body)
	if !ok {
		return no("fail-time-off-when", "Say which day: time off tomorrow, time off Thursday, or time off 3 days from 14 July.", nil)
	}
	off := TimeOff{}
	if actor.TimeOff != nil {
		off = *actor.TimeOff
	}
	off.Days = slices.DeleteFunc(slices.Clone(off.Days), func(d int64) bool { return d < today-weekLength }) // Long gone.
	started := func(day int64) bool {
		_, _, start, _, works := b.workShiftOf(id)
		return day < today || day == today && works && b.ClockMinute(b.now) >= start
	}
	words := map[string]string{"day": b.dayWords(days[0]), "most": numberWord(timeOffInRow)}
	if len(days) > 1 {
		words["day"] = numberWord(len(days)) + " days from " + words["day"]
	}
	if args.Stream == timeOffCancel {
		were := len(off.Days)
		off.Days = slices.DeleteFunc(off.Days, func(d int64) bool { return slices.Contains(days, d) && !started(d) })
		if were == len(off.Days) {
			return no("fail-time-off-notyet", "You haven't got {day} off, or it's begun.", words)
		}
		off.Taken = max(0, off.Taken-(were-len(off.Days)))
		actor.TimeOff = &off
		words["left"] = strconv.Itoa(max(0, b.timeOffDays()-off.Taken))
		return spatialEffect{kind: timeOffKind, entityID: id, entity: actor, payload: EventPayload{Verdict: timeOffCancel}, message: b.fillPhrase("time-off-back-to-work", "You'll work {day} after all.", words)}, nil
	}
	year, _ := b.workYear(days[0])
	last, _ := b.workYear(days[len(days)-1])
	if off.Year != year {
		off.Year, off.Taken = year, 0
	}
	all := slices.Concat(off.Days, days)
	slices.Sort(all)
	switch {
	case started(days[0]):
		return no("fail-time-off-past", "It's too late to take that off.", nil)
	case slices.ContainsFunc(days, func(d int64) bool { return slices.Contains(off.Days, d) }):
		return no("fail-time-off-had", "You've got that off already.", nil)
	case len(days) == 1 && (b.dayOff(id, days[0]) || b.coveredOn(id, days[0]) != nil):
		return no("fail-time-off-free", "That's a free day of yours already.", nil)
	case last != year || year > func() int64 { y, _ := b.workYear(today); return y }():
		return no("fail-time-off-next-year", "You can't ask for that yet: it's next year's.", words)
	case off.Taken+len(days) > b.timeOffDays():
		words["left"] = numberWord(b.timeOffLeft(id, days[0]))
		return no("fail-time-off-left", "You haven't enough days left this year for that. You have {left}.", words)
	case b.timeOffRow(id, all) > timeOffInRow:
		return no("fail-time-off-row", "{most} working days in a row is the most.", map[string]string{"most": capitalize(words["most"])})
	}
	for _, d := range days {
		if !b.coverFor(id, d) {
			words["day"] = b.dayWords(d)
			return no("fail-time-off-cover", "There's nobody to cover for you {day}. Try another day.", words)
		}
	}
	off.Days, off.Taken = all, off.Taken+len(days)
	actor.TimeOff = &off
	words["left"] = strconv.Itoa(b.timeOffDays() - off.Taken)
	return spatialEffect{kind: timeOffKind, entityID: id, entity: actor, payload: EventPayload{Delta: days[0]},
		message: b.fillPhrase("time-off-booked", "You've got {day} off, on your usual pay. You have {left} days left this year.", words)}, nil
}

// TimeOffWords reads the ways of asking for time off, and of working it after all.
func TimeOffWords(said string) (args ActionArgs, ok bool) {
	said = strings.TrimSpace(said)
	for _, c := range []string{"cancel time off", "cancel day off", "work after all"} {
		if day, is := strings.CutPrefix(said, c); is && (day == "" || day[0] == ' ') {
			return ActionArgs{Body: strings.TrimSpace(day), Stream: timeOffCancel}, true
		}
	}
	for _, c := range []string{"take time off", "time off", "take a day off", "day off", "book time off"} {
		if day, is := strings.CutPrefix(said, c); is && day != "" && day[0] == ' ' {
			return ActionArgs{Body: strings.TrimSpace(day)}, true
		}
	}
	return ActionArgs{}, false
}

// TimeOffNow is what the observer has left, the days they've got, and the working days
// they could still ask for soon, for the menu.
func (b Town) TimeOffNow(scene Scene) (line string, booked, free []string) {
	b.now = scene.tick
	id, today := scene.ObserverID, townDay(scene.tick)
	e := b.Entities[id]
	if e.Contract == nil && !b.isStaffMember(id) && b.workplaceOf(id) == nil {
		return b.phrase("fail-time-off-job", "You haven't a job to take time off from."), nil, nil
	}
	line = b.fillPhrase("time-off-none", "You have {left} days of paid time off left this year.", map[string]string{"left": strconv.Itoa(b.timeOffLeft(id, today))})
	if b.wantsOff(id, today) {
		line = b.phrase("time-off-today", "You have today off.") + " " + line
	}
	if e.TimeOff != nil {
		for _, d := range e.TimeOff.Days {
			if d > today {
				booked = append(booked, b.dayWords(d))
			}
		}
	}
	for d := today + 1; d <= today+weekLength; d++ {
		if _, no := b.planTimeOff(id, e, ActionArgs{Body: b.dayWords(d)}); no == nil {
			free = append(free, b.dayWords(d))
		}
	}
	return line, booked, free
}

// timeOffThread is a thread about somebody's own time off, coming up or just over
// (threads.go), and the words it keeps, or "".
func (b *Town) timeOffThread(id, key string) (string, map[string]string) {
	if !b.worksShifts(id) || !b.chance("thread/off/"+key, 0, timeOffTalk, 1) || !b.hasWordList("thread_"+threadOffSoon+"_open") {
		return "", nil
	}
	today := townDay(b.now)
	if b.offWork(id, today) {
		return "", nil
	}
	for d := today + 1; d < today+weekLength; d++ {
		if b.onTimeOff(id, d) {
			return threadOffSoon, map[string]string{"off_when": b.dayWords(d)}
		}
	}
	for d := today - 1; d >= max(1, today-backLately); d-- {
		if b.onTimeOff(id, d) {
			return threadOffBack, map[string]string{"off_when": b.calendarDay(d - 1).Weekday}
		}
	}
	return "", nil
}

func timeOffThreadLists() []string {
	ids := []string{"words-off_when"}
	for _, kind := range []string{threadOffSoon, threadOffBack} {
		for _, part := range threadParts {
			ids = append(ids, "words-thread_"+kind+"_"+part)
		}
	}
	return ids
}

func (b *Town) validTimeOff(id string, e SpatialEntity) error {
	if o := e.TimeOff; o != nil && (e.Kind != Actor || o.Year < 0 || o.Taken < 0 || o.Taken > b.timeOffDays() || !slices.IsSorted(o.Days) || len(o.Days) > 0 && o.Days[0] < 1) {
		return fmt.Errorf("invalid time off for %q", id)
	}
	return nil
}
