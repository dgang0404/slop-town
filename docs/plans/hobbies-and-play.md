# Hobbies and play

The owner recorded these notes on 11 December 2026. This plan follows [food and sleep](food-and-sleep.md).

## Why

The owner: a player can be the porter, say who they saw and how they felt, and there is no substance. Hobbies would give the base game something to do, and break up play with small games told in text.

## The notes

- **Hobbies.** Townsfolk have hobbies, and can have more than one. Examples: yo-yo, playing music, dancing, whittling, painting.
- **Getting good at one.** Someone who specialises in a hobby gets the chance to compete or perform in it.
- **Sports.** Some sport as a text mini-game. How football, American football, baseball or tennis would work in text is still an open question. **Answered (owner, 24 December 2026, by the question tool): like the card games.** Each sport is turn-based in the game window, on a drawn pitch, court or diamond; each turn the player picks a play (pass, shoot, serve wide, swing or hold), settled by checks on the players' stats against the other side. Townsfolk play by the roll, and "let my character play" works. One shared engine, with each sport as data.
  - **Built, 27 December 2026, the drawings** (`sport_board.go`): every sport for one or two is drawn in the game window from where the game stands, with the score: the dartboard, skittles, marbles, hopscotch, the rope, tag, hide-and-seek (never where the hider is), the track, the target, the hockey goal, the rounders posts and the rugby pitch. `TestEverySportHasItsWindow`.
  - **Built, the shared engine** (`court_sports.go`): one side picks a play, the other picks how to meet it, and both are checks on their own stats and practice; reading the play right helps a good deal. A new sport of this kind is a row in `courtSports` and its words. The first three are played on the sports field: a tie-break at tennis, a game of badminton, and one against one at a basketball hoop. `TestCourtSports`.
  - **Built, 27 December 2026:** volleyball, squash and a netball shooting match, as rows on the shared engine.
  - **Built, 27 December 2026, baseball** (`baseball.go`): one against one, two innings each, with strikes, balls, outs and runners on the bases. The pitcher picks a pitch and the batter a swing, neither knowing the other's, the townsfolk included. Two people alike win as often as each other, and no one choice kept to all game is a sure thing. `TestBaseball`, `TestNoSurePlayInBaseball`.
  - **Built, 27 December 2026, American football** (`gridiron.go`): one against one, with four downs to make every ten yards, runs, short and long throws, kicks at goal, and a defender guessing which. `TestAmericanFootball`.
  - **Built, 27 December 2026, team football and cricket in the window** (`team_board.go`): the two sides, who has the ball or the bat, and the score. `TestTeamMatchesHaveTheirWindow`.
  - **Not built:** courts as places of their own.
- **Card games.** A few card games that the player, NPCs and townsfolk can play together.
- **In the base game.** This belongs in the foundation, not a mod, so every town has it.

## Rules it keeps

The rules of the [master design](../design/Slop_Town_Master_Design_Revised_v7.docx) and AGENTS.md apply:
- the same rules for the player and the townsfolk;
- hobbies and skill vary by person, drawn from the seed and their nature;
- the rules live in `internal/simulation`;
- they work for people given from outside as well as seeded ones.

## Steps

1. Give each person in a sized town one to three hobbies and a starting skill in each. Type `hobbies` to recall your own interests. Keep the skill levels in the save.
2. Practise where you are. When someone has spare time, they may work on one of their interests. The player can choose the same activity. Nearby people may see dancing or hear music. Draw the length of practice and the amount learned from seeded ranges.
3. Let people share a hobby. Someone who saw you practise can ask about it or invite you to join in. Either person can turn down an invitation or miss the meeting.
4. Let a specialist perform or compete when an opportunity comes along. What witnesses notice depends on the performance and what they can perceive. Draw preparation time and the size of the occasion from seeded ranges.
5. Try a small card game at a table. Players and townsfolk take turns under the same rules. A hand stays private until its owner plays or shows a card.
6. Try a short sporting contest in text. Choose the first sport after trying a few exchanges in play.

## Sports, a proposal

The notes above already name football, American football, baseball and tennis, and leave how any of them would work in words still open. Football, as a kickabout, is step 8. The other three are still only this proposal.

One sport at a time. A contest is a few exchanges told in sentences, such as a kick, a pitch or a serve, not a diagram and not a running scoreboard. People who are free and know each other can start one in a place the town already has: a park, a yard, or a quiet stretch of street. The player can be asked to join, or can stand and watch. What they hear depends on how near they are. A contest lasts a seeded while, a few exchanges or a whole short match, and then people go back to their day. The same choices apply to everyone. Skill stays hidden. Talk during it is ordinary friendly talk, so time together can warm a friendship the way a game of cards does. Football was the first one tried, because it needs only a ball and an open space. American football, baseball and tennis stay open. Draw the length of a contest from a seeded range.

## Step 1 — remembering your hobbies

### What was built

The five starting interests are yo-yo, music, dancing, whittling and painting. A person's nature leans the draw. For example, someone outgoing is more likely to take up dancing, and someone careful is more likely to take up whittling. The seed can outweigh either lean. Each person gets one to three distinct interests. Each interest starts with a private skill from 1 to 10, drawn using the seed and that trait.

`internal/simulation/hobbies.go` takes a seed, a stable person ID and the supplied person. It needs no street, workplace or role. Generation uses it for every actor in a sized town after their nature is set. Each hobby and skill stays on the saved entity. Loading checks the count, the kinds, uniqueness and skill bounds. Someone with no hobbies still loads: a save from before this step, or a person given from outside without them (changed at the merge, 12 December 2026).

In terminal play, type `hobbies` to recall your own interests without spending a turn. The terminal reads the acting character's scene. The seed-42 player says “You enjoy painting.” and “You enjoy playing music.” Practice starts in step 2.

### Tests

The hobby tests play a village turn, compare every actor's saved interests and skills after restore, and check each character's own scene. Invalid, too many and repeated hobbies fail to load; none loads. Across 64 seeds, an independently supplied person draws all three possible hobby counts. Changing their nature while holding the seed and identity fixed changes both preferences and starting skill.

