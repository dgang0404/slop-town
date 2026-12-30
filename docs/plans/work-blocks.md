# A working day in Slop Town

## Owner decisions

Work always uses blocks. The rest of the day stays free. A player can accept the whole shift in one go or change individual blocks before starting. A quiet block flows into the next without asking. Keep the town running every minute, including other people's work and conversations. The player can take control when needed.

| Example day | What happens |
| --- | --- |
| 05:00–07:30 | Free morning |
| 07:30–09:30 | First block |
| 09:30–11:30 | Second block |
| 11:30–12:30 | Lunch, automatic unless there's a choice worth making |
| 12:30–15:00 | Third block |
| 15:00–17:30 | Fourth block |
| After 17:30 | Free evening, then one command to sleep |

Fit blocks to the actual roster. Keep pay, travel and break rules. Arriving late or returning from an interruption joins the current block. Nobody repeats a finished block or earns time twice.

- **Take it easy** saves energy at the risk of poorer work. **Work normally** balances the two. **Work hard** improves the chances of excellent work and leaves less energy afterwards. Explain that trade in the menu. Apply the same consequences to townsfolk. Check a whole shift for excessive fatigue and check that needing rest matters in town combat, including a Slop Wave.
- **One optional work game per working day** across all jobs. Shuffle the common set by seed and exhaust it before repeating. Let the character play instead at any point. The result counts towards the actual duty and trade. Preserve the day's choice and progress across a save, a second job and interruptions.
- **Routine work continues** through customers, passers-by, nearby chatter, ordinary toilet breaks and mild hunger before lunch. Actually eat, take breaks and carry deliveries through the streets. Give control back if the person cannot safely continue or needs a decision.
- **Stop for the selected game, a meaningful question, a date invitation, serious trouble including a Slop Wave, or shift end.** Resume after ordinary interruptions if still able and on shift. Never resume over danger or a player's decision to leave.
- **Aim for one or two worthwhile conversations** on an ordinary shift, including lunch. Let quiet days happen. Draw on real relationships and events, such as a colleague asking for help or a friend suggesting evening plans. Keep independent talk going. Put relevant replies first, fold away questions already asked, group other topics and make leaving easy. Check replies answer the last line. Routine remarks need no acknowledgement.
- **Multiplayer** uses one clock. Players choose activities up front with seeded defaults. Players on automatic work wait for others to finish their selected activities. If everybody is ready, proceed without another confirmation. Never skip another player's free time or an incident.

## Build order and handover

1. Reuse the day planner. Split the actual shift, support effort and activity choices up front and route ordinary work through the same plan from the map, page, keyboard and typed commands.
2. Handle routine needs, deliveries, meaningful stops and resuming. Check tiredness through work and into town fights.
3. Rotate the daily game across occupations. Check saved games, delegation and actual job results.
4. Improve conversations and lunch, then test ordinary days in a village and a big town. Leave map travel as it is unless play reveals a problem.
5. Check the shared clock with mixed automatic, selected and off-duty players when multiplayer is available.

Aim for 10–15 minutes of real play on an ordinary day. Allow about 2–3 minutes before work, 10–20 seconds each for travel and planning, 30–60 seconds for the game, 1–2 minutes for conversations, 10–30 seconds for routine work and lunch, 5–8 minutes in the evening and 10 seconds for bed. Check these during play after the changes. No separate measurement phase.

## Starting point

Commit 30a0e029 introduced optional day plans. On ui-nitpicks at 0d179fa1, internal/simulation/day_blocks.go sends a single automatic work action until shift end. cmd/sloptown/day_blocks.go runs the plan. Keep other day plans optional. Work checks already use effort and focused tasks add active minutes in work_check.go. Trace how those minutes affect tiredness before changing the cost. The four-block workday is pending.

## Save blocker before changing shifts

