# The arcade's Underslop: the first-person game in the base game

The owner, 27 December 2026: "its the whole underslop game the map (no safe rooms or berics) the slops the magic wether u got the magic mod or not its just an arcade game … its littrally the underslop."

So the arcade's first-person machine is the Underslop itself, for everyone, in the base game, with no pack needed. This replaces two earlier decisions: that the base arcade has no shooting, and that the magic shooter waits for the magical mod. The 18+ Underslop pack stays its own thing and will be built on this same engine and map.

## What it is

- **The same map** as the Underslop: seeded and procedural, wide halls with cover, big rooms, caves on several storeys, pits, balconies, ramps and slop cities. **No safe rooms and no barracks.** A new map every go, from the town's seed and how many times the machine has been played.
- **The same slops**, all 30, by their grades and kinds, moving and fighting their own way.
- **The same magic**: fire, water, ice, electric, gas and slop, the ring, the powers, the shield as mana, melee, blocking, sneaking, jumping and ducking.
- **The same bounce**: falling never hurts. Land from high enough and you bounce about half as high as you fell, less each time, or higher if you jump as you land. Running into a wall at fire's speed throws you back the other way, nearly as fast, and turns you to look that way (owner, 27 December 2026).
- **Everyone is equal.** 10 health and 10 shield. The character's level, stats and equipment don't matter, and nothing in the go changes them.
- **Potions:** two shield potions and one health potion, and that's all. There's nothing to find, pick up, loot or carry home, and slops drop nothing: "you dont find any items in the underslop and no material is coming from the arcade" (owner, 27 December 2026).
- **The score is the only prize.** The machine keeps a high-score table by name and day, for the player and townsfolk alike, saved with the town.
- **No talking.** No talk window and no T key.
- **For all ages.** Slops burst into slop. No blood, no bodies, and nobody dies: at no health the go is over.

## The start of all first-person play

This is the first piece of everything first-person in Slop Town (owner, 27 December 2026). Two things come after it, on the same engine:

- **Slop zones, with Slop Waves:** the part of town that becomes a slop zone is shown in first person, its own streets, shops and homes, inside and out. **A zone can be almost the whole town.** Whatever people have built with the [building pack](mods.md#a-building-and-construction-pack) is there too, as they built it (owner, 27 December 2026).
- **The Underslop pack:** the same Underslop, with its safe rooms, barracks and jobs.

So the engine must take **a map given from outside** as readily as one it makes itself: floors at any height, walls, doorways, stairs, streets with buildings on them, and the rooms inside. The Underslop's own map maker is one giver of maps; a town's streets and buildings will be another. It also has to stay quick on a map as big as a whole town, drawing only what's near and in sight. Turning a town into such a map isn't part of this work.

## The rules to build from

They're all in [mods](mods.md). Follow them, and don't invent new ones:

- [Controls](mods.md#combat-controls), without T, J and P.
- [Movement and melee](mods.md#movement-and-melee-in-both-views), [blocking](mods.md#blocking-with-a-sword), [bouncing](mods.md#trampoline-landings).
- [The attack roll](mods.md#one-attack-in-turns-and-in-first-person), [damage after the shield](mods.md#damage-after-the-shield), [attack speed and mana](mods.md#attack-speed-and-mana).
- [Powers](mods.md#powers-and-supplies), [the six flight paths](mods.md#six-flight-paths-to-try), [spells meeting in flight](mods.md#when-spells-meet-in-flight).
- [The 30 slops](mods.md#thirty-slops-thirty-ways-to-fight), [their numbers](mods.md#first-stat-choices-for-all-30-slops), [how many turn up](mods.md#how-many-slops-turn-up-together).
- [The map, the look and sneaking](mods.md#beyond-the-walls-two-monster-packs-owner-21-december-2026).

The arcade has [the three missions](#the-missions-owner-27-december-2026) too: payloads, nests and breaches. Where mods.md speaks of what a payload carries, pay, materials, clearing or mending for the town, equipment, experience, the battle screen, dying or 18+ goods, it means the pack, not this.

## The missions (owner, 27 December 2026)

"the arcade should be able to do the missions as well, the payload escort but there is always an empty payload, and the slop nests and plugging up a breach is good in the arcade as well."

**Not built.** They come after the map and the bigger areas, and before the end of the go and its score (step 5). One will be picked before a go, beside the map and the weapon, and *just explore* is the game as it is today. They're the [three jobs](mods.md#beyond-the-walls-two-monster-packs-owner-21-december-2026) of the deep road. The rules live in `internal/underslop` and are seeded like the rest. There's still no money, experience, material or anything to find.

The owner's:

1. **Escort a payload** from where you start to the way out. It's always empty: there's nothing in it, nothing to look inside and no reward from it. Slops go for it as well as for you.
2. **Clear the slop nests:** destroy each nest in the area. A nest lets slops out until it's gone, and then [it stays gone](mods.md#nests-and-growing-up).
3. **Plug a breach:** get to the broken place slops come in by, and hold it while it's mended. No building pack and no materials needed.

Ours, the simplest we could think of, for the owner to change:

- **The payload follows you.** It keeps close behind the nearest player at about 8 feet a second, half a walk, and stops when nobody is within 30 feet or a slop is right at it. If it knew the way by itself it would give away the way out, which has to be found every time. **Settled:** it follows the player and never shows the way out. Wrecked, it goes again once you've stood by it for 10 seconds (owner, by the question tool, 27 December 2026).
- **It can be stopped, never lost.** It has 60 health. At none it stands still until somebody stays beside it for 10 seconds, and then it goes on with half.
- **Nests:** two to four in an area, more further in, away from the start and the way out. Each has 40 health, takes blows and magic like a slop, and lets out one grade 1 slop every 20 seconds, up to six of its own at once.
- **The breach** is one in an area, and slops come in by it one at a time, every 15 seconds. It takes 45 seconds of somebody standing within 12 feet to mend. **It slips back while you're away**, so you have to hold your ground (owner, by the question tool, 27 December 2026). How fast is to be found by trial: stepping aside for a few seconds costs a little, and leaving it costs a lot. Slops come quicker while it's being mended. Mended, it stays shut.
- **The way out always works**, done or not, so nobody is stuck. Leaving with the mission unfinished only means going without its points (owner, by the question tool, 27 December 2026). A finished mission gives points, and the next area has the same mission again, harder.
- **Finding them:** nothing points the way to a nest, a breach or the way out. Each goes on the map once you've seen it.



## Difficulties and an ending (owner, 27 December 2026)

"The difficulties should be their own thing, it is fps mode, not turn based." As it is now it's "beatable but pretty hard".

**Not built.** The difficulties come with the bigger areas and the party's size. The last area comes with the missions.

The owner's answers, by the question tool:

- **Four of them,** picked on the start screen and apart from the town's: easy, medium, hard and nightmare. As it plays now becomes hard, and medium is what it starts on.
- **They change** how many slops come and how tough, how hard they hit, how quick and smart they are, your potions and shield, and "how big the map is, the more you have to travel and look around and beat even more slop that are even harder".
- **A last area, then endless:** after so many areas there's a big last fight. Win it and you've beaten the game, and you can go on for a high score.

How it'll be made:

- **One table** of numbers by difficulty, next to the party's size, so the two multiply. Hard with one player is exactly today's game, with a test that says so. The six kinds of magic stay as even as they are on all four.
- **The last area** comes sooner on easy than on nightmare. The screen says when you're about to go in. Beating it shows an ending with the score, and then offers to go on.
- **The numbers come from trying whole goes,** with the clumsy player and with a better one that dodges, drinks, picks its magic by the ring and falls back when hurt. The better one should beat easy most times, medium about half the time, hard now and then, and nightmare rarely.

## One player to five (owner, 27 December 2026)

"It needs to scale if there are 5 players or only 1 player in the arcade, so the single play isn't messed up or multiplayer too easy."

**Not built.** It comes with the missions, since they share the numbers. Joining in comes much later, with multiplayer.

- **One number, the party's size from 1 to 5,** is given when a map is made. Everything that scales reads it from one place. A flag sets it for trying out, and it isn't on the start screen while there's nobody to play with. The engine allows four players today, so that goes up to five.
- **One player is the base** and stays just as it is, with a test that says so.
- **More players bring** more slops, more of them at once, and a few more of the higher grades. The missions scale too: the nests and how fast they let slops out, how much a payload takes, and how fast a breach slips back. A slop's own health goes up only a little, so shots don't feel weak. What one slop does to one player never goes up.
- **Areas stay the same size.**
- **The numbers come from trial,** with parties of 1 to 5 of mixed magic: about the same share of areas cleared, and of health lost by each player, at every size. Watch for five having it easy by healing each other or all firing at one slop.
- **For the multiplayer step:** somebody dropping out eases what comes next, never what's already there.

## How it's made

- **Full screen in the browser**, from the local page the game already serves. The address bar goes too. The way out is always in sight and says the game is saved. Esc pauses.
- **Full solid colour** ([the owner's answers](#the-owners-answers-after-playing-27-december-2026)): everything filled with flat colour and hardly any lines. No textures or shadows. The engine makes the coloured triangles and the browser's graphics chip fills them, with our own code and nothing downloaded. It has to stay light enough for a cheap laptop.
- **Written in Go**, in a package of its own (`internal/underslop`) that knows nothing of the town, the page or saves, so the pack, the slop zones and multiplayer can all use it. It's built to WebAssembly to run in the browser, with a thin page round it. No paid or outside dependency.
- **A fixed step for the rules, drawing apart from it.** The same seed and the same key presses always give the same go, whatever the frame rate. The frame rate is a setting.
- **Built for one to four from the start.** The engine takes each player's input every step. Townsfolk can take the empty places as bots by the same rules. People on other computers come with multiplayer (step 27).

## The order

1. The engine's fixed step, one room, walking, looking, jumping, ducking, bouncing, and the wireframe on the page in full screen, with the way out and pause.
2. The seeded map, handed to the engine the same way any other map would be, with a small made-up street of buildings as a second one to prove it.
3. Magic, the shield, potions, melee and blocking, against one slop.
4. All 30 slops, and how many come at once.
   - Then the map, the bigger areas, and [the missions](#the-missions-owner-27-december-2026).
5. The go's end, the score, the machine at the arcade and its high-score table, and the typed command.
6. Sneaking and the eye (built early, in step 4), spells meeting in flight, combined spells.
7. Townsfolk as bots, up to four.
8. Sounds and the six pieces of music, with [sound](sound.md) in step 24.

## The owner's answers after playing (27 December 2026)

These replace anything older here or in mods.md that differs. Each says whether it's built.

- **Speed** ("walking speed is way too slow"; "always fast"; "on fire power fast it should be like speed racer"): **built.** After "the speed could be a little faster" it's about 17 feet a second from the start, and `X` sprints at about 25. Sneaking stays at 5.
- **Sneaking** ("the speed I was walking at was a good stealth speed"): **built**, at 5 feet a second, by the rules in [mods.md](mods.md#beyond-the-walls-two-monster-packs-owner-21-december-2026) ("Sneaking in the underslop"): Caps Lock switches it on and off, being noticed is a check each time either moves, and an eye shows how noticed you are. Shift only ducks. A first blow from someone unnoticed counts for more, as in the town. The teams' part (each player seeing a sneaker by their own roll) waits for the teams.
- **A map** ("players need a mini map that gets fills when they explore the underslop"): not built. The answers: a small round map in a corner that turns with you, and M opens the whole of what you've explored, floor by floor, while the game goes on. It shows the ways out you've found, the slops you can see now, and the areas you've left with slops alive in them. It never hints at a way out you haven't found.
- **Colours by the slops** ("the full solid colour map should be closer colour coded to what slops are around"): **built.** An area wears the colours of the magic most of its slops have, and the ground and walls round each group's home take on that group's own colour. When the last of a group is burst, its colour goes.
- **Leaving** ("how do I kill the game"): **built.** *Leave the game* on the pause screen ends the go and says it's safe to close the tab.
- **Colour** ("it needs some more colour"; "Full solid colour"): **built.** Everything is filled with bold flat colours, each kind of area with its own set.
- **The opening and pause screens** ("this needs work"): **built.** The whole window, the real place drifting by behind it, a big Play, what to pick, and How to play as a picture.
- **Bare walls:** faint lines were built, and full colour has replaced them: big blocks in two close tones show how near a wall is.
- **Trial effects:** add them all, for players and slops alike. **Not built** beyond chill and soaking.
- **The slop houses** ("can they look more evil, and make them all from different eras please"): **built.** This replaces one era for each city in mods.md. Every city mixes eight eras by the seed, and no two houses side by side are alike.
- **Fire's two gears** ("maybe it's not that fast at first, it's still pretty fast and it lasts longer, then you can hit E again to go to that super fast mode"): **built.** `E` once runs at 36 feet a second for 30 seconds, `E` again at 52 (60 with the sprint) and uses the time up three times as fast, and once more goes back down.
- **Three spells** ("fire should be shotgun, gas should be a bigger ball, electric should be way longer", since "it's hard to hit the gas guy"): **built.** Fire is strong up close, gas is a big slow ball that bursts, and electric has a long reach. For the first person these replace the flight table in mods.md.
- **Water** ("the water ball should bounce a few times before it pops"): **built.** "A few" is taken as popping the third time it touches something, and the owner agreed (by the question tool, 27 December 2026).
- **Ice** ("ice should be a horizontal blade as the projectile"): **built.** For the first person this replaces the spear in mods.md.
- **Slop's rate** ("slop should be able to fire faster, they have no shield, the healing defence isn't that big of a deal"): **built,** at a spell every 48 steps.
- **Slop's radius and heal:** settled by the question tool. The radius meant was the guard blast, now **25 feet**. The shot's splash is **6 feet**. **No more heal:** slop is the quick one. All **built**.
- **Leaving flight and leaping into the air** ("should be able to cancel the gas fly so the player can get a big bounce, and the player should be able to teleport into the air"): **built.** The owner changed this for the first person: in mods.md a teleport only lands on clear ground.
- **The slops' shapes:** Quaternius's free models (CC0), in solid colour. **Built.**
- **Standing out** ("we need to make sure the background is full colour and the slops stand out really good, some of them look like normal objects"): **built.**
- **Changing magic** ("if you don't shoot anything in the fps you shouldn't get a penalty switching, but we can make it even for slop"; "can't flip through the magic yet; that penalty makes Q feel like it's a bad button"): **built.** It's free until you've cast since you last changed, and slop has the same rule.
- **The sides of the screen** ("the side of your screen should change a little when you flip magic"): **built.**
- **The doorways** ("the doorway has a little glitch"): **mended.**
- **For one player or five** ("it needs to scale if there are 5 players or only 1 player in the arcade, so the single play isn't messed up or multiplayer too easy"): **not built.** See [one player to five](#one-player-to-five-owner-27-december-2026).
- **The missions** ("the arcade should be able to do the missions as well"): **not built.** See [the missions](#the-missions-owner-27-december-2026).
- **What you hold:** picked at the start of each go, from a few that are a fair trade. **Built:** sword, spear, hammer or bare hands.
- **Size of an area:** "way way way way bigger if we can". **Not finished.**
- **Going back:** "you can go back, maybe you want to practise something or you think you forgot a slop". **Partly built:** you can walk back and beaten slops stay beaten.
- **The way out:** "you should have to find it every time". No mark, arrow or colour. **Not finished.**

## Settled for now, to change after playing it

These are proposals, not the owner's words:

- **The score** is points for each slop beaten, doubling with its grade as its health does, and points for each new area reached.
- **The way on** is always deeper: there's no last room, slops get harder the further in, and the go ends at no health or when the player leaves.
- **Which model each slop has,** and what we added to it: [the table below](#step-4-so-far-the-monsters).
- **Time in town** passes for a go as it does for the arcade's cabinet now (`job_cabinet.go`).

## Results

**Steps 1 to 3 are built (27 December 2026). Step 4 is under way:** all 30 slops are in, and the owner's answers above are being built. Steps 5 to 8 aren't started, but for sneaking and its eye. There's a plain running score with no table.

### Step 1: the engine and the page

- **To play:** `go run ./cmd/underslop -map room` for the test room, then open the address it prints. It serves this computer only. The machine in the arcade comes at step 5.
- **To rebuild the WebAssembly** after changing the engine: `go run ./internal/underslop/page/build`. The result is committed, so an ordinary `go build` needs nothing extra, and a short test fails if it's out of date.
- **The engine** (`internal/underslop`): 60 fixed steps a second, for one to four players. A map is a list of solid pieces, each a flat shape of up to 16 corners at any angle, standing between any two heights, with a flat or sloping top (up to 45 degrees). Lines can be painted on floors and walls. Maps from outside are checked before they're used.
- **Moving:** walking, running, jumping, ducking and bouncing by the numbers in mods.md. Steering works in the air. Dodging comes in step 3.
- **Numbers the plan didn't give**, chosen here and easy to change (in `game.go` and `draw.go`): a body 2 feet wide and 6 feet tall, 3 feet when ducking; stairs up to 1½ feet walked without a jump; ducking goes at walking pace; things are drawn up to 300 feet away.
- **Drawing:** each edge is worked out against the solids in front of it, so only what can be seen is drawn. Joins between pieces of the same colour in a flat wall don't show.
- **Time to draw one picture at 1920 by 1080**, on the owner's laptop, as WebAssembly: about 3 ms for the test room, and 3 to 6 ms in a made-up spread of 2,500 blocks. In the browser, with the step and the reading of keys, the middle time was about 5 ms and the longest 13 ms. A picture has 16 ms at 60 a second.
- **Checked by short tests:** the same inputs give the same game, whatever the frame rate; four players sent about at random for 40,000 steps never got inside a wall or each other; drops of 4 to 200 feet bounce by the table; a low ceiling shortens a bounce; the ramps, stairs and duck gap in the test room work.
- **Checked in Chrome without a window, by a script:** the page loads, goes full screen, takes the mouse, walks, runs and jumps; Esc pauses and stops all drawing; Carry on and Leave work. Not checked: Firefox and other browsers, a slower computer, and how it feels to play.
- **Still to come here:** more than one player on the page, controls that can be changed, and the way out saying the game is saved, which waits for the arcade's machine in step 5.

### Step 2: the seeded map

- **To play:** `go run ./cmd/underslop` makes a new Underslop each run and prints its seed. `-seed 14` makes that one again, `-map street` is the made-up street, `-map room` the test room, and `-port` picks another port.
- **How maps are handed over:** the engine asks for its ground an area at a time, by number, and gets plain maps of solids back (`Land`, in `land.go`). The Underslop's map maker, the street and the test room all go in this way, and the makers live in a package of their own (`internal/underslop/maps`) that uses the engine only from outside. A town's streets can be one more.
- **It goes on for ever.** Areas follow one another east or north and downward, never crossing. The area each player is in and those either side of it are kept, and the rest dropped; one that's come back to is made again just the same.
- **An area counts as reached** when a player's feet are first past its entrance. The passage leading to it doesn't count. The first area counts as one. The page shows the number at the bottom.
- **The areas:** three sorts. *Halls:* 4 to 6 squares of 40 feet each way, in rooms of one to nine squares, at three floor heights, with pillars, crates, bunkers, raised platforms and bridges, balconies, sunken pits, ramps and steps, and roofs 20 to 36 feet up. *Caves:* two or three storeys, 24 feet apart, joined by ramps winding round open wells, with shafts to drop down, rocks, mounds and hanging shards. *Slop cities:* streets and squares under a 70-foot roof, with buildings of one to three floors to go into, stairs inside, and one style of roof to a city.
- **The six kinds** show in the line colours, the marks on the floor and what turns up more: pits where it's flooded or foggy, shards where it's frozen, crates in the old workings. No kind comes twice running.
- **Always a way through:** a lane 12 feet wide runs through the middle of every square and is never shut, and the rooms are joined like a maze with some loops.
- **Checked by short tests, about 15 seconds in all:** for 36 seeds, three areas each, a walker separate from the engine found every floor, step, platform, bridge, balcony and pit reachable on foot by walking, jumping, ramps and stairs, and found nowhere to get stuck, even for someone thrown up by a bounce. The engine itself then walked through all three areas. Four players sent about at random on 12 seeds always had ground under them. The same was done for the street. Roofs that slope, and the tops of pillars, rocks, shards, crates and walls, are scenery and weren't required to be reachable.
- **Time to draw one picture at 1920 by 1080**, as WebAssembly on the owner's laptop: about 4 ms in the biggest halls or caves (470 solids), 5 ms in the biggest city (724), and 7 ms from above that city's roofs. Whatever is wholly behind one nearer thing is now skipped. In the browser the middle time was 2 to 4 ms.
- **A small hitch:** the next area but one is made as you come into an area. The biggest took about 22 ms in the browser's WebAssembly, so a picture or two could be late there. Step 3 shares most of that work out.
- **Not done:** arches, rail tracks as solids, gas or water as anything but lines, and buildings bigger than one plot. Areas are laid out on squares, which shows in the straight lanes.

### Step 3: magic, fighting and one slop

- **To play:** `go run ./cmd/underslop`, or `-map room` to meet the slop at once. Left button hits (hold half a second and let go for a heavy blow), right button casts (swapped by the owner, 27 December 2026), middle button or `V` guards, `C` with a direction dodges, `1` to `5` and `Z` pick the magic, `Q` goes to the next, `E` uses its power, `R` and `F` drink. The pause screen lists them.
- **Built by the numbers in mods.md:** 10 health, 10 shield that is also the mana, one health and two shield potions; the attack roll, glancing and critical hits, flanks, cover and aim; the ring; mana coming back; the six flight paths; fire's speed and being thrown back off walls, gas flight, the teleport with its preview, water's and ice's gifts, chill and soaking, and defending as slop; the waits on powers and on changing magic; ordinary and heavy blows; the dodge. Players and slops go through the same code.
- **The slop** is the grade 1 Pursuer (fire, 3 health, 3 shield), one to an area, waiting by the way out. It comes when it sees you, sprints with fire's speed, throws fire, swings, holds an arm up before a heavy blow, and goes round pits it couldn't jump out of. If it loses sight of you it goes to where you were, looks about, and gives up. A burst one doesn't come back.
- **The go** ends at no health, with the score and Play again, which makes a new map. Nothing is kept yet.
- **Late pictures:** most of the work for the next area but one is now shared out over many steps. In one test on a busy computer the longest step was about a third of the time a whole area takes; it hasn't been timed on a quiet one.
- **Numbers and choices that are ours, not the plan's:** the arcade's fighters have 5 in every stat, no skill, and a sword (5 feet, and its bonus when guarding), while the slop has bare hands (3 feet); a dodge takes a quarter of a second; a blow lands up to 45 degrees either side; more than 60 degrees from the front is a flank; a shot within 4 inches of the middle is well aimed; a soaking slows recovery and the power's wait by a quarter; being thrown off a wall lasts a second at most and needs 3 feet of free running first; there's a second between slop blasts at low health. The slop sees 100 feet, searches for 6 seconds, sprints from 25 feet and throws from 8 to 60. A slop is 10 points and a new area 10.
- **Checked by short tests:** rolls, shield and ring, mana timing, every spell reaching its target and stopping at walls, blows, dodge, changing magic, powers, potions and the slop blast; four players and the slop doing everything at random for 40,000 steps never got inside a wall or each other; the same inputs still give the same game. Someone who stands still is beaten in about 5 to 13 seconds; a simple scripted fighter won 20 fights of 20.
- **Checked in Chrome without a window, by a script:** casting, hitting, guarding, drinking, changing magic, the end of a go and Play again. The teleport was tried there once. Not checked: a real mouse, other browsers, how it feels, and flying or fire's speed in the browser.
- **Not done:** the eight trial effects in mods.md (burning, stunning, blinding and the rest) beyond the agreed chill and soaking; slops finding their way through rooms to someone out of sight.
- **To look at:** standing hard against a bare wall shows an empty screen, since a wall is only its edges. A teleport to the foot of a wall ends like that.

### Step 4, so far: speed, sneaking and what you hold

- **To play:** `go run ./cmd/underslop`. `WASD` moves, `X` switches sprinting on or off, `Caps Lock` switches sneaking, and `E` races when fire is in hand. `-map street` has the longest straight to race on.
- **Racing** builds from 14 to 52 feet a second in a little under a second, or 60 with the sprint on. Turns sweep: it takes about half a second to come round a corner, and letting go or turning back brakes. The view widens by up to 26 degrees and streaks fly past at the edges. Both are left out for anyone whose computer asks for less motion.
- **Walls** throw a racer back, when they hit one at more than 11 feet a second straight on; anything less slides along. (How hard is [further on](#step-4-so-far-bouncing-higher-and-off-walls).) The throw lasts a third of a second, so there's speed again for the next wall. Holding forward against a wall bounces on it again and again.
- **Spells and speed:** at fire's speed, 52 to 60, a player overtook their own spell, since spells fly at 50. A spell now leaves with the caster's own speed along the way it's cast added to the 50, so it always goes ahead of them at the same rate. Casting backwards or sideways takes nothing off. Its range is still 150 feet. Slops' spells do the same.
- **What else goes by speed:** a jump covers about 14 feet, or 20 at a sprint, and the lanes don't depend on it. A dodge is still 6 feet, quicker than a sprint, and isn't there while racing. Gas flight goes along at 14 or 20 and climbs at 10 as before. A sprint is heard 30 feet away, the usual speed 12, fire's speed, a spell or a blow 60, and sneaking not at all.
- **Slops** run at 8 feet a second and 1.4 more for each point of Coordination: 18 of the 30 catch someone who isn't sprinting, 12 can't, and none catches a sprint but a fire slop using its own speed (1.6 times).
- **Sneaking:** `Caps Lock` switches it on and off, and starting it cancels a sprint. Every 3 feet that you or a slop goes, the slop rolls a d20 with half its perception, against 21 and half your coordination. Added to it: 6 within 5 feet, 4 within 10, 1 within 20, then 3, 7, 11 and 15 less by 30, 50, 75 and 100; up to 10 for facing you; 2 less for each third of you it can't see; and up to 3 more if you go over 15 feet without stopping for a second. Keeping still makes it 4 harder, and if neither of you moves there's no roll. A roll that just does it makes the slop stop and look for 4 seconds; 5 over, or a second good roll in that time, and it has you. A slop round a corner can still hear you within 10 feet. Spells, blows and landings from over 1.5 feet give you away. In 60 tries each, a sneaker got right up behind a slop 23 times without stopping and 58 times by stopping now and then, and never from in front, where it saw them from about 32 feet.
- **The first blow** or spell on a slop that hasn't noticed anyone is reckoned as the town does it (`internal/simulation/brawl_unseen.go`): 2 easier to land, counted once with a flank, no guard up in time, and half as much harm again. The screen says "they never saw you coming".
- **Caps Lock in browsers:** some send one event for each switch, and some give the old state with the press. The page switches on the press and then goes by the state sent with the next key or mouse movement. Checked with made-up events in the three ways browsers are known to do it, and one real key press in Chrome. Not tried on a real Mac.
- **What you can hold:** sword (5 feet, better guard), spear (8 feet), hammer (8 feet, 2 more damage than a sword, a surer heavy blow, but 1½ seconds between blows) and bare hands (3 feet, and [much quicker since](#step-4-so-far-casting-faster-and-bare-hands)). The reaches, the 1 more damage for a weapon and the hammer's surer blow are from mods.md; the hammer's and bare hands' timing and the hammer's further damage are ours.
- **All the numbers in this section are ours** but those said to be the owner's or from mods.md. They're in `pace.go`, `sneak.go` and `weapons.go`. The old 5, 12 and 24 feet a second in mods.md are out of date for the arcade.
- **Checked by short tests:** at top speed nobody goes through a wall a quarter of an inch thick at four angles, at 60 pictures a second or at 4, nor through any of the 30 slops; 8 throws between two walls in ten seconds; who can catch whom; when a sneaker is noticed; the unseen blow; each weapon's reach, damage and timing. A scripted clumsy player's go lasts about 68 seconds and reaches 2.4 areas.
- **Checked in Chrome without a window:** the usual speed, sneaking, sprinting, racing down the street, pausing and leaving, with pictures looked at. Not checked: how it feels with a real mouse, other browsers, and drawing times on a quiet computer (another full test run was going on, and a picture took 11 to 21 ms, two or three times the usual).

### Step 4, so far: full solid colour

- **How it's drawn:** `internal/underslop/paint.go` turns the map into triangles once, and what moves into triangles for each picture. `page/web/draw.js` hands them to WebGL. The rules never look at either. Filling on the processor was reckoned at 6 to 13 ms a picture, too slow for a cheap laptop. A browser without WebGL gets a plain message and can't play.
- **Shapes read** by how bright each side is (tops brightest, undersides darkest, no two sides of a corner alike), by fading into the area's own dark colour far off, and by the two-tone blocks. Slops are brighter than anything round them, with a dark rim and white eyes. What leads up is gold (orange in the crackling workings).
- **The way out** has no colour, mark or light of its own. The coloured ground shows where slops live, not where they are now, and a group's colour can show a little past the wall of its room.
- **Timed in Chrome** at 1600 by 813 on this laptop's Intel Xe graphics, a whole picture and the game's step, waiting for the graphics chip: the biggest cave of a few 8.9 ms in the middle and 13.9 for the slowest 1 in 20; a slop city 7.7 and 13.3; the street 6.4 and 10.3. Another full test run was going on, with 18 programs waiting for the processor. In the same conditions the wireframe took 11 to 21 ms. A go now starts in about 1 second, since joins between walls needn't be looked for. Not tried on an older or cheaper computer.
- **Checked by short tests:** every face points outward and nothing has a hole in it; the camera; the same map paints the same; all 30 slops and all four weapons show; slops are brighter than every colour in every kind of area but the gold.
- **Looked at in Chrome:** all six kinds of area, the street, six slops, casting, guarding and being hit.

### Step 4, so far: the slop houses

- **The eras,** told apart by shape first: old stone (battlements and leaning turrets), timber-framed (each storey stands out past the last, steep crooked roof), brick terrace (tall, a roof like hunched shoulders, two chimneys), twenties (stepping in as it rises, fins, a fan over the door), fifties (low, one long slope, a zigzag and a mast), modern block (three or four storeys, balconies), colony pod (round, domed, one storey) and flood salvage (odd sheets and patches). They're a plain list in `maps/houses.go`, with one function that builds any of them, so other maps can use them or add more.
- **What's wrong with them:** doorways like mouths, most with teeth. Crooked windows nailed over with odd boards, long cracks, slop hanging from the eaves with a pool at the step, chimneys bent like claws. Each house takes some of these by the seed. Storeys are shoved out of line, up to about 2 feet over the whole house. The walls themselves are upright, since the engine has no leaning walls, so what you see is what you bump into. Teeth, slop, boards and claws can be walked through.
- **No eyes on them** ("get rid of the eye, keep the teeth", owner, 27 December 2026): the slit eyes and brows they had are gone from every side of every era. A front never has two boarded windows side by side on a storey, so no pair of them makes a face, and the round pod has slots where it had round panes.
- **Checked:** the walks through every area, with nowhere to get stuck and every floor in reach, still hold (the short tests' seeds). Each era's house keeps to its plot with its doorway clear, and of 142 houses no two side by side were alike. Pictures of three cities and of all eight eras on the test street were looked at.

### Step 4, so far: nobody is safe on a roof

- **What was wrong:** when somebody stood where there's no walking to, such as a sloping roof, every slop after them stood still where it was. That was so before the slop houses, which made such roofs common, and one of the tests' people was now on one.
- **Now** they make for the nearest place they can walk to with a clear view of that person, best with room for a few of them, and fight from there. The distances are ours.
- **Checked:** the test that failed passes unchanged (32 of 32 in the Underslop, 6 of 6 in the street). A new one puts somebody on top of each of the street's twelve houses, and all four slops come to where they can see them each time.
- **The tests are quicker:** the engine's short set ran in 39 seconds, where it had taken about 230 on the same busy computer, with none dropped. They run side by side and share the maps they make. One long random walk is now four shorter ones from different seeds, as long all together.

### Step 4, so far: faster, and what E does

- **The speeds** are ours, to change by play: 17, 25 with the sprint, 36 at fire's first gear (40 with the sprint) and 52 or 60 flat out. Slops run faster by the same share, about a fifth, so the quick ones still catch anybody who isn't sprinting and none catches a sprint without fire's speed.
- **Fire slops** use the same two gears and the same time: flat out when they're more than 40 feet off, and the first gear nearer.
- **Leaving flight:** `E` ends it at once. You keep the speed you were going, fall, and bounce half as high. Coming down with Shift lands without a bounce. The wait afterwards is the ordinary 4 seconds.
- **Leaping into the air:** look at open air and let go of `E`, up to electric's ordinary reach. Rings show where you'll be, with a line to the ground below. You keep your speed, fall and bounce. Looking at a floor, a ledge or the foot of a wall lands there, as before; higher up a wall, it leaves you in the air beside it. It never goes inside or through anything, over the outer wall or higher than the highest thing in the area: tested from 4,000 places each in a room with a roof and one without.
- **On screen:** a line in the middle says what `E` does now, and while running or flying which gear it is, the seconds left and the keys.
- **Not done:** slops leap only to the ground, as before.
- **Found on the way:** a short slop could walk in under the edge of the floor above while hopping off some stairs, bump its head for ever and hold up everybody behind it. It now steps clear first, and a hop that gets nowhere no longer counts as getting on. The roof test makes three goes at each house.

### Step 4, so far: the three spells

Every number here is ours, to change by play. Players and slops use the same ones.

| Spell | How it flies | What it does |
| --- | --- | --- |
| Fire | Nine sparks spread about 7 degrees each way, at 80 feet a second, for 45 feet | 1.8 times an ordinary spell when they all hit, up to 12 feet. Less and less to 40 feet |
| Gas | One ball 3 feet across at 22 feet a second, for 110 feet. One every second and a half | Bursts on whatever it meets. All of an ordinary spell for whoever it touched, and down to half for those 8 feet away. Never its own side, nor through a wall |
| Water | A ball at 50 feet a second that rises and falls to where it was aimed, then bounces off floors, walls and ceilings, with four fifths of its speed each time. It pops at the third touch, or on the first body it hits, or after 150 feet | An ordinary spell, however often it has bounced |
| Ice | A flat blade 4 feet from side to side and 4 inches thick, straight, at 50 feet a second for 150 feet | An ordinary spell for everyone in its width, side by side. Over the low and under the high. It shatters on walls, but only its ends break off at the sides of a gap. If it beats everyone it hits, it goes on once at half |
| Slop | Straight, at 50 feet a second for 150 feet. One every nine tenths of a second, where the rest are one a second (gas one and a half) | An ordinary spell, or healing for its own kind |
| Electric | 900 feet a second for 300 feet | A bit over half an ordinary spell up to 15 feet, rising to 1.4 times at 110 |

- **Mana** is 1 each, as for the others. Each makes one roll for each target in a cast.
- **Electric's one bounce** stays, at half the harm: a shot that misses can still come back off a wall.
- **What one cast does on average** to somebody standing still, over 200 casts:

| | 5 ft | 10 ft | 20 ft | 30 ft | 40 ft | 60 ft | 95 ft |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Fire | 7.7 | 6.6 | 3.3 | 1.1 | 0.8 | 0 | 0 |
| Water, ice | 4.4 | 4.4 | 4.4 | 4.4 | 4.4 | 4.4 | 4.4 |
| Electric | 2.2 | 2.2 | 2.2 | 2.5 | 3.3 | 3.6 | 5.5 |
| Gas | 3.8 | 3.8 | 3.8 | 3.8 | 3.8 | 3.8 | 3.8 |

- **Slops** throw fire from nearer (28 feet), gas from up to 50 and electric from as far as they notice people (100). The Elementalist, the Strategist and the Puppetmaster come closer than they did; the Harasser and the Archmage keep further off.
- **Does fire beat gas now?** Yes, against the grade 2 gas slop: a clumsy player played by the computer won 12 of 12 with fire, and about 10 of 12 on average with water, ice or gas. Here is every kind against every kind, as goes won in 100, from only 10 goes each, so take small differences lightly. The player's magic is down the side and the slop's along the top.

| Grade 2 slop | Fire | Water | Ice | Electric | Gas | Slop |
| --- | --- | --- | --- | --- | --- | --- |
| Fire | 100 | 60 | 90 | 100 | 100 | 100 |
| Water | 100 | 60 | 90 | 80 | 70 | 100 |
| Ice | 100 | 100 | 90 | 80 | 90 | 100 |
| Electric | 100 | 70 | 90 | 80 | 40 | 100 |
| Gas | 90 | 80 | 80 | 100 | 70 | 100 |
| Slop | 50 | 0 | 30 | 90 | 0 | 70 |

| Grade 3 slop | Fire | Water | Ice | Electric | Gas | Slop |
| --- | --- | --- | --- | --- | --- | --- |
| Fire | 30 | 20 | 0 | 40 | 60 | 0 |
| Water | 50 | 50 | 10 | 20 | 50 | 100 |
| Ice | 50 | 40 | 0 | 20 | 70 | 100 |
| Electric | 70 | 10 | 10 | 20 | 60 | 100 |
| Gas | 60 | 10 | 0 | 30 | 10 | 100 |
| Slop | 30 | 0 | 0 | 10 | 10 | 0 |

- **Your own ball can't hurt you,** and it's slower than a sprint, so somebody who throws one standing still can run past it.
- **To watch:** fire never beat the Healer (the grade 3 slop kind), which keeps its distance, though every other kind but slop always did. The Coordinator (grade 3 ice) beat nearly everyone. That may be the computer player's clumsiness; try them by hand. `UNDERSLOP_BOUTS=10 go test -run TestBouts -v ./internal/underslop` prints the tables again.

### Step 4, so far: water's ball, ice's blade and slop's rate

- **Bouncing round corners** works on purpose: in the tests a ball off a wall reaches a slop that a wall hides. A roll that misses lets the ball or blade go on past, as with every spell.
- **The blade** gets no bonus for its width: one it only catches with an end is a glancing aim, and harder to land. Slops' own ice is the same blade, so it's harder to step out of the way of.
- **Ice's strength was left alone.** Against single slops in 16 goes each, all kinds together, a clumsy player with ice won 94 in 100 at grade 2 and 54 at grade 3. The other spells won 82 to 85 and 32 to 42, leaving out slop.
- **Fire against the grade 2 water slop** fell from 60 in 100 (10 goes) to 6 (16 goes). Its balls now come back off walls, and the Lure is another shape. Fire is meant to lose to water, but watch this one.
- **Slop's rate was found by trial:** two fighters with the arcade's numbers, played by the same rules on open ground, 400 goes for each of the five others at 10, 25 and 40 feet, shots only. Before is a spell every 60 steps (one second). The rule was the slowest that comes to 45 to 55 in 100. 48 is dead even, and is one number to change.

| Steps between spells | Slop wins, in 100 | Fire | Water | Ice | Electric | Gas |
| --- | --- | --- | --- | --- | --- | --- |
| 60, before | 44 | 19, 44, 68 | 46, 91, 95 | 16, 26, 28 | 33, 14, 14 | 54, 54, 63 |
| **54, now** | **47** | 24, 49, 76 | 46, 92, 97 | 21, 26, 34 | 36, 16, 13 | 54, 58, 63 |
| 48 | 50 | 26, 52, 82 | 46, 94, 97 | 22, 28, 37 | 38, 21, 18 | 58, 62, 69 |
| 42 | 53 | 31, 52, 84 | 48, 95, 98 | 25, 31, 40 | 44, 27, 24 | 64, 64, 71 |
| 36 | 57 | 35, 60, 89 | 52, 95, 98 | 31, 36, 39 | 50, 31, 27 | 70, 70, 73 |

- **Even only on the whole:** slop beats water nearly always from further off and loses to ice and electric. No rate alone puts that right.
- **Mana:** slop's shots have never cost any, so it can keep the rate up for ever. Healing is as it was.
- **The slops you fight** are under the same rule, but each throws at its own slower pace (75 to 150 steps), so nothing changes for them.

### Step 4, so far: slop's rate, radius and heal, settled together

This replaces the rate above. The splash, the blast and the rate have changed again [since](#step-4-so-far-casting-faster-and-bare-hands).

- **Slop's shot now splashes** 3 feet all round from where it lands, on a slop, a wall or the floor, with half its harm at the edge. Before, it hurt only whoever it touched, and its splash was drawn about 2 feet wide. The splash is drawn at its real size. It heals anybody of slop it reaches, never who threw it, and spares their own side otherwise.
- **The other radius** is the blast from guarding as slop, 15 feet in mods.md. It's as it was.
- **What slop's heals are:** guarding gives 1 health every 4 seconds to everyone of slop within 15 feet, whoever guards included. A shot that hits somebody of slop heals them by its harm and 1 more. Hitting an enemy heals nobody. So for one player alone, +3 means 4 health each time they guard.
- **The bouts** are as before, at 10, 25 and 40 feet, with 300 goes for each pair at each distance. Half are shots only. In the other half both guard between shots once they're worn down. Overall is the middle of the two.

| Steps between spells | More heal | Splash | Shots only | Guarding too | Overall |
| --- | --- | --- | --- | --- | --- |
| 60, as the others | 0 | none | 44 | 59 | 51 |
| 54 | 0 | 3 ft | 47 | 60 | 53 |
| **48, now** | **0** | **3 ft** | **49** | **61** | **55** |
| 45 | 0 | 3 ft | 51 | 61 | 56 |
| 60 | 3 | 3 ft | 44 | 71 | 58 |
| 72 | 3 | 3 ft | 40 | 66 | 53 |
| 84 | 3 | 3 ft | 35 | 63 | 49 |

- **Why no more heal:** with it, slop has to cast slower than everybody else to stay even, which is the opposite of what was asked. Without it slop casts five times for every four of the others. The heal is one number, `slopHeals`, the rate is `castEvery` and the splash `slopSplash`.
- **The splash makes no difference one against one,** as these bouts are on open ground.
- **Three slops at once,** 40 goes each with the clumsy player: at grade 1 slop won 65 in 100, where the others won 50 to 85. At grade 2 it won 17, where they won 5 to 32. The radius hardly shows, since three slops are seldom within 3 feet of each other for long. With 40 goes a difference of 15 may be chance.
- **A mistake put right:** that clumsy player never cast slop at all, as it waited for mana that slop doesn't have. Its earlier numbers for slop were for blows only.

### Step 4, so far: bouncing higher, and off walls

- **Jumping with a bounce** ("when you fall you should be able to jump to trampoline jump"): press `Space` from 0.15 seconds before you land to 0.1 after, or hold it, and the bounce and a jump are added together. From 10 feet up the plain bounce goes 5 feet, and a timed one 18. One after another they build up to 48 feet, which is enough for any roof, but never nearer than 6 feet to the top of the area. The view dips further and a ring spreads out where you land. Without a press, the bounce is as it was.
- **Off a wall at fire's speed** you keep 90 in 100 of your speed, and never less than a sprint, going off the way a ball would, with a foot of lift. The fast run goes on in the new direction, so you can go from wall to wall. Slops are thrown back at half speed as before.
- **The view turns with it** in 0.2 seconds, by the shorter way round, and the mouse still works meanwhile. A change of less than 40 degrees doesn't turn it. *Turn me when a wall throws me* on the Controls page switches it off, and it's off for those whose computer asks for less motion.
- **In corners and narrow ways:** after two throws within half a second of each other the view stops turning and half the speed goes, until there's been none for a second and a half.
- **Checked by short tests:** early, late, held and missed jumps; a run of them; a straight hit, slanting ones both ways, a brush, with the setting off, and with the mouse moving; and racing into a corner and a 10-foot passage from 24 directions, where nobody got inside a wall and the view went back and forth at most twice in six seconds. In Chrome a throw off the end of the street was looked at, picture by picture. Not checked: how it feels.

### Step 4, so far: casting faster, and bare hands

- **Every magic casts faster** ("you should be able to rip through your shield if you need to"). Holding the button goes on casting, down to the last of the shield, and nothing is kept back. Each spell does the same harm as before. Slops cast no faster than they did.

| | Seconds between spells, before | Now | Full shield to none, before | Now |
| --- | --- | --- | --- | --- |
| Fire | 1 | 0.6 | 9 | 5.4 |
| Water (13 shield) | 1 | 0.53 | 12 | 6.4 |
| Ice (13 shield) | 1 | 0.5 | 12 | 6 |
| Electric | 1 | 0.5 | 9 | 4.5 |
| Gas | 1.5 | 0.67 | 13.5 | 6 |
| Slop | 0.8 | 0.53 | has none | has none |

- **With no shield left** you can't cast until some comes back (the plan's rule: a point every 2 seconds, once you've gone a second without casting and 3 without being hit), or you drink, turn to slop or use what you hold. To make it plain, the shield bar flashes red with a white edge, each point flashes white as it goes, the gem by your hand turns grey and cracks and splutters, and a line says so. It does that when the last goes and each time you press after.
- **Slop** can't be five spells to the others' four any more and stay fair. The faster everyone casts, the sooner the others' shields run out, and slop has none to lose. The bouts are as before, 300 goes a pair at each distance, with the 6-foot splash and the 25-foot blast:

| Steps between slop's spells | Shots only | Guarding too | Overall |
| --- | --- | --- | --- |
| 28 | 54 | 63 | 58 |
| **32, now** | **50** | **59** | **55** |
| 33 | 50 | 59 | 55 |

- **The blast and the splash hardly matter** to who wins one against one: at the old rates, 15 feet gave 55.3 in 100 and 25 gave 55.9; a splash of 3 feet gave 55.2 and 6 gave 55.3.
- **Bare hands** ("needs to be so much faster") punch every 0.27 seconds, not 0.75, left and right by turns for as long as the button's held or as fast as you tap. The right does half what it did, and the left a quarter. They have no heavy blow, since holding is the flurry. Holding cast as well casts first, and punches when the shield's gone.
- **Harm each second,** against a grade 1 slop that stands still, from 2.7 feet, all blows counted whether they land or not:

| | Before | Now |
| --- | --- | --- |
| Sword | 4.2 | 4.2 |
| Spear | 4.2 | 4.2 |
| Hammer | 3.8 | 3.8 |
| Bare hands | 4.5 | 4.8 |

- **In fights up close only,** the clumsy player against one grade 2 slop of each of five kinds, 150 goes each: spear 66 won in 100, hammer 64, sword 42, bare hands 34 (38 before; 4 either way is chance). It walks at them and doesn't stay close, which bare hands need.
- **A flurry holds nobody still:** hits don't stop a slop from doing anything, and in a test big ones of each kind hit back about as often as when left alone. Every punch that lands shows on it.
- **The mouse buttons are swapped:** left hits, right casts (owner, 27 December 2026).
- **How hard a go is now** hasn't been measured. Players are stronger than they were, and "as it plays now", for the difficulties, means after this.

### Step 4, so far: the Controls page

- **From the opening and the pause screen.** Every action is listed with its key or button. Pick one and press the new key, mouse button (the side ones too) or turn of the wheel. It works with the keyboard alone. *Swap hit and cast* is at the top, *Put them all back* at the bottom, and mouse speed, up and down the other way, and turning at walls are there too.
- **Nothing is ever left without a key.** If the new one was in use, the page says by what and the two change places. `Esc` always pauses. Keys the browser or computer needs (`Ctrl`, `Alt`, the function keys) are refused.
- **Kept** in the browser's own storage, and back to the first ones if what's stored makes no sense.
- **Every prompt** names the player's own key: the power, the potions, the magic list, the tips and the pictures in How to play. Letters go by what's printed on the keyboard where the browser says.
- **Only the page knows of keys.** The game is still given what's done, so the same doings give the same game.
- **Checked in Chrome** by driving it at 1366 by 650, 1600 by 745 and 1920 by 1080: changing by keyboard and by mouse, a key in use, a side button, the wheel, a refused key, the swap, closing and opening the page again, spoilt storage, and playing with the changed keys. Not tried: a real mouse with side buttons, or another browser.

### Step 4, so far: flipping through magic, the sides of the screen, and doorways

- **Changing magic** costs no wait, mana or health, and leaves the first cast ready, if you haven't cast since you last changed. `Q` goes through all six as fast as you can press it, and the number keys and `Z` pick one. (In mods.md `Q` goes through the five that use mana. It takes in slop now that slop has the same rule.)
- **After a cast** the next change still goes, and starts the wait in mods.md: 20, 10 or 5 seconds, or none, by how much mana you had. The wait only holds you once you've cast again, and only then does the screen count it down. A power's own wait goes on through any change, as before.
- **Slop is the same.** It no longer needs full mana to change to (mods.md, 24 December), nor leaves you with half. Your mana is kept while you're slop and comes back as it was, so changing never gives any.
- **Quick presses were being lost.** The game held a key down for one picture too long, so two quick presses could count as one. A test now presses `Q` every other step, at 20 to 144 pictures a second.
- **The sides of the screen** glow softly in the colour of the magic in hand, with a short flash when it changes. Being hit is still sharp splinters and streaks on the side it came from. With less motion asked for there's no flash.
- **The list of magic** is now on the left above your health, one under another, since the weapon stood in front of it on the right. Looked at in windows from 900 by 560 to 1920 by 1080, with all four weapons.
- **The flicker in doorways** was in every opening between rooms and into passages: the sill was the colour of the wall and exactly level with the floor. It's the colour of the floor now. The same search found chimneys and upstairs walls showing through ceilings, and patches, teeth and slop on house fronts fighting with each other. All are mended.
- **A test looks for any two flat pieces** of different colours that lie in the same place and can be seen: 60 houses of each era, the street, and 7 areas of 8 maps. It leaves out only the underside of the whole map.

### Step 4, so far: the monsters

Every slop is one of Quaternius's free models, in the colour of its magic, and no model is used twice. The owner picked the twelve marked with a star from the bigger pack, Ultimate Monsters (28 December 2026); who has which was the coordinator's suggestion. The rest are ours, for the owner to change. What we added ourselves is in brackets. mods.md's tables of the thirty say what each looks like too.

| Grade | Fire | Water | Ice | Electric | Gas | Slop |
| --- | --- | --- | --- | --- | --- | --- |
| 1 | Pursuer: Cat* | Swarmer: Slime | Ambusher: Skull | Harasser: Alien | Scout: small Bat | Scavenger: Crab |
| 2 | Pack leader: Deer | Lure: Penguin (a light on a pole) | Sentry: Panda (a shield) | Interceptor: Chicken | Skirmisher: Bee | Disruptor: Alien_Horns*, low and wide |
| 3 | Elementalist: Mushnub_Evolved* | Bodyguard: Orc_Enemy* | Coordinator: Alien_Arms* | Breaker: Green_Blob* | Hunter: Glub_Evolved* | Healer: Mushnub* (a plus) |
| 4 | Reinforcement leader: Yellow Dragon | Siegemaster: Pig (a ram) | Warden: Yeti | Executioner: Skeleton (a blade) | Strategist: Alpaking_Evolved* | Commander: Mushroom_King* (a flag) |
| 5 | Conqueror: Dragon (a lance) | Behemoth: Cthulhu | Overlord: Demon (a crown) | Archmage: Wizard* (shards) | Puppetmaster: Ghost (hanging blocks) | Broodmaster: Green_Spiky_Blob*, low and very wide (small slimes round it) |

- **The new models** are .glb files. `convert` checks every size and place in one before it reads it, and keeps the shape as it stands at the start of its idling. The Disruptor's fin looked stuck on, so it's gone. The Commander's flag is turned so that it shows from in front.
- **The Sentry's shield** is a real one now: a point at the bottom, a pale rim, a boss, and dark wood, which no magic's colour is. It's held low at its side, so that both eyes and its mouth show from in front, and comes in front of its body while it guards. It counts for nothing by itself: guarding works as it does for everyone.
- **Every grade 5 is over 8 feet one way or the other** (owner, 28 December 2026), not counting wings and what they carry: the Broodmaster 8.1 feet wide and 5.7 tall, and tall the Overlord 9.9, Puppetmaster 9.2, Behemoth 8.8 (and 7.1 wide), Archmage 8.6 and Conqueror 8.4. A test checks it.
- **Fitting in:** a boss's lair is moved to the nearest place with room for all of it, if there's one near. By a wall, in a doorway or under a low roof it draws itself in, and swells out again after; it's hit where it's drawn, so it's a smaller mark meanwhile. For walking and bumping it's as wide as anyone, as before, so it gets through any way a player can, the Conqueror still sprints and the Behemoth still charges, and there's always a way round it.
- **Trials,** the clumsy player against each alone in the test room, 60 goes with each size: no boss changed by more than 2 in 100. The Broodmaster is won against 45 in 100 (it was 43), the Overlord 17 (17), the Puppetmaster 5 (5), and the Archmage, Conqueror and Behemoth never. The others with new shapes were within 2 as well, but for the Strategist, which got harder to hit (5, from 18), so it was made wider again (21).
- **None can pass for a thing.** All 30 have big eyes, and nearly all a mouth. They breathe, sway, bob or flap even when they stand still, and waddle, bounce, stomp or hover as they go. mods.md has no slop that hides as an object: the Ambusher hides behind things.
- **Standing out:** a dark edge that gets thicker with distance, light on every side of them, shining eyes, and much less fading far off than the map has. Every colour of a map is held below a set brightness, and greys and near-black distances were given colour.
- **Tested** against every colour that makes up more than a five-hundredth of a map, over the first areas of 32 seeds, the made-up street and the test room, near and far, in plain light and in the light of the slop's own home: each of the 30 differs in brightness alone by at least 25 of 255, without counting its colour. The nearest is a blue or orange slop on the palest ice. Outlines are tested as well: no two share more than 75%, and the closest are the Warden and the Elementalist at 74%.
- **Sizes** changed a little to suit the models. Most slops are wider than they were, so easier to hit.
- **How it's kept:** `models/convert` reads the models and writes `models/models.bin` (824 KB), with the sources and licence beside it in `models/SOURCES.txt`. Only the shapes are kept. Past 70 feet a slop has a simpler shape of up to 1,000 faces, and slops behind you aren't drawn.
- **Timed in Chrome** as before, at 1600 by 813 on this laptop's Intel Xe graphics, with 7 to 11 programs waiting for the processor: a big flooded cave 7.0 ms in the middle and 10.4 for the slowest 1 in 20; a slop city 7.8 and 12.8; the street 6.7 and 9.4. With 19 waiting it was 9.2 and 14.4, 8.4 and 15.4, and 7.0 and 10.7. Not tried on an older or cheaper computer.
- **Looked at in Chrome:** all 30 close to, some of them at 60 to 110 feet, and seven of them in each kind of area.
- **Found on the way:** a slop under 3 feet tall could squeeze in under stairs where there's no way on, so all of them now need at least 3 feet of room.

### Step 4, so far: the Slops page and names

- **Slops,** from the opening and from pause: all thirty at once, drawn by the game itself and going on the spot in their own ways, in six columns by magic. The one picked turns slowly, larger, with its name, magic, grade, what it does in a fight and what beats it. None is locked. The lines say what each really does (`gallery.go`).
- **Fight this one** goes straight into the test room with it, and says afterwards who won. From pause, that ends the go you were in. The map on the opening stays the one you had if you hadn't begun it.
- **Names:** look straight at a slop for half a second and a small tag gives its name and magic, until half a second after you look away. It never shows for one out of sight. Settings has a switch for it.
- **Checked in Chrome** at 1366 by 650, 1600 by 745 and 1920 by 1080: nothing scrolls, no words under 16 pixels, by mouse and by the arrows, there and back from the opening and from pause, a fight won, one lost and one left. A picture of all of them takes about 9 ms at 1920 by 1080. Not tried: a real mouse, or a browser other than Chrome.

### Step 4, so far: the opening and pause screens

- **The opening** fills the window: the title, one line, the four weapons with a drawing and what each is best at, a big Play, and the map's number with *New map*. Type a number to play that map again. How to play and Settings are buttons. The weapon and the settings are remembered for next time where the browser allows it.
- **Behind it** is the very map you're about to play, dimmed, with the view strolling about at 5 feet a second. The game stands still meanwhile, though the slops breathe and sway. It keeps within about 110 feet of the start, so it never gives away the way out. It stays still for people who ask their computer for less motion. Play starts at once, since the map is made already; making one takes about a second and says so.
- **How to play** is a drawn keyboard and mouse with the keys lit and labelled, grouped as move, fight, magic and potions by colour and by edge, and the ring as a picture.
- **Pause** has Carry on, How to play, Settings, New map and Leave, and says which map it is. Leave ends the go and says it's safe to close the tab. Leave and New map don't ask first.
- **Tips in play,** one line for 6 seconds, each shown once: casting and hitting at the first slop in sight, guarding when first hit, a potion when shield or health is low, changing magic after the first slop is burst, and that nothing marks the way on. Settings switches them off or starts them over.
- **By keyboard:** the arrows go to the nearest button that way, Enter presses it, and Esc goes back or carries on.
- **Checked in Chrome** by driving the page at 1366 by 650, 1600 by 745 and 1920 by 1080: nothing scrolls, no words are under 16 pixels, and the pictures were looked at. The drift takes 7 ms a picture at 1920 by 1080, about 30 times a second. Not tried: a real mouse, or a browser other than Chrome.
- **To come:** the mission joins the weapon and the map here once [the missions](#the-missions-owner-27-december-2026) are built.
