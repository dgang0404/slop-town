# Getting through doorways and fast travel

Status: recorded 30 November 2026 from the owner's description. The one-command walk through a doorway, `go home` as a walk, fast travel and `places` are all built; see “Results”. It follows the master design's movement rules (sections 7.4, 7.7 and 7.9).

## What the master design already says

- **Movement is walking.** “Movement is resolved through the grid, not by teleporting between rooms.” A named destination is walked one step at a time by pathfinding, and each step costs time (7.7).
- **Fast travel takes time.** “Fast travel advances simulation time and can be interrupted by en-route events” (7.4).
- **Interruptions.** A multi-step action is an intention that can be interrupted. The system pauses at a safe point, presents the event, and lets the player respond, continue or change plans (7.9).

## Through a doorway in one command

Today a doorway takes at least three commands: walk up to it, open it, then go through. The owner wants one.

- **One command.** From anywhere a character can see an entrance or exit, such as a door, a gap in a wall, a cave mouth or stairs, one command walks them up to it, opens it if it is closed, and takes them through to the other side. For example, “go into the workplace” from across the street, or “go through to the bedroom”.
- **Step by step.** It is still walking: each step takes its time, residents carry on, and the usual sight and sound rules apply on the way.
- **Interruptions.** If something happens on the way, such as someone speaking to the character or a door turning out to be locked, the trip pauses and the player gets choices to resolve it.
  - If the choice fits the trip, such as answering someone briefly or waiting a moment, the trip carries on afterwards.
  - If the choice goes somewhere else, such as following the person who spoke or turning back, the trip is dropped.
- **Same rules for everyone.** A resident going through a doorway uses the same steps and can be interrupted the same way.

`enter the workplace` already takes the last two steps in one command once the door is open. `go home` currently moves the player straight inside, which the master design rules out; it should become a walk to the home's entrance followed by going in, by the same rules.

## Fast travel

- **Where to.** A player can fast travel to the front of any entrance they have been through before, from anywhere in town, even from across it.
- **Players only.** Residents walk their own routes and don't fast travel.
- **Which levels.** Fast travel is for easy and medium only. Hard, super hard and the duper levels have none.
- **Still a walk.** Following the master design, fast travel spends the time the walk would take and can be interrupted on the way, by the rules above. It saves the player typing each step, not the town's time.

## Owner decisions (30 November 2026)

1. **Wording.** “go into NOUN”, such as “go into the workplace”.
2. **Faster on easy.** Fast travel on easy takes half the walk's time. On medium it takes the full time.
3. **`places`.** A `places` command lists the entrances the player has been through, to choose a fast-travel destination from.

## Results

### Through a doorway in one command (30 November 2026)

`go into the workplace`, `go into the workroom` and `go out to the street` each take one command (`ActionGoInto` in `internal/simulation/travel.go`). Each turn takes one step of the shortest route on the grid: open a shut door in the way, or move a square. The trip ends on the first square properly inside the place, past its doorway.
- **Like walking.** Every step is an ordinary move that takes its time and tires the walker. Residents carry on, and what the walker sees and hears changes as usual.
- **Pauses.** If someone speaks to the walker or introduces themselves, the trip stops with “You pause your walk.” The player chooses what to do. Typing the trip again picks it up from where it stopped; doing anything else leaves it.
- **Going home.** `go home` now walks the same way to the home's entrance, opening doors on the way, then goes in. The worker's basement is under the workplace, so from the street the walk goes through the workplace door. The refusals “Go out to the street first.” and “The basement is under the workplace. Go inside first.” are gone. `go into my home` and similar wordings mean the same.
- **Menus.** “What can I do here?” offers “go into the workplace” or “go out to the street” wherever they would work, including in the plain fixture workplace. `enter the workplace` still works as before.