### Printouts

Replayed and read the seed-42 base-game printout. All 864 lines matched. The new command shows interests only when requested.

### Checks

The focused simulation tests passed. The first full run found one comparison that expected the unsized clerk and sized clerk to have identical hobbies. The comparison now checks the intended difference and still compares the other fields. The final `go test -timeout=45m ./...` passed. The simulation package took 24 minutes 20 seconds. Both smoke runs printed `seed=42 sha256=60261db115f851c52ad8e47ec6c6b787992eab8518bf7656591bd22b923e96b5`.

### Merge notes

The five new `pattern` IDs are `hobby-yo-yo`, `hobby-music`, `hobby-dancing`, `hobby-whittling` and `hobby-painting`. Their complete insert is at the end of `internal/storage/lexicon/action_wording.sql`. Comparing the SQLite dumps with the branch base found exactly these five added rows. The only phrase registration is beside `seekPhraseIDs`. Outing selection has no hobby hook.

Merged into main on 12 December 2026. The five rows were added again to main's `words.sqlite3` beside the story-pull rows, and the phrase registration and load check sit beside the story pull's. The hobby tests, the pull tests and the town test passed, the smoke check printed the expected hash on both runs, and every printout replays exactly.

## Step 2 — practising where you are

Type `hobbies` to recall your interests, or `actions` to see what you can practise. The seed-42 player can type `practise painting` or `practise music`. You stay where you are. Practice lasts 8 to 25 minutes, drawn from the seed. Like other long actions, it can be interrupted.

Townsfolk and the street cast get one chance each evening, at a seeded minute between 6 and 8. Someone who is awake at home, free of work and other business, may take up one of their interests. Curiosity leans the chance. They use the same action as the player.

At most one hobby session an hour counts, even when someone switches interests. The seed decides whether that session sticks (three chances in four). A level takes the usual number of sessions, at least two. Skill stops at ten. Sessions and the time of practice are saved with each interest. Both start at zero when missing. The player sees no skill numbers.

Music carries within earshot. A listener remembers hearing music without being told who played it. The other four hobbies leave a memory only with someone who saw the person practise. The journal can say “I heard music” or “I saw … practising painting.” Invitations belong to step 3.

### Checks

The village tests cover the player's choices, a nearby witness, the journal wording, private skill, the hourly limit across interests, and a saved town restored during practice. Across 32 evenings a more curious resident chose practice more often; both took some evenings off. Across 160 hours, the length and learning varied and skill stopped at ten. Played painting and music in the terminal and reopened the SQLite game. Both first-person entries survived.

Replayed all 16 printouts from their original scripts. Four changed. The ordinary day, base game and magic action lists gained the player's own hobbies. In seed 28's overhearing story, Leila looks away during her alibi. Practice adds events to the evening, changing the event number used for that draw. The book now remembers the glance in chapter two. The kettle is still found and Leila is still taken to the station. Recorded these four again; all 16 transcript blocks match the runs byte for byte.

Vet passed. The full suite reached its 45-minute limit in the 300-seed mystery test on the first complete attempt. Retried `go test -timeout=45m ./...` with `GOMAXPROCS=2 GOGC=350`. Every package passed. The simulation took 37 minutes 55 seconds.

Both smoke runs printed `seed=42 sha256=60261db115f851c52ad8e47ec6c6b787992eab8518bf7656591bd22b923e96b5`.

### Merge notes

Most of the rule is in `internal/simulation/hobby_practice.go`. The two additions in `outings.go` offer practice after the ordinary townsfolk and street-cast turns. There are no edits to `world.go` or `coordinator.go`. The SQLite dump adds 13 rows to `pattern` and one to `command_hint`, all in the final inserts of `internal/storage/lexicon/action_wording.sql`. The database was edited in place. Its other rows match the branch base.

## Step 5 — euchre at a table

### What was built

People can play euchre at a table the town already has. The player stands at the workplace's second table, with three people free nearby, and offers a game. Each person says yes or no from how warm and outgoing they are. Townsfolk do not start a game on their own yet.

Four players, two partnerships, the 24 cards from nine to ace, trump from the turned card and then by naming, the bowers, going alone, five tricks, and points to 10. If everyone passes both rounds, the dealer has to name a suit, so the hand is played. The same choices for the player and for everyone else. A careful person orders up only with more trump. A curious person goes alone more often. A higher intellect, or a higher hidden cards skill, makes a better card more likely. Shuffles and deals come from the seed.

The cards skill is not a sixth hobby. Adding one would change which interests people are dealt, and the evening practice code is left as it is. The skill stays hidden. A finished game sets it to one, then it grows the way other skills do.

A hand stays hidden until its owner plays a card or the card is turned up. The player sees their own hand, the turned card, and the cards on the table. A developer view can list every hand.

Between plays, anyone at the table may say a short line. Everyone can say the plain ones. Intellect of 7 or more can mention a suit someone has shown out of, or that the other side has played a lot of trump. Charm of 7 or more can say “Lucky again.” after their own side has taken a trick, or draw a quiet player in. Coordination of 7 or more deals with a quick riffle. The line the player chooses, or one remark from the table, is an ordinary conversation with a friendly intent, so talk at the table counts the way other friendly talk does.

The seats, the turns, the private hands and the talk are in `internal/simulation/cards.go`. Euchre's own rules are in `internal/simulation/euchre.go`. Bridge can be a later file on the same table: it would deal its own deck, bid, and score, and keep these seats, hands, turns and talk.

### Checks

A full hand stays legal, including following suit and the left bower. Scoring covers a march, a made bid, going alone, and a euchre. The same hand gives two people the same choices. Talk lines open from intellect, charm and coordination, and only from cards that have actually been seen. A game in progress saves and restores, and a repeated card does not load. The player's lines never name a hidden card. One game, played through, finishes and leaves a cards skill.

