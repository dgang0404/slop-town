# Talk printouts (owner, 23 December 2026)

Roadmap step 10: after the conversation and richer-words work, and before anything on step 11.

## What the owner asked for

Printouts of conversations alone, not whole games. Each is a short scene set up the way the tests set one up: who is there, where, what they know of each other, how they feel, then the talk played through. The owner reads them fast to check:
- **coherence**: every line follows from the one before and makes sense to any reader;
- **the loops**: follow-ups, come-backs, warnings and promises returning days later, and how real the flow feels;
- **tone**: plain, warm, sharp, teasing, tipsy and the rest, and how a line lands;
- **people stay themselves**: each townsperson shifts with mood and the moment but is still recognisably themselves across scenes.

It is far quicker than finding each kind of talk in play. And it has to happen before release (owner, 23 December 2026): players must not be the ones who find the talk is off. They would notice straight away, the game would lose its magic and feel broken.

## The scenes

Many kinds, several of each, across seeds, eras and natures: at work, intimacy and courtship, a date, sport and games, bugs and wildlife, small talk, greetings and depth, jokes, teases and in-jokes, drink, grief and condolence, a grudge and making up, a lie told and caught, a warning, a promise kept or broken, a missed meeting, a loan, secrets and confidences, free lines, group talk, and townsfolk talking only among themselves.

**The grown-up packs too** (owner, 23 December 2026): with the 18+ packs on, scenes for everything adult the game has: expletives in talk, the burlesque show, the night-time intimate scenes, and the rest of the grown-up packs' talk, read the same way for coherence, tone and people staying themselves. The same person turns up in several scenes, so the reader can tell whether they stay themselves.

## How

A developer command (in `cmd/sloptown` or `cmd/slopdev`) builds each scene on a full seeded town with the simulation's own rules, as the tests do, and writes the talk as the terminal would show it, with a heading saying who, where and what the scene sets up. Each scene can be printed with its marked copy (slot values and catalog lines, as in the [marked printouts](full-town-cleanup.md)) for checking a line's source. Nothing here is recorded as a fixed printout; they are made fresh to read.

## Read, fix, print again (owner, 23 December 2026)

Step 10 doesn't end with the first read. It runs as a loop: the owner reads the printouts and notes what's off; those notes go back up to the words and talk work (word lists, templates, the talk rules) to be fixed; then the printouts are made again and read again. Round and round until the talk feels right. The owner expects the first read to find things off. Step 11 starts only when the owner says the talk reads right.

## Built: the printouts, first piece (24 December 2026)

- **`sloptown talk`** (`cmd/sloptown/talk_printouts.go`): `-seed N` picks the town, `-scene NAME` one scene (all of them if left out), `-out DIR` writes each to `SEED-NAME.txt` (the screen if left out). A scene is a town made as a new game is, played turn by turn to the scene's hour (no time is skipped), then staged, then played through the terminal's own loop with the commands echoed, so it reads exactly as play does. The player's part is a script of steps: open the talk, then "say ACT" picks that act from the menu on screen and says its first line (or a set one), and anything else is typed as it stands ("wait", "listen", "bye"). A scene that can't be set up in a town says so in its file, and the rest go on. About seven seconds a scene.
- **Staging** (`simulation.StageTalk`, `talk_stage.go`): picks a townsperson who is awake and out of their home where the scene asks (a kind of place, or "work" for a coworker on shift; someone at their own work where the player has none), puts the player beside them, and sets how the two feel both ways: liking, trust, being drawn to each other, a row yesterday, and the townsperson's mood. A pair puts two townsfolk side by side with the player by. Only the printouts call it; play never does.
- **Sixteen scenes:** two strangers on the street; old friends; someone who doesn't like you; a coworker on shift; the day after a row; two people drawn to each other; a friend on a low day; two townsfolk talking with the player standing by; an evening at the pub; looking for bugs on the field; a lie told; a warning; a promise made; a secret shared; teasing a good friend; a disagreement. Still to add, from the list above: intimacy and dates, sport and games, grief, a lie caught, a promise kept or broken days later, a missed meeting, a loan, free lines, group talk, and the grown-up packs' scenes. Those need more than feelings set: a death, a promise made days before, a pack turned on. They come in the next pieces.
- **Round 1, for the owner's read:** the sixteen scenes in towns of seeds 42, 7 and 101, in `outputs/talk-printouts/round-1/` beside the project, with a README. Kept out of the repository, as above.
- **Noticed on a first skim** (for the owner's read to confirm or not, nothing changed yet): after a row, the Apologize act offers only "You've nothing to apologize for.", as if the other had apologized, while "I'm sorry." is under Chat; a friend on a low day (mood −3) answers "Well, hello." with a smiling emoji; a stranger the player barely likes answers a hello with "Oh, it's you. Really good to see you."; "How are you bearing up?" can get "doesn't answer straight away" and then nothing; the two townsfolk staged together don't talk to each other; an act with nothing to say still shows in the menu, and gives a notice in place of a line ("No joke comes to mind."); a promise to meet gets "I'd only let you down."; a close friend at work greets the player with "Mm. Hello."; right after a hello, the quick replies offered can be "Don't be hard on yourself. It wasn't your fault." and "I'm sorry if I offended you."; "I've been wanting to say something." gets "Not right now." from someone glad to see you. The secret scene has nothing to confide yet, since the player starts with no secret; a later piece stages one.
- Tests: `TestStagingATalk`, `TestATalkPrintoutPlaysItsScene`.
- Short tests passed for `internal/simulation` and `cmd/sloptown` with the first eight scenes; with the other eight, `cmd/sloptown` again and the staging test.

## Fixes from the owner's read of round 1 (24 December 2026)

- **Apologising after a row** (owner: "fix the apologize one first"). Saying sorry for a row (`sorryChoice`, loops.go) was filed under Chat, so the Apologise act stood empty with "You've nothing to apologise for.", which read as if the other had apologised. It now goes under Apologise, and taking a sorry (or not) goes under Answer (`actOf`, opening_menu.go). The empty act's notice now reads "There's nothing you owe them an apology for." `TestArguingAndMakingUp` checks both acts. The after-a-row scene, replayed in seeds 42, 7 and 101, offers the sorry under Apologise in all three, and all three are accepted. The printouts' script now matches an act in either spelling, since seed 101's town spells it "Apologise".
- **The answer fits the sorry** (owner: "make the replies fit the apologies next"). The sorry and its answer came from two separate lists, so they didn't always fit: "I didn't mean it." / "I've missed you too."; "Let's put it right." / "Of course I do." A sorry is now one of four kinds, seeded per sorry (`sorryList`, loops.go), each with its own answers yes and no (heart.sql, `row_sorry_apology`, `_forgive`, `_mend`, `_miss`, 16 to 20 lines each): a plain apology ("I was out of line. Sorry." / "It takes two. I'm sorry too."), asking to be forgiven ("Can you forgive me?" / "Of course I do."), asking to put it right ("Can we put the other day behind us?" / "Let's start fresh."), and missing them ("I hate this." / "Same. Let's be done with it."). The same goes for the player's answers when a townsperson says sorry. `TestArguingAndMakingUp` checks that the answer is from the sorry's kind. Replayed in seeds 42, 7 and 101: all three fit.
- **Still to fix:** the hello right before still comes warm ("There you are! How lovely to see you.") the day after a row.
- Short tests passed for `internal/simulation` and `cmd/sloptown`.
- Short tests passed for `internal/storage/...`, `internal/simulation` and `cmd/sloptown`.