Results:
- **Simulation.** In a seed-42 practice town, `go into the workplace` from the street took three turns: “You open the door.”, “You walk toward the workplace.”, “You go into the workplace.” A second trip was refused as already there. `go out to the street` took two turns and ended with “You step out onto the street.”, and the save restored. A trip into the crate was refused. Someone speaking to the walker, or introducing themselves, paused the trip, and a quiet turn let it go on. On super hard, `go home` from the street opened the workplace door and walked in before going down to the basement. [Simulation checks](../../internal/simulation/travel_test.go) · [Home checks](../../internal/simulation/home_test.go)
- **Terminal.** “go into the workplace” and “go out to the street” each ran as one command, and the menus offered them. On super hard `go home` walked through the workplace and ended with “You go down to the basement.” The parser maps “walk into the workplace”, “go into the shop” and “go into my apartment” to the right trips. [Terminal tests](../../cmd/sloptown/play_test.go) · [Home test](../../cmd/sloptown/home_test.go)

The `go test ./...` suite (internal/simulation 1010 s, run with `-timeout 45m`) and the seed-42 smoke command passed for this step. The smoke hash repeated unchanged.

### Fast travel and places (30 November 2026)

The rules are in `internal/simulation/fast_travel.go`.

- **Places.** Each time the player goes into a place, it is remembered: the workplace, the workroom where there is one, and their home (`Places` on the player). `places` lists them and says whether the level allows fast travel. It takes no game time. Only towns with fast travel keep the list, so older saves and hard towns replay exactly as before.
- **Travelling.** `travel to the workplace`, `fast travel to the workroom` or `travel home` takes the player to the front of that place's entrance from anywhere: outside the workplace door, outside the workroom door, outside their home, or at the stairs down to the worker's basement. From inside their home the first step is going out. It needs no line of sight.
- **Still a walk.** As the master design asks, every turn is a step on the grid that takes its time, doors open on the way, and someone speaking to the player pauses it with “You pause your walk.”
- **Faster on easy.** On easy each turn covers two squares, so a trip takes about half as long. On medium it covers one.
- **Who and where.** Only the player fast travels; a resident is refused. From hard up there is none: “There is no fast travel on hard.” A place the player hasn't been into is refused too.
- **Lines.** “You make your way there.” on the way and “You arrive outside the workroom.” at the end. The journal says “I arrived outside the workplace.”

Results:
- **Simulation.** In seed-42 workroom towns on easy and medium, travelling before going anywhere was refused. After going into the workplace, then the workroom, then home, the player's places were the workplace, the workroom and home. From home, travel to the workroom arrived in front of its door, and on easy it took fewer turns than on medium. Travel home then arrived outside the house or apartment, and the save validated and restored. On hard and super hard nothing was kept and travel was refused, the porter couldn't fast travel, and places saved on hard were rejected. [Simulation checks](../../internal/simulation/fast_travel_test.go)
- **Terminal.** On easy, `places` first said “You haven't been into anywhere yet.”; after going into the workplace and home it listed “the workplace” and “home: your house”. After reopening the save, `fast travel to the workplace` arrived outside it, and the journal said so. On hard, `places` and `travel` both said there is no fast travel. [Terminal test](../../cmd/sloptown/travel_test.go)

The `go test ./...` suite (internal/simulation 1017 s, run with `-timeout 45m`) and the seed-42 smoke command passed for this step. The smoke hash repeated unchanged.


## A map of the whole town, with fast travel from it (owner request, 14 December 2026)

"The mini map of the whole town should have some tags, and we should be able to use fast travel from the mini map." First part built 14 December 2026, see below.

- **The town map.** A `town map` command, and "Town map" in the Up/Down + Enter menu. It draws a small map of the town: its streets as lines, the side streets off the main one, and the sports field.
- **Only what the character knows.** Places the player has been through carry numbers, with their names listed underneath, like the name tags on the local map ([terminal](terminal.md)). For example: "1 the workplace · 2 home · 3 the post office · 4 the field". Streets the player hasn't walked are left faint or blank. A `★` marks where the player is.
- **Fast travel from it.** `travel to 3`, or choosing a numbered place from the map's menu, fast travels there. It follows the rules above:
  - easy and medium only;
  - half the walk's time on easy, the full time on medium;
  - it can be interrupted on the way.
  
  On hard and above the map is still there to read, without travel.
