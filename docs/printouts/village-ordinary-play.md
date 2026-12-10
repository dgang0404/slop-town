# Village ordinary play without a bakery interior (version 192)

Written after automated checks, not a hand-played terminal transcript. Spoilers and developer knowledge may appear here; the in-game opening stays in-world.

## What this proves

Depth roadmap item 4 and depth item 4 in the [depth plan](../plans/depth.md) are covered by `TestTownFreeTownOrdinaryPlay` in `cmd/sloptown/workplace_free_test.go`. Each listed village seed must:

- Save at the latest content version (260, large towns and cities; 259 brought work for most; 258 brought hands at their stations; 257 brought more careers; 256 brought hands at the bakery; 255 brought helpers at businesses; 254 brought side streets; 253 brought homes for the street cast; 252 brought hunger; 251 brought night; 250 brought talking about the eggs; 249 brought many kinds of egg; 248 brought breakfast habits and grief that comes and goes; 247 made a thing first seen “a”; 246 had townsfolk eat breakfast at home; 245 brought the laying coop's food eggs; 244 let anyone eat food they carry; 243 had a long wait open with “You wait.”; 242 had what's in view but out of reach say to walk over first; 241 had a neighbour with no first visit to the shops; 240 had naming what's out of view say you can't see it; 239 had a worker answer an overheard check-in only to a coworker; 238 had a long wait or walk not repeat its last step's lines; 237 had bedtime end a quiet stretch; 236 had a long quiet night named a night; 235 had hard news passed on draw concern, not thanks; 234 had someone passing beside a waiter pass close by; 233 had a conversation end a quiet stretch; 232 had overheard sympathy end one; 231 had talk of the day's batch name what the workplace bakes; 230 had close family told of by first name; 229 had an alibi name its witness's pronoun; 228 had mourners answer small talk without a bright voice; 227 had the workplace go by its own name; 226 had an alibi as its own story beat; 225 had things indoors lie on the floor; 224 had last night end at 6:00; 223 had walks not retell what's unchanged; 222 had packs tell lines in their own voice; 221 had questions retold in a running conversation; 220 had gestures with everyday replies; 219 had connected beats in everyday talk; 218 had a short menu after small talk; 217 had scene notes wait during talk; 216 had small talk in your words and their voice; 215 had the table follow the thread too; 214 had coworkers follow the thread; 213 added asking about the dead, lies and weddings; 212 added asking what happened; 211 added following the thread of a memory; 210 showed people at the table; 209 told remembered favours specifically; 208 made kneading train coordination too; 207 fixed names in reports; 206 made lending a hand ask for the task's stats; 205 added furniture in the townsfolk's homes; 204 added looking around a room; 203 added good turns seen and retold; 202 added lending a hand at work; 201 made requests come from real needs; 200 added listening closely; 199 made a closer look take time; 198 added furniture at home; 197 brought back recalled feelings by person and memory; 196 made embarrassment and irritation differ by person; 195 framed a resident's book as a neighbour's; 194 made check-in states agree with their speaker; 193 added street jobs from catalog places).
- Start with a catalog workplace whose `InteriorKind` is not `bakery`.
- Reach street food on foot, take it, and still hold `town/stand-food` after quit and reopen.
- Greet the table guest with ordinary conversation (`Hello.` or `You say …`).
- Enter the starting workplace with the legacy command `go into the bakery` (alias for the saved workplace).
- Continue after restart without losing the food.

Seeds checked: **1, 2, 3, 4, 5, 11, 13**.

Seed **42** remains the routine bakery fixture: `TestTownTownSaveStillWelcomesLegacyCommands` expects `InteriorKind == bakery` and `You are in the bakery.` after `go into the bakery`.

Simulation `TestEveryStartStillHasReachableFood` still covers village and town seeds **0–23** for a reachable stand.

## What remains (top-priority bug)

New `sloptown town` / `bakery` timelines load catalog lexicon and use `generateStartingRoom` (`town/workplace-1`, catalog supply IDs), including bare `-seed 42` and sized `-town` games. Version 193 assigns street jobs from catalog places (`street_business`). Mail, phone, workroom rounds and discreet-take notice follow the saved roster, not the baker/porter names. The fixture smoke timeline is separate; `GenerateTown` remains only for `LegacyRoom`, older-save generators, and tests that pin crate/spoon IDs.

## Verification

- `go test -count=1 -run TestTownFreeTownOrdinaryPlay ./cmd/sloptown/`
- `go test -count=1 -run TestTownTownSaveStillWelcomesLegacyCommands ./cmd/sloptown/`
- Seed-42 smoke hash unchanged: `60261db115f851c52ad8e47ec6c6b787992eab8518bf7656591bd22b923e96b5`

Routine transcript replay for seed 42 stays [`town-42-base-game.md`](town-42-base-game.md).