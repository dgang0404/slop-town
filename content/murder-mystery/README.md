# murder-mystery

The first example mod: a cosy whodunit (docs/plans/murder-mystery.md). Someone in town is found dead, and the player works out who did it, where and with what, from what residents saw, heard and passed on.

This pack switches on the `death` and `mystery` themes and supplies the mystery's words: its weapons (each with the harm it leaves and a trace to find), the motives, and the narrator's lines. The rules are the game's own, so the same rules apply to everyone.

Play it in a town the player sizes: `go run ./cmd/sloptown bakery -second-table -town village -mod murder-mystery -play`. It plays from start to end: on an evening soon after you arrive, someone in town is killed, and the next morning the town hears where the body lies. Examine the body and the things around town, ask people “What did you see last night?”, and check what they tell you with whoever they say saw it. When you think you know, find the culprit and `accuse NAME on the street with WEAPON` (or `at home`). How many wrong guesses you get depends on the difficulty. The example pack and the tuning that makes every seed solvable are still to come; see the plan.