- **Mouse, if on.** Hovering a number shows the place's name, at no cost. Clicking it asks "Travel to the post office?", so a stray click can't spend the player's time.
- **Read aloud.** The list under the map says it all in words, so a screen reader needs nothing from the drawing.

### The town map, first part (14 December 2026)

- **`town map`** lists the town's streets: the main one first, then each side street "off it". Each street shows the numbered places the player has been into, and where the player is: "Honeysuckle Row (you're here): 1 home: your house · 2 the workplace".
  - The streets are signposted, so everyone knows them.
  - Places come only from where the player has been (`town_map.go`).
- **`travel to 2`, or `travel to the post office`,** fast travels there on easy and medium.
- **Fast travel now knows every place the player has been into,** not only home, the workplace and its workroom: shops, the post office, the station.
- **Arriving says the place,** "You arrive outside the post office." Before, it always said "the workplace", even when the workplace was a confectionery.
- **The person numbers leave travel alone.** "travel to 2" is the map's place 2, not the second person in view.
- `TestTownMap`:
  - a shop the player went into is on the map, numbered, on its street, and marked as where they are;
  - fast travel takes them back to its door;
  - the save restores.
  
  `TestCommandsByMapTag` checks that travel's numbers aren't read as people.

**C1 built.** Town map is in the Up/Down + Enter menu and in the shared page. Choose Read the town map or pick a known destination by number and name. Without fast travel the menu opens the map directly. Checks are in [terminal](terminal.md#step-9-progress).

**C4 built (19 December 2026).** `town map` draws the town above its list, scaled to the terminal (`cmd/sloptown/town_drawing.go`). `town map in words`, first in the menu, gives the list alone for a screen reader. Both maps, in the terminal and on the page, now come from what this list knows (`town_plan.go`): the streets, faint where the character knows no place yet, the numbered places they've been into, their home and the sports field. The page used to show every shop and house. It now numbers the places the same way, with the list in words under the map. Where fast travel is allowed, choosing a place asks before setting off.

The field is on the map but isn't a fast travel destination. `go to the sports field` walks there.

The town plan (`town_plan.go`) already gives a client such as the web view a drawn plan of the streets and every shop sign, so a drawn terminal version can come from it.

## Walking with someone (owner, 20 December 2026)

Base game. Walking with one person, in a small group, and running were built on 20 December 2026 (below). "A command called walk with, hike with, run with … This could keep conversations going while moving. This option needs to be consensual so it needs to go off of the nature of the player and the NPC."

- **Asking.** `walk with NAME`, to a place or just for a walk. They say yes or no by their nature, how well they know the asker, how they feel and whether they're due somewhere. Townsfolk ask the player, and each other, by the same rules. A no is an ordinary no.
- **Going.** They keep beside each other a step at a time, and wait for whoever's slower. It's still walking: each step takes its time and can be interrupted.
- **Talking on the way.** A conversation goes on while they walk, and what they pass can come up in it.
- **Stopping.** Either can drop out at any time, without a reason. They also part when one has to be at work, gets too tired, or arrives.

**Order, each its own commit:**
1. Walking with one person, talking on the way.
2. A small group.
3. Running, by endurance. Hiking comes with the places outside town (step 12).
4. By transport, once trams and buses exist ([big town](big-town.md), step 21 of the roadmap).

**What's there already:** paths and steps, interruptions, a yes or no by nature, and couples' outings where both travel on their own and meet there ([relationships](relationships.md)). Staying together and talking on the way are new.

**Done when:** the player and a townsperson can each ask, be turned down, walk somewhere together while talking, and part; two townsfolk do the same; and a save made halfway goes on from there.

### Walking with one person: built 20 December 2026

`internal/simulation/walk_together.go`, with its words in `walking.sql`.

- **Asking.** `walk with NAME`, or "Between the two of you…" in the talk menu. Townsfolk ask each other and the player, at most once a day each. A townsperson names a place to walk to; the player leads where they like.
- **The answer** is a check, with liking, trust, warmth, how outgoing they are, mood, charm and tiredness in it. Someone busy says so. Someone at odds with the asker says no, whatever the roll. A child walks only with family. An answer holds for an hour or more, and a no has no other effect.
- **Going.** Whoever falls behind hurries, and a townsperson who leads waits. `walk with NAME` again keeps up with them. Fast travel brings company along.
- **Talking.** Townsfolk have their ordinary conversations on the way. Someone walking with the player makes a remark now and then, some about the places they pass, without stopping the walk. Talking to them doesn't end it.
- **Parting.** `walk alone`, or a line in the talk menu. A walk also ends on arrival, at a home's door, when a townsperson is due at work or bed, is worn out or has walked far enough, or when the two lose each other.
- **Afterwards.** A walk of any length warms both a little, once a day with the same person.
- A save from before this keeps its own wording, so it has fewer lines for the answers.

Checked: build, vet, and the short tests for internal/simulation, internal/view, cmd/sloptown, internal/storage and internal/bootstrap. Played on a copy of the owner's save: a yes, a no, a "busy", and being asked.

Still open: `walk with NAME to PLACE` (for now, ask and then go there), and hiking.

### A small group: built 20 December 2026

- **Size.** One leads, with up to four others. A townsperson takes two to four, and an introverted one two.
- **Asking.** One person at a time, each answering for themselves. Someone who is at odds with, or distrusts, anyone already along says no. Company suits outgoing people and puts introverted ones off; a friend already along helps.
- **Joining.** Anyone can ask to join people who are walking, the player included, and townsfolk can ask to join the player. The one asked answers for the walk, and says no if any companion is at odds with whoever asks.
- **Leaving.** One person going doesn't stop the rest. When the leader goes, the walk is over. `walk alone` says goodbye to everyone.
- **Talking.** Townsfolk talk with whoever is beside them on the walk, and the player hears one remark at a time.


Checked: build, vet, and the short tests for internal/simulation, internal/view, cmd/sloptown, internal/storage and internal/bootstrap. `TestAnyTownCanBeLivedIn` failed once, and again on its own: the day reached a card game in progress, where a bare `cards` shows the hand and the numbered plays, and the test took that for a refusal. The test now allows it when the plays are shown, and passed on every size of town. Played on a copy of the owner's save: two people asked one at a time, talk on the way, and a goodbye to both.

### Running: built 20 December 2026

`internal/simulation/running.go`, with its words in `walking.sql`.

- **A way of going, not an action of its own.** `run`, then go anywhere: every trip covers twice the ground in a minute. `stop running` or `slow down` goes back to a walk. Nobody runs indoors.
- **Tiring.** Each running square takes three or four strides' worth of effort, by the person, and two for the strong or trained. In the test the player lasted 8 minutes untrained and 15 trained. Worn out, they slow to a walk by themselves. Running counts toward endurance by the same rule as walking, so it trains sooner.
- **Together.** `run with NAME`. The answer is the walking one with fitness, tiredness and a seeded liking for running added. If the leader of a walk starts running, each companion decides: whoever would sooner walk drops out, and the rest run along.
- **Townsfolk.** Some are keen runners by seed and body. They ask for a run instead of a walk on some days, and take some of their outings at a run while they're fresh.
- **Talk** is shorter and rarer, between breaths.
- **Checked:** 20 December 2026, on `e0cee442`, together with the Creep Sheet changes: `go vet` and the short tests for simulation, view, cmd and storage all passed.

**Hiking waits for step 12** (owner, 20 December 2026, by the question tool), when the woods and other places outside town give it somewhere to go.

### Hiking (owner, 24 December 2026)

Step 12 ([roadmap](roadmap.md)), with the edge of town's wood, quarry, mine and clay pit ([gathering](gathering.md)). By the question tool, all four:
- **Wildlife and finds.** More and rarer animals, bugs and plants than in town, by the [rarity rule](bug-collecting.md), each with its usual follow-up ([follow-ups](follow-ups.md)), and a little gathering where it's allowed.
- **Talk on the way.** `hike with NAME` keeps a conversation going as walking with someone does: a good place for heart-to-hearts and plans.
- **Tiredness and fitness.** A hike tires by endurance, as running does, and grows it with practice. Rain, mud and frost make it harder.
- **Getting lost.** On harder levels or in fog, a hiker can lose the path for a while, by a check with their carefulness and how well they know the way.
The same for townsfolk: the active and outdoorsy hike on their days off ([follow-ups](follow-ups.md)).

**How the edge of town is laid out (owner, 25 December 2026, by the question tool):**
- **A trail out of town.** A path leads off the street's far end into an outdoor area of its own, with the seed's sites spaced along it, so a hike is really walked, minute by minute, with the wildlife, weather and getting lost on the way. Item 3's farms and allotments can join the same trail.
- **Workers now, gathering later.** Each site has its staff, shifts, moments and a job game, like the other new places. Felling, quarrying and the materials they give wait for step 13 ([gathering](gathering.md)).
- **Why the town is cut off shapes the sites.** Each reason the town is closed in allows some sites and rules out others (an island has a shore and a wood and no mine; a crater town may have a quarry in its walls), and the trail ends at the town's boundary: the wall, the shore, the valley's sides.

**Built, 25 December 2026: why nobody leaves** (`closed_in.go`, `settings.sql`). It was planned ([procedural towns](procedural-towns.md#why-nobody-leaves-owner-request-14-december-2026)) but never built, and the trail needs it. The seed picks one reason from those the town's setting has: an island, a walled town (a big town only), a valley ringed by mountains, an oasis, a clearing in a deep forest, a town on a lake, a crater town, or the end of the line (not in a colony or a garden town). The overview says it after the town's beginnings, in one of three gentle lines a reason ("Mountains ring the valley, and the one pass out has been snowed in for as long as anyone can say."). Each reason has its edge, where the trail will end: the shore, the wall, the foot of the mountains, the edge of the sands, the edge of the forest, the marsh, the crater wall, the end of the old track. Test: [TestWhyNobodyLeaves](../../internal/simulation/closed_in_test.go), over 24 seeds in large towns and villages.

**Built, 25 December 2026: the trail out of town** (`trail.go`). A path leads off the street's far end, the way nothing else opens (off the town's ground, or through a hedge with no door in it; where the very end is hemmed in, from the nearest square back along the street), and runs a seeded 24 to 40 squares to the town's edge. It's a floor of its own, three squares across, with the path down the middle. Its squares are the street's, so it's out of doors under the town's sky and weather, and walks and routes cross onto it and back as they do onto a side street. At the street's end: "A path leads off south from here, out of town towards the foot of the mountains." On it, "You are on the path out of town.", with what's beside it by the town's edge, a line for every six squares ("Gorse grows close along the path, and somewhere ahead you can hear the sea."), and at its end "The path gives out at the wall, and goes no further." Test: [TestTheTrailOutOfTown](../../internal/simulation/trail_test.go), over 12 seeds.

**Built, 25 December 2026: the sites at the edge of town** (`trail_sites.go`, `edge_sites.sql`). There are four new kinds of place: a wood, a quarry, a mine and a clay pit. Each has a keeper and hands, its own tasks, shifts, moments, fixtures and stock. Names vary by era: in a colony the wood is a tree belt and its keeper a tree keeper; in the twenties the mine is the pit.
- *Which sites a town has.* `closed_in_site` says which sites each reason for being cut off allows. An island has a wood and a clay pit, a crater a quarry and a mine, and the end of the line any of the four. The seed opens one or more of them, drawn after every other place, so no other town's places change.
- *Their people.* Only big towns have sites: a village or a town needs its few free grown-ups for the graveyard, walks, the job centre and people given from outside. Each site is kept by a grown townsperson who has no other work, and at least half of those with no work stay free. The first full check on the sites failed in some forty tests across small towns for this reason. Every big town checked (80 seeds) gets its trail, so no site is ever left without one. Sites are never the player's workplace, but the player can take a job at one ("woodcutter at the tree belt") and go to work there along the trail.
- *On the trail.* Each site's gate stands beside the path, spaced out from the street's end to the edge: "You see the closed gate into the tree belt to the east." The sites take no plot or row on the street, and nobody has a flat over them.
- *Small fixes that came with it.* The trail now counts as the street, as a side street does. Going out of a site says "You go out onto the old path out of town." Addresses and "You are on" name the trail. The street's weather lines, which are about pavements, stay off the trail, which gets its own weather with hiking.
- *What waits.* Felling, quarrying and what the sites give wait for step 13's shared systems ([gathering](gathering.md)). Inside, a site is for now a room like the builder's yard.

Test: [TestTheSitesAtTheEdgeOfTown](../../internal/simulation/trail_sites_test.go), over 16 seeds. It checks that each site fits the town's edge, is never the workplace, has a keeper, stands on the trail, and can be walked into from the street's end. At least three kinds come up.

**Built, 25 December 2026: hiking, part 1: out along the trail** (`hiking.go`, `hiking.sql`).
- *The walk.* `hike` walks out along the trail to its end, minute by minute like any trip: out of the door, along the street, and onto the path. "You reach the end of the old path out of town. It's very quiet this far out."
- *Tiredness.* The trail's squares now tire and train a walker as the street's do. Mud after rain, snow and frost each take an extra stride out of the legs. Worn out short of the end, the hiker stops: "You're puffed. You stop where you are and catch your breath." Rest, then hike on or go home.
- *Weather.* On the trail, the weather is told as it is out there, the same for an hour: "The path is churned to mud, and every step sucks at your boots."
- *Who can hike.* It's offered to anyone free and not worn out while the town has a trail, by the same rules as the player.
- *Since built:* getting lost, wildlife and finds, townsfolk hiking and `hike with NAME` (below).

Test: [TestHiking](../../internal/simulation/hiking_test.go). It checks the hike reaches the end tired, and won't go on from there. A worn-out hiker stops short and is told so. A wet hour costs more strides than a dry one. The trail's weather is told on the trail and not on the street. `hike` joins [TestEveryTypedCommandHasANote](../../cmd/sloptown/typed_command_notes_test.go).

**Built, 25 December 2026: hiking, part 2: getting lost** (`hiking.go`).
- *When it can happen.* Only in fog, or on hard and above. On easy and medium in clear weather, nobody loses the path.
- *The check.* At each new stretch of the trail, a hiker makes a check: a twenty-sided die, plus their perception, their carefulness, and up to +2 for knowing the way (a hike finished counts, up to five). The number to beat is 9 in fog on easy or medium, and 5 on hard in clear weather. Each harder level adds 2, and fog adds 4 on top.
- *Lost.* The hike stops and says so: "You've lost the path. Everything round you looks the same." `hike` goes on looking for a seeded 3 to 8 minutes ("You cast about for the path, going a few steps one way and then the other."). Then the hiker finds it again and walks on: "Your foot finds the worn ground of the path. You go on."
- *Who it applies to.* Everyone, by the same rules.

Test: [TestGettingLostOnAHike](../../internal/simulation/hiking_test.go). On easy in clear weather, nobody gets lost over four towns. In fog on super hard someone does, and every lost hiker finds the path and reaches the end. Seeds with no foggy hour in their first 200 days are skipped. [TestHiking](../../internal/simulation/hiking_test.go) checks that a finished hike counts toward knowing the way.

**Built, 25 December 2026: hiking, part 3: wildlife and finds on the trail** (`hiking.go`, `bugs.go`, `wildlife.go`, `bugs.sql`).
- *Bugs.* The long grass beside the path is a place of its own for bugs: "You look in the long grass beside the path for a while." Fifteen real creatures live there and nowhere in town, from the wood ant and the speckled wood butterfly to the rare dark green fritillary, emperor moth and minotaur beetle. A town has a seeded 9 to 13 of them, by a draw of their own, so no town's street bugs change.
- *Animals.* The trail has more kinds of animal than the street, a seeded 10 to 16 against the town's 4 to 9. Each animal counts one step commoner there, so the rare ones turn up more often. The town's own animals are drawn as before.
- *Follow-ups.* Catching, watching, following a sound and telling others work out there as they do in town.
- *What waits.* The little gathering waits for step 13 ([gathering](gathering.md)).

Test: [TestWildlifeOnTheTrail](../../internal/simulation/hiking_test.go), over six towns. On the trail, bugs are looked for in the long grass, and something lives there in summer. The trail has more kinds of animal than the town, and more of the rare ones. [TestLookingForBugs](../../internal/simulation/bugs_test.go) counts the town's bugs and the trail's apart.

**Built, 25 December 2026: hiking, part 4: townsfolk hike on their days off** (`hiking.go`, `outings.go`).
- *Who hikes.* The active and outdoorsy: a seeded keenness from 1 to 10, plus their strength, their curiosity and how fit they are. Those at 9 or more are hikers.
- *When.* A hiker takes some of their free days' outings as a hike, a seeded 20 to 60 days in a hundred. Mud, snow, frost and fog keep them home unless they're very keen (12 or more).
- *How.* They walk it by the same hike as the player, getting lost the same way. They sit down for a rest when their legs give out, then go on, and stay a while at the end before going home.
- *In a real run.* Fifteen hours on seed 2's large town: one townsperson set off on a hike and reached the end.

Test: [TestTownsfolkHikeOnDaysOff](../../internal/simulation/hiking_test.go). Some townsfolk are hikers and some aren't. Nobody who isn't keen goes. A hiker goes on a free day within sixty days and never on a working one. Tired quickly on purpose, they rest on the way and still reach the end.

**Built, 26 December 2026: hiking, part 5: `hike with NAME`** (`hiking.go`, `walk_together.go`).
- *How it works.* A hike together is a walk whose way is the hike's. Whoever leads hikes, and the rest keep beside them, talking on the way as on any walk.
- *Asking.* "Will you come for a hike with me, out of town?", or "I'm walking out of town for a bit. You could come, if you like." from an introvert.
- *The answer.* It's the walking one, plus how keen and fresh they are for a hike, less something for mud or fog: "Go on, then. I'll get my boots muddy." or "That's too far for me just now."
- *The walk.* A hike together lasts a seeded 90 to 180 minutes, against a walk's 25 to 70.
- *Townsfolk.* Keen hikers ask too, on their free days, and lead: on along the trail by the same hike, resting when their legs give out. The player says yes with `hike with NAME`, or from the talk menu, and keeps up with `walk with NAME`.
- *Menus.* The talk menu offers the hike after the walk and the run, and only while a hike is possible.

Test: [TestHikingTogether](../../internal/simulation/hiking_test.go). A keen close friend says yes and keeps beside the player along the trail to its end, with every line filled. A townsperson asks the player, the save stays valid, the player's yes starts a hike they lead, and the leader goes on along the trail. `hike with NAME` joins [TestEveryTypedCommandHasANote](../../cmd/sloptown/typed_command_notes_test.go).