Vet passed. `go test -timeout=45m ./...` passed with `GOMAXPROCS=2 GOGC=350`. The simulation package took 26 minutes 7 seconds. Both smoke runs printed `seed=42 sha256=60261db115f851c52ad8e47ec6c6b787992eab8518bf7656591bd22b923e96b5`.

Replayed all 16 printouts that have a `go run` command. Each transcript matched. `village-ordinary-play.md` has no such command. A new one, [town-42-euchre.md](../printouts/town-42-euchre.md), is one full game with talk, written after playing. Oskar and Lina Rossi play the clerk and the guest. The other side wins, 6 to 10.

The new `pattern` rows are `euchre-offer`, `euchre-yes`, `euchre-no`, `euchre-lead`, `euchre-trick`, `euchre-out`, `euchre-heavy`, `euchre-lucky`, `euchre-draw`, `euchre-riffle`, `euchre-pass`, `euchre-order`, `euchre-alone`, `euchre-name`, `euchre-nothing`, `euchre-play`, `euchre-discard`, `fail-euchre` and `euchre-command-note`. The command note is also a `command_hint` for `euchre`. They were inserted into `words.sqlite3` in place. `cmd/sloptown/play.go` gained the help sentence, the `euchre` command, and the action name. `world.go` gained the hidden cards skill, the saved table, and the two checks that load them.

## Step 3 — sharing a hobby

Someone who saw another person practise can ask about it: “I saw you practising painting.” The answer is that they like it, with no skill number. Music only heard, with nobody in view, is not something you can ask about. If the witness shares that interest, they can also invite them to join in a little later, in the same place. The time is drawn from the seed, 20 to 89 minutes on.

Either person can turn an invitation down. Warm, outgoing people agree more often. Townsfolk who agree sometimes find something else to do, and careful people miss less often. The player misses by not being there. If both are there, the session counts for each of them, under the same hourly limit as practising alone. If the player is there and the other person is not, they waited. If the player is not there, they are not told. An invitation left unanswered through the day lapses.

The same rules hold for anyone. An empty share still loads: a save from before this step, or a person given from outside. A bad kind does not.

In play, the lines sit at the end of the menu, so they don't renumber the others. When someone asks the player, or invites them, the player hears it and can say yes or no.

### Checks

The village tests cover asking after a sighting, not asking again the same day, an invitation a warm neighbour accepts, a meeting kept and one missed, and a meeting the player was not at, which they are not told about. Across 40 days a prickly introvert joined less often than a warm outgoing person, and both sometimes declined. Across 40 meetings a careless person missed more often than a careful one. The player always meant to come. A more curious witness spoke about a hobby they had seen more often, and not every day.

Replayed all 16 printouts from their original scripts. None changed.

Both smoke runs printed `seed=42 sha256=60261db115f851c52ad8e47ec6c6b787992eab8518bf7656591bd22b923e96b5`.

`go test -timeout=45m ./...` passed, with `GOMAXPROCS=2 GOGC=350`. The simulation package took about 28 minutes.

### Merge notes

The rule is in `internal/simulation/hobby_share.go`. `outings.go` calls it after the evening practice, and resolves a meeting at the start of the townsfolk turn. `world.go` stores the share on the person and checks it on load. `coordinator.go` adds the line the player hears. The SQLite dump adds 10 rows to `pattern`, in the insert before `hobby-command-note` in `internal/storage/lexicon/action_wording.sql`. The database was edited in place.

## Step 6 — townsfolk play cards

Townsfolk who are free at the same time, and who know each other, can sit down to euchre at a table the town already has. That is the workplace's second table, or a table in a home when they are visiting. Whoever starts asks the others. Each says yes or no the same way they would if the player had offered. Outgoing people and curious people start a game more often. An introvert, or someone set in their ways, starts one less often, and still sometimes. A careful person usually stops after one hand. An easygoing person usually plays on until someone reaches ten. Either can still choose the other. Then they go back to their day.

They use the same choices as the player. Someone watching hears a line when they sit down, one moment from the table, and who won. They never see a hand. If only three people will play, and the player is close and is known to them, the player is asked to make a fourth, and can say yes or no.

Talk at the table is ordinary friendly talk, so a friendship warms by the same rule as any other chat.

Bridge is the next card game. It can deal, bid and score in its own file, and keep these seats, hands, turns and talk.

### Checks

Townsfolk start a game and finish it, and someone can refuse. A watcher hears the short lines and not a hidden card. The player can be asked to take the fourth seat, and can decline. Four people who play together like each other more afterwards, by the ordinary rule for friendly talk. A game in progress, including an unanswered invitation, saves and restores. Outgoing and curious people try more often than an introvert who is set in their ways, and a careful person stops after one hand more often than an easygoing one. Both ends still sometimes do the other.

Vet passed. `go test -timeout=45m ./...` passed with `GOMAXPROCS=2 GOGC=350`. The simulation package took 26 minutes 26 seconds.

Both smoke runs printed `seed=42 sha256=60261db115f851c52ad8e47ec6c6b787992eab8518bf7656591bd22b923e96b5`.

Replayed all 17 printouts that have a `go run` command, from their original scripts. None changed, so none was written out again. `village-ordinary-play.md` has no such command.

The new `pattern` rows are `euchre-sit`, `euchre-fourth`, `euchre-alone-out`, `euchre-hand`, `euchre-win` and `euchre-says`. They were inserted into `words.sqlite3` in place. `outings.go` gained one call, `euchreTurn`, after small talk. The saved flags live on the euchre table, which already loads, and the invitation is checked with the rest of that table. No new field was added in `world.go`.

## Step 7 — bridge at the same table

Type `bridge` at a table where three people nearby are free. Each one says yes or no the same way they would for euchre. Three yeses sit you down. One game at a time: bridge is not offered during euchre, and euchre is not offered during bridge.

The deal, the auction and the score live in `internal/simulation/bridge.go`. Four seats, two partnerships, the 52-card deck. A call is pass, double, redouble, or a higher bid. Four passes deals again. Three passes after a bid settles the contract. The first of that side to name the strain plays it, and their partner is the dummy. The lead is the seat to the declarer's left. The dummy's cards are named after that first card, and not before. An opponent's hand is never named.

The sitting lasts until one side has 100 points from contracts it made. Until then nobody is vulnerable, as in a rubber. Overtricks and penalties are kept apart from those points. A finished game practises cards for everyone at the table, the same private skill as euchre. Cards stay a skill, not a hobby.

Someone careful opens on a stronger hand than someone easygoing. Curiosity opens a little more readily, and being set in one's ways a little less. A low intellect misses a sound bid more often than a high one, and a high intellect still misses sometimes. Play follows suit. The same hand offers two people the same cards.

Once the cards are being played, someone may say the same friendly line as at euchre, so a friendship can warm by the ordinary rule for chat. Townsfolk still start euchre on their own. They do not start bridge yet. The sports proposal above is not built.

### Checks

A legal auction names the declarer, and a trick has to follow suit. A doubled contract, a game at 100, and a doubled penalty score as a non-vulnerable rubber. The same hand offers the same plays. A careful person opens less readily than an easygoing one, and a low intellect misses more often than a high one; neither end is certain. The player's message does not name a hidden card, and it names the dummy only after the opening lead. A game can finish, and cards skill is then at least 1. A hand in the auction saves and restores, and a duplicate card does not load. Someone can refuse. Euchre and bridge do not run at once. A void is not treated as a balanced hand, and the bidder's partner is the one who can redouble.

Vet passed. `go test -timeout=45m ./...` passed with `GOMAXPROCS=2 GOGC=350`. The simulation package took 23 minutes 29 seconds. Both smoke runs printed `seed=42 sha256=60261db115f851c52ad8e47ec6c6b787992eab8518bf7656591bd22b923e96b5`.

Replayed all 17 printouts that have a `go run` command, from their original scripts. None changed, so none was written out again.

The new `pattern` rows are `bridge-offer`, `bridge-pass`, `bridge-double`, `bridge-redouble`, `bridge-bid`, `bridge-play`, `bridge-nothing`, `fail-bridge` and `bridge-command-note`, plus the `bridge` command hint. They were inserted into `words.sqlite3` in place. `world.go` stores the table and checks it on load. `outings.go` was not changed.

## Step 4 — a specialist performs

Someone whose skill in a hobby is 7 or more can be asked to perform it, or to compete with someone who shares it. The chance comes once, on a seeded minute between 3 and 5 in the afternoon. Curiosity makes it more likely and being set in one's ways makes it less likely, and both still sometimes do the other. The player is offered it for half an hour and can let it pass. Townsfolk take it or leave it on the minute. Type `perform` when the chance is there. The words do not give the skill.

Getting ready takes 10 to 55 minutes, drawn from the seed. A careful person tends toward the long end and an easygoing person toward the short one, and the two ranges overlap. The gathering is close by, a little further, or wide, again from the seed. An outgoing person leans toward the wide one and an introvert toward the close one, and either can still draw the other end. The performance itself lasts 8 to 20 minutes.

If someone else with that hobby is in the same place, it may be a contest. They can refuse. A careful person who agreed usually stays, and an easygoing one more often finds something else to do. The player means to come, and misses only by not being there. If the other person does not come, whoever waited is told, and nobody else sees a performance. There is no winner and no skill number.

A witness sees it only from close enough, and only if they can see the person. A wide gathering carries further than a close one. Music is also heard within earshot, and someone who only hears it is not told who played. The performance counts as practice for whoever was there, under the same hourly limit as practising alone.

The sports proposal above is not built.

### Checks

A careful person prepares longer and stays more often than an easygoing one, and neither end is certain. An outgoing person's gathering runs larger than an introvert's, and an introvert still draws both the close one and the wide one. A curious person takes the chance more often than someone set in their ways, and neither always nor never. Skill of 6 is not offered the chance. A performance in progress saves and restores, and a bad hobby does not load. Someone close enough sees the dancing, and someone further off does not. Music is heard nearby and not from far away. The player's line says what they are doing and not a skill. A cold person and a warm one both sometimes join a contest and sometimes refuse.

Vet passed. `go test -timeout=45m ./...` passed with `GOMAXPROCS=2 GOGC=350`. The simulation package took 18 minutes 10 seconds. Both smoke runs printed `seed=42 sha256=60261db115f851c52ad8e47ec6c6b787992eab8518bf7656591bd22b923e96b5`.

Replayed all 17 printouts that have a `go run` command, from their original scripts. Sixteen matched. [town-11-ordinary-day.md](../printouts/town-11-ordinary-day.md) gained one line while waiting until evening: “You see the guest dancing.” The day still reads, so that transcript was written out again from the same script.

The new `pattern` rows are `perform-ready`, `perform-did`, `perform-with`, `perform-missed`, `perform-ask`, `perform-yes`, `perform-no`, `perform-yes-reply`, `perform-no-reply`, `perform-saw`, `perform-saw-two`, `perform-see`, `perform-see-two`, `observed-show`, `observed-show-two`, `fail-perform`, `long-keep-preparing`, `long-finish-preparing`, `long-stop-preparing` and `perform-command-note`, plus the `perform` command hint. They were inserted into `words.sqlite3` in place. `world.go` stores the occasion, the day's chance, and the player's offer, and checks them on load. `outings.go` offers the chance after a hobby meeting, and starts a performance that has come due at the beginning of the minute.

## Step 8 — a game of football

A kickabout, not a league. A few people who know each other can start one at the end of the street or outside a business. Townsfolk start one on their own, in the evening or on a day off, when they are free and someone they know is there. The player types `football` to start or join, and `football no` to turn an invitation down. Anyone asked can say no. Someone who is not there misses it.

A game lasts 20 to 60 minutes and is three to six exchanges, drawn from the seed. Each exchange is one sentence: a pass, keeping the ball, a tackle, or a shot that goes in, is kept out, or goes wide. There is no diagram and no running score. The score is said once, at the end, or the game is called level. A careful person usually passes, or keeps the ball when there is nobody to pass to. An easygoing person usually shoots. Either can still do the other. How it goes depends on coordination, strength, a hidden football skill and the seed. The words never give a number. There is no separate agility on the character.

