# A finer town clock (design draft)

Status: approved 29 November 2026. The owner approved making the clock finer (“we need to be able to do a day's worth of stuff”) and accepted the numbers below, adjusting them later if play shows they don't work. Step 1 is built; see “Results”. This draft is the first checkpoint in [group-talk-feelings.md](group-talk-feelings.md#8-suggested-checkpoint-order).

## The problem

A day is 24 turns (`townDateAt` in `internal/simulation/calendar.go`), so every action costs about an hour. On seed 42 the walkthrough reaches the next day after a few steps, a wait and one line at the workplace. Nobody can spend a day in town, and feelings that should fade in under an hour can't be expressed.

## What depends on the clock today

- **The date.** Only the date uses the 24-turn day. It drives journal chapters (“Day 2 of spring”), account dates and the scene date.
- **Everything else counts turns, not hours:**
  - The workers' routine legs and check-ins (every few turns).
  - Relief (3 turns) and being weighed down (4 turns).
  - Mint growth and regrowth (4 to 6 turns).
  - Baking bouts, fatigue, and the second table's talk at each check-in.

So the date can change length without touching those rules. They would then run in minutes, which is too fast for some of them (see “Rules that move onto town time”).

## Proposal: one turn is one minute

- **A turn is one minute of town time.** A day is 1,440 turns. The town starts at 7:00 in the morning on day one, so a player has a full waking day before midnight.
- **The world steps one minute at a time for everyone.** Residents act on the same minutes as the player, so the player and residents follow the same rules (AGENTS.md).
- **Short actions take one minute:** a step to the next square, a spoken line, opening a door, taking or putting something, looking, a one-minute wait.
- **Long actions take several minutes, one turn at a time.** This is the way walking to a target already works (`ContinueWalk`). Each minute resolves residents, and anything noticeable can interrupt the action, as it interrupts walks today.

  | Action | Minutes (placeholder) |
  | --- | --- |
  | Step, speak, open, close, knock, take, put, drop, look, harvest | 1 |
  | Wait | 1, or `wait 10`, `wait 30` and `wait until noon` for longer |
  | Rest (sit down) | 15 |
  | Knead, water | 5 |
  | Call by phone | the length of the call |
  | Sleep | until morning (later checkpoint) |

- **Waiting longer is one command.** For example, `wait 30` or `wait until the workplace opens`. It runs minute by minute and stops early when something happens that the character notices, such as someone speaking to them or a sound nearby. A day's worth of play is therefore a handful of long waits and walks, not 1,440 commands.
- **The time of day shows the way the character would know it.** The view says “early morning”, “around noon” or “late evening”. Exact times appear only from a clock in view, a phone or the workplace's opening hours. Developer tools show the exact minute.
- **The journal** keeps its chapters by day. Within a day it can say “That morning…” or “Around noon…”.

## Rules that move onto town time

These are turn-counted today and would run far too fast at one minute per turn. Each one gets its own content version so older saves keep their behaviour:

1. **Worker routine and check-ins.** Every few turns becomes every half hour or so, during opening hours.
2. **Relief and being weighed down.** These become feelings on town time (group talk checkpoint 2).
3. **Mint growth and regrowth.** Hours or days, not minutes.
4. **Baking bouts and fatigue.** A bout takes about an hour, and fatigue builds over the working day.
5. **The second table's talk.** It follows the workers' check-ins.

## Older saves

- **Content versions.** A save made before the new clock keeps its 24-turn day and turn-counted rules. It replays exactly as before, and the smoke hash stays the same. New towns get the minute clock.
- **Stored data.** The tick stays the unit that is saved. Only its meaning changes with the content version, so the save format stays the same.

## Suggested order

1. **The minute clock and the time of day** in the view, for new towns. Dates come from minutes.
2. **`wait` with a length or a time,** stopping early when something is noticed.
3. **Long actions spread over minutes:** rest, knead and water.
4. **The rules in “Rules that move onto town time”,** one checkpoint each, starting with the workers' routine.
5. **Feelings on town time** (group talk checkpoint 2).

## For the owner to check

Settled by building and playing since (the minute clock, 7:00 starts, rough times of day in the view, exact times from `time`). Kept for the record.

- **The time scale:** is one minute per turn right?
- **Starting time:** is 7:00 in the morning a good place to start?
- **The minutes for each action:** are the numbers in the table reasonable?
- **The time of day:** should the view show it roughly (“around noon”), with exact times only from a clock?

## Results

### Step 1 — the minute clock and the time of day (29 November 2026)

`TownSetup.MinuteClock` and the terminal's `-minute-clock` flag create a town where each turn is one minute, starting at 7:00 on day one. It works with any town type. The workplace save keeps `MinuteClock`, so a reopened save keeps its clock whatever flags are given. `dateAt` and `timeOfDay` in `internal/simulation/calendar.go` turn a tick into the date and a rough time of day: night, early morning, morning, around noon, afternoon, evening and late evening. The scene, the journal and heard accounts use the town's own clock. `calendar` and the new `time` command print, for example, “Day 1 of spring, year 1, early morning.” `ClockMinute` gives the exact minute for developer tools. A town made without the setting keeps the 24-turn day, shows no time of day, and saves exactly as before, so the pinned replay digests did not change.

This is opt-in rather than the default for now. The workers' routine, feelings and mint growth still count turns, so on the minute clock they happen every few minutes (step 4). The clock should become the default for new towns once those rules move onto town time.

Checks:
- Day boundaries: 17 hours (1,020 turns) after the 7:00 start is midnight and day two. A season still lasts seven days. There is no overflow at the end of the clock.
- A practice town and a second-table town waited 30 turns and were still in the early morning of day one, while a 24-turn town was already on day two.
- In the terminal, a timeline created with `-minute-clock` and reopened without the flag still showed the early morning of day one after 30 waits. A timeline created without it reached day two after 24 waits and shows no time of day. [Simulation checks](../../internal/simulation/minute_clock_test.go) · [Terminal test](../../cmd/sloptown/calendar_test.go)

The `go test ./...` suite (internal/simulation 1038 s) and the seed-42 smoke command passed. The smoke hash repeated unchanged.

### Step 2 — longer waits (29 November 2026)

`wait 30`, `wait for 2 hours`, `wait an hour` and `wait until noon` are now single commands. The terminal parses them in `cmd/sloptown/play.go` into `ActionArgs.Minutes` or `ActionArgs.Until` and submits one request per turn, counting the minutes down, the same way a walk takes one step per request. The simulation owns the rules in `internal/simulation/long_wait.go`:
- **Limits.** A wait can last up to 720 minutes. A time of day can only be waited for on the minute clock, and only one the character can sense: early morning, morning, around noon, afternoon, evening, late evening or night. Asking for the current time of day is turned away (“It is already morning.”).
- **Stopping early.** The wait stops when the character notices something: being spoken to or introduced to, a letter, a phone call, someone coming into view, or voices whose words they can make out. Murmurs and missed words don't stop it. The message ends “You stop waiting.” Reaching the time of day ends “It is morning now.”
- **Saves.** Each turn is its own request and receipt, so reopening and retrying a batch replay the same minutes. Old saves never used the new arguments, so they replay unchanged.

Checks:
- In a quiet minute-clock town, `wait 45` took 45 turns. `wait until morning` then stopped at 8:00 after 15 more, and `wait until around noon` stopped at 11:00.
- In a 24-turn town `wait 30` took 30 turns.
- In a practice town on the minute clock, hour-long waits over the first two hours stopped early for the workers' introductions and check-ins.
- In the terminal, a batch retry of “wait 45, wait until morning” spent no extra time, and the reopened save was still in the morning of day one.

As expected, the workers' check-ins every few minutes end most long waits in a practice workplace. That is step 4. [Simulation checks](../../internal/simulation/long_wait_test.go) · [Terminal test](../../cmd/sloptown/long_wait_test.go)

The `go test ./...` suite (internal/simulation 1043 s) and the seed-42 smoke command passed for step 2. The smoke hash repeated unchanged.

### Step 4a — the workers' routine on town time (29 November 2026)

New minute-clock towns save `ClockRules: 1`. It records which turn-counted rules have moved onto town time, so minute-clock saves made before this step (`ClockRules` absent) keep their old rules and replay unchanged. Validation rejects a level above the latest, or any level without the minute clock. `routineLeg` in `internal/simulation/town_time.go` sets how long the workers stay with one station. It is 4 turns on the 24-turn day and in older minute-clock saves, and 15 minutes on town time. Everything in the routine follows from it:
- **Stations.** The workers switch between the shopfront and the prep area every leg, so a round takes half an hour.
- **Check-ins.** They happen at most once per round (`recentConversation`).
- **Shifts.** A shift is eight legs, which makes two hours. The worker's workroom round fills its last two legs, so the last half hour (`inWorkroomRound`, `workShiftIndex`).

Fatigue still builds per step rather than per minute. Opening hours came in step 4d.

Checks:
- **Check-ins.** In a seed-42 practice town on the minute clock, the workers checked in on turns 5, 38, 68, 98, 128, 158, 188 and 218 over four hours. A 24-turn town checked in 28 times in the same 240 turns, and so did a minute-clock town with `ClockRules` set back to 0.
- **Waits.** An hour's wait starting at 8:40 lasted until the next check-in, more than 20 minutes later. In the terminal, five hour-long waits reached the morning and heard at least two check-ins.
- **Workroom.** The round runs from minute 91 to 120 of each shift. A tool used at minute 40 still counts at minute 110 of the same shift.

[Simulation checks](../../internal/simulation/town_time_test.go) · [Terminal test](../../cmd/sloptown/long_wait_test.go)

The `go test ./...` suite (internal/simulation 1044 s) and the seed-42 smoke command passed for step 4a. The smoke hash repeated unchanged.

### Step 3 — long actions (29 November 2026)

New minute-clock towns now save `ClockRules: 2`. Resting takes 15 minutes, and kneading and watering take 5 (`longActionMinutes` in `internal/simulation/town_time.go`). The design keeps every existing rule:
- **The first minute.** The action happens as before: sitting down resets fatigue and can bring relief, and the knead or the watering counts once.
- **The minutes after.** The actor is busy finishing. The actor's `BusyWith` and `BusyUntil` fields record this in the save. Each later request for the same action is a busy minute (“You keep kneading.”, then “You finish kneading.”). It is marked `Busy` on the result, and the journal reads it as time spent waiting.
- **Interruptions.** Something meant for the actor stops it: being spoken to, introduced to or called, or a letter arriving (“You stop watering.”). Choosing the same action again within its time carries on. Any other action ends it.
- **Residents.** The workers follow the same rule. A worker who sits down lets their turns pass for the quarter hour.
- **Saves.** Older minute-clock saves (`ClockRules` 0 or 1) rest for one turn, and validation rejects busy state in them.

The terminal's “You rest for a turn.” becomes “You sit down to rest.” on this clock. The journal now says “I kneaded the dough…” instead of leaving “You knead the dough…” in the second person; that was a gap in the existing wording.

Checks:
- **Resting.** In a seed-42 practice town, resting took exactly 15 turns and ended “You finish resting.” Resting again started a new quarter hour, and waiting cleared the busy state.
- **Kneading.** Kneading at the prep bench took 5 turns and counted one knead.
- **Watering.** Watering the mint was stopped on its fourth minute by the workers' introductions, and choosing it again finished on the fifth.
- **Residents.** The workers' rests over 300 minutes were always at least 15 minutes apart.
- **Terminal.** A rest took 15 turns, a batch retry spent no more time, and the journal kept one “I sat down to rest.” [Simulation checks](../../internal/simulation/long_action_test.go) · [Terminal test](../../cmd/sloptown/long_wait_test.go)

The `go test ./...` suite (internal/simulation 1041 s) and the seed-42 smoke command passed for step 3. The smoke hash repeated unchanged.

### Step 4b — mint growth on town time (29 November 2026)

New minute-clock towns now save `ClockRules: 3`. Each planter's seeded leaf and regrowth delays stay at four to six, as before. On town time they count hours instead of turns (`growthHour` in `internal/simulation/town_time.go`), which is what they meant on the 24-turn day, where a turn is about an hour. Save validation uses the same delays, so a reopened save checks growth against town time. The 24-turn day and minute-clock saves at `ClockRules` 2 or below keep four to six turns.

Checks:
- **Growth.** In a seed-42 practice town the mint watered on minute 1 had no new leaves an hour later. It unfolded exactly at its seeded delay, a whole number of hours between 4 and 6. After a harvest it regrew at its own delay and not a minute earlier, and the save restored in between.
- **Older towns.** A 24-turn town and a `ClockRules: 2` save unfolded after four to six turns.
- **Terminal.** Harvesting right after watering said “There are no new leaves to harvest yet.” After the save was reopened and the player waited through the day, the mint put out new leaves and could be harvested. [Simulation checks](../../internal/simulation/plant_time_test.go) · [Terminal test](../../cmd/sloptown/long_wait_test.go)

The `go test ./...` suite (internal/simulation 1045 s) and the seed-42 smoke command passed for step 4b. The smoke hash repeated unchanged.


### Step 4c — letters on town time (29 November 2026)

New minute-clock towns now save `ClockRules: 4`. A letter takes three hours to arrive (`mailDelay` in `internal/simulation/mail.go`). That matches the three turns it took on the 24-turn day, where a turn is about an hour. Save validation checks delivery and reading against the same three hours. The 24-turn day and minute-clock saves at `ClockRules` 3 or below keep three turns.

Checks:
- **Simulation.** In a seed-42 practice town the player posted to the porter on minute 5. Nothing had arrived at minute 184, and a save claiming early delivery was rejected. The letter arrived at minute 185, and the save restored.
- **Older towns.** A 24-turn town and a `ClockRules: 3` save delivered after three turns.
- **Terminal.** Following the README walkthrough on the minute clock, `read letter` after three two-hour waits (each can stop early) found nothing, because the porter's reply was still on its way. After the save was reopened and the player waited, “A letter arrives for you.” stopped the wait and the reply could be read. [Simulation checks](../../internal/simulation/mail_time_test.go) · [Terminal test](../../cmd/sloptown/long_wait_test.go)

The `go test ./...` suite (internal/simulation 1182 s) and the seed-42 smoke command passed for step 4c. The smoke hash repeated unchanged.

A post round at fixed times of day, for example morning and afternoon deliveries, would be a later choice for the owner.

### Step 4d — opening hours and kneading on town time (29 November 2026)

New minute-clock towns now save `ClockRules: 6`. Level 5 adds opening hours and level 6 moves kneading practice onto town time (`workplaceOpen` and `kneadCounts` in `internal/simulation/town_time.go`).
- **Opening hours.** The workplace is open from 7:00 until 18:00. After closing, each worker walks to the resting place behind the prep area and sits there (`afterClosing` in `internal/simulation/resident.go`). The first step of the routine at 7:00 gets them up. Their check-ins need both workers at a station, so there are none overnight, and the second table's talk follows the check-ins. A seated worker can still read and answer a letter.
- **Kneading.** A knead still takes five minutes and still happens on its first minute. On town time it counts as practice only once the dough from the last counted knead has had an hour to rise. The actor saves `KneadTick`, the start of that knead. Two kneads an hour apart earn the light loaf, the same two kneads it took on the 24-turn day, where a turn is about an hour. A knead too soon still makes a dense loaf, so the feedback stays in the bread. Validation rejects a `KneadTick` in an older town, or a counted knead without one.
- **Older saves.** The 24-turn day and minute-clock saves at `ClockRules` 4 or below keep the routine running all night and count every knead.

Results:
- **Closing.** In a seed-42 practice town, half an hour after 18:00 both workers were sitting in the back. The save restored. No worker spoke between then and 7:00 on day two; they checked in again in the morning, and the worker was up. A save at `ClockRules` 4 kept checking in after 18:00. [Simulation checks](../../internal/simulation/opening_hours_test.go)
- **Kneading.** The first knead counted. A second knead a few minutes later still made a dense loaf and did not count, and the save restored in between. A knead an hour later counted and the next loaf was light and springy. A save with the knead time removed, or with `ClockRules` set back to 5, was rejected. At `ClockRules` 5 two kneads in a row were enough, as before.
- **Terminal.** After waiting until late evening, `look` showed “the worker sitting” and “the porter sitting” in the back. After the save was reopened and the player waited until morning, it was day two and neither worker was sitting. [Terminal test](../../cmd/sloptown/long_wait_test.go)

The `go test ./...` suite (internal/simulation 1036 s, run with `-timeout 45m`) and the seed-42 smoke command passed for step 4d, after one older letter test was changed to accept later `ClockRules` levels. The smoke hash repeated unchanged.

The player can't yet read the opening hours anywhere. A sign on the door or a card in the window would be the natural place, and could also say when the workplace is closed. The front door is not locked at night.

### Step 4e — fatigue on town time (29 November 2026)

New minute-clock towns now save `ClockRules: 7`. Tiredness still has five levels, and the fifth is still “tired legs”. On town time twelve steps make a level (`stridesPerLevel` in `internal/simulation/town_time.go`), so about an hour of walking, around 60 steps, tires someone out instead of five steps. Each actor saves `Strides`, the steps taken toward the next level. Sitting down clears both. Endurance training is unchanged: resting after a walk that ended tired, over at least four squares, counts as a bout. Validation checks the step count against the route walked and rejects strides on someone seated or already tired. The 24-turn day and minute-clock saves at `ClockRules` 6 or below still tire after five steps.

Results:
- **The player.** In a seed-42 practice town, five steps left the player untired, with five strides saved, and the save restored. After 59 steps fatigue was 4 with 11 strides. The 60th step brought “tired legs”. Resting then counted an endurance bout and cleared the steps. A save at `ClockRules` 6 was tired after five steps. [Simulation checks](../../internal/simulation/fatigue_time_test.go)
- **The workers.** The workers walk about 90 steps between 7:00 and closing. Each one took one break, at about 14:20, then sat down at closing. A save at `ClockRules` 6 had the workers resting within the first two hours.

The `go test ./...` suite (internal/simulation 1050 s, run with `-timeout 45m`) and the seed-42 smoke command passed for step 4e. The smoke hash repeated unchanged.

Only walking tires people so far. Kneading, carrying and other work could add to tiredness too. The owner asked whether tiring work should also make someone stronger. Walking already trains endurance this way. Strength could be a separate level that rises through lifting and hauling, as the farmer's has ([phase 5](phase-5.md)), and it would get its own design note first.

### Step 5 — feelings on town time (29 November 2026)

This is group talk checkpoint 2; see [group-talk-feelings.md](group-talk-feelings.md#checkpoint-2-results). New minute-clock towns now save `ClockRules: 8`. `ReliefTurns` and `WeightTurns` count minutes on town time (`reliefLength` and `weightLength` in `internal/simulation/town_time.go`). Relief is a quick feeling and lasts an hour. A heavy answer is an everyday worry and lasts four hours, the four turns it took on the 24-turn day. The view, the relaxed shoulders other people see, and save validation all use the same lengths. The 24-turn day and minute-clock saves at `ClockRules` 7 or below keep three turns of relief and four of weight.

Every turn-counted rule now runs on town time.

### Step 6 — the minute clock by default (29 November 2026)

The owner asked for the minute clock to become the default. In the terminal, `sloptown town` now creates a minute-clock timeline unless `-minute-clock=false` is given (`cmd/sloptown/town.go`). The save keeps its clock, so a timeline made earlier keeps its 24-turn day when reopened, and replays don't change. The simulation's `TownSetup` is unchanged: its zero value is still the 24-turn day, so the simulation tests and the pinned replay digests stay the same.

The README walkthroughs with workers were written for the 24-turn day, and their turn counts depend on it, so their commands now include `-minute-clock=false`. The plain workplace has no workers and plays the same either way, so the first walkthrough keeps its command. Rewriting the walkthroughs for the minute clock is left for later. The terminal tests that follow those walkthroughs pass `-minute-clock=false` too.

Results:
- **Default.** In the terminal, a new practice timeline with no clock flag showed “Day 1 of spring, year 1, early morning.” after 30 waits, and still did after a restart. [Terminal test](../../cmd/sloptown/calendar_test.go)
- **Older day.** A timeline created with `-minute-clock=false` reached day two after 24 waits and showed no time of day. Reopened without the flag under the new default, it kept its 24-turn day.
- **Walkthrough.** The first README walkthrough (open the door, enter, open the crate, take and put back the spoon) played the same on the minute clock, with “early morning” from `time`.

The `go test ./...` suite (internal/simulation 1040 s, run with `-timeout 45m`) and the seed-42 smoke command passed for step 6. The smoke hash repeated unchanged. That run reused a cached internal/storage result, which hid two failures: `TestPhase2Acceptance` and `TestIntroductionAcrossRestart` build the terminal and create workplaces without a clock flag, then check replay digests pinned for the 24-turn day. They now pass `-minute-clock=false`, and internal/storage passes.

## Is one minute per turn the right size? (owner question, 29 November 2026)

The owner asked whether two minutes per turn, about 450 turns between 7:00 and 22:00, would play better than 900 one-minute turns. The recommendation for now is to keep one minute, for three reasons:
- **What a turn costs.** A turn is the cost of the smallest action: one step, one spoken line, opening a door. Two minutes for a single step or a single line makes conversations and walking across a room slow in town time.
- **Commands.** Players don't type 900 commands. Long waits, walks to a destination and long actions already cover many minutes per command. On seed 42, repeating `wait until late evening` from 7:00 reached 20:00 in 28 commands. It stopped 27 times for the workers' check-ins and other things the player would notice.
- **Speed.** The simulation is fast enough: 240 turns of the practice workplace run in about a hundredth of a second.

If playtests show days still feel long, the cheaper fixes are a `sleep` command and longer default waits, rather than a coarser turn. Changing to two minutes later is possible: the routine leg, the long-action minutes and the time of day are all written in minutes, so a minutes-per-turn setting would be one more `ClockRules` step.

## Getting through a day (owner, 28 December 2026)

The first part is built, 28 December 2026: `plan` in the terminal and the page's menu (below, "What's built"), and `build all day` (the building pack, [mods](mods.md)). The owner: "players get to choose where they spend time … we need a way to move through the day that is fun and easy, but time should slow down some time, like with music". A day must never take hundreds of commands. By the question tool, the same day:

- **You pick a few blocks, then it plays.** The morning, the afternoon and the evening are each for something: building, work, friends, a hobby, rest. The character does it by the rules townsfolk already live by, and it stops when something needs the player. About 10 to 25 choices a day.
- **Every tick is still played out.** A block is a run of ordinary actions, never a jump.
- **Time slows down for** music and shows, for talking and friends, and for trouble (fights, fires, accidents, arrests).
- **An ordinary day is about 10 to 15 minutes** of the player's own time, when nothing big happens. That leaves about half a second for a minute of the town, so the largest towns have to be timed first.
- **On a server the clock is steady.** Everyone's blocks play out side by side, and somebody is only asked when something needs them. When everyone's just passing time, it goes faster.
- **A block and playing by hand change over at any time.** Stop one part way, do things yourself, then start another or carry on with the old one.
- **Blocks stay blocks, with music or without** (owner, 28 December 2026, later the same day, in place of two earlier answers that music made a block real time until it stopped): a planned day keeps its pace, and the music plays at its own speed over it. With music on all day, a block would otherwise have lasted as long as the real day. **Going by hand is what's real time while there's music** ([sound](sound.md)).
- **What stops a block:** when it matters. Trouble, big moments, somebody you know wanting to talk, news about people you care about, a choice that's yours. Strangers' small talk is answered for you.
- **What you see:** the good bits as they happen, a few lines a block, with the map moving all the while.
- **Money: never spent** by the character on their own.
- **Needs** (ours, for want of an answer): they eat what they have, wash, rest and use the toilet on their own. Hungry with nothing to eat, the block stops and asks, since they can't buy anything.
- **Will blocks work with many players?** The owner chose them on that condition. Yes: nobody waits for anybody, and a block needs only the autopilot that [multiplayer](multiplayer.md) already plans.
- **Settled: a steady shared clock** (owner, 28 December 2026: "yes, in multiplayer we should do a steady shared clock"): a town day takes about 10 to 15 minutes for everybody, blocks are for the long parts such as work and sleep, and music plays at its own speed for whoever's near without slowing the town. This takes the place of the idea of a whole server in real time.
- **What doesn't carry over as it is: slow moments.** With one player the clock can slow for a talk or a song. With one clock for everybody it can't slow for two people without slowing the whole town, and at a 15-minute day a three-minute song would last nearly five hours of the town's. So a busy server's day has to be longer than 15 minutes, or its songs and talks have to take less of the town's time than they seem to. To settle at multiplayer, step 27.

**What's built** (`internal/simulation/day_blocks.go` chooses, `cmd/sloptown/day_blocks.go` plays it, 28 December 2026):
- `plan` shows what today could go on; `plan work` is for this part of the day, and `plan work, friends, sleep` for the whole of it. The blocks are work, building (your own house), friends, a hobby, rest and sleep. Only what's possible today is offered.
- Each block names the next ordinary command, which is checked and played like a typed one, a minute at a time. The rules stay the same, and nothing is decided that a typed command couldn't.
- Any key, typed line or click on the page hands the day back between two minutes; `carry on` goes back to it, `stop` drops it.
- With friends, it goes where they were last seen, or somewhere the player's character likes, walks up to them, and leaves the talk to the player.
- `go to my plot`, `go to my post` and `go to my larder` came with it, and can be typed too.
- A block that's over early leaves its time to the ones after it.
- `pace` sets how fast a planned day goes by (`cmd/sloptown/day_pace.go`): `pace easy` (about 15 minutes), `pace steady` (about 10, the usual), `pace quick` (about 5) and `pace flat out`. Nights and piped lines aren't held back.
- **Checked:** two days in a village of 15 through the terminal (a shift, meals, rest, bed), and a block played and stopped through the page. **Not yet timed:** the largest towns.
- **Slower for talk:** a minute somebody speaks in lasts as long as it takes to read, up to four seconds. Trouble, a show, or somebody they know speaking stops the block altogether.
- **A day off** is a book, a hobby or a while at the place they like best, changing from stretch to stretch by the seed, with a bath at the hour they'd have one.
- **Still to do:** music in real time (step 24), tidying up in a block, townsfolk's own plans being asked about, and a line a day of how it went.