Local main now includes the planner through 0d179fa1. A copied town failed to load after a gang smashed a bookshop. Two novels and a book of poems were gone but still listed for sale. Removing stock now clears the listing. Restore checks the original bytes first, then clears stale listings on gone items with no placement before validating the town. It leaves live stock subject to the existing checks.

The rebuilt terminal read all four copied saves. Both Town 2 files reached age confirmation, where testing stopped. Both Town 3 files showed their rooms. The originals were unchanged. Build and vet passed. TestLeaningOnAShop, TestRestoreDestroyedShopStock and TestTownSnapshotRoundTrip passed, including saving and reopening the repair and rejecting misplaced live stock. Package-wide short tests started. The next gameplay change is still step 1 above.

## First pass on main

The owner confirmed Town 2 opens. The save repair and planner through 098f8d16 were pushed to main. The earlier package short run is still in progress.

The roster supplies the actual start and end. Long shifts follow the example's proportions, with lunch from 40% to 50% of the shift. Short shifts use four equal parts without a scheduled lunch. Both still use ordinary need breaks. The existing seeded long-shift threshold decides which applies. These timings are a first pass for play.

Work → Plan my shift lists remaining blocks. Select an effort, then Start my shift, or type `plan effort 2 hard` and `plan work`. The ordinary `work`, `work until something happens`, `work hard` and `work easy` commands use the planner when a shift remains. Individual named tasks still exist. The plan remembers effort for this session. A boundary gives control back to the planner without a prompt. Automatic work and waiting through lunch omit the display delay. Each minute still runs and accepts input. Lunch tries carried food. There is no automatic purchase on the player's behalf.

Played seed 42 with 15 residents, job 5, on easy. On Tuesday the teaching assistant was due from 09:39 to 14:37. Set block 2 hard and block 4 easy. The shift paused when a colleague asked for help and resumed with `carry on`. It originally ended at 14:36, a minute short of the payroll check. Fixed by running the final minute as a wait and verified 14:37 after reopening that local test save. Build, vet and focused tests for menu choices, roster coverage, rejoining, end time, a shift from bed and a planned day passed. Both package short runs started. Page play and automatic resumption after a conversation remain unchecked.

## Daily game

Choose a work block and “Play the daily game here”, or type `plan game 1` then `plan work`. Use `plan game off` for an automatic shift. The chosen slot and effort are session preferences. The actual game, its moves, the daily limit and the position in the shuffled set live in the town save. Work game at the station draws from the same set. Skipping a day leaves the next game alone. Starting consumes that day's game even when the character takes over. Changing jobs preserves the count. Each set contains the five existing boards. The board supplies the die, and the real duty determines practice and results.

Replayed Tuesday from the village morning copy. The teaching assistant got the pigeonholes, handed over to the character and resumed coaching automatically. A colleague asked for help. The shift ended at 14:37. The first replay mentioned coin boxes at school, so a board borrowed from another job now opens with its own instructions. Replayed with the new wording and verified the instructions, coaching and 14:37 finish. Build, vet and focused menu, shuffle, save, delegation, shift and game tests passed.

Still to do: test the page, revisit interruptions and resumption after talk, automate supply errands, check fatigue in combat and measure real play without other tests running. The multiplayer clock is future work. The old work-game descriptions in the economy plan describe the earlier job-specific version. This decision supersedes the earlier two-game limit and serving exception for the optional board. Serving customers still uses ordinary conversation.

## Package checks

Both terminal short runs passed (638.8 seconds after the block change and 570.4 after the game change). The simulation runs for the earlier save fix and the first block change each timed out after 60 minutes during overlapping runs. Neither printed an individual test failure. Different groups of tests were still running, including supply chains. These are incomplete checks. The final daily-game run has a 90-minute limit. Run future simulation checks one at a time.

**Final result on f9f0959e:** both complete package short runs passed. The terminal took 570.426 seconds and the simulation 4,842.476 seconds (80 minutes 42 seconds). The final simulation check included the save fix, four blocks and daily game. No individual failure remained. Use at least a 90-minute timeout here. No overnight checks or printout replays ran.