Someone close enough to see a player hears who did what. Further off, within earshot, there are only shouts and a ball, and no name. A finished game practises the football skill for everyone who played, and counts once that day as friendly talk, so they can warm to each other.

The same rules apply to the player and to townsfolk. A game in progress saves and restores. A bad phase, or the same person on both sides, does not load.

### Checks

A careful person shoots less often than an easygoing one, and neither end is certain. A low coordination completes fewer passes than a high one, and a low strength scores fewer shots, and neither end is certain. A curious person tries to get a game up more often than someone set in their ways, and the quieter one still sometimes does. A morning that is not a day off is not when townsfolk start one. An evening is, and so is a morning on a day off. A cold, careful, introverted person and a warm, easygoing, outgoing one both sometimes join and sometimes refuse, and the warm one joins more often. The length stays inside 20 to 60 minutes and three to six exchanges, and both ends of those ranges show up. Someone on the spot sees who played. Someone a little further off hears shouts and a ball, and not a name. Someone elsewhere hears nothing. A game runs to the end, the line does not say a skill, both players' football skill rises, and the two warm to each other for the day. The game saves and restores. A bad phase and a duplicated player do not load.

Played and read: [town-42-football.md](../printouts/town-42-football.md). Oskar walks south, waits, and kicks a ball about with Kenji Moreau. They tackle, one of them keeps the ball, both shoot wide, and the game ends level. No skill number. The last shot, the level result, and Kenji's forms practice share one line, because that minute's news is joined. It still reads.

Vet passed. `go test -timeout=45m ./...` passed with `GOMAXPROCS=2 GOGC=350`. The simulation package took 41 minutes 35 seconds. Both smoke runs printed `seed=42 sha256=60261db115f851c52ad8e47ec6c6b787992eab8518bf7656591bd22b923e96b5`.

Replayed every printout that has a `go run` command, from its original script. Seventeen matched, including the new kickabout. The same script matched at the merge, before football. [town-28-overhearing.md](../printouts/town-28-overhearing.md) then changed: a game the player does not see adds an event, and a slip is rolled on each event's place in the record, so Leila Kowalski's face slips again when she gives her alibi and the conscience-caught heading closes chapter 2. The commands are the same and the day still reads, so that transcript was written out again from the same script.

The new `pattern` rows are `football-start`, `football-ask`, `football-no`, `football-refused`, `football-join`, `football-without`, `football-pass`, `football-keep`, `football-tackle`, `football-shoot`, `football-goal`, `football-save`, `football-wide`, `football-end`, `football-level`, `football-hear`, `fail-football` and `football-command-note`, plus the `football` command hint. They were inserted into `words.sqlite3` in place. `world.go` stores the kickabout and the football skill and checks them on load. `outings.go` starts a townsfolk game after euchre, and resolves a due exchange at the start of the minute. Hobby trips, days off, small talk, performances and euchre stay in that chain.

## Step 9 — reading and study

The hope of becoming learned needs intellect at 9, and nothing in the game raised it except reading a book you already held. Now someone with free time can settle down to read: at home, inside a library or a bookshop the town has, or at the spot of a hobby trip. The player types `read` or `study`. Townsfolk do it on their own. A curious person sits down more often and for less time. Someone set in their ways sits down less often and stays longer. A person whose hope is to become learned sits down much more often.

A sitting lasts a seeded while. The minutes that count build a hidden tally, and every so often intellect takes one step. Later steps take longer. A careful reader adds a steady share every time. An easygoing one adds little, then a burst. The words never give a number. A sitting cut short still counts the minutes already spent. Someone close enough sees the reader, and at home it is by the window. The same sight rules and short repeat limit as practising apply. Someone who has been studying may mention a book in conversation; that line comes last, so it does not renumber the others.

The same rules apply to the player and to townsfolk. The tally and a sitting in progress save and restore. A negative tally, or a sitting with no busy reading, does not load.

### Checks

A careful hour stays modest. An easygoing hour sometimes bursts past that, and neither nature gains nothing. Across the street a curious person sits down more often than someone set in their ways. A hopeful sits down much more often still. A curious reader flits and someone set in their ways stays. Later steps of intellect take longer. A sitting begins without a step of intellect. Someone on the spot sees reading by the window, once, and a second sighting within the short span is not news. The journal says reading and not a number. Filling the tally raises intellect one step, and not two. The street is not a place to settle down. The save restores. A bad tally does not load.

Measured on seed 7 (`TownTown`) over three weeks: five people hoped to become learned, three of them reached intellect 9 or more, and the other two rose (5→7 and 7→8). Intellect moved for thirteen of eighteen people. Three casual readers newly reached the goal. A hopeful who keeps at it can arrive; a casual reader usually does not.

Vet passed. `go test -timeout=45m` passed with `GOMAXPROCS=2 GOGC=350` for each package. The simulation package took 28 minutes. Both smoke runs printed `seed=42 sha256=60261db115f851c52ad8e47ec6c6b787992eab8518bf7656591bd22b923e96b5`.

Replayed every printout that has a `go run` command, from its original script. Sixteen matched. [town-11-ordinary-day.md](../printouts/town-11-ordinary-day.md) gained one line in the bookshop: “You see Aisha Delacroix reading.” [town-28-overhearing.md](../printouts/town-28-overhearing.md) moved again: a sitting elsewhere changes the place of each event in the record, so Leila Kowalski's face no longer slips and the conscience-caught heading opens chapter 3. Both days still read, so those transcripts were written out again from the same scripts.

The new `pattern` rows are `reading-begin`, `reading-seen-home`, `reading-seen`, `journal-saw-reading`, `observed-reading`, `fail-read-where`, `fail-read-now`, `long-keep-reading`, `long-finish-reading`, `long-stop-reading`, `reading-mention`, `reading-mention-reply` and `reading-command-note`, plus the `study` command hint. They were inserted into `words.sqlite3` in place. `world.go` stores the tally and a sitting in progress and checks them on load. `outings.go` has one extra hook after a performance: `readingTurn`. A sitting cut short by arrest, death, or another command still counts.

