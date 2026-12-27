# Pastimes: what you actually do at the arcade, the alley and the pier

Owner request, 14 December 2026: "Will the player go into the arcade and play mini games that are open source and can be played in the terminal? … Could be a sentence or two. No mini game if it's not open source and proven to be fun already."

This plan says, for each place where people go to enjoy themselves, what happens there. It adds to [workplaces](workplaces-and-economy.md) ("More places and jobs"), [hobbies and play](hobbies-and-play.md) (sports and card games), [gym and entertainment](gym-and-entertainment.md) and the [casino](casino.md).

## Three kinds of pastime

1. **A full game.** It has real rules, is played a turn at a time with a sentence a turn through the numbered menu, and is as full as euchre or poker. It's only made a full game when its rules are **traditional and free** (folk games and sports with no owner) and **proven fun for generations**. We write the code ourselves, under GPL-3.0, from the rules. We never copy another game's code, art, name or look ([decision 0004](../decisions/0004-free-and-open-content.md)).
2. **A short play.** It takes a sentence or two. There's one choice (careful or bold, aim left or right, who to go with), and the outcome comes from the stats that fit, a hidden skill that grows, and the seed. It takes a few minutes of game time. Most fairground stalls and arcade machines are this.
3. **A place to be.** Being there does something: mood, meeting people, being seen, overhearing, a memory. Rides, a walk on the pier and listening to the band are this.

**For everyone:**
- Townsfolk do all three by the same rules, by nature, money and the time they have ([NPC parity](end-goal.md)).
- Each place has its regulars, rivals and high scores, so it has a social life even when the player isn't there.
- Everything costs what the setting charges ([money](money.md)).
- Everything is played with Up/Down + Enter and a screen reader. A full game reads its state aloud in plain sentences ("Your ball rolls to the left of the jack, two feet short.").

## Playing any game as a roll (owner, 14 December 2026)

"For accessibility, all mini games can be played as a roll, so the player's character just plays, and a roll from coordination or intellect or whatever determines what happens in the mini game. Some players might want to do this for a speed run of Slop Town."

- **Every full game and short play has a "Let my character play" choice:**
  - offered at the start, and at any turn of a game already going;
  - chess, poker, skittles, bingo and the arcade pack's real-time games all have it.
- **How the outcome is settled:**
  - one roll, or a short run of rolls, from the stats that fit the game and the character's hidden skill for it, with the seed;
  - the game's own stats:
    - chess and draughts: intellect;
    - cards: intellect and charm;
    - skittles, darts and billiards: coordination and strength;
    - the arcade: coordination;
    - bingo: luck, with attention;
  - it uses the same rules townsfolk already play by, so a character plays exactly as a townsperson of the same stats would;
  - a game of chance still uses its odds and the lucky item.
- **Told in a sentence or two:** "You play steadily and take the game in thirty moves, your bishop doing most of the work." The moves aren't shown one by one unless asked.
- **Time:**
  - the game still takes its time in the town (a frame of skittles takes its minutes);
  - the player isn't asked anything along the way, so it's quick to play through. That's what a speed run wants.
- **Practice still counts.** A rolled game grows the skill as a played one does, so nobody is punished for choosing it, and nobody gets more for it.
- **No game window when the character plays.** It's the character playing, not the person, so the window doesn't open. The game is told in the story's words, as anything else the character does is, and the screen stays as it was. Switching to "let my character play" in the middle of a game closes the window.
- **Easy to reach in game:**
  - the choice is on the game's own menu, first or second line, with every game;
  - the setting is one line on the main menu's settings, not buried;
  - a short command works anywhere, `autoplay on` / `autoplay off`, and says which way it's now set.
- **It's a setting as well as a choice:** `play games: by hand / let my character play / ask each time`, set at a new game ([new-game menu](roadmap.md), G1) and changeable any time. On hard, the setting is allowed too. It's about how to play, not how hard the game is.

## Every game in the arcade, and every arcade game a command (owner rule, 26 December 2026)

Built in roadmap step 20 (owner, 27 December 2026).

"We should keep adding to the arcade every game we get just like the jobs arcade. This will give the player the option to live in the homeless shelters, eat free food and play the arcade and not walk in the town much if they want. Add in the docs any game added to the arcade business it needs to be in the commands and vice versa."

