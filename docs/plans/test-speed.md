# Test speed

Status: 30 November 2026. Measured after an outside review suggested separating long tests from quick ones, and profiling before guessing at the cause.

## What was slow

The full suite took about 17 minutes, almost all of it in `internal/simulation` (about 1,010 seconds). Timing every test showed:
- **95 tests took 599 of 600 seconds** of top-level test time. All were long group-conversation scenarios with names such as `TestHeardCircleAfterTheAfreshOverAndOverOnceMoreOverAndOverMissSurvivesReopen`. Each replays the scenarios before it, so the family grows with every variant.
- **The other 128 timed tests took under half a second combined.**

A CPU profile of the slowest test (8.3 seconds) put about 70% of the time in `Observe`. Witnesses, overhearers and residents deciding whether to talk each built a character's whole scene, text included, only to ask whether one person could see another. The busiest caller was `apartFrom`, which built two full scenes per pair of residents every turn. SQLite, save validation and state copying were not the bottleneck.

## What changed

- **A fast line-of-sight check.** `sightOf` in `internal/simulation/sight.go` answers “can this character see that one?” by the same rules as `Observe`: the same floor, a clear line past walls and closed doors, cover on either side, and what is visible inside containers. It builds no text. Every caller that only asked that question now uses it: witnesses of actions and conversations, overhearers, the answer-first and check-in rules, noticed expressions, discreet takes, and residents deciding whether they are apart from a conversation.
- **Checked against the scene.** `TestSightMatchesTheScene` compares the two for every character and every entity, turn after turn, in practice, second-table, workroom and super-hard towns on four seeds each. They agreed on every check. Behaviour didn't change: every existing test, every pinned replay hash and the smoke hash are the same.
- **A quick mode.** Tests that play a town for many turns, or replay a save across restarts, call `scenario(t)` first, and `go test -short ./...` skips them. That marks the 229 tests that took 0.2 seconds or more: 197 in the simulation, 27 in storage and 5 in the terminal. The full `go test ./...` still runs every test and is what to run before a commit.

## Results

| Run | Before | After |
| --- | --- | --- |
| Slowest single test | 8.3 s | 0.7 s |
| `internal/simulation`, full | about 1,010 s | 97 s |
| Whole suite, full | about 17 min | about 2 min |
| Whole suite, `-short` | — | about 5 s of test time |

### Every test in parallel (A1, 14 December 2026)

The suite had grown to 1,279 tests, and the simulation package took about an hour.
- **What changed:**
  - every top-level test in `internal/simulation` runs with `t.Parallel()`;
  - the 300 seeds of `TestEverySeedIsSolvable` run as subtests side by side;
  - the counters tests shared became atomic.
- **The race detector** found nothing on a run of the seeds test.

| Full check, `go test -p 1 -json ./...` | Before | After |
| --- | --- | --- |
| `internal/simulation`, wall time | 3,864 s | 1,314 s |
| The whole check passed | yes | yes |

The "after" run shared the machine with other work, so its time is an upper bound.

The slowest single tests now set the pace:

| Test | Time |
| --- | --- |
| `TestEverySeedIsSolvable` | 1,314 s |
| `TestTownsfolkLendAHand` | 1,237 s |
| `TestTheLargestTown` | 930 s |
| `TestReadingThreeWeeks` | 506 s |
| `TestCourtshipOverThreeWeeks` | 434 s |

These are the next to split or shorten.

### A day on the largest town (roadmap step 3, G2, 17 December 2026)

A played day on 420 townsfolk (seed 42, the player waiting each minute from 5:00), timed turn by turn and profiled over the whole day, on one machine with nothing else running.

**Where the time went:**
- **Building whole scenes for actions that don't use them** (about a fifth): every townsperson's step, going in or out, travelling or going to sleep built their whole scene, text included, before the action was checked. These now pass the same checks as `Observe` without the scene (`selfOnly`, movement.go).
- **Finding someone's home** (about a fifth): each look went through every home's household. Homes are now remembered by who lives in them, checked on each use like homes by floor (`homeOf`, home.go).
- **Looking through everything in town** for a closed door in the way of each step, the containers on a floor (larders), the people at a table, and the things named as a table: each now goes through only its own kind, from the cache of things by kind (observation.go, cards.go).
- **Every free townsperson weighing every other person** for walking out before seeing whether they were in reach: reach is now checked first. The checks have no side effects, so the result is the same.
- **The town's ID made safe for a path** on every check of who someone is: it is now made once (`worldPrefix`, fast_travel.go).

Nothing in the game changed: the short tests pass in every package as before.

| A day on 420 townsfolk | Before | After |
| --- | --- | --- |
| The whole day | 160.6 s | 64 to 67 s |
| A turn on average | 111 ms | 45 to 46 ms |
| The slowest turn | 292 ms | 124 ms |
| The busiest hour's turns (13:00) | 185 ms | 57 ms |
| Memory in use at the day's end | not measured | 72 MB |

**The budget** (`TestTurnsStayWithinTheBudget`, turn_budget_test.go): 46 ms a turn on average and 131 ms for the slowest, from the measurements above. The test plays the same day and fails when either passes its budget by more than twice, which leaves room for a slower or busier machine. It plays a whole day, about a minute, so it runs in the full check and not the short tests. It isn't parallel, so the package's other tests wait while it is timed. Memory is noted in its log, with no limit (owner, 16 December 2026).

**The short tests** (`go test -short`, one package after another, same machine):

| Package | Before | After |
| --- | --- | --- |
| `internal/simulation` | 351 s | 307 s |
| `cmd/sloptown` | 49 s | 49 s |
| Storage, content, view and bootstrap | 3 s | 3 s |

What's left of a turn is spread across the rules, with nothing over a twentieth: the scenes the remaining actions build, needs and meals, feelings, witnesses and shopping.

## Not done

- **Content versions.** The review also warned against keeping every experimental content version working forever. Second-table towns are at version 57, and every checkpoint since the start can still be loaded. Choosing a release point after which older experimental saves are no longer supported is a requirement change for the owner to decide.
- **More speed.** What remains of a turn's time is spread across the rules; the next candidates are the scene text itself and copying notebooks. Nothing stands out the way `Observe` did.