## Step 10 — a hand of poker

A real hand at a table the town already has. Two to six people. A deck of fifty-two. Two cards each, kept hidden, then three shared cards, then one, then one. One stake, and only what someone can spare. Each adult in a sized town has a little set aside, from the seed. A stake is refused when it would leave them without enough for the day, so a hand cannot spend them out. The words never give that number. A later pack can lower the floor. This one does not.

The player types `poker` at a free table where someone else can spare a stake. The choices are check, bet what you can spare, call and fold. Each is a numbered line, and each is its own menu command (`poker check`, `poker bet`, `poker call`, `poker fold`), so Up, Down and Enter are enough. The cards are named in words: “Your cards: the king of hearts, the seven of clubs.” The shared cards are read out in full each time. A hand stays hidden until the showdown, and the showdown names the hand (“a pair of kings”), not the cards still hidden from a watcher. Someone within earshot who is not at the table hears “You hear a game of cards.”

Intellect and a hidden cards skill change how often someone bets, calls or folds. A high intellect still misses. A low one sometimes calls with nothing. From intellect 7, someone may remark on a pair that is actually on the table. From charm 7, someone may say “Lucky again.” at the end. That is the talk. Finishing a hand practises the cards skill, the same one euchre and bridge use.

Townsfolk can start a hand when the player is not at the table, so a game of euchre the player is waiting on is left alone. The same rules apply to the player and to everyone else. A hand in progress saves and restores. A bad hand, or a purse spent below the reserve, does not load.

**Poker stakes and money (owner’s decision, 13 December 2026).** Keep the hidden `Spare` amount until step 3 of the money plan (`docs/plans/money.md`). The agent working on money will then use each player’s own money for stakes and winnings. Everyone keeps a reserve they cannot bet in the base game. A pack may lower it.

In `internal/simulation/holdem.go`, replace the starting allowance in `giveSpare` and connect `canStake`, the table’s `Purse` and `installPoker` to the same balances used in shops. Check that saving and reopening a hand counts each stake once and that paying out the pot preserves the total. Ordinary narration uses words. Counting your own money gives the exact amount.

**Checks on 13 December 2026.** In a large seed 42 town on easy, the player walked south twice and used the Your time menu. The clerk and guest declined the first hand. The clerk joined the second. Using the arrows and Enter, Oskar checked, called and won with a straight. Separate hands covered bet, fold and answering by number. The terminal named only Oskar’s own cards and the public board. No purse balance or skill appeared. The shuffle now varies by turn, and a spectator needs sight of the speaker for the public account.

The focused tests cover hand rankings, the reserve, private cards, restoring the hand and seeded career leans including the worker exception. The original poker test could skip the table or create an invalid outgoing level. It now uses the seated guest and waits for a willing turn.

## Step 11 — cricket on the sports field

The sports field is the open ground at the far end of the street, the same place a kickabout already uses. It is not a new row of the map and not a new resident. `go to the field` walks there, one step at a time, and sits on the Going line. A kickabout at that end is named as the field: “On the sports field, Oskar Novak kicks a ball about with Kenji Moreau.” A kickabout outside a shop is unchanged.

Cricket is only played there. The player types `cricket` to start or join, and `cricket no` to turn an invitation down. When someone asks, the menu offers `cricket yes` and `cricket no`, so Up, Down and Enter are enough. A game is four to eight balls and lasts 20 to 60 minutes. Each ball is one sentence: a bowl, a block, a run, four, six, bowled, or a catch. The score is said once, at the end. There is no diagram.

A careful batter usually blocks. An easygoing one usually swings. Either can still do the other. Coordination helps keep the ball. Strength helps a boundary. A hidden cricket skill rises when a game finishes, and the game counts once that day as friendly talk. The words never give a skill. Someone close enough hears who bowled and who batted. Further off, within earshot, there is only “You hear a bat and a ball.”

Townsfolk start a game in the evening or on a day off, and only when they are already on the field, at about half the chance of a kickabout. Anyone asked can say no. Someone who is not there misses it. The same rules apply to the player and to townsfolk. A game in progress saves and restores. A bad phase, or the same person on both sides, does not load.

**Checks on 13 December 2026.** On the same seed and size, Go → go to the field now finishes the trip. Your time → cricket started a match with Clara Morales. Waiting through the menu gave five balls and a level finish, 0 each. A catch on the first ball used to end a two-person game. The two now swap roles after a wicket. A nearby player can no longer be signed up automatically. Tests cover both menu answers to an invitation, restoring play, batting choices and match length. I reviewed the spoken lines as terminal text. I did not run a screen reader.

Replayed all 18 scripts in `docs/printouts`. Recorded `town-11-ordinary-day`, `town-42-magic` and `town-42-base-game` again for the field command. The large base game also has different passers-by and a changed workplace scene after cricket. The other 15 matched. The README smoke hash stayed `60261db115f851c52ad8e47ec6c6b787992eab8518bf7656591bd22b923e96b5` twice.

The merged word list starts with main’s database. All 1,506 pattern IDs are present and SQLite’s quick check passed. Existing syntax errors in the older SQL rows prevent executing that file in one pass, so the missing patterns were imported individually.

`go vet ./...` passed. The full `GOTMPDIR=$HOME/.cache/slop-gotmp go test -p 1 -timeout=60m ./...` run had one failure. `TestTownsfolk` compared the clerk with a practice-world clerk without accounting for the sized town’s `Spare` field. Excluding that field from this comparison left every other field matching. After that test-only change, vet and all seven focused tests passed, including the comparison and both cricket invitation answers. The full suite was not repeated after the test correction.

## Every sport (owner request, 14 December 2026)

The owner: "card games are way more complicated than sport. We should have every sport that isn't trademarked and is open source in the game."