- **Every game goes in the arcade.** Each game the game gets, now and later (the job games, card and table games, sports played in the game window, the open-source arcade games, a pack's games), also has a machine or table at the arcade place in town, playable by the same rules as anywhere else.
- **The arcade and the commands match, both ways.** A game at the arcade can also be started by its typed command, with its easy-mode note. A game with a command has its place at the arcade. A test checks that the two lists match, so a new game can't join one and miss the other.
- **A whole way to live.** A player, or a townsperson by nature, can sleep at the council's shelter, eat the free kitchen's meals and spend the day at the arcade, hardly walking the town at all. That's a real way to play, and nothing nudges them out of it.

## The arcade in the base game, and music in the game window (owner, 14 December 2026)

"For the arcade games in the Slop Town game window, let's use any game that is open source, and have this in the base, foundational game. The music the arcade plays when the game window is open will come from a seed: it should play a MIDI file of a classical work that is open source."

This replaces the arcade pack below. The real-time arcade is in the base game.
- **Any open-source game, played in the game window.**
  - The arcade's machines run real games whose code is under a licence that fits the game's: GPL-3.0, or GPL-compatible permissive licences ([decision 0004](../decisions/0004-free-and-open-content.md)).
  - Their art and sounds must be open too, or replaced with our own.
  - Each is checked and credited before it goes in. The docs name them by kind (a snake game, a falling-blocks game), not by any other game's name.
  - Our own games in free genres count too.
- **Played two ways:**
  - by hand in the game window;
  - or with "let my character play", which settles it by a roll and opens no window. This also keeps the arcade playable with two buttons and a screen reader.
  
  Each machine keeps its high-score table, and townsfolk play by roll.
- **The machines in the seed mix** (owner, 14 December 2026: "a bunch, but nothing crazy, simple games").
  - **We write each one ourselves**, as a simple game in a genre nobody owns. A genre and its rules are free; a particular game's name, art, sounds, levels and look aren't. So each has its own look, fitting Slop Town, and a seeded name from a list, never another game's name.
  - Each arcade has a seeded handful (four to six) of these, fitting its era.
  - **The list:**

    | Machine | How it plays | Eras | By hand with a screen reader |
    | --- | --- | --- | --- |
    | Garden worm | A worm grows as it eats, and mustn't bite its own tail or the wall. | fifties on | Yes: turns are called out, and it can run a step per key press. |
    | Drifting rocks | A little craft turns and fires in a field of drifting rocks that break into smaller ones; the edges wrap round. Drawn as filled rocks and our own craft, not outlines. | present day, colony | No: autoplay. |
    | Brick wall | A bat keeps a ball in play to knock out a wall of bricks. | fifties on | No: autoplay. |
    | Table tennis for two | Bat and ball against a townsperson at the machine, or against the machine. | fifties on | No: autoplay. |
    | Gentle landing | Bring a lander down slowly on a flat spot before the fuel runs out. | fifties on, colony | Yes: height, speed and fuel are read out each step, and it waits for a key. |
    | Duck crossing | Get a duck across a busy lane and a river of logs to the pond. | present day, garden town | Yes, one step at a time. |
    | Bop the moles | Moles pop up; bop them before they duck. | all | Yes: each mole squeaks from its own side. |
    | Copy the tune | Lights and notes play in a growing order; play them back. | all | Yes: it's played by ear. |
    | Bagatelle | Pins, cups and a sprung ball, the old parlour game the pinball table grew from. Traditional, nobody's. | twenties on | Yes: where the ball lands is told. |
    | Racing horses | Wind-up tin horses race. Roll balls into holes to move yours on. | twenties, fifties | Yes: the race is called like a commentator. |
    | The crane | Steer a claw over the prizes and drop it. | fifties on | Yes: what's under the claw is told. |
    | Fortune machine | A coin, and a seeded card with a vague fortune. Not a game, but every arcade has one. | twenties on | Yes. |
    | The long corridors | A first-person walk through a seeded maze: keys, doors, treasures and the way out (below). | fifties on, colony | Yes: played by ear, each step told. |

  - **A first-person machine** (owner, 14 December 2026: "it'd be cool to have a first-person mini game").
    - **Why not a famous one:** the best-known first-person game of the early nineties had its engine's code released under the GPL, but its levels, art, sounds and music were never freed. Free replacement data made by others exists, but shipping it would be a look-alike of one particular game, which the rules above leave out. So it's our own.
    - **Now the Underslop itself** (owner, 27 December 2026): the machine is the whole Underslop, slops and magic included, in the base game for everyone, with no safe rooms or barracks. See [the arcade's Underslop](arcade-underslop.md), which wins wherever the older notes below differ.
    - **In the base game, "The long corridors":**
      - a first-person walk through a seeded maze of rooms, with a seeded look fitting the era: brick cellars, a ship's decks, the colony's corridors. **Drawn as a coloured hidden-line wireframe, full screen in the browser** (owner, 24 December 2026, by the question tool: "fps is all in the browers it needs to be full screen … this is diffrent game play"), in the local web page the town viewer already uses, not the terminal's game window; the shaded-walls ray-cast look first planned here is dropped. The terminal keeps the by-ear version below. How the first-person play works is in [mods](mods.md#beyond-the-walls-two-monster-packs-owner-21-december-2026);
      - **a new maze every play** (owner, 14 December 2026): each go builds its maze from the town's seed and how many times that machine has been played, so it's different every time. The same town replayed or turned back in time gets the same mazes in the same order, so it stays fair and repeatable. Size, twistiness, keys and dead ends grow with the player's high score on that machine;
      - **full screen** (owner, 21 December 2026): the first-person view can take up the whole window, with the terminal a switch away; the deep road pack's tunnels use this same simple drawing. **The browser's own address bar and tabs go too** (owner, 26 December 2026), so it's the whole screen, not only the page, **with a nice easy way to quit always there**: the way out stays in sight on the screen and says the game is saved, and Esc, which the browser itself uses to leave full screen, pauses the game rather than dropping the player back unprotected;
      - **jump and duck, cover and height** (owner, 21 December 2026): the player can jump and duck to avoid being hit, and the map has bunkers to shelter behind, pillars, inclines and perches to climb to, so it's interesting to move through. This needs floors and ledges at different heights, so the drawing shows heights (still simple shaded walls, with steps, slopes and ledges, our own code); monsters' shots can pass over someone ducking or under someone jumping;
      - **the drawing** (owner, 21 December 2026): coloured hidden-line wireframe over real 3D geometry, only the visible edges drawn, no textures, lighting or shadows; CPU-drawn in Go for low-end computers, with a frame-rate setting that never changes the fixed-step play (movement, combat, collisions, seeded outcomes, multiplayer sync), and shared with the deep road pack's tunnels ([mods](mods.md), "How it's drawn").
      - **not just tight corridors** (owner, 21 December 2026): the maze mixes corridors with bigger rooms, halls with pillars to duck behind, open crossings and the odd wide chamber, so first-person play has room to move, hide and round on things; the same holds for the tunnels of the deep road pack ([mods](mods.md#beyond-the-walls-two-monster-packs-owner-21-december-2026)); With the magical mod's shooter, even the maze's hallways are wide, with cover and different floors, and there's height for flyers ([mods](mods.md), "Room to fight everywhere", owner, 22 December 2026).
      - you find keys, open doors, collect a seeded few treasures, and reach the way out before the lamp runs low;
      - something wanders the corridors (a caretaker, a lost dog, a maintenance robot), and being caught sends you back a room. There's no shooting in the base game; with the magical mod the maze gains a shooting game with spells, not guns ([the magic shooter](mods.md#the-magic-shooter-owner-21-december-2026), owner 21 December 2026).
      - **By ear:** your footsteps echo differently near walls; a bell rings from the way out, louder as you near it; doors creak from their own side. Each step's view is also told in a line ("A corridor ahead; a door on the left"), so it can be played with two buttons and a screen reader.
      - **By roll:** "let my character play" settles it by perception and coordination.
      - **Up to four players** (owner, 14 December 2026: "it would be awesome if there could be multiplayer in the first-person arcade game, maybe up to 4 players"): two to four people in the same seeded maze at once, each with their own view, working together to the way out. Townsfolk can take the empty places, by the same rules as everyone else, so one player can still fill a game. Players at the same machine in one game come first; players from other games wait for multiplayer ([roadmap](roadmap.md)). The owner chose co-op (15 December 2026): whoever is at the machine, player or townsperson, works together. The machine still keeps a high-score table by each player's tag.
    - **In a pack, a first-person shooter of our own:** the same engine and maze with something to fight, for the combat or arcade packs, with our own monsters and art, never anyone else's. This is for the owner to decide, as it's the violence the base arcade leaves out. **The owner's answer (15 December 2026):** yes, as a pack. Its art is as basic as it can be, simple shapes, and it must run without a graphics card ("or it's a bust"). It's a normal pack anyone can add, not an adults-only one: simple shapes and cartoon fights, no gore. The co-op maze stays in the base arcade (owner, 15 December 2026).
  - **High scores, and talk around them** (owner, 14 December 2026: "the arcades should record players' and NPCs' high scores in all mini games; there should be player-to-player and NPC-to-NPC talk in and around it").
    - **Every machine and every short play keeps a table** of its best scores: the worm, the corridors, the crane, the coconut shy and the rest.
      - Who set each one, the player or a townsperson, is kept by name with the day.
      - A score played by roll ("let my character play") counts the same as one played by hand.
      - The table is something anyone at the machine can read, so it's seen, not hidden.
      - It's saved with the town, and a seeded few are already set at a new game by townsfolk who play.
    - **Townsfolk play for real,** by their nature and skill, and their scores come from the same rules as the player's, so a keen regular climbs the table over weeks.
    - **Talk in and around the arcade,** by the town's usual rules for who hears what:
      - townsfolk talk to each other about it: a new top score, a rival, a machine that's "rigged", who was in last night;
      - they talk to the player the same way, and the player can talk to them: boast, congratulate, ask for a tip, challenge someone to beat a score;
      - being knocked off the top stings or spurs someone on, by their nature;
      - holding the top spot is a little standing among the regulars;
      - word gets about as hearsay, so someone who's never been in may have heard of the town's best;
      - a big score can make the paper ([town news](town-news.md)).
    - **Players on a server** (after single player) see the same tables, and talk to each other at the machines as they would anywhere, each seeing only their own character's view.
  - **Two-player machines in multiplayer** (owner, 14 December 2026): table tennis for two, and brick wall taken in turns or side by side, can be played by two players at the same machine on a server, as well as against a townsperson. It follows the multiplayer plan's rule that each player sees only their own character's view; the machine's screen is something both can see (multiplayer comes after single player, on the owner's own server).
  - **Left out on purpose:**
    - falling-block puzzles and maze-chase games, whose best-known versions are guarded by their owners closely enough that even a look-alike is a risk;
    - anything violent beyond bopping moles;
    - anything not simple.
  - Each machine has autoplay, a seeded high-score table and its own seeded name, so "the worm machine at the arcade" can be called something different in every town.
  - Open-source games by others can join the list only if code and art are GPL-compatible and they're as simple as these ([decision 0004](../decisions/0004-free-and-open-content.md)).
- **Music while the window is open:**
  - a seeded pick of a classical work, played as MIDI;
  - the works themselves are long out of copyright, but a MIDI file is a new recording of one and has its own licence, so the files must be CC0, public domain, or openly licensed (CC BY or CC BY-SA, credited), or made by us from public-domain scores;
  - the pick is seeded per machine and per visit, so the same machine has its own few favourites;
  - it stops when the window closes;
  - it plays through the game's sound settings ([sound](sound.md)): `music off`, a volume, and quiet enough not to talk over a screen reader;
  - with sound off, nothing plays and nothing is lost.
- **The same music for the other games' windows:** cards and chess can have their own seeded calmer pieces. This is set in the same list of works, tagged by mood.



A real-time game in the terminal, one where you bat a ball or steer, can't be played with two buttons and a screen reader. That breaks the game's own rule. So:
- **In the base game, arcade machines are short plays:**
  - you put in a coin and choose how to play (steady or daring);
  - your score comes from a hidden arcade skill, dexterity, and the seed;
  - every machine keeps a **high-score table with initials**, and townsfolk play too.
  
  The fun is the table: "Mei Lopez has had the top score on the space machine for a week." Beating a rival's score, or being beaten, is noticed and talked about.
- **An optional arcade pack** can add real-time mini-games in the terminal, each written by us in a genre nobody owns:
  - a snake that grows as it eats;
  - a bat-and-ball tennis game;
  - knocking down a wall of bricks;
  - landing a craft gently;
  - a maze chase.
  
  Mechanics aren't owned; names, art and looks are, so ours look and are named like nothing else. Each has the "let my character play" choice (below), so nobody is ever stuck. Old terminal games under permissive licences exist too. Any we'd bundle is checked under decision 0004 first.
- **Era names:**
  - the twenties: a penny arcade of wind-up machines (a fortune teller, a strength tester, the "what the butler saw" kind of peep show, made decent);
  - the fifties: amusement machines and a pinball-style table;
  - present day: video games;
  - the colony: sim pods;
  - after the floods: a salvaged machine hall.

## Every game, task and job touches the whole person (owner, 14 December 2026)

"This mini game stuff should affect the outgoing and introverted-ness and mood and other stats. All games and tasks and jobs should be integrated with everything else."

No pastime, task or job is a side room. Each one goes through the same shared systems as everything else ([mods work together](mods.md)), for the player and townsfolk alike, and none shows a number:

- **Social energy (introverted and outgoing):** the existing emotional endurance ([emotional endurance](../../internal/simulation/emotional_endurance.go)) counts games like company:
  - a solo game (the worm machine, patience, a jigsaw, the maze) recharges an introverted person and slowly drains an outgoing one;
  - a busy arcade, a card table or a match drains the introverted and lifts the outgoing;
  - two-player games and spectators sit in between.
  - **Strengths at both ends:** the introverted focus longer alone; the outgoing play better with a crowd watching.
- **Mood:** winning, a new high score, a good hand or a fun evening lifts it; a losing streak, a bad beat or being knocked off the top lowers it.
  - How much, and how long it lasts, is seeded per person and leaned by their nature, as every feeling is.
  - A sore loser and a good sport are both real.
- **Tiredness and hunger:** long sessions tire, and so do physical games and jobs ([food and sleep](food-and-sleep.md)). Someone worn out plays and works worse. Food, the toilet and breaks follow [one shared rule](body-needs.md).
- **Stats and skills:** what a game uses, it trains, slowly and with a ceiling, like any practice:
  - quick machines train coordination;
  - puzzles, cards and chess train intellect;
  - spotting games and the maze train perception;
  - strength games (the hammer, the tug of war) train strength;
  - games in company train charm a little.
  
  Each game also keeps its own hidden skill. The same goes for jobs: a worker's hands get stronger and a clerk's mind sharper.
- **Relationships:** playing together counts as time together; friendly rivalry can warm or sour a pair, by nature; helping someone win, or beating them graciously, builds trust.
- **Money and standing:** stakes, prizes, wages and tips go through the same money; the top of a high-score table or employee of the week is a little standing ([workplaces](workplaces-and-economy.md)).
- **Memory and talk:** a great game, a terrible shift or a famous score goes in the notebook as something seen or done, is told and overheard, and can make the paper ([town news](town-news.md)).
- **Time and place:** everything takes game time at a place, so someone at the arcade isn't at work, and a missed shift because of a long session has its own consequences.

**How it's built:** each pastime, task and job, when added, declares in data what it touches (social energy, mood, tiredness, which stat, which skill, money) and by how much as seeded ranges, and the shared rules apply it. Nothing hard-codes its own effects, so a pack's new game or job joins in the same way.

**Test, for every pastime and job:**
- an introverted and an outgoing townsperson playing the same game in company come out with opposite social energy;
- a win lifts mood and a loss lowers it;
- the stat it trains moves with practice;
- the same holds for the player.

## The places

### Skittle alley (full game)
- **Rules:** nine pins stand in a diamond, and each player throws three balls a turn. Knock down all nine and they stand again. The highest score over a set number of turns wins.
- **Choices each throw:** line (left, centre or right of the front pin) and weight (gentle, firm or hard).
- **Outcome:** skill and strength. Too hard can miss wide; gentle and true can take the lot.
- **Where:** at the pub or a hall. A pub team plays another pub on a set weekday ([town calendar](town-calendar.md)).
- **Townsfolk:** have favourite lines, and boast or sulk by nature.

### Bowls on the green (full game)
- **Rules:** a jack is rolled, and each side rolls woods that curve to one side. The woods nearest the jack score.
- **Choices:** which side to draw, and weight. Late in an end, you can aim to knock an opponent's wood away.
- **Who plays:** older townsfolk most, by seed. It's a place for quiet talk and gossip.

### Billiards, snooker and pool (full game)
- **Rules:** the traditional rules, simplified to positions a sentence can say ("the red near the top-left pocket, the black on its spot").
- **Choices each shot:** which ball, which pocket, soft or firm, and whether to play safe.
- **Outcome:** skill, intellect for safety play, and how hard the angle is.
- **Where:** a billiard hall in the twenties and fifties, a pool table in the present-day pub, a zero-g variant in the colony. That's the colony's own rule: the balls drift. We write it ourselves; it doesn't copy anything.

### Bingo (full game, one that anyone can win)
- **Rules:** the caller draws numbers from 1 to 90. Each player has a card of fifteen numbers. A line, two lines, then a full house.
- **The caller's calls:** old rhyming nicknames for numbers, written fresh as our own lines, and seeded per caller.
- **The skill:** listening. You have to claim, so you must say "House!" when your card is full. Miss it, or claim wrongly, and the hall laughs.
  - On easy, the game reminds you.
  - On hard, the numbers go by and you have to keep up. Your card is read on request.
- **Where:** the bingo hall or the village hall, one evening a week. Townsfolk come by habit and sit in the same seats.

**Owner, 20 December 2026, by the question tool:**
- **Dominoes:** double-six, two players, draw when you cannot play, first to empty the hand wins; a blocked game goes to the fewest pips left.
- **Bingo money:** a small seeded stake for a card, and prizes from the pot for a line, two lines and a full house, keeping the same reserve poker uses so nobody spends what they need.
- **Where bingo is held, until the named halls exist:** the pub if the town has one; otherwise the street table, which every town already has. A village often has no pub.

### Dominoes, draughts and chess (full games)
- **The rules are centuries old.** Draughts comes first, being simplest, then chess.
- **Moves are offered as a numbered list,** so two buttons are enough:
  - "1 Move the piece on c3 to d4";
  - "2 Take on e5".
- **Townsfolk play with seeded strength.** A chess club meets weekly, and the club champion can be challenged.
- **The board is told, not drawn,** for the screen reader: "board" reads the position row by row on request.
- **Dominoes, as the owner chose on 20 December 2026:** double-six, two players, draw when you cannot play, first to empty the hand wins; a blocked game goes to the fewest pips left. Each hand stays private.

### Dance hall (short play, with a caller's dance as a full game)
- **Asking someone to dance:**
  - they say yes or no, by affection, nature and how they feel;
  - dancing together counts as time together, so a courtship can start here ([inner life](inner-life.md));
  - stepping on toes is a seeded, comic line.
- **Built (27 December 2026), at the village hall** (hall_dance.go): one evening a week, never bingo's, `dance with NAME`. Yes or no, a good dance or a stumble, by both people; one asking each an evening; townsfolk come and ask each other. The caller's dance is still to come.
- **Dances by era:** waltz, foxtrot, swing, rock and roll, disco, and the colony's own.
- **A caller's dance** (barn dance, ceilidh-style) is the one full game:
  - the caller calls a figure, and you choose the right move from three;
  - get it wrong and the set goes into a tangle, which everyone laughs at, kindly;
  - it's a listening game, so it works with a screen reader.

### The fairground (comes for a week, on seeded dates)
- **Rides (a place to be):**
  - the carousel, the big wheel (you can see across the town from the top: an observation), the waltzer, the ghost train;
  - each person's stomach for rides is seeded, so some feel sick;
  - who you ride with matters.
- **Stalls (short plays):**
  - **Coconut shy:** aim and throw, by strength and skill.
  - **Ring toss** and **hook-a-duck:** mostly luck. These are games of chance, so a lucky item works here ([casino](casino.md)).
  - **Test your strength:** strength, with townsfolk watching.
  - **Shooting gallery with corks:** skill.
- **Prizes** are toys and trinkets, kept as belongings. Winning one for someone is a gift.
- **The fortune teller:** a seeded, vague fortune. It never tells the truth about the mystery, though people may think it did.
- **The fair's people** are newcomers for the week, with names, natures and their own small stories. They leave when the fair moves on, which is the town's one way in and out ([why nobody leaves](procedural-towns.md)), and they can return next year.

### Boating lake (short plays)
- **Hiring a rowing boat:** an hour on the water with someone. Time together, a quiet place to talk where nobody overhears, ducks.
- **A race to the island:** strength and endurance.
- **The island:** dragonflies and pond creatures for [bug collecting](bug-collecting.md).
- **The colony and flood-town versions:** a reservoir with pedal boats; a flooded square with salvaged punts.

### The pier
- **A walk to the end (a place to be):** sea air lifts mood, and there are gulls, which may steal your chips.
- **Penny slots (short play):** odds as at the casino, the house at 52%, the lucky item allowed.
- **The telescope (a place to be, with a use):** a coin lets you look along the shore. You can see who is walking on the beach far away, an observation that can matter to the mystery.
- **The end-of-pier show:** see [gym and entertainment](gym-and-entertainment.md).
- **Fishing off the end:** in the hunting and fishing pack only.

### Bandstand (a place to be; the band is a hobby)
- **On Sunday afternoons the band plays:** mood rises, people sit together, and children run about.
- **Joining the band** takes an instrument and skill, by practice. The band's music is public-domain marches and tunes ([arts pack](mods.md), MIDI in [sound](sound.md)).

### Swimming baths (short plays)
- **Lengths:** endurance grows.
- **A race:** strength, endurance and skill.
- **Diving:** bold or careful.
- **Era:** open-air lidos in the twenties and fifties, an indoor pool now, a recycling-water pool in the colony.
- **Built (27 December 2026), indoors** (swimming.go, swimming_baths.sql): a big town has baths with an attendant, free to go in, called what the era calls them. `swim` for lengths, which practise swimming and grow the same fitness walking does; `dive`, which goes well or badly; `race NAME`, two lengths, once a day with each person, and they can say no. About a quarter of townsfolk are swimmers: they make a day's outing of it now and then, swim, dive and race each other. Still to come: open-air lidos, which need the seasons; water outside; and hot tubs, saunas and spas.
- **All water is base game** (owner, 22 December 2026, by the question tool: "swimming should be in the base game"). Wherever the town has water: swimming baths and lidos, wild swimming in the sea, a lake or a river where the town's seeded setting has one, paddling, boating and rowing, surfing where it fits the coast, and hot tubs, saunas and spas fitting the era. Cold water and weather follow the [calendar](town-calendar.md)'s words. The fishing pack and the harsh weather pack use the same rivers, lakes and coast through shared places, never directly. Townsfolk swim and soak by the same rules as the player, by their nature and the seed. Not designed in detail or built.

### Observatory (short play, at night)
- **On a clear night** ([town calendar](town-calendar.md) weather words), look for something.
- **What can be seen** is real constellations and planets, named from open sky data (CC0 or public domain, under decision 0004), by season.
- **Finding a rare sight** (a comet, a meteor shower) is remembered and talked about. Star-gazing is a hobby with its own collection, like bugs.
- **Built (27 December 2026)** (night_sky.go, observatory.sql): a big town has one, open from five till ten in the evening and free, in every setting but the colony, whose sky isn't ours. `stargaze` on a clear evening once it's dark, `stargaze with NAME`, and `stars` for what you've seen. There are 26 things to find, by season, the rare ones rare. Knowing the sky is a skill. Some townsfolk are star-gazers and come by themselves. A rare sight is talked about in town, as are races and dives at the baths and who danced with whom (outing_news.go): whoever saw it may tell somebody who wasn't there. Still to come: the collection window's own page.

### Art gallery (a place to be; showing is a hobby)
- **The pictures:**
  - public-domain paintings described in words (arts pack);
  - townsfolk's own work, by their painting skill;
  - and the player's own pictures, if they add them.
- **Opening night:** people dress up, praise or criticise, and say whether the painter is in the room.

### Evening classes (short plays that teach)
- **Built (27 December 2026)** (hall_class.go): one evening a week, never bingo's or the dance's, from seven till half past eight, and free. `join the class`. Each week it's another of the town's hobbies. It starts a beginner off, brings on anyone who has the hobby faster than practice does, and puts people in pairs. Townsfolk come by their nature. The notice by the hall's door says when it is and what it is. Still to come: woodwork, a language, cooking and first aid, which need skills of their own first.
- **At the village hall or college,** on a set weekday: woodwork, a language, cooking, first aid, dancing.
- **Each class** teaches a skill faster than practising alone ([mentors](mentors.md)), and the classmates become familiar faces.

### Ice-cream parlour (a place to be)
- **Seasonal:** busy in summer and shut in winter.
- **Flavours** are seeded per person, and buying someone their favourite is a gift that fits.
- **Built (27 December 2026)** (ice_cream.go, ice_cream.sql): a big town has one, open from spring to autumn, and all year where it's always hot. Five flavours. Townsfolk go for one now and then, much more often on a fine summer's day, and have the one they like best if there's any left. Give somebody their favourite and they warm to you, once a day. Nobody's favourite is told: you find out by watching or by trying.

## Order

1. Bingo, draughts and dominoes. They need no new place, since the pub and village hall will do, and they're full games with simple rules.
2. Skittles and bowls. Each is a full game and a team night.
3. The arcade and its high-score tables, as short plays.
4. The fairground week: rides, stalls, its own people.
5. Dance hall, boating lake, pier, swimming baths.
6. Billiards, chess, the observatory, the gallery, evening classes.
7. The arcade's real-time open-source games and the game window's music, once the window and sound are in.

Each is one branch with its own tests. The rules are tested like the card games: scoring, turns and saving mid-game. Townsfolk play without the player. Each has a printout played live.

## The game window (owner, 14 December 2026)

"We might need a mini game window in the UI, because we have chess and card games and all of this … we can probably use free art. The window shouldn't take up space on the screen when a mini game isn't being played. There should be an animation when it comes on the screen, and the screen reformats to fit it."

- **One window for every full game and short play:** cards, chess, draughts, dominoes, bingo cards, the skittle diamond, the bowls green, the billiard table, the arcade machines and their high-score tables.
- **Only when the person plays.** A game the character plays by roll opens no window ("Playing any game as a roll").
- **Hidden when no game is on,** taking no space. When a game starts, it slides in with a short animation, and the rest of the screen (story, map, who's who) reflows to make room. When the game ends it slides away and the screen takes its room back.
- **In the terminal:**
  - the window is a pane drawn with box characters, sized to the terminal;
  - the opening animation is a few frames of the frame growing to size;
  - the board is drawn in text: card faces as short words and suit symbols, chess and draughts boards in letters with row and column labels.
- **In the graphical client** ([decision 0003](../decisions/0003-own-graphical-client.md)): the same window with free art:
  - card faces, chess and draughts pieces, and dominoes from CC0 or public-domain sets;
  - CC BY sets with credit;
  - all checked under [decision 0004](../decisions/0004-free-and-open-content.md).
- **Accessible:**
  - the window never replaces the words: every move is still a sentence in the story and a numbered choice;
  - when the window opens, a screen reader hears one line ("The card table opens.");
  - the animation can be turned off (`animations off`), and is off by default when the terminal says motion should be reduced;
  - Up/Down + Enter work the same with it open or closed.
- **Drawn to be pressed, on the page** (owner, 27 December 2026: "there needs to be some visuals to help"; built the same day, `internal/view/web/games.js`). A press is the same command the terminal takes, found in the terminal's own menu.
  - **Chess and draughts** are a board: press a piece and the squares it can go to light up. The last move is marked. Every legal move can be pressed or typed, not only the five on the menu's page (`Contest.boardMove`).
  - **Cards, dominoes and bingo:** the cards and tiles that can be played have a gold edge and are played by pressing them; a tile that fits both ends asks which. Called numbers are marked on the bingo card.
  - **The jobs' games** have pieces (`JobBoard`, `internal/simulation/job_board.go`): a rack of pigeonholes, a street map with the way walked so far, a gauge with the right part marked, pictures of the places to look. Each says in a sentence or two how it's played. On easy, the gauge's buttons say where each would leave it.
  - A job's game used to stop the page drawing at all, since it has no seats; it doesn't now.
  - Checked in headless Chrome: all nine job games played to the end by pressing the drawings, in a real town; chess, draughts, euchre, dominoes and bingo drawn, and a chess move and a card sent, from boards made up for the check.
  - **Sports** are drawn on their own ground, grass, boards, clay or paving, with the players, the ball, the net or the goals where the game has them; darts and archery have a proper board and target. Every sport's board was drawn on one sheet and looked at.
- **The simulation stays out of it.** The game's state is already an observation (hands, board, scores) that the character can see. The window only draws that observation, as the map draws the street (`cmd/sloptown` and the client, not `internal/simulation`).

## Talking while you play (owner, 15 December 2026)

"A tick is a tick." The town keeps going while anyone plays, and anyone can speak to a player at a game, as anywhere else. Their words show in the terminal, under the game window.

- **Real-time games (the arcade and other reaction games): no pause.** The game window keeps running while the terminal does. In a real arcade, someone comes up and talks to you. If you're good, you can answer and keep playing; or you stop for a second to answer, and the game goes on without you, so you might lose a life. The owner: "real-time reaction-based games are different, but that makes this fun."
- **Card games and other turn-based games: no pause needed either.** As at a real table, you hold your cards until your turn. Talk before, during or after a turn doesn't matter, because each player's move is settled before the next player's. The table only waits on the person whose turn it is (and, on hard or on a server, on that turn's timer).
- **Townsfolk at the arcade** play the version without a window: the roll on their stats ("Playing any game as a roll"). They take the same time at the machine, and can be spoken to the same way. Whether they answer or keep playing is up to their nature and how the game is going.
- **A fight at the machine** (owner, 15 December 2026): if someone starts a fight with a person mid-game, the game is most likely ruined. Whether the attacker ends up in jail doesn't change that ([law and combat](law-and-combat.md)). Only someone far better at the game, with fighting and other stats well above the attacker's, might fend them off and keep their game going. In a real-time game, the person playing by hand has to deal with both at once. For anyone playing by roll, the fight weighs on the game's roll. The rules are the same for players and townsfolk, and a ruined game is remembered and can be talked about like any other.
- **Machines are shared.** One person uses a machine at a time, or one group at a multiplayer machine. Anyone who wants a turn has to wait, or ask whether it's being used ("Are you on this one?"). The person using it can say yes, nearly done, or go ahead, by their nature. This gives the arcade queues, small courtesies and the odd quarrel.
- **The same rule for shops:** two people after the same thing, one last loaf or one jacket on the rail, have to share, ask, or be first to it. Player or townsperson, the rules are the same.
- **Real-time games and town time (settled, owner, 24 December 2026, by the question tool):** in single player the town moves a minute when a command is entered, but a real-time game runs on the real clock. So while the window is open, ticks come from the clock: one real minute of play is one town minute, so three minutes at a machine is three minutes in town for everyone there, ticked through as normal. On a server the server's own pace applies.
- **When (owner, 24 December 2026):** the arcade stays at roadmap step 24; step 12 is finished first.

## Built: the game window and letting the character play, for the card games (14 December 2026)

**The game window:**
- **The simulation** (`game_board.go`) gives a client the card game the character is seated at, as they see it: the seats, whose turn it is, who folded, their own hand, the cards face up, a bridge dummy once shown, the pot, trumps and the score.
  - Nobody else's hand is included, and someone watching gets no board.
  - `TestGameBoardShowsOnlyWhatTheCharacterSees` checks this.
- **In the terminal** (`cmd/sloptown/game_window.go`):
  - sitting down to poker, euchre or bridge prints "The poker table opens.", then a framed board after each turn that changes it: seats with ▸ for whose turn, "Your hand: A♠ 10♦", the cards on the table, the pot;
  - "The game window closes." is printed when the game ends;
  - in a real terminal it draws in a line at a time, and `animations off` (or `SLOPTOWN_ANIMATIONS=off`) stops that;
  - `TestGameWindowText` checks the frame.
- **In the web view:**
  - a card-table panel slides in and the map and actions columns shrink to make room; it slides away when the game ends;
  - cards are drawn as cards, with labels a screen reader reads ("ace of spades"), and the page announces the window opening and closing;
  - with reduced motion asked for, there's no animation.

**Letting the character play** (`autoplay.go`):
- Every card game's numbered lines end with "Let my character play." It's last, so the numbers players know don't move, and it's on the arrow-key menu for poker.
- Choosing it plays the rest of the hand with the character's turns chosen by the townsfolk's own rules (intellect, cards skill, the seed). It's told in a seeded line and how the hand ended.
- `autoplay on` has the character play every game, starting at the deal. `autoplay off` gives the cards back.
- No game window opens while the character plays, and one that's open closes.
- `TestLetMyCharacterPlay` checks that:
  - it's the last line and on the menu;
  - the hand plays out;
  - no money is made or lost, and the reserve is kept.

**A bug found on the way:** in every town, the player's next poker command after the deal failed with "invalid walking route". Being pulled up to a card table moved the player without counting the step. Coming up to the table is now a step walked, for poker, euchre and bridge (`toTable`, cards.go).

**Played live:** seed 42, large, easy. A hand of poker by hand, with the window opening, updating and closing. A hand by "Let my character play". A hand with `autoplay on`, which opened no window.

**Still to do:**
- the window for later games (skittles);
- the arcade machines;
- the music.

**Checked (14 December 2026):** the full suite passed, with an unchanged smoke hash. The euchre printout was read and recorded again: "Let my character play." ends every menu, and the window opens with the first hand, draws the board each turn and closes after the last line.

## Built: dominoes and the weekly bingo evening (20 December 2026)

Dominoes and bingo are in `internal/simulation/dominoes.go` and `bingo.go`. The words are in `internal/storage/lexicon/table_games.sql`. Draughts and chess already had numbered moves; they now open the same game window as the card games, in the terminal and on the page.

**Dominoes:** double-six, two players, draw when you cannot play, first to empty the hand wins; a blocked game goes to the fewest pips left. Moves are a numbered list. Each hand stays private. The board is read out in words. "Let my character play" finishes the game. Townsfolk sit down by the same rules.

**Bingo:** one evening a week, 19:00 to 21:00, numbers 1 to 90, a card of fifteen, a line, two lines, then a full house. You must claim. A missed or wrong claim gets a laugh. Easy adds "You can claim now."; hard does not. Calls are our own rhymes, one of two lists per caller, and the rhyme matches the number. A small seeded stake fills the pot; prizes come from the pot, keeping the poker reserve. Townsfolk come by habit. Until a hall exists, bingo is at the pub if the town has one, otherwise at the street table. Seed 42 village has no pub, so bingo is at the street table. Seed 42 large has a pub, so bingo is there.

**Played live:**
- Village seed 42, easy, terminal and page: bingo at the street table, with matching rhymes, a wrong claim laughed at, townsfolk missing and claiming, and the window opening and closing. Dominoes with Ivan Okafor: numbered moves, private hand, board in words, "Let my character play", window closed. A save was kept.
- Large seed 42, easy, terminal and page: bingo at the pub on day 4. Rhymes matched (16 sweet sixteen, 38 candles on the cake, 45 halfway to ninety, 54 sweep the floor). Wrong house claim laughed. Walking out of the pub closed the window and dropped the seat; sitting again bought a new card. Townsfolk claimed a line, two lines and a full house. Dominoes at the Crumpet Street table on a surprise-me large town (no pub there): terminal and page, one move by hand, then "Let my character play". Chess and draughts windows opened on that large town with Sven Delacroix.
- Easy remind did not appear in those evenings: on seed 42 the townsfolk claimed each prize before the player's card was ready. `TestBingoEasyRemind` covers the remind.

**Left alone:**
- Village seed 42, 11 days, player waiting: dominoes on days 1, 3, 4, 7, 9 and 10; bingo on day 4 (`bingo_played` 84) and day 11 (`bingo_played` 86). Clara Morales claimed a line on day 4; Ivan Okafor claimed two lines and a full house. On day 11 Ivan claimed a line, Marcus Morales claimed two lines and a full house.
- Large seed 42, 8 days, player waiting: dominoes every day (196 to 295 plays). Bingo on day 4 (`bingo_played` 111): Dev Lindqvist claimed a line, Saffron Johansson two lines, Clara Reyes a full house.

**Checked:** build, vet, and `go test -short` for `internal/simulation`, `internal/storage`, `internal/view` and `cmd/sloptown`. `TestLookingChangesNothing` passed. `python3 rebuild.py --check` matched. `TestTurnsWrittenTogetherAreTheSameSave` failed once with "invalid canonical workplace snapshot", then passed twice. The printouts were not recorded. No real screen reader was tried.

**Fixed as it was merged (20 December 2026):**
- Saves from before dominoes and bingo still open.
- Bingo money is worked out from what each person has at that minute. Before, a player's full-house prize was lost, and the next number undid any pay or spending since the last one. The last to leave takes the pot.
- Off easy, the numbered list no longer shows that a card is ready. The list is also made from the game after the move, so a prize just claimed isn't offered again.
- A late claim is laughed at once, not at every number.
- A game of dominoes ends when someone walks off, is due at work, or has sat over it for an hour or two. Until then its players stay at the table and aren't asked to another game. People walking together aren't drawn into either game.
- Someone who has died can't be the caller.

**Checked:** 20 December 2026, on `8f263b05`: `go vet` and the short tests for view, cmd, storage and bootstrap passed. Simulation passed but for `TestSavesFromBeforeTheCleanUpDontLoad`, which took any save one version back as too old; corrected, and passed by itself.

**Still open:**
- ~~A toilet or meal prompt repeats on each short bingo wait, and "carry on" is not a command.~~ Done 20 December 2026. A need is mentioned once in a game, or while looking after a pet, a garden or a catch, until it's seen to. `carry on` goes back to the task it broke into, and is in the menu under "Wait longer".
- ~~Chess and draughts lack "Let my character play".~~ Done the same day, with every other sport.
- ~~Bingo's notice check uses the target `12`.~~ Each person now has their own, from 10 to 14, less the hidden bingo skill. Prize shares are a sixth of the pot for a line, a third for two lines, and the rest for a full house.

## The collection viewer (owner, 22 December 2026)

"When do we build the mini game-asset viewer for cards and chess and art pics, and if there are open-source bug pics or bird pics, as long as they're open source, in the bug jar, and when you get it you can view the asset in the viewer. This mini window will be different from the FPS arcade and the Underslop."

Answers by the question tool:

- **In roadmap step 9**, with the map, the UI step: a small window of its own, separate from the game window (card games, chess), the first-person arcade and the Underslop.
- **What it shows:** the base game's own things you have: a bug in your jar once you've caught it, cards, a chess set, paintings. Packs add their pictures when they're built: birds you've seen (the birdwatching pack), the arts pack's pictures. Like every view, only what the character has or has seen.
- **Pictures:** free, open licences only, from the fixed list in [release and tools](release-and-tools.md) (CC0, public domain, CC BY 4.0, CC BY-SA 4.0 and the rest). Old public-domain natural history drawings first, for no credit needed and one look; a CC0 or CC BY photo only where no drawing exists, with its credit shown in the viewer. Each picture's licence is checked and recorded when it's added.

**One window for the games and your things (owner, 24 December 2026, by the question tool):** "the window will be used for the mini games like chess and cards this window is important". So the viewer is the game window's second view, not a window of its own: one small window that slides in beside the map, with "The game" and "Your things" as tabs when a game is on, and a game starting comes to the front. It's still apart from the first-person arcade and the Underslop.

**Built, 24 December 2026:**

- **What a character has** (`collection.go`, `Town.Collection`): a bug in hand or in the jar, the bugs kept for good at home, and the keepsakes carried or kept at home, by what they are: books, papers, jewellery, hats, clothes, candles, clocks, pens, music, cards, toys, sewing things and flowers. Food, the bug net and the jar aren't shown. A bug is named as its finder says it ("glossy seven-spot ladybird"); a species from a pack's data keeps its own name and has no picture yet. It's part of the scene, so it works for townsfolk as for the player. Test: `TestTheCollectionIsWhatYouHave`.
- **The page:** a "Your things" button under "What's near me", or the I key, opens the window. A list of your things on the left, each by its map picture, and the chosen one drawn large with where it is ("In your bug jar", "Kept at home, for good", "Carried"); a bug with an old drawing is shown by the drawing, with its credit beneath. With nothing to show, the window says what will show there. Close, the I key again, or the tabs move between the views.
- **The old drawings** (`internal/view/assets/drawings/`): 22 of the base game's 43 bugs have an old public-domain drawing, found on Wikimedia Commons and cropped to the figure: from John Curtis's *British Entomology*, Albin, Donovan, Morris, Blackwall's and Koch's spiders, Calwer's beetle book and others, 1720 to 1900. A picture was used only when its figure is surely the species: a drawing of that one species, or a plate filed under it alone. Plates mixing species were left out, as were newer pictures whose artist's dates couldn't be found. Checking each record caught two that looked right but weren't: Curtis's earwig is the northern earwig, and Koch's woodlouse plate mixes kinds. Each picture's credit, licence and Commons page are in `drawings.json`, the credit shows beneath it in the viewer, and the page's Credits name every source. The other 21 bugs (among them the two-spot ladybird, the common earwig, both woodlice, the ant, the froghopper, the crickets and grasshopper, and several moths) show their map picture until a drawing is found. Test: `TestEveryDrawingIsFreeAndCredited` (each is public domain, credited, from a Commons page, of a catalog bug, and its file is there). Commons limits how fast pictures can be fetched, so the pictures were cropped from 480-pixel copies where the larger ones were refused; they show well at the viewer's size.
- Checked live: a stag beetle in the jar, a brimstone and a winter moth kept for good, a book carried and cards at home, shown with their drawing and credit, or by their map picture.
- Short tests passed for `internal/simulation`, `internal/view` and `cmd/sloptown` with the viewer; `internal/view` again with the drawings.
- **Not yet:** a chess set and paintings aren't things anyone has yet (painting is a hobby with nothing made), so they show only through the game in the same window; they join the list when they become things.