So the sports should be as full as the card games, and there should be many of them. A sport's name and rules are free to use; only leagues, teams, brands and branded variants are not. Nothing here names a league, team, brand or real player.

Candidates, grouped by the place each needs:
- **On the sports field:** football, cricket, rugby, rounders, hockey, athletics (running, jumping, throwing), archery.
- **On a court:** tennis, badminton, netball, basketball, volleyball, squash.
- **On a green or lawn:** bowls, croquet, quoits, horseshoes, golf on a short course.
- **Indoors, at the pub, the hall or home:** darts, billiards and snooker, skittles, table tennis, chess and draughts.
- **In the water or on the road:** swimming, rowing, cycling, and fishing in the [fishing and trapping pack](mods.md).
- **Children's games in the street:** tag, hopscotch, skipping, marbles, hide and seek.
- **Combat sports:** boxing, wrestling and fencing, under the [law and combat](law-and-combat.md) rules: a bout is agreed, never a fight.

Each one should:
- be played with real rules, a sentence a turn, through the numbered menu (Up/Down and Enter), and read sensibly by a screen reader;
- grow a hidden skill with practice, drawing on the stats that fit;
- follow the same rules for townsfolk, who play by nature and the seed, at the places and times the town has for it;
- fit the era (the gym and entertainment plan's era rule).

**Order.** The questions are which ones first, and whether courts, a green and a swimming pool join the town's places. Suggested: the ones that need no new place come first (darts and skittles at the pub, chess, children's street games, athletics and rugby on the field), then courts and a green, then water.

## Step 12 — friendly darts at the pub

Start on 301 and finish on exactly zero. Going past zero costs the visit of up to three throws. Coordination, perception and practice affect accuracy. Townsfolk choose their own games and targets. No money changes hands. The menu checks opening hours at the current time and includes destinations the character can see or remembers.

On large seed 8, Down and Enter took me to the pub on Hazelnut Street after 11. Priya Nguyen played. I won in four visits with a single two. Tests cover practice for both players, score variation, restoring the position and rejecting duplicate players and invalid scores. A town can currently have only one game of the same sport running at once.

Checks on 14 December 2026. `go vet ./...` and `go test -p 1 -timeout=80m ./...` passed. Both runs of `scripts/check-smoke.sh` gave `60261db115f851c52ad8e47ec6c6b787992eab8518bf7656591bd22b923e96b5`. The seed 42 base-game transcript matched all 860 lines. Menu checks used a pseudo-terminal, with the lines read as text.

## Step 13 — nine-pin skittles

At the pub, each player gets six hands of three balls. A cleared frame goes back up for the remaining balls. A hard roll trades accuracy for power. Strength, coordination and practice matter. Townsfolk choose by temperament and seed. As in darts, someone without a willing opponent can practise alone.

On large seed 8 I used both numbered rolls and beat Mateo Patel 47 to 31. Tests cover both game lengths, resuming between hands and impossible scores.

Checks on 14 December 2026. `go vet ./...` and `go test -p 1 -timeout=80m ./...` passed. Both runs of `scripts/check-smoke.sh` gave `60261db115f851c52ad8e47ec6c6b787992eab8518bf7656591bd22b923e96b5`. The seed 42 base-game transcript matched all 860 lines. Menu checks used a pseudo-terminal, with the lines read as text.

## Step 14 — chess at a table

The player has white. The first five legal moves favour captures, checks and central squares. More moves and first moves turn the pages. Position names the pieces and squares. Both sides use the same rules. The computer’s choice depends on intellect, practice and the seed. Draws by threefold repetition or fifty moves without a pawn move or capture are automatic. The move record is checked from the opening when loading.

On large seed 42 I went south twice, played the guest, read the position and turned the pages. The game ended in a draw after 74 turns. Tests counted 8,902 legal sequences through three half-moves and checked castling, en passant, promotion, mate and an invalid move. The first suite caught a helper staying at work for 55 extra minutes to play. Checking the shift roster fixed it. The initial changes to who passed the workplace disappeared and the full rerun passed.

Checks on 14 December 2026. `go vet ./...` and `go test -p 1 -timeout=80m ./...` passed. Both runs of `scripts/check-smoke.sh` gave `60261db115f851c52ad8e47ec6c6b787992eab8518bf7656591bd22b923e96b5`. The seed 42 base-game transcript matched all 860 lines. Menu checks used a pseudo-terminal, with the lines read as text.

## Step 15 — English draughts

Black starts. Captures are compulsory, each complete jump sequence is one numbered choice, and reaching the back row ends a jump and crowns the man. Kings can move either way. A blocked side loses. Repetition and forty moves each with no captures or advancing men are automatic draws. Intellect and practice influence the choice between legal moves.

On large seed 42 I played the guest, asked for the position, checked both pages and won on my 23rd move. The double jump from b4 through d6 to f8 crowned a man. Tests cover the opening, compulsory multiple jumps, crowning and rejecting a backwards move by a man.

Checks on 14 December 2026. `go vet ./...` and `go test -p 1 -timeout=80m ./...` passed. Both runs of `scripts/check-smoke.sh` gave `60261db115f851c52ad8e47ec6c6b787992eab8518bf7656591bd22b923e96b5`. The seed 42 base-game transcript matched all 860 lines. Menu checks used a pseudo-terminal, with the lines read as text.

## Step 16 — tag in the street

Nearby children start games in daylight by temperament and seed. A touch swaps the chaser and runner. The child still chasing at the whistle loses. Speed or a change of direction draws on strength or coordination, perception and practice. Watching requires sight of both children. The current player generator gives seed 42 an adult, so I tested both child roles with family data in the simulation. Down and Enter let the adult watch four turns through Fatima Rossi’s win. I recorded the changed workplace crowd and morning map. The first full run timed out during TestEverySeedIsSolvable. The same suite passed with GOMAXPROCS=4 and GOGC=220.

Checks on 14 December 2026 passed. Ran go vet ./..., go test -p 1 -timeout=80m ./... and scripts/check-smoke.sh. Both smoke runs matched 60261db115f851c52ad8e47ec6c6b787992eab8518bf7656591bd22b923e96b5. Replayed and recorded the seed 42 base game again. Menu checks used a pseudo-terminal and I read the output as text.

## Step 17 — hopscotch

Children take turns on a chalk course of eight to ten squares. A missed throw or a foot on the line costs a turn. Each child keeps their place. Perception, coordination and practice help with the throw and the return.

On 14 December 2026, TestHopscotch, vet and both smoke runs passed. On large seed 42 I watched 23 turns using Down and Enter. Kai Lindqvist fouled at square eight, then made it home to win. I replayed the base game and recorded changes to the workplace crowd and the evening recap. The full run was interrupted. The combined sports check below covers this step.

## Step 18 — skipping

Children compete over three turns each. A turn lasts thirty seconds or until the rope catches. Turning faster gives more chances to jump and makes a catch more likely. Only the best count matters.

On 14 December 2026, TestSkipping passed for both speeds, saving between turns, rejecting a bad score and practising together. Using Down and Enter in large town 42, I watched all six turns. Oluwaseun Abebe beat Maya Featherstone 59 to 43.

## Step 19 — marbles

Children flick a shooter at a ring of thirteen marbles. A harder shot is likelier to knock one out, but the shooter must stay inside for another shot. First to seven wins. Nobody keeps the other child’s marbles.

On 14 December 2026, TestMarbles passed for extra shots, scores, restoring play and the winning shot. I watched 37 turns through the arrow menu in large town 42. Mateo Farah took the seventh marble to beat Anya Rossi.

## Step 20 — hide and seek

The children swap roles after each count and race back to base. A child can hide near base or farther away. The seeker chooses where to look without seeing the hiding place. Both are back at base between turns.

On 14 December 2026, TestHideAndSeek passed for both roles, scoring, saving and the wording of the result. In large town 42 I watched Lucia Reyes reach base twice and spot Fatima Rossi once. On the fourth turn Fatima went out of sight and I heard no result.

## Step 21 — athletics

A hundred metres, the long jump and the shot put make up a short meeting. The faster time wins the race. The best legal distance in three attempts wins each field event. If nobody takes up the offer, a player or a townsperson can practise alone.

On 14 December 2026, TestAthletics passed for a pair and for solo practice, including mark and score checks on restore. In large town 42 the arrow menu gave me 17.40 seconds, a best jump of 3.38 metres and a best put of 5.88 metres. The last put was a foul. The solo result now repeats the best legal mark.

## Step 22 — touch rugby

Two people can play on the field. Each gets two attacks from thirty metres out. Choose a straight run or a sidestep, then defend the middle or the wing when possession changes. Grounding the ball scores one point. The sixth touch ends the attack.

On 14 December 2026, TestRugby passed for tries, turnovers, both roles, practice and restoring the touch count and distance. In large town 42 nobody took up the first offer. Ruth Reyes joined later and won 2 to 0 in 21 turns.

### Combined check for steps 17 to 22, 14 December 2026

The 13 focused sports tests and `go vet ./...` passed. The single final `go test -p 1 -timeout=90m ./...` run passed in 36 minutes 50 seconds, including 1,567.680 seconds for the simulation. Both runs of `scripts/check-smoke.sh` matched `60261db115f851c52ad8e47ec6c6b787992eab8518bf7656591bd22b923e96b5`. SQLite passed its quick check. Every phrase ID in the wording file was present, including the new sports phrases and their command hints.

I replayed and read `town-42-base-game.md`. The workplace crowd, late passers-by and bedtime account changed, so I recorded it again. A second run matched all 871 lines. The old script still tries to visit a café and talk to Mira Murphy in a town where that visit no longer works. Those replies already appear in the merged printout. I left the script and shops alone.

The terminal checks used Down and Enter in a pseudo-terminal. Seed 42 gives the player an adult, so I watched the children and tested the playable roles using a seeded family in the simulation. I read the lines as text without running a screen reader.

## Roadmap step 11, owner decision

Add rounders, field hockey and archery on the existing field. Courts, greens, pools and combat sports wait.

### Step 11 field games and simultaneous play

Rounders uses short alternating deliveries, catches and throws to second or fourth. Hockey is a shootout, with a choice of side for the shot or save. Archery has solo and paired ends. Each choice plays a turn, including letting the character play. Shared contests now keep separate games of the same sport, including through breaks and saves.

Seed 42, with terminal commands and saved games reopened in Chrome at 375 and 1300 pixels. The village declined both team games and I finished solo archery. In the large town I beat Mei Haddad at hockey 2–0 in the terminal. Using the page buttons I lost rounders to Ruth Reyes 2–0 and hockey to Thaddeus Zielinski 3–0. The saved events included two simultaneous hockey games, two archery sessions and three games of hopscotch. No real screen reader was tried.

Initially nobody finished any of the new games in three unattended days in town 42. After adding evening trips for free townsfolk the same 4,320 minutes produced six completed archery sessions, three rounders games and two shootouts.

Football and cricket now keep additional matches and advance each separately. An existing availability gap could count a footballer as free to play elsewhere. Membership now covers all matches. Tests covered independent team matches and finishing either one. I did not manually join a second football or cricket match. The existing join command still targets the first match.

The changed evening routine exposed an assumption in TestGriefSharedDrawsTogether. On seed 4 the pair clash and take two meals to warm by a step. The test now checks both halves for such a pair. The relationship rules are unchanged. Build, vet, focused tests including looking without changing anything, the catalog rebuild and check, and the short tests for simulation and lexicon passed. The final simulation run took 1,182 seconds. A repeat of the unattended run gave the same counts.

### Fixed as it was merged, 20 December 2026

- With several football or cricket matches on, joining picks the one beside you with room, sooner one with somebody you know. Saying yes to an invitation after starting another game no longer puts you in both.
- "Let my character play" is in every sport and board game, chess and draughts included.
- A save from before rounders, hockey and archery opens, and isn't offered them.
