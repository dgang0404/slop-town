# Make the existing town play well

The owner has paused new features. This is the current work on main. Leave the Underslop alone. Keep the working day already built. Defer new activities, further work-block features, voice selection and multiplayer development until the owner has tried the repairs.

## Repair order

1. **Crashes and broken commands.** The owner confirmed the destroyed-stock save repair. The reported walking error matches the destroyed-stock failure. Capture the last move and error if it recurs. Compare clicking the music stand, walking to it and using the same action from the buttons. Check every listed job command against the parser, starting with `copy out a tune for a beginner`. Keep pay, possessions and time intact on rejected commands.
2. **One Play panel.** See [terminal](terminal.md#play-panel-cleanup). Keep the map visible, with narration, nearby actions and current choices first. Use inline lists, Back and Escape. Arrow keys should move through the current question first. Never transfer a flute by selecting a person and pressing Enter by accident. Confirm the recipient and item, with Cancel first. Keep Terminal for history and typing. Check keyboard, phone, map and screen reader in live play.
3. **Six everyday groups.** People covers social actions and gifts. Go somewhere includes home, shops and Work. Look around covers senses and objects. Free time includes waiting, planning, music, hobbies and games. Look after yourself includes meals, rest and hygiene. My things holds belongings, money and commitments. Keep Settings in the header. Show a hint for the selected choice. Keep help and saving reachable.
4. **Context.** Put Carry on first when interrupted. At work put the current shift and daily game in reach. Hide applying where already employed and explain why if typed. Remove finished and impossible choices. Check duplicate job games in the town's cabinet. Never hide an action's only route. Opening menus and looking must stay free.
5. **Conversation and text.** Put relevant replies first, collapse used questions, group other topics and keep leaving easy. Check mismatched replies, names, pronouns and raw braces in descriptions, including the door, telephone and cabinet. Avoid making every overheard remark a prompt.
6. **Sound.** Reduce repeated footsteps and bird calls. Leave silence between bursts even as the clock advances quickly. Keep music clear and other ambience subtle. Check music on the move, stopping it away from home and mute. Portable players already exist. Check what the player can discover and operate.
7. **Combat already in town.** Reproduce the reported sequence of attacking until someone goes down, examining twice and trying to hit them again. Examine currently can say standing while attack says down. Align posture, map, narration and choices. Compare the base game with Brawler enabled, including when the fight panel appears, available defence and exits, and fatigue after a shift. No new attacks or combat systems.
8. **Play before resuming features.** Play ordinary days in a village and a large town through the map and buttons, then the keyboard. Include work, lunch, conversation, shopping, evening, sleep, saving and reopening. Record dead ends, time spent waiting and whether an ordinary day approaches 10–15 minutes. Repeat each reported failure in the real interface before calling it resolved.

## Handover

The four blocks and rotating game are on main. See [work blocks](work-blocks.md). The first panel pass is 3056be08. Sample panel checks passed, but live gift, focus and responsive checks remain open. Keep evidence here. Run package short checks sequentially because overlapping runs timed out.

### Music-room command

The terminal split task verbs after the first word. It now checks whole catalog verbs and preserves the complete instruction for the simulation to validate against the worker's station. TestMultiwordWorkCommands passed for the reported music-room line and all current multiword task verbs. A made-up object was rejected. Still check the music stand in live map play.
Build, vet and the terminal package short run passed (136.7 seconds).

### Footsteps and birds

The page previously looped both sounds. It now plays brief bursts with seeded quiet gaps measured in real time. All surfaces share a gap and the dawn chorus shares one with daytime birds. The words remain available for what is in earshot. Music and weather keep their own timing. Mute stops playback.

Build, vet, JavaScript syntax and the view package short tests passed. A controlled playback check with a simulated clock and audio objects covered 1,000 rapid updates, changing surfaces, dawn to daytime, uninterrupted rain and mute. Still needs an actual listening pass with music and a busy street.

### Examining someone after a fight

The shared appearance code now checks the same down state as combat before choosing an ordinary posture. Death and laying out retain priority. Build and vet passed. TestFight, TestExamineSamplesBeforeThePorterMoves and TestExamineSomeoneDown passed, including repeated examinations with the player and a resident switching roles. The package short run started separately. Still check the full sequence from the player's buttons and review the available responses in combat.

### Walking and the map

The screenshot next to the walking report in the owner's notes shows the same
`invalid ware "town/ware-272"` as the save failure. The repair in 098f8d16
clears the sale listing when stock is destroyed and repairs affected saves on
load. The owner confirmed loading. On a copy of town 3, walking across the
shop, saving and reopening worked. No separate crash reproduced. The exact
move during the original shop attack is unknown. The other copy asked for
age confirmation and was left there.

The music stand screenshot showed a different failure. Enter from the map's
Terminal box sent “walk to the music stand” through the building entrance
parser. The Play button could use a direct walking target. Reproduced the
same wrong shop directions with “walk to the butcher block” before the fix.
Afterwards the player reached the block. Keep “go to” for entering places
and “walk to” for approaching people and objects, with existing shortcuts
such as “walk to work”. TestMapWalkCommands covers both.

In a temporary Chromium profile with a fresh copy of town 3, clicking the
block, sink and block again beside Terminal selected walking, washing and
walking. Enter really reached the block. The first browser check assumed
the sink's preferred action would contain “sink”. It timed out because the
actual choice was “Wash your hands”. The repeat checked the actual reply.
This checks the same path as the music stand, without opening the gated town.
Build, vet and the focused walking command test passed.

### Changing the map selection

Reproduced on the smaller map. Click the block, leave its choices open and
click the sink. Play still showed the block because the page treated the
inline choices like a pop-up covering the map. Allow changing the subject
while protecting a pending answer or words being entered. Selecting a thing
clears a previously marked square. A floor change clears it too.

Build, vet, JavaScript syntax and the view short tests passed (11.831 seconds).
With a temporary Chromium profile on a copy, Play switched from the block to
the sink and back on desktop, then to the sink and block at 390 by 820. The
phone-width walk button reached the block. These were mouse checks at two
sizes. A physical touchscreen and a screen reader still need a pass.

### Shared command menu

The walking fix passed the terminal short tests in 466.632 seconds. The
simulation check started after the combat repair is still running.

The terminal builds the six everyday groups once for both views. Work and
the town map are at the top of Go somewhere. Wait or plan leads Free time
when waiting is possible. My things includes Help, saves and notes. The
terminal keeps Settings and the page has it in the header. Returning to
interrupted work, a wait or a day plan comes before the everyday groups.
The current question or game still takes precedence. Both handovers and
presents ask for confirmation with Cancel first, including from People,
an object, or Act. The command itself is unchanged.

Build, vet, JavaScript syntax, TestEverydayMenu and the terminal (487.766 seconds) and view short tests
passed. In a temporary Chromium profile on a copy of town 3, opened Work,
Wait or plan and Help, saves and notes and backed out on the normal and
big map. No turns elapsed. No ordinary held item was available to give on that copy. Under What's near
me, chose a colleague, then Give them some music and a record. The question
named both the record and the recipient. In both layouts Cancel had focus.
Enter cancelled, with zero commands sent. The Work list still offered
applying at the current employer on this pass.

### Keys in Play

The smaller panel previously let the map handle arrows while a command
button had focus. Up and Down now browse visible choices and Escape uses
the current Back or Cancel. The map still has its movement keys when focused.
Build, vet, JavaScript syntax and the view short tests passed (10.834 seconds).
Checked in Chromium at widths 1280 and 390 and with the big map at 1440.
Started on People, used Down and Enter to reach Work, then Escape twice.
Across all three runs the page sent zero commands or turns.

### Applying at your own workplace

The application check now recognises existing staff and all of a person's
contracts, including another job on a different day. The same check decides
whether to list the action and what to say if it is typed. On the shop save
copy, Work opened with Plan my shift. Applying was gone. Typing “apply for
work” returned “You already work here.” The copy used the fallback for an
older save. New towns have two wordings.

Build, vet, the catalog rebuild and its consistency check passed. The lexicon
short tests passed (15.977 seconds). TestCurrentEmployerNotOffered checked
both the player and another worker. It passed alongside TestJobsSameApplication,
TestExchangeJobs and TestJobsTwoEmployers. The package short run is queued
behind the previous simulation check to avoid running both at once.

### Conversation cleanup in progress

In the shop copy, Ask opened with 19 entries. After speaking, the short
list could put a question aside only for the long list to put it back.
Changing tone or choosing individual words made the same question look
new. Keep previous questions available in Already asked for this
conversation only. Keep new evidence, different people, answers and
refusals separate. Give the current story and replies priority over
unrelated chat. Keep the existing numbers usable from every submenu.

Build, vet and focused terminal and simulation tests passed, including
TestConversationChoices, TestTheActMenu, TestShortMenuAfterSmallTalk,
TestAHeartToHeart and TestChoosingWordsInTalk. On the shop copy I asked
Fern “How are you keeping?” by number. The plain, gentle, blunt and
editable versions moved together to Already asked. The plain question was
gone from Ask and came back in a fresh conversation. This first pass left
14 entries after a check-in. Further grouping and the browser check follow.

The earlier simulation short run passed in 2,697 seconds. The queued
employer run stopped with exit 143 and no result. The terminal short run
passed in 221 seconds. On a copy of the shop save in Chromium at 1280 and
390 pixels, I opened People, chose Fern, asked after her, found the question
only under Already asked and left using the end button.

### Replies that fit the question

A listener could answer “I always hope you'll be about” with “Hello.”
The speaker and listener drew unrelated lines. In a new town, 30 openings
and 30 questions each have their own warm and cool replies. How the listener
takes it still decides which answer to give. They can still put off answering.
Town news questions no longer specify a street or time the answer can't
guarantee. Questions about a batch work for plural goods too. A person
without a conversation to report now says so. Existing saves keep their
own words and the old independent lists. The club guest list reply in the
playtest comes from a separate pack and is unchanged.

Rebuilt the catalogue and checked it against the SQL. Build, vet, lexicon
short tests and focused simulation tests passed. TestFlirtRepliesMatch
checks every paired row and the fallback for older saves.

### Shorter follow-up menus

After a check-in the shop menu now has ten entries instead of fourteen.
In Chromium I repeated the exchange at 1280 and 390 pixels, including
Already asked and leaving the conversation. The page also has its separate
button for changing whom to ask. More topics holds greetings, offers,
promises, jokes and lies during a conversation. Ask groups age and birthday
together and puts opinions about town together. Asking the boss how work is
going now counts as a question even though it starts out as casual chat.

Build, vet and focused simulation and terminal checks passed, including
numbered choices, nested groups and choosing words carefully.

### When someone promises to answer later

New promises in towns with the paired replies keep the question alongside
the promise. Whether the listener brings it up or is reminded, they recall
what was asked and give the matching answer. An older promise without a
question still works as before. TestWhatsPromisedIsFollowedUp now checks
both routes. Build, vet, the catalogue rebuild and check, lexicon short
tests and focused conversation tests passed. The package short runs for
the terminal and simulation are running again, including the employer fix.

The first terminal run after grouping failed TestTheActsComeBackAfterALine.
It expected Lie on the first screen. The test now opens More topics using
the number printed after the greeting and checks that Lie is inside it.
Build, vet, the focused test and the terminal short run passed (162 seconds).
No printouts were recorded. The latest simulation short run is still in
progress, with output in /tmp/tmp.FzqeeRMtP2/conversation-sim.log.

### Gossip that finishes the thought

An immediate willing answer could stop at “Where do I start?” Now the
listener gives the story about the named person, using the same fact as
a delayed answer. Once asked or told, that story no longer comes round
again in the exchange, including after a refusal or a promise to tell
later. Both sides can still change the subject or leave. New towns ask
broader questions and avoid inventing specific outings, jobs or meetings
from someone's nature. Existing saves keep their own wording.

Rebuilt the catalogue and checked it against the SQL. Build, vet and
focused checks passed, including TestGossipIsTrue, TestGossipQuestionGetsOneStory
and both ways of settling a promise. The new test covers all four subjects
with a player and a townsperson asking.

### What else have you heard?

When the speaker already has this follow-up, put it in reach just after
asking for news, including a change of tone. It used to skip the first
story regardless of whether anyone had told it. Now it passes over stories
this listener already told the asker. With nothing else to tell they say
so. Asking the ordinary news question again can still get “As I said”.
Build, vet and focused tests passed including TestNewsFollowUpUsesTheUntoldStory,
TestNewsToldAgainSaysSo and TestFollowUps.

### Questions at the club and in company

The club guest list is in adult/clubs/lists.json, tracked on main. The
keeper knows whom they recognise, but can't tell whether the asker knows
them. Ask who is there and let the keeper name people they recognise
without guessing a seat, an arrival time or a place by the band. The
music and crowd lines should also fit what is actually known. Checked
all 80 guest question and reply combinations for missing names or stray
slots and all 96 crowd combinations for stray slots. For example,
“Who's in tonight?” can get “I can see Pascal Rosen from here.”

Build and vet passed. All 14 bundled packs started in TestEveryPackStartsAGame.
The keeper and night out checks passed. The longer test that waits for
evening in large towns is still running.

The other reported question asked about one particular preference while
the listener could be answering about any of eight. Keep the question
broad. A preference already shared from either direction shouldn't be
asked for again. After “And you?” keep the answer and the option to stop
in reach. Checked the three sets of wording for all eight preferences.
Pack text changes apply to newly created towns. On a copy of the shop
save the ordinary news question got a report of an introduction and
moved to Already asked. This character didn't have the extra news
question. Its place in the menu was verified separately in a test.

Build, vet, lexicon short tests and focused simulation checks passed.
TestTalkInAPrivateEvening checks both the response and stopping, then
checks the other speaker's menu for repeated questions. The new simulation
package short run is queued behind the previous one. Its output will be
in /tmp/tmp.FzqeeRMtP2/gossip-sim.log. No printouts recorded.

### Names in a room and on a closer look

The two longer checks including the evening wait passed (517 and 571
seconds). The earlier simulation package short run passed in 2,662
seconds. The gossip package run has started.

A plain look names each person first. Details that follow use the person's
saved pronouns, with they/them when missing. A group still gets names,
and standalone map details keep the name so they make sense when read
alone. On a copy of the shop save, examining Fern Leung used the full
name once instead of four times. The spouse still had their own name.
No names or pronouns in the save were rewritten. Build, vet and focused
terminal and simulation tests passed, including TestDescriptionAfterName,
the saved pronoun checks and the examination tests.

The nested braces on the cabinet, telephone and door were reproduced
with the shop save's own developer setting enabled. With slots off the
same descriptions read cleanly. The echo option always hides this
setting, so check in ordinary play when investigating.

### Someone down at work

The shop copy showed Inaya down and busy at work in consecutive lines.
A look and a closer examination now check whether the person is awake
and able to act before describing a task. Build, vet and focused tests
passed. TestExamineSomeoneDown covers both the player and a resident
with work still on their schedule.

### Keep descriptions clear when people are grouped

Crowd summaries and the tidy terminal move the sentence about a person
away from their name. Keep the named wording for these layouts, including
a shared task. A consecutive description can still use pronouns. Build,
vet and focused tests passed for simulation, terminal and view, including
TestMovedDescriptionsKeepNames and TestThePageSharesTheTerminalsLook.

### Pronouns in new towns (owner, 30 December 2026)

Match seeded pronouns to identity when creating the town. Women and trans
women get she/her, men and trans men he/him. Nonbinary, trans nonbinary,
gender fluid and unknown identities get they/them by default. A person's
name has no part in this. Honour explicit choices, including supplied
residents. Leave existing saves as they are. This replaces the separate
random pronoun draw described in depth.md for newly seeded people.

Build, vet and focused tests passed. TestCastIdentityIsItsOwnDraw checked
all seven identities across 60 villages and restored a saved set different
from the default. TestChosenPronounsOverrideIdentity checked an explicit
choice in a large town. The given resident checks passed too.

### Braces belong to the town that asked for them (owner, 30 December 2026)

Start new games with plain descriptions. The owner had deliberately
turned the marks on in the shop save. Keep that choice when reopening
that town, without copying it into another town. Under Settings, How
turns are told, choose Show filled-in words in braces or Hide braces
around filled-in words. The typed commands are still `slots on` and
`slots off`. Keep the marked developer printouts as they are. No
printouts were recorded. Build, vet, the slot and save settings checks,
and the marked text tests passed.

### Keeping Settings within reach (30 December 2026)

A hint could disappear as the mouse went down, moving the button before
the click finished. Keep hints visible on hover and keyboard focus.
Opening Settings also brings the Play tab forward on a phone, even if
the menu was already open on another tab.

On a copy of the shop save in Chromium at 1280 and 390 pixels wide,
clicked through Settings to hide and show braces at both widths. The
telephone, cabinet and door stayed in the description each time. No
screen reader was tried. Build, vet, JavaScript syntax and the terminal
and page short tests passed. The earlier simulation short run passed
in 2661.644 seconds. The gossip run is still running and the names run
is queued behind it. Their logs are gossip-sim.log and names-sim.log
in /tmp/tmp.FzqeeRMtP2 while this session lasts.

### Stopping music away from home (30 December 2026)

The owner's transcript shows “stop the music” looking for a machine
at work, then “stop singing” succeeding. The general command now stops
your singing if there is no recording switched on at hand. A recording
takes priority when both are going. “Stop singing” still targets only
your voice. A nearby performance finishing on the page no longer offers
a stop button for an unrelated machine. Away from home the Music menu
and `music` name the portable players sold in this setting and explain
which ones others can hear.

Build, vet and focused music checks passed, including both kinds of
portable player. The previous gossip package run was terminated without
a result. The gossip and follow-up tests passed on rerun. The names
and sound simulation short runs and terminal short run are in progress.

### Quiet gaps and mute (30 December 2026)

The page now keeps track of sounds still fading and short sounds that
outlast a turn, so mute reaches them too. Repeated map updates at the
same volume no longer keep restarting a fade. Keep the existing gaps
between footsteps and bird calls. Speech sounds and choosing a voice
remain deferred while we repair existing play.

Build, vet, view short tests and the new browser sound regression check
(`node internal/view/sound.test.mjs`) passed. In a separate Chromium
profile with a copy of the shop save, tried `sound on`, `sing`, `music`,
`stop the music` and `sound off`. The rain dropped to half volume during
singing, returned when singing stopped, then went silent on mute. The
shop hint named the pocket music player and portable speaker.

In a controlled Chromium check with the game's real sound files, 100
rapid updates started just one set of footsteps and one dawn chorus.
Both ended. Changing to grass and daytime birds during the gap started
neither. Footsteps resumed first, then mute stopped them. Checked
playback and levels, not by ear. A listening pass on a busy street and
buying a portable player through the page are still outstanding. The
longer short runs are still pending in /tmp/tmp.FzqeeRMtP2 under
names-sim.log, sound-sim.log and sound-cmd.log.

### Down on the map (30 December 2026)

The terminal sound short run passed in 213.706 seconds. The names and
sound simulation runs are still running.

Reopened a copy of the shop save in Chromium. Examine already said Inaya
was down but the map still drew her standing. Squares now report down
before sitting, hiding or sleeping, keeping the separate states for the
dead. The page turns the person's own figure on its side and puts down
beside their name in the map label. On a fresh copy, examined Inaya
twice and tried to attack again. Both examinations and the map agreed
and the game refused the blow. No screen reader was tried.

Build, vet, JavaScript syntax, view short tests and the focused fight,
examination and square tests passed. The large town check covers both
a resident and the player looking at themselves and each other.

### Fight choices (30 December 2026)

Played the same general store fight in two seed 42 villages in Chromium.
The ordinary town now offers Fight while blows are being exchanged.
Clicked through attacks until the player went down. While you're down
offered wait, rest, listen and shout for help. With Brawler the panel
also offered heavy attack, defend and grab something. Chose defend,
raised the guard and saw the next blow miss. Both towns offered go home,
go out and shout for help. Give in belongs here in a ring bout too.

Only current opponents appear as attack targets in Fight. Starting a
separate fight still goes through the person's menu. Once the existing
three-turn window passes, the old blow remains in memory but the next
attack asks first again. Updated the hints for fighting and resting.
Build, vet and focused menu, fight and pack tests passed. The terminal
short run is underway. Still check the wording when resting while down.

### Resting where you fell (30 December 2026)

An older village save reproduced “You sit down on the window ledge to
rest” while the player was down. Rest now leaves the person lying where
they fell. Reopened a separate copy and got “You rest where you fell.”
New towns have a choice of lines. The old save uses the plain fallback.
Rebuilt the catalogue and checked it against SQL. Build, vet, lexicon
and focused terminal tests passed. Two simulation test compilations
were killed before running. Retrying with fewer workers and a memory
limit while earlier short runs finish.

### A miss leaves earlier injuries alone (30 December 2026)

Brawler sometimes called someone fine on a missed heavy blow, even
after an injury. The line now describes only the miss. Played a new
Brawler village on seed 42 from the terminal. After an injury the next
swing missed without contradicting it. Continued until the opponent
went down, examined twice, tried another attack and saved. Both looks
said down and the attack was refused. Existing saves can retain the
earlier pack wording.

### Tired after work (30 December 2026)

The same tiredness that affects a job check now affects aim in ordinary
fights and Brawler, including its spell rolls. Use only the strongest
current tiredness stage. Hunger and delaying a break already affect the
strength of a blow, so they do not also cost aim. No new combat rules
for the arcade and no new attacks.

Build and vet passed. The terminal short run passed in 1063.428 seconds.
The memory-limited retry passed the focused simulation checks in 10.874
seconds, including resting while down. TestCombatFatigue used the work
activity's exertion until the rest threshold, then compared the same
100 rolls tired and rested in large towns for the player and a resident,
both with and without Brawler. Tiredness made some blows worse and none
better. This was a controlled comparison, not an entire shift played
by hand or a live Slop Wave.

At handover the earlier names and sound simulation runs are still in
progress. The combat simulation short run is queued behind both to
avoid more memory pressure. Check names-sim.log, sound-sim.log and
combat-sim.log in /tmp/tmp.FzqeeRMtP2. No full checks or printouts.

### Checking the previous runs before day play (30 December 2026)

The names, sound and combat short runs all failed the relief check.
The names run also failed mood and rumour checks. Each failure repeated
twice alone. The observations now use pronouns after names. Check for
the worker and the relaxed shoulders, and for the exact mood detail in
its named or shortened form. Expect the speaker's actual object pronoun
in the witness question. Also fixed an article before the player's name
when their identity name differs from the actor label. Build and vet
passed and the three checks passed twice together.

### Two working days on the page (30 December 2026)

Played medium, seed 2, from 05:00 to the following morning with separate
test saves. Both shop assistants worked 07:34–12:24. That gave a useful
comparison but missed the automatic lunch on a long shift. Used Chromium
with the map, buttons, keyboard and some typed commands. These were guided
runs with time spent reading, searching menus and checking code. They
don't establish a human playing time or cover a screen reader or phone.

| Day | Page time to waking | Inputs attempted | Commands sent separately from map travel |
| --- | --- | --- | --- |
| Village | about 4m 19s | 62 | 20 |
| Large town | about 6m 54s | 36 | 15 |

Inputs include opening menus, keys, searches that went nowhere and
retries. The large town used more shortcuts. Don't infer that it takes
fewer choices. Both fit inside the 10–15 minute budget in this exercise.
The large town took roughly a minute and a half to get from planning
work to the late morning interruption. Waiting in the tea room from
12:29 to 17:00 took roughly 40 seconds, with the clock still showing
12:29 while the text changed.

* Village. Had a bath, planned work, helped Arjun with a heavy load,
  resumed work and asked about the smell afterwards. Ate an apple,
  tried to buy a bug net, waited and bought it for seven tallies.
  Went home, practised painting, used the toilet and slept. Reopened
  at 05:02 with the net still under My things → What I’m carrying.
* Large town. Used the keyboard for the bath, work plan, helping Anil
  with a stuck drawer and asking how work was going. The reply asked
  for more care and the question moved to Already asked. Entered the
  tea room from the map, bought and ate a scone, waited, walked home,
  practised painting, used the toilet and slept. Reopened at 05:17
  and checked the next day's shift.

**Fixed and replayed.** In the village I resorted to typing “pitch in”.
In the large town I found it under Free time. Put it beside Carry on
while the offer stands and on the asking coworker's menu. On the map,
with one person in reach, lists of song titles and days lost the words
explaining the choice. Keep Give, Lend and Take a shift above their
lists. Replayed the village to 07:50, saw Carry on and Pitch in together,
then saved during the request and reopened. Arjun's map menu showed
the three separate headings. Choosing Pitch in there took a minute,
Arjun thanked me and the offer cleared.

**Still to check, in order**

1. Work ran past Salma asking whether we were friends. Check who was
   being addressed and stop for an answer if it was the player. In
   the village a later stop around 11:30 looked like routine customer
   chatter, then Arjun gave up waiting. Check for a second request
   getting buried. On reopening mid-request the offer survived but
   Carry on with the day did not.
2. In the large town I could send a typed wait while Go home was
   underway. The trip finished after the wait. Check the terminal
   field during travel and make progress clear during long waits.
3. At 12:39 the parts store showed Malik but said there was nobody to
   pay. The net offered only Examine on the map. Check duty and break
   coverage before changing the wording. Buying worked at 13:40.
4. Repeat with a full shift including lunch and a buttons-only run.

Build, vet, JavaScript syntax, TestEverydayMenu and the view short
tests passed. Terminal and simulation short runs started separately
(day-ui.log and day-sim.log in /tmp/tmp.LZL1g2baRe).

### Work interruptions (30 December 2026)

The previous page and terminal short tests passed (5.367 and 193.991
seconds). The previous simulation run was still going at this check.

Checked the events in the two test saves. Salma asked the player directly
at 08:00. Arjun made three requests with identical words, at 07:50,
11:30 and 11:50. The narrator had dropped repeated lines including the
reason for stopping. The simulation now marks requests for a hand and
pending relationship offers as needing an answer, even from somebody
just met. Keep these lines outside the ordinary repetition filter.

Replayed both shifts from the morning in the terminal. All three
requests appeared in the village. In the large town the shift continued
past Anil asking Yohannes for help, then stopped for Salma. The first
reply was “I don’t know you well enough for that.” The relationship rules
still decide which answers fit. Build, vet and focused block, work and
menu tests passed. Package short runs started (interrupt.log in the
same temporary folder). Still check saving at the interruption.

### Carrying on after reopening (30 December 2026)

The town kept the request, but the terminal forgot what had stopped.
At a decision the active save now keeps the remaining blocks, original
block end, effort and daily game choices, interrupted task and remaining
wait. On reopening or changing slots, check the character and timeline
minute. Leave the plan paused. The player decides whether to answer,
carry on or stop. A finished or dropped plan clears the saved prompt.
An older save without these instructions cannot reconstruct a lost plan.

In Chromium, saved the village at Arjun's first request. Reopened at
07:50 with both Carry on with the day and Pitch in. Helped him, resumed,
saw his next request at 11:30, helped again and finished the shift. The
finished save had no remaining plan. Added the original question to the
reopening message so players can see what they're answering.

Build and vet passed. The focused terminal run passed in 14.763 seconds,
including repeated requests after reopening, switching between a stopped
plan and a copy, wait minutes, hobby command, effort and game choice.

Saved at Salma's 08:00 question in the terminal. Reopened in Chromium
at 08:00, saw her exact question and clicked the refusal. She answered
“I understand. I’ll leave it there.” Ended the conversation at 08:01
and Carry on with the day was first again. This restores the pending
offer, not the entire history of an ordinary conversation.

At handover the older simulation run (day-sim.log), interruption checks
(terminal then simulation in interrupt.log) and final terminal short
run (resume-ui.log) are still outstanding in /tmp/tmp.LZL1g2baRe.
No full checks or printouts. Next check travel while a command is in
progress, then the shop counter and a long shift with lunch.

### Walking without slipping in another command (30 December 2026)

Both previous terminal short runs passed (408.884 and 372.585 seconds).
The two simulation runs were still going at this check.

Reproduced in the large town at 08:01. Pressed Go home and sent “wait 5”
during the first step. The game accepted it in the middle of the walk.
Now the page holds the draft and explains when to send it. Stop walking
and Keep going stay above the panels, including when switching tabs on
a phone. Stop finishes the step underway. A manual stop offers the rest
of the walk. Check each automatic step against the last turn so another
turn from elsewhere breaks the sequence. Refresh choices when stopped
rather than asking for a new menu on every step.

Build, vet, JavaScript syntax and view short tests passed, including
rejecting a stale next step without spending another turn. The first
browser runs exceeded the 45-second test limit while still walking.
With a longer test limit, Chromium at 1280 and 390 pixels kept “wait 5”
unsent, stopped at 08:02, offered Keep going and reached home at 08:38
after exactly 37 turns. Both runs had other tests running. The route
still takes time, and this is not a speed benchmark.

### The clock during a long wait (30 December 2026)

Reproduced on the large town's first morning. The header stayed at
05:00 for the entire typed hour and jumped to 06:00. A map request
had to wait for the next prompt and held up reading the page's clock.
The terminal now shares the latest observed time, part of day and
weather with the transcript, even when there is no new text. The page
keeps reading it while one map check is outstanding. Older map replies
can't turn the clock back. The town still runs every minute.

In Chromium at 1280 pixels, typed “wait 60”. At 390 pixels used Play →
Free time → Wait or plan → Wait an hour. Both headers showed intermediate
times all the way to 06:00. Checked the saved events, exactly 60 minutes
in each, matching the original. The display samples the time, so several
fast minutes can pass between readings. This fixes the frozen display.
It does not shorten the time the computer takes to run those minutes.

Build, vet, JavaScript syntax, focused clock and walking checks and the
view short run passed. The terminal short run (walk-clock.log) and
earlier simulation runs (day-sim.log and interrupt.log) are still running
in /tmp/tmp.LZL1g2baRe. No full checks or printouts. Next revisit the
parts store at 12:39 and play a full shift with lunch.

### A shift with lunch and the parts store (30 December 2026)

Played a medium difficulty village (seed 5) in Chromium using the buttons
from bathing through going to work, planning the shift and clocking off.
The courier worked 07:34–09:00 and 09:00–10:27, ate an egg from home,
then worked 11:11–12:59 and 12:59–14:48. Checked all 44 lunch minutes
in the save. One was eating and 43 were waiting. No work and no second
meal. The toilet break took care of itself too.

Five requests for help stopped the shift. Helped three times and carried
on twice. The same two people kept asking about bins and sorting. Much
of the courier's day was serving customers. Three messages announced the
end of work. Revisit that repetition and check another roster in a large
town before drawing conclusions about other jobs.

Replayed the seed 2 village at 12:39. Malik was visible but resting and
there was nobody covering the parts store. Kept the cover rules. The map
now shows the price beside Examine and Buy. When nobody is serving,
Examine explains why Buy is missing. Typed purchases explain it too.
No private reason for a break or return time is shown.

Checked the typed refusal, then reopened in Chromium. Clicking the shelf
and choosing the bug net showed seven tallies and the counter notice
without spending a turn. Waited ten minutes. At 12:49 the same shelf
offered Buy. Paid once, from 229 to 222 tallies. Saved and reopened at
12:50 and found the net under My things → What I'm carrying.

The previous walking and clock short tests passed, as did both packages
in interrupt.log. The older day-sim.log hit its two-hour limit. Both
tests running then, TestGravesideAndVisits and TestNoSurePlayInBaseball,
passed twice on rerun.

Build, vet, catalog rebuild and check, the lexicon short tests and the
focused shop, map menu, everyday menu and looking tests passed. The
large-town sale test now also checks the shelf price and a refusal with
all staff on break. The terminal and simulation short runs continue in
/tmp/tmp.LZL1g2baRe/shop-short.log. No full check or printouts.

### Replaying the courier shift (30 December 2026)

The entry was close enough to serve, so the planner never walked to the
supplies. Planned work now goes to the assigned station before picking
a task or game. Manual tasks stay available. A coworker who has asked
for a hand won't automatically ask again that day, even if the request
lapses. The day is saved on the asker. The plan gives one closing line
after payroll and still introduces the next block if there is one.

Replayed the same seed 5 morning through 14:48 in the terminal. The
saved work events went from 187 serving tasks to 39 restocking tasks
of a different length. One request for help instead of five. Ate lunch
and got one closing line. This checks the existing carrying task at
the supplies, not a delivery route through town.

The previous shopping terminal and lexicon short runs passed. The
simulation run was still going. The seed 2 save test expected a second
request from the same coworker. Changed it to require the saved request
once, an answer, and a completed shift.

Build, vet and focused work, day-plan, courier and saved interruption
tests passed. Both package short runs started in shift-short.log in the
same temporary folder.

### A shorter Play menu (30 December 2026)

Reproduced both screenshots outside in the village. Search spent a
minute, found a woodpecker and returned to the first menu. Town map
printed rows of dots in the side panel. Removed both shortcuts from
the graphical Play menu. The terminal keeps Search, the text map and
the drawing for people who play without the graphical map. The typed
commands still work. Places I've visited remains under My things.

Look here, Listen, Look for bugs and Look for wildlife keep Look around
open. Back returns to the everyday groups. Moved hiking to Free time.
Go to work is under Go somewhere once. Work holds planning, hours and
job choices. Grouped multiple fast travel destinations, left out the
current place and folded long lists of known walks. Kept nearby doors
and the short way home. Kept a help route for People when nobody's
in earshot.

Opened all six everyday groups in Chromium on the village street. After
listening, Escape initially failed because replacing the buttons lost
focus. Restored focus inside Play when the player stays in a list.
Retested looking for bugs at desktop width and listening at 390 pixels.
Both stayed in Look around, Escape returned to the groups, and Go
somewhere showed no text map. Checked hiking under Free time on both.
No real screen reader tried. This pass covers the everyday groups and
these routes, not every job, pack or conversation.

Build, vet, JavaScript syntax, focused menu coverage and the view short
tests passed. The terminal run in menu-short.log and earlier short runs
in shift-short.log and shop-short.log are still running in
/tmp/tmp.LZL1g2baRe. No full checks or printouts.

### Talk to the group (30 December 2026)

Owner decision. Three people including the speaker make a group without
sitting down. Count visible people who are awake and able to respond on
the speaker's square or any touching square, including diagonals. A
neighbour's neighbour doesn't extend the conversation down the street.
Keep the rules for card tables.

People offers Talk to the group before individual names. Type “talk to
the group” or use the old “talk to the table” spelling. The same nearby
people are considered when townsfolk choose a group question. The game
checks who is still there after each line. Used questions fold under
Already asked. Asking quietly, inviting someone in and interrupting keep
their existing requirements. Older saves can use the updated prompts.

In Chromium, reopened the seed 5 workplace at 14:48. Sven and Caspian
stood together beside the player. Opening People and the group cost no
time. Asked what they had seen. Sven said they had checked on Caspian.
Asked about sounds at 14:49, then ended the conversation at 14:50.

Build, vet, catalog rebuild and check, group questions, listening,
standing neighbours, conversation wording, command hints, menu coverage
and TestLookingChangesNothing passed. Previous terminal and view short
runs passed. Group short runs started in group-short.log and group-sim.log
in /tmp/tmp.LZL1g2baRe alongside the two earlier simulation runs.

### People, My things and the morning at home (30 December 2026)

People puts the group and nearby names first, then available calls,
letters and gifts. Shout for help goes last. My things starts with what
you're carrying when you have something. Tasks, money and the calendar
are easy to find. About me holds the character description, mentor,
places visited and hobbies.

In the seed 5 village at 05:15, Look after yourself had eleven choices.
Grouped getting washed and ready, including laundry. Kept the toilet
first when needed. Kept the ordinary Sleep and Nap commands and put
their custom lengths together. Free time groups garden tasks and folds
multiple practice choices under Practise a hobby.

Following the food cupboard route in Chromium showed a missing step.
On arrival the walk disappeared and opening the cupboard meant finding
it again on the map. Look after yourself now uses the same walk,
visible cupboard and open command as the rest of play. It can offer
food only when the town actually offers eating it.

At desktop width and 390 pixels in Chromium, walked to the cupboard,
opened it and ate breakfast through the same menu from 05:15 to 05:19.
A late map refresh had been closing that list. The page now leaves an
unchanged menu in place. The eleven choices became seven. Checked the
washing, sleep, practice and About me lists and found the bug net under
What I'm carrying after reopening the seed 2 shopping save. Calls and
letters were checked by tests. No screen reader was tried.

Build, vet, JavaScript syntax, view short tests, menu coverage, breakfast
and focused meal tests passed. Two background group runs stopped with
exit 143 before reporting results. Restarted the catalog and simulation
short tests in nearby-short.log alongside home-short.log for the terminal
and view in the same temporary folder.

### Listening on the street (30 December 2026)

An older large town still said “at the table” when listening outdoors.
Its saved word lists filled that part in after the prompt was picked.
Updated the catalog and corrected those two listening lines when read
from older lists. Reopened a copy and used “talk to the group”, listened
and ended the conversation on Crumpet Street. It now says “Follow the
talk nearby without joining in.” People who really are seated still
appear that way in the scene.

Catalog rebuild and check, build, vet, focused terminal and simulation
checks and the catalog short run passed. The broader terminal and
simulation runs were still going at handover, including the two earlier
simulation runs for the shift and shopping.

### Following talk on either side (30 December 2026)

Reopened the large town on Crumpet Street. Listened, waited for a pause
and asked what people had seen. Gisela said she'd seen Grace give a small
smile. Asked who she'd talked to and she remembered Grace checking on
her. Others came and went between the two questions.

In a day alone, seed 5 village recorded 107 conversation events and no
group questions. A townsperson could choose to listen, or ask a group
and have a different neighbour answer, only for the small talk code to
discard the turn. It expected the person they first approached to reply.
Nearby staff also had to stand on exactly the same square to start talking.

Previous terminal, view and catalog short runs passed. Two simulation
runs stopped with exit 143 without a result. The earlier shopping run
was still going.

Free chats and quiet moments between staff now consider the nearby
group before the ordinary exchange. A diagonal neighbour can be part
of it before anyone walks closer. Listening uses a turn without
counting as a chat. If another neighbour answers, the people who spoke
remember the chat. A call or visit meant for one person stays personal.

Build, vet and focused short tests for standing groups, a third
neighbour answering, listening, complaints and seated talk passed.
The village repeated the same counts. The 25-person town with seed 7
had both a group question and an invitation to speak by midmorning.

In seed 7 with 25 residents over 1,440 minutes, 72 conversation events
included two open group questions and one invitation to speak. Five
more were separate table exchanges. The first two group replies had
little to offer. At 20:23 a question about what people had heard got
“Miriam Mendes told me they saw Neha Barros practise yo-yo.” The eight
listen events do not distinguish ordinary listening from close attention.
These counts are for the change to who gets to answer, before the
following change to hearing two speakers.

A server between two pairs is in reach of both. The old list of
interruptions kept only the last person heard, and a public group
question could pass without anyone else remembering it. Keep each
speaker heard last turn once, inside the existing Interrupt list.
Remember the public question, keeping a quiet word private. Check
who's still there when the listener takes their turn. Ordinary group
questions go to everyone nearby. One turn still gives one action.

Checked with a listener between two standing pairs in a large town.
Either public speaker could be interrupted. A quiet remark stayed
private and a person who fell asleep dropped off the list. This was
a simulation test, not a staffed bar played by hand. Repeated the
Crumpet Street conversation in the terminal, saved and reopened it.
Ran the 25-person day again with both changes, got the same counts
and reopened the save. Two days in different towns aren't enough
to pick a new frequency. Group talk is still sparse in these runs.

Build, vet and focused short tests passed, including both sides,
small talk, families, listening, interruptions and complaints.
The broader simulation short run started in listeners-short.log under
/tmp/tmp.LZL1g2baRe. It and the earlier shopping simulation run were
still pending at handover.

### Gatherings and a barkeep shift (31 December 2026)

The shopping short run passed. The later simulation run failed
TestTownsfolkCallOnTheBereaved. Two towns had a caller where the test
expected at least three. The first isolated repeat gave the same result.

Played seed 7, 25 residents, Midwest, job 2, from 08:48 to 16:10.
Opened the optional work game, saved and reopened. The numbered board
had disappeared and “3” wasn't understood. Typing “work 3” worked.
Finished the five moves, took a toilet break and washed. “Carry on”
tried to serve from the washstand and forgot the task. Replanning
the shift walked back to the counter. At 11:30 helped Simone with a
stuck window, then resumed, ate lunch and worked until 16:10. At that
point Simone was one square west and Arturo was several squares away
to the southeast, so both were visible but only Simone was in reach.

The terminal now shows the work board on reopening, accepts its printed
move numbers and sends resumed work through the ordinary shift planner
so the walk back to the station happens.

Build, vet and focused short tests passed. The new barkeep test
reopened the board, completed it by number, took the break and
resumed at the post through Simone's request. The broader terminal
run started in shiftboard-short.log under /tmp/tmp.LZL1g2baRe.

### How often residents can talk in a group

Counted once at the start of each minute during four unattended
1,440-minute days. A minute counts once for the town if at least one
awake resident could see two other responsive residents on their square
or a touching square. Excludes the player and special street characters.
A long gathering contributes many minutes. The last column counts open
questions and invitations to speak, excluding ordinary table asides.

| Town | Seed | Minutes with a gathering | Open questions | Invitations |
| --- | ---: | ---: | ---: | ---: |
| Village | 5 | 0 | 0 | 0 |
| Village | 42 | 142 | 3 | 0 |
| 25 residents | 7 | 737 | 2 | 1 |
| 25 residents | 19 | 602 | 0 | 0 |

Temporary counters in a separate build of the day runner recorded
160 and 195 times respectively that a resident in a group in the two
larger towns considered starting small talk. Of those, 137 and 169
found nobody eligible. The same speaker can consider several listeners.
Of 354 and 360 familiar candidates, 324 and 333 were still within the
usual four to eight hours between chats without shared news. The group
choice comes after choosing an individual. It also has its own seeded
chance, checks for someone busy and can give way to listening. These
figures describe four days, not a target rate for every town.

Replayed the barkeep shift with the fix. Saved with 58 in hand,
reopened and used 3, 3, 4, 4, 4. Washed after the break, carried on
and walked back to the counter. Helped Simone, ate and finished at
16:10. This was terminal play. No browser or screen reader check here.

Four further days before changing the rule gave these counts.

| Town | Seed | Minutes with a gathering | Open questions | Invitations |
| --- | ---: | ---: | ---: | ---: |
| Village | 3 | 0 | 0 | 0 |
| Village | 11 | 51 | 0 | 2 |
| 25 residents | 4 | 536 | 1 | 2 |
| 25 residents | 9 | 277 | 0 | 1 |

Owner decision, 31 December. Let a newcomer open a conversation with
a pair. Keep the pause for private chats and repeated group questions.
The terminal short run passed.

### Checking visits after group talk changed

Both isolated repeats failed. In the original twelve towns, two
deaths went undiscovered within the test window and eight of the
remaining ten people lived alone. Both shared households received
callers. With the simulation from 53f0538b, seed 9 also discovered
the death in time. Discovery can be missed. Keep all twelve towns,
and sample extra shared households when fewer than four can be
checked. Still require visits in at least three towns and at least
four different replies. No changes to deaths, grief or visit rates.

The expanded visit and grief checks passed in 241 seconds before the
newcomer change. The earlier simulation comparison also passed the old
test, with the extra discovery in seed 9.

### A new voice in a group (31 December)

If the usual chat draw succeeds but nobody is available for a private
chat, someone who knows a nearby listener can try a public question.
A pair counts as recent if they spoke to each other more recently than
either spoke to the newcomer and are still within their chat pause.
Both must be free and visible to the newcomer. This opening doesn't
reset their private chats. The speaker remembers the nearby group in
the save. Another automatic question between those same people waits
for the usual seeded pause. Listening, private words and questions
chosen by the player remain available under their existing rules.

Repeated the eight days with the same temporary counters. Gathering
minutes stayed the same in each town. Counts below combine open
questions and invitations, excluding the separate table exchanges.

| Town | Seed | Before | After |
| --- | ---: | ---: | ---: |
| Village | 3 | 0 | 0 |
| Village | 5 | 0 | 0 |
| Village | 11 | 2 | 1 |
| Village | 42 | 3 | 1 |
| 25 residents | 4 | 3 | 3 |
| 25 residents | 7 | 3 | 6 |
| 25 residents | 9 | 1 | 1 |
| 25 residents | 19 | 0 | 1 |

Open questions went from six to eight and invitations from six to
five. Both villages where groups formed had fewer repeat openings.
The four bigger towns had eleven exchanges between them, up from
seven. These are short samples. A village can still go a whole day
without three residents in reach.

Build, vet and focused short tests passed, including a newcomer with
two recent private chats, the pause in both directions, conversations
on both sides, listening, family talk and a day of small talk with
save and restore. The broader simulation run is in group-open-short.log
under /tmp/tmp.LZL1g2baRe.

Ran seed 7 again into a separate save, reopened it and took another
turn. It had the same six group exchanges. The first three had little
news. One of the later replies quoted the exact question back.

The listener now skips a memory that would repeat the same question
and looks for another reply. Replayed seed 7 for a day. At 21:44,
“Have you had a chance to talk with anyone lately?” got “I heard you
check in on Odette Barros. They said they felt fine.” The earlier
three exchanges still had little news.

Build, vet and the focused group tests passed, including the repeat
question check. The visit, grief and looking checks passed together
in 300 seconds with the newcomer rule. The broader simulation short
run started before the reply fix and was still running at handover.

### Planning a shift from Play (31 December)

At the workplace, Work moves out of Go somewhere and onto the first
level. Away from it, Go to work replaces duplicate walking directions
to the same business. Fast travel still has its own meaning. Picking
a pace or the daily game returns to the block list, including when
the label hasn't changed. Settings → How turns are told now mentions
{} in the hint and the switch. The setting was there all along.

Build, vet and focused terminal and page short tests passed, including
the barkeep, shift menu, game selection and braces saved with a town.

### Home reading and Play messages (31 December)

In a new seed 7 town, reading at home gave “Wash Day”, a short poem
about a shirt blowing off the line. Six original CC0 poems are in
richer_words.sql. Each home has a seeded starting page and each reader
has their own bookmark. Older saves use their own short verses without
the door introductions. Books and recipes keep their usual pages.
Rebuilt and checked the catalog. The lexicon short tests passed.

A separate Chromium session confirmed that the small desktop map
had no second Play button and that the {} switch was visible under
How turns are told. In the big map I chose hard, easy, hard and easy
in sequence. All four choices returned to Plan my shift. Work was on
the first level after reaching the tavern.

### Keeping the story beside the map

Play used to stop at the first numbered result and replace a reply
with an empty panel on refresh. It now keeps the words through a
refresh, shows messages from map turns as the terminal receives them
and keeps text after conversation choices. A command reuses the menu
it received. A walk skips intermediate menu requests until it stops.
The small desktop map already shows Play, so its spare button is gone.

In Chromium the small map stayed in Plan my shift after choosing
the existing effort. The same check passed at 390 pixels wide in a
fresh game. An earlier test tried to find Work under Go somewhere
with a saved character at work. The new direct route was visible in
the tavern. Look here showed the room and the map. A wait on the map
said “You wait and let the time pass.” in both Play and Terminal.
The two Node tests for planning and numbered replies passed. No real
screen reader check or measured speed comparison.

The final desktop walk home took four map turns. Both panes ended
with the same description of the room through the cupboard to the
southeast. Five menu requests were seen over that check including
arrival and refresh. Build, vet and page short tests passed.

### Group questions with something to say (31 December)

Residents now use readiness to speak alongside carefulness when
deciding whether to open a chat to the group. Private pauses, the
newcomer rule, quiet words and the option to stay silent still apply.
For open questions and waiting for a gap, a speaker needs a report
of their own to prompt a gossip question, or a sound they listened
to for a sound question. Otherwise they ask about sights or recent
talk. A direct invitation keeps its chosen topic. Nobody looks into
a listener's memories to guarantee an answer.

Ran one day per seed with the previous build and again with the
change, then checked each kind of exchange in a separate run. Counts
exclude private remarks and table asides.

| Town | Seeds in order | Before | After |
| --- | --- | --- | --- |
| Village | 3, 5, 11, 42 | 0, 0, 1, 1 | 0, 0, 1, 1 |
| 25 residents | 4, 7, 9, 19 | 3, 6, 1, 1 | 8, 10, 3, 4 |

Open questions rose from 8 to 14 and invitations from 5 to 13.
Reading the actual replies, 4 of 13 originally and 15 of 27 now
reported an incident, remark or observation. The rest were blank,
declined or had no news. Counting any overheard voice as a report
gave 12 concrete answers in the first trial. Requiring a report
improved three, including a small smile noticed in village 42.
The increase in frequency was entirely in the bigger towns. Several
answers are still brief observations about faces. Eight days are
a sample, not a promise about any particular shift.

Build, vet and focused short tests passed for groups, small talk,
reading and older shelves. A new test initially tried to clear an
uninitialised notebook. Removed that unnecessary setup and reran it.
The previous broad simulation short run is still running.

### One walking button for work

The broader terminal run caught TestTheMenuHoldsEveryAction. Removing
the duplicate shop walk had removed its literal door command too. The
single Go to work button now uses that command where available.
Build, vet, menu coverage, the route to work, the everyday menu and
the shift menu all passed on rerun. In Chromium, from outside in seed
7, Go to work walked into the tavern and Work appeared at the top
level. The broader terminal rerun is in door-short.log alongside
group-open-short.log in /tmp/tmp.LZL1g2baRe. Both still pending.

### The copy launched by the desktop icon (31 December)

The terminal rerun passed in 363 seconds. The desktop shortcut runs
the main checkout’s sloptown executable with play. That file still
reported d1aaef68 with local changes. The last browser checks used
separate binaries. In a disposable seed 7 save inside the tavern,
the desktop binary put Work under Go somewhere and sent the player
back to Play after changing block 1. For future desktop handovers,
rebuild the executable the shortcut names and check its revision
after committing. Test with a separate configuration and save.

The owner wants poems at home. Removed the etiquette passages and
their word lists. An empty poetry shelf no longer falls back to prose.
More poems and openly licensed short stories wait for the library.

Rebuild and catalog check, build, vet, lexicon short tests and focused
reading, older save and menu tests passed. With the replacement build
in Chromium, the same save offered Work directly and stayed in Plan
my shift through hard, easy, hard and easy. A second old-build save
gave a poem about planting an oak at home. The earlier broad simulation
run had not reported a result at this check.

### Village circles and the two street regulars (31 December)

The earlier counts missed the two street regulars. They had their
own routines and were outside the search for a private chat. They
can now open a public conversation with two free neighbours. A
villager without a familiar chat lined up can include them too.
Keep the existing willingness to start talking, the group's pause,
and the choice to keep quiet. No automatic answer for the player.

Ran one whole day before and after in villages 3, 5, 11, 42, 1, 2,
4 and 6. Counting each minute with a visible, awake resident beside
two others once, including diagonals, gave 0, 0, 65, 172, 28, 554,
83 and 91 before. Only seed 4 changed, to 84. Public exchanges rose
from five to seven, both additions in seed 4. One resident drew the
clerk in and the guest later opened a question. One private question
in each run is excluded. Two villages never formed a trio. Finding
company remains a separate issue from speaking once together.

The previous terminal short run passed in 363 seconds. The older
simulation run ended with status 143 without a test result.
Build, vet and the focused short conversation and observation tests passed, including a Hard village.

### Finding activities on Hard (31 December)

Free time → Things to try (how to play free time) names the packs
in this save and explains how to get started. It uses the same help
allowance as other subjects. Opening a menu is still free. The
guide includes dating and games, and directions for building,
boxing, collecting bugs, magic and mysteries when applicable.

Free time → Building groups current options. At the open council
hall, each application shows the actual house design before you
choose. Reading those labels costs nothing. Once approved, the
plan can be reviewed from the menu. Fight night sign-up is near
the top of Free time when offered. Dates still need mutual free
time and interest. A worker's shared outings currently wait until
their shift ends, even if it starts much later in the day.

Build, vet and focused short tests passed. In Hard villages all
14 pack directories started individually with required dependencies
and appeared in the guide. The menu checks cover the shared command
paths. Separate simulation tests covered plans, residents applying
and building, players and residents boxing and casual dates. In a
fresh Hard seed 42 village with Building, checked the guide in the
terminal and after reopening in Chromium. It named the community hall.
This checks discovery and startup. Still to check every activity in
play, including combinations, long-running resident use and smaller
towns. Fight night currently needs four eligible residents and puts
all four on the card, leaving no spare opponent in some villages.

### Getting to work and leaving blocks on automatic (31 December)

The previous broad short runs passed, terminal in 221 seconds and
simulation in 3,938 seconds. The owner wants a reminder near shift
time and a seeded choice when a block is left alone.

The reminder uses the planned commute and the existing margin before
work. At home it points outside first. At work it marks Work, the
planner, Start and the unchosen blocks. The page uses a short wiggle
and keeps a still mark for reduced motion or animations off. Starting
a shift remains a choice, including starting late. The worker, day,
block and town seed give the same automatic pace in the preview and
during work, including after a late start. A manual pace wins. The
daily game stays optional. Completed shifts clear their selections.
This is local play. Multiplayer synchronisation is still ahead.

Build, vet, focused simulation and terminal short checks, view short
tests and JavaScript syntax passed. In Chromium on a copy of the
tavern save at 08:47, the 08:48 shift offered hard, normal, easy,
easy. Choosing normal for the first left three automatic marks.
Starting exposed the ordinary menu while the shift was running.

### Reading a shift in Play (31 December)

During automatic work the page now shows the current block, its pace
and end time, or lunch, with Step in. The ordinary choices return at
a stop. A click arriving just after a question cannot answer it.
Play keeps the terminal colours, separates events and filters the
numbered follow-up choices already shown as buttons. Unrelated numbered
results stay. The first request for the menu could arrive before work
copied the selected pace. Read the selection directly for the heading.

In Chromium on a disposable seed 7 tavern shift, changed block one
from automatic hard to normal, started, stepped in and resumed.
Both headings showed normal until 10:16. Simone asked for help
with a stuck window and the panel offered Pitch in and Carry on.
On the street Go to work appeared on the first level. Checked the
animation with animations on and its absence with reduced motion.
The shift label remains visible without hovering. No screen reader
or networked multiplayer run. The browser run stopped at the request.

Build, vet, JavaScript syntax and both JavaScript test files, view
short tests and focused terminal checks passed, including a day in
blocks, a courier, a barkeep and saving during a shift. The broader
terminal and simulation short runs for this change go to
/tmp/tmp.LZL1g2baRe/work-blocks-short.log.

### A whole shift with lunch (31 December)

The previous short runs passed for the terminal (204 seconds) and
simulation (3,400 seconds). Played the seed 7 Midwest tavern job in
Chromium from an 08:47 copy, using Play. Picked normal for the first
block and kept the other three automatic. No game selected. The only
decision during work was Simone's stuck window at 11:30. Picked Pitch
in and Carry on. An ordinary toilet trip needed no input. Lunch ran
from 11:44 to 12:29 with one meal and 44 minutes waiting, checked in
the save. Finished at 16:10. The first run took about 39 seconds
including button delays. The automatic pace felt quick enough to
miss a heading.

Play still said Lunch at 12:51 during service. The clock now carries
the current shift heading between menu updates. Incoming story text
also checks for instructions already shown on buttons. On the repeat
run lunch showed at 11:44 and the first sample of block three was
12:31. The heading describes the next planned minute, so it can
appear a minute before the boundary.

Build, vet, JavaScript syntax and tests, view short tests and focused
terminal shift, activity and menu checks passed.

The last wait runs payroll. The closing line now includes the current
balance. The change across the day can include other transactions,
so the game doesn't label it all as wages. No extra turn or button.
Checked the courier finish in the terminal test. Played the tavern
shift again with the page buttons. Block three appeared at 12:29.
Play and the reopened save both gave 213 thimbles at 16:10.
Build, vet, view and focused terminal short tests passed again.

Seven Play clicks from Work, including three to open menus. Four
commands went to the game. Those set the pace, started work, helped
Simone and resumed. Lunch took no clicks. This run began inside the
tavern and excluded the commute, optional game and multiplayer.

Both complete short package runs passed (terminal 167 seconds, view cached).

### Finding group talk on a crowded square (31 December)

Owner priority: check that existing play is reachable for residents
and players before adding features. For each activity, check the
button path, typed command, resident behaviour and real conditions
on Hard. Record what was actually tried. The wider audit is open.

The clicked square looked up commands under individual names. A
question for everyone has no named target. What's near me now lists
Talk to the group and Listen when a group is available. Play shows
them directly on your square and on neighbouring people, including
diagonals. People still leads there and the typed command is
`talk to the group`. No table required. The ordinary Listen action
takes a turn and can catch speech then. It doesn't replay earlier
remarks. The group choices can include following the talk, waiting
for a pause or interrupting a speaker heard last turn. Joining means
taking a turn in the local group. There isn't a continuing discussion
you can select by subject.

Checked two disposable saves in Chromium. Sitting with Sven and Caspian
on the exit square gave both actions beside Go out. Caspian talked
over the question. On Crumpet Street, waiting for a pause got a reply
from Gisela. In a separate 140-turn Listen run there, the save recorded
118 conversation events town-wide, including six public questions
and five invitations to speak. Three exchanges appeared in earshot.
One was Suzu drawing Mohan in, reported as one person speaking to
another. Group activity can still sound like a private chat. Don't
infer how often any one gathering talks from the town total.

Build, vet, both JavaScript test files, the view and terminal short
tests and eight focused simulation tests passed. These include public
voices on both sides of a counter and keeping quiet remarks private.

### Hearing a group and joining in (31 December)

Public questions, interruptions and invitations to speak now sound
different from a conversation between two people. Overhearing no
longer quotes a quiet question to one person. The existing rules
for who speaks, who hears and how often they talk stay in place.

After a public question the character heard, Join the group opens
the usual group choices. It's on Play, under People, in What's near me,
on the nearby squares and in Look around so Listen can lead straight
there. The terminal gives the command. The invitation lasts until the
next turn. The speaker and at least one other person must still be
nearby. After that, Talk to the group still works with enough company.

The first repeat on Crumpet Street showed why checking for both
speakers was too strict. Mohan answered Suzu and walked away during
the same minute. Suzu still had a group. Keep the same test for the
speaker as Interrupt uses.

Reopened copies of the earlier street save one minute before the
exchange. Both the terminal and Chromium showed Suzu drawing Mohan
into the group. Look around → Listen offered Join the group directly.
Waited for a pause and asked what people had heard. Suzu answered
with what Mohan had just said about Meera. This is the existing
conversation memory at work. Joining doesn't guarantee an answer
or reserve an ongoing thread.

Build, vet, catalog rebuild and check, the lexicon short tests and
focused terminal and simulation checks passed. Tested private words,
the next turn, the answerer leaving and the speaker leaving. Broader
short runs for the terminal and simulation started in the background
with output in /tmp/tmp.LZL1g2baRe/joingroup-short.log.

## Finding Building on Hard

The previous group conversation checks finished. The terminal short
tests passed in 225 seconds and the simulation short tests in 3,724.

In a Hard village the guide named the community hall and typing its
name worked from home, but the menu left it out until you saw the
door. Building also disappeared while the council had your request.

With the Building pack on, open Free time → Building. Before opening
time you can wait. During opening hours you can walk to the public
hall even on a first visit. The walk and the wait can still be
interrupted. Looking at the menu doesn't add a place to your map.
At the hall the choices use the current time to show the drawings.
Check back for the next meeting, a refusal or the way to your plot.
Review the design separately from changing it. Council votes, spare
land, supplies and daylight still matter on every difficulty.

Checked two Hard villages in isolated saves. In Chromium on seed 42,
waited for 9 am, chose Visit the community hall and saw three designs
with materials and rooms. Asked for a one-room oak house. Building
showed Sunday 7 March at 19:26. A separate terminal application on
that seed lost the vote. On seed 14 the council approved a two-room
steel house. Reopened the save, walked from the hall with Go to my
plot and chose Build for the day. The first attempt fell down and hurt
the character's hand. Confirmed the interruption in the terminal too.
Ask neighbours to help now groups the three possible days together.

In a separate Hard seed 42 village a resident applied independently
on day 10 for three rooms and a porch. The council refused on day 21.
No house went up from that application. The large-town tests separately
covered deciding to build, walking to apply, saving the application,
finishing an approved house from the last stage and moving in.

Build, vet and all 12 focused short tests passed, including checking
that looking leaves the town alone. The broader terminal and simulation
short runs started in the background. See
~/.cache/sloptown-builder-check/builder-short.log.

## Hard pack follow-up

The broader terminal run found that the Building guide check still
expected “ask for a plot” in the middle of a sentence. It failed twice
in isolation. Made the opening-hours instruction explicit and kept the
check. Build, vet, every pack's startup test and the Hard Building menu
test passed. The earlier simulation run was still going at this point.

## Brawler on Hard

A village used to need four eligible fighters to put on a single
night and would book all four. With two eligible residents there
can be one bout. With three or four and a possible walk-in opponent,
one resident can come as a spare. Work, grief, injury and the other
trip rules still apply. Nobody signs the player up automatically.

After the public announcement, choose Free time → Go to fight night
or type `go to fight night`. The walk leads inside or to the outdoor
ring, as announced. At the ring use Free time → Put my name down
to box. Someone eligible must actually be there and free. The
agreed bout is for fists. Magic belongs in ordinary fights when
both packs are on.

Build, vet, the catalog rebuild and check, the Hard village test,
the whole fight night and purse tests, the shared menu and every
pack's startup checks passed. The small-card check found a free
opponent on village seed 3. It put the two people at the ring to
check eligibility separately from the walk.

### Magic with Brawler

Compared main with arcade-underslop at 8c0cc517. Kept the town in
turns and the separate arcade in first person, as agreed in mods.md.
Followed the arcade's later owner decisions where the old town
numbers differ. Free time → Magic works before trouble starts. Fight
→ Magic offers the same powers during a street fight. The menu
uses the character's own kind and legal choices on Hard.

Use a combat turn for one second of a power. Fire has 30 turns at
double pace. Switching to triple pace spends the remaining time
three times as fast. Gas flies for 20 and Electric reaches 100 feet.
Changing during a power cuts it short and starts the four-turn wait.
Cycling without casting is free. Switching after casting sets a
four-turn wait for the next change after another cast. Slop sets
mana aside, protects a full-health person from a single lethal hit
and bursts within 25 feet in sight. The shield recovers three points
in four turns, three times as fast guarding, after the hit delay.
These apply to both sides. Townsfolk can also choose powers when
fighting, including closing distance and keeping out of reach.

Build, vet, focused short checks for combat, the menu and all pack
starts passed. Chromium on Hard seed 42 with both packs let me change
from Ice to Fire and use both speeds. No arcade files changed.

### An errand after a fight

On Hard village seed 42 with Brawler and Magic, a fight left Viola
down. Two copies of the seventh day's save refused to open because
she'd given an errand on day two. Loading now checks that the giver
is a person. Their present ability to speak has no bearing on that
old request. A copy opened, advanced a turn and saved again. The
previous broad run stopped before reporting a simulation result.

### When a boxer doesn't arrive

On Saturday on the same Hard seed, I reached the ring at 7.50 pm.
Both locals were booked and one never came. The bout fell through.
Now a walk-in can take the empty place once the bout is due, before
the call or any bets. On the second play I signed up at 8.11 pm
against Laura Vega and betting opened. Build, vet, the missing
boxer test and the errand save and restore test passed.

### Spell reach and the Hard playthrough

On reopening the fight night save the bout started. Laura swung,
missed, then broke through my Ice shield. I saved and reopened
during the bout, hit back, tried a heavy blow, guarded and gave in.
Laura won and held out a hand at 8.33 pm. With both packs on,
boxing still has passive shields. Nobody can cast in the ring.

The town measures five feet per square. Fire's nine sparks fade
with distance out to 90 feet and light Gas. Electric grows stronger
at range and reaches 300 feet. Gas reaches 160 feet and bursts
within eight feet. Water, Ice and Slop reach 150 feet. Ice catches
opponents sharing a square. Slop splashes within six feet and can
heal the caster once in three turns. A shield that takes the whole
hit keeps off a chill or soaking. Secondary damage from spells
only hits people already fighting the caster. A Slop guard burst
is still dangerous to anyone nearby.

These are two implementations. Town turns resolve a shot at a
person, using the centred hit for a successful volley. They don't
track each spark, wall bounces, height, momentum or the time a
projectile spends in flight. The arcade's kill unlocks don't gate
the town's six choices. The two modes don't exchange a live fight.

Build, vet and 21 focused short tests passed, including all pack
starts, both terminal fights, six choices on Hard, range, shield
effects, splash healing and restore. In 18 staged matchups run
12 times each on seed 42 the townsfolk used powers, spells and
changes of kind. These trials check choices during a fight. They
don't measure how often residents start fights in ordinary play.
The wider package checks still need their final result.

### Follow-up on Hard combat

The wide terminal and storage checks passed. The simulation run's
only failure was the register of fixed numbers. Replaced two retired
shield entries with the six current timing rules. Build, vet and the
register check passed.

### Talking to the group

A public speaker can offer help, ask what's on people's minds
when thoughtful, or tell a joke that needs no private history.
Residents draw from the same choices. The group menu now offers
Talk to one person in place of the empty leads detour. It ends
group talk and opens the ordinary conversation with that person.
Build, vet and focused checks passed for public questions on Hard,
residents, listening, joining and switching to one person.

### Finding powers before a fight

Combat and magic is now on Play when both packs are active. This
supersedes Free time → Magic. Change magic shows the kind in use.
Switch to Fire and choose Use fire speed, then pick a destination
on the map. The next press offers triple speed. Gas can fly outdoors.
Electric needs a visible landing. Water and Ice work through hits
and shields. Slop bursts on defence. A fight in progress keeps Fight.

Choose a nearby name in Combat (with both packs, Combat and magic)
to see legal blows and spells. The menu asks before starting trouble,
with cancellation first and a warning about reputation. During a
fight only a new target needs confirmation. Typing a complete command
still counts as deliberate. Boxing remains under Free time.

On Hard in Chromium I switched from Ice to Fire before a fight and
used speed. I saw the next speed and a nearby resident in the same
list. The active packs belong to the save. Adding a pack to disk
doesn't turn it on in an existing town.
Build, vet and the menu, combat, cancellation and pack start tests passed.

### Colours on Play

Play uses the terminal's colour setting and the selected palette
for people, places, speech, commands and warnings. The labels stay
plain for matching and reading aloud. Checked in Chromium on copies
of two saves. I changed to Gas, flew and landed. I also used Fire,
opened a cast at Lorenzo and cancelled without submitting a spell.
On Crumpet Street I listened, joined the group and opened Suzu's
full conversation menu. Build, vet, page tests and focused terminal
checks passed after limiting speech colour to actual lines.

### Waiting for a pause

The first browser run also showed an introverted speaker still had
only the four old questions when waiting for a gap among strangers.
The everyday choices now work through a pause too. On a copy of
the Crumpet Street save I listened and joined. I offered help and
Suzu replied “Not right now, thanks.” The offer moved to Already
asked. Confirmed the same exchange from the terminal. Build, vet,
focused group and combat checks, and both page script tests passed.
The wider simulation and terminal checks need a fresh run after
these changes. A real screen reader hasn't been tried.

### Brawler and Magic together on Hard

Played from fresh village saves with both packs on. From the street
after a 90-minute wait in seeds 1–24 and a further wait of up to 210
minutes in seeds 1–18, I tried the listed targets on a separate
copy. I alternated casting and guarding for up to six pairs of turns.
Five of the twelve encounters had return attacks. These were short
windows, sometimes cut off by lost sight or arrest. The count isn't
a rate for the whole town.

* Seed 14. Kamila Eriksen answered Ice twice with Water, then used
  Slop after losing her shield. A final Ice hit brought her down.
* Seed 17. Yara Gupta cast Gas, tried a punch, flew and cast three
  more times. My Electric shield broke and I was bruised. Flight was
  the only active movement power I saw in the twelve encounters.
* Seed 6. Inaya Halvorsen closed in for seven turns before using
  Fire and a punch. When I waited eight extra turns before the first
  shot she switched from Fire to Gas against Electric, flew and kept
  casting. Those timing checks are separate from the twelve.

Checking the chase showed a separate problem. Even with Fire speed
already active, someone closing for a punch used a single walking
step. They now use the player's approach when quickened and in
sight, stopping within reach. The old step remains for blocked sight.
No change to who fights back or to how often powers are picked.

Replaying all twelve from the same saves on the new build gave
identical text. A separate chase test checks double and triple
speed and stopping short of the opponent. Its first run got a wait
because the resident was on a break. Starting off break fixed the
test. Build, vet and focused short fight and magic checks passed.
The earlier terminal and page short tests passed. The wider
simulation check is still running.

### Choosing powers on Hard

The earlier short run passed for the terminal, page and simulation.
The separate run after the Fire chase fix started when that finished.

Only two of the twelve targets started with Electric. Neither returned
an attack. The old decision required Electric, a distant target, at
least as much fighting practice as magic, an open landing beside the
target and a favourable roll. A nearby Electric caster never tried to
get clear for a better shot while fighting back.

The developer command `sloptown fights -n 30` now splits successful
power uses by kind without counting extra turns. Before changing the
choices, the other figures matched the old report exactly. These are
staged fights on copies of a town, separate from the street games.
At seed 42, the twelve magic situations (360 fights) gave 78 teleports,
5 flights and 91 bursts of speed. Build, vet, the simulation trial
test and focused terminal fight checks passed.

Electric casters with more practice in magic than fighting now look
for a clear landing beyond punching distance with a line back to
their opponent. A fighter better with their fists can cast Electric
to set up a teleport, then check the landing again on their next
turn. They weigh how long walking would take and avoid rushing a
flying opponent. Fire speed is for longer approaches. Gas casters
can fly when crowded outside and keep their flight while casting.
Kind changes and powers still use the ordinary waits. These decisions
apply after someone chooses to fight back. Calling for help and
getting away are still possible.

Replayed the twelve starts. Still one flight and no teleports there.
For closer encounters I waited up to 105 more minutes after the early
street saves, then used walk to before attacking the first listed
target in village seeds 2, 3, 6, 10, 14, 16, 17, 18 and 21 on Hard.
Same nine starts before and after. Two flights both times, teleports
up from none to two. Abebe Moretti teleported clear and broke my
shield with lightning. Khadija Falk appeared to the east while
someone shouted for help. Yara Gupta and Itzel Mendes both flew.

The same 360 staged fights now gave 79 teleports, 5 flights and
60 bursts of speed. In the distant caster against fists trial,
checking sight and spell reach before choosing took rejected moves
from 8.8 per fight to none. Walking closer still takes turns. Gas
against Electric and Electric against Ice still recorded occasional
refusals. The report counts them even when walking replaces the
rejected move. No estimate here of how often a fight starts.

Build, vet and focused short checks passed, including the two
directions of teleport, its cooldown, flying and casting from the
air. Wider terminal checks started. The new simulation short run
is queued behind the previous Fire check to keep memory use down.

### Finding Combat on Play

An ordinary attack could be available beside someone while the
menu hid Combat because the town lacked Brawler. Play and the
terminal now list Combat for valid targets in those towns too.
The warning stays. Brawler with Magic still offers Combat and
magic, and Fight takes over during a fight. Build, vet and focused
short combat and menu tests passed.

### Resizing the game page

Removed the Walk or wait box. The action list starts at the top.
Your things is above the map. Click a square and press Enter to
walk, or use Go somewhere → One step. Space waits, as does Free
time → Wait or plan. The standalone map page keeps a compact
step and wait choice. Keyboard reminders are under Map key.

Drag the short handles between columns, between the two maps or
between actions and Around you. Tab to a handle and use the arrow
keys for the same adjustment. Double-click a handle or press Home
on it to reset that split. The browser remembers proportions for
each layout, including when a game or belongings are open. Narrow
screens still use tabs. Tiles use one size for both dimensions and
the map keeps the character in view when its panel changes size.

Checked in headless Chromium at 1540 and 390 pixels wide on isolated
Hard village saves. Opened Combat → Rania Phan without packs and
Combat and magic with both packs. Tried the dividers, keyboard
adjustment, reset, reload, belongings, big map and phone tabs.
After dragging, a click selected the intended square. Indoor tiles
measured 46 by 46, 112 by 112 and 68 by 68. No real screen reader
or physical touch device tried. Build, vet, view short tests and
six page script tests passed. The earlier background terminal
process ended without results. A fresh terminal short run started.

### Fighting with buttons on Hard

The fresh terminal short run passed in 343 seconds. Pushed the
Combat and panel commits. Played in Chromium on copies of Hard
village saves with Brawler and Magic. All moves used page buttons.

* Seed 14. Combat and magic → Kamila Eriksen → cast → Cancel
  spent no turn. Confirming instead cast Ice. Defending sent me
  back to the main menu and the desktop Play column left the
  result in Terminal. Focus fell back to the page.
* Repeated after the fix. The next Fight choices now open directly
  using the current targets. The heading gets focus, the result
  appears in colour beside the buttons and the confirmation is
  never restored. Four consecutive guards took four clicks instead
  of eight. At phone width I switched to Gas, flew, cast, lost my
  shield and got home. When casting stopped being available the
  menu didn't explain why. Long turns still need scrolling.
* Seed 17, big map. Yara Gupta flew. I switched from Electric to
  Fire and cast twice. Yara went down needing the hospital. I
  could shout for help. Under Yara I found examine and rob only.
  The automatic carry in care.go excludes the player. A direct way
  for the player to help needs a separate decision.

At 1540 by 790 and 390 by 760 checked the browser's accessibility
tree, including the warning, button names and live result. On the
light pink desktop theme the sampled Fight buttons were 44 pixels
high with text contrast of at least 6.46 to 1. No physical phone,
other palettes or real screen reader tried in this pass. Build,
vet, view short tests and all seven page script tests passed. The
earlier Fire simulation short run was still going after an hour.

### The candy store and the fight buttons

The earlier Fire simulation short run finished successfully in 4,305
seconds. The layout terminal run passed. The other tactics terminal log
was empty, so it doesn't count as a pass.

* Step in paused automatic work. The button now says that and explains
  how to resume. Command notes keep their // and stay visible without
  hovering, unless the player turned tips off. Text faces were already
  the default. Keep an explicit choice of pictures, both or neither.
* The small map used to keep the last reply when the terminal was
  visible. Carry the current coloured reply through both layouts,
  including later lines of an automatic shift. Keep text faces together
  in buttons and coloured lines. Long battle reports scroll separately
  so the actions remain within reach. View short tests and seven page
  checks passed. Terminal short tests began alongside this work.

* Hospital help already existed, with a strength requirement and no
  named target. A free helper can now offer assistance to a visible,
  downed neighbour within reach. The player chooses the person in Play
  or on the square and uses Continue to hospital for each step. The
  automatic search for a willing strong passer-by remains. Tested on
  Hard from the hospital door through admission with a weak helper.
  The first test checked an obsolete town after submitting its move.
  Reading the coordinator's current town fixed the test.
* Zero shield explains missing mana in the battle report. With both
  Brawler and Magic enabled, Go somewhere also leads to Movement powers
  outside a fight. The Combat hint says which packs are needed otherwise.
  A save keeps its original packs.

### Combat sports in Free time

In a Brawler town choose Free time → Games and sport → Combat sports
or type `combat sport 2` through `combat sport 5`. Choose a move by
number or button. Leave ends the match. Like the job arcade, practice
takes no town time and isn't saved. A private copy uses the fight trial
rules. You play yourself. Teammates and opponents choose their own moves.
After a knockout you can watch the others finish. Teams have equal
numbers, without promises about equal ability. In a small village named
arcade doubles fill missing places. You can start from anywhere.

All four sizes reached a result. Tests checked the town snapshot stayed
identical and rejected a move against yourself. In the Hard village
(seed 17, Brawler and Magic) played 2 against 2 with the small map
buttons. Two casts, a missed heavy blow and Farida's Gas knocked me out.
Watched Bo keep fighting until round eight. Started 5 against 5 with the
big map and left. Outside practice, switched to Gas and flew from
Movement powers. The five-a-side list is long.

Terminal short tests passed in 239 seconds. One overlapping build read
the command loop before the new menu file was included. A fresh build,
vet and focused menu, page, hospital, casting and practice tests passed.
The live rematch exposed a further issue. A toilet break could hide
emergency help, and an unconscious fighter got advice to hit back.

Follow-up on Hard. An ordinary toilet need can wait for emergency
assistance. The Fight list now offers help directly, and a downed
fighter no longer gets mana advice. Played the rematch in Chromium
from the same save. Yara flew, fell to Fire, then came with me to
the cottage hospital via Help and five Continue presses. Confirmed
Yara was there in What's near me. The admission test also passed
with a toilet need. Build, vet and focused checks passed.

### Tell in a crowded shop

Loose observations of expressions now sit under Tell → Expressions I
noticed. Memories already under someone's name stay there. The buttons
omit the repeated “To be plain with you” introduction while the actual
spoken line keeps the speaker's wording. The conversation regression
tests passed, including a large town check for the group and the
original spoken words.

The arcade now groups buttons by opponent and puts switching under
Change magic. The terminal numbers stay the same. The small map keeps
the same order as the big map, with Leave last. Checked a cast in
five-a-side and a teleport in two-a-side, switching maps mid-match.
A Hard terminal test also starts five-a-side from home. The long list
went from over twenty moves to five names, Change magic, Watch and
Leave on the first turn. One more issue showed up in that match. When
everyone stood the same distance away, all five picked the first person
on the list, which was always the player on our side.

In a tie each arcade fighter now looks across at their opposite
number first. Anyone nearer still takes priority. Replayed the same
five-a-side opening. The opponents targeted four different members
of our team and I could guard on turn two. Checked both layouts and
the browser accessibility tree, without a real screen reader. Build,
vet, the focused short runs and all eight page script checks passed.
The wider view short run passed. Terminal and simulation short runs
are in the background. The wider simulation run started before the
target tie change, which has its own passing regression test. No
printout replays. Still to check in play with the owner's particular
settings and save are the work interruption and face examples.

### Candy store shift and the three panels

Played a full Hard shift in Chromium in a separate large Midwest town
(seed 1, present day, job 38). Started at 10:39 am, played the five
clues in block two, took lunch from 1:09 to 1:46 pm and answered Jarrah
Yildiz at 1:15. Ended the conversation and carried on. Play and Terminal
agreed at 4:54 pm on $122.48 in hand. The terminal drawing of the board
buried the next clue in Play. Reopening the save during lunch also left
the question out of Play even though the answers were there.

The page now uses the same turn for the game reply and Play. The board
stays in its own window and in Terminal. When work stops for a question,
Play starts at the interruption. Around you shows the current exchange
above the room description and clears it when the conversation ends.
Terminal retains the history. Replayed from the work game through the
lunch interruption, then reopened at Jarrah's question on the final
build. Checked the same words in all three panels, answered by button,
switched map sizes and typed bye. The exact Vera interruption from the
owner's shift was covered by a scripted example, not seen in this town.
Jarrah's compliment only had a refusal as a direct reply. The other
topics were available. The wording and choice of answers still need review.

Build, view vet, short view tests and all 12 page script checks passed.
The previous terminal and view short runs passed. The earlier broad
simulation run stopped before reporting a result. No simulation change,
printout replays or real screen reader in this pass.

### Answering a compliment at lunch

The candy store exchange at 1:15 was a flirt. When flirting back was
unavailable the only direct reply was a refusal. The person declining
then felt embarrassed as if they had made the approach.

The simulation now offers a friendly answer for a compliment, a look or
a tease. It clears the question without changing attraction or counting
as a refusal. Flirting back still needs the usual checks. A clear no
still stops further approaches. The person who made the approach gets
the reaction to a rebuff. Townsfolk who receive an approach warmly but
cannot return the attraction can answer in a friendly way too. Dates and
other invitations keep their own answers.

Reopened the earlier Hard candy store save in a separate Chromium
profile. Jarrah said “You’ve a way of making the day go faster.”
I chose “Thank you. That’s nice to hear.” Jarrah said “I’m glad we
got to talk.” Both map sizes, Around you and Terminal agreed.

On separate copies in Terminal, “I’d like to keep this friendly” got
“Of course. I’ll leave it there.” The person declining no longer blushed
at being turned down. Reopened after thanking Jarrah and ending the
conversation. The shift was still available to resume.

Build, vet, the lexicon rebuild check and focused short relationship,
flirting and talk tests passed. The regression covers the three kinds
of approach, who feels rebuffed, and a friendly reply with no attraction.
Stopped two overlapping test builds to free memory and ran the checks
in sequence. Wider storage and simulation short checks started in the
background. No printout replays or real screen reader.

### Three commands in Play

Play keeps the current command and the two before it while the page is
open. Scroll up for context. Terminal keeps its longer history. A menu
or a change of map size costs no turn and uses no history slot. Later
lines from automatic work belong to the same command. Older replies
keep their colours and faces but their links cannot run commands.
Only the current reply is announced as a status.

The bar between replies and actions moves up and down. Drag it, or
focus it and use Up and Down. Double-click or press Home to restore
the starting split. The browser remembers the proportions for each
layout. With nothing to read, the buttons get the whole space.

Checked on a copy of the Hard candy store save in Chromium. Answered
Jarrah and ended the conversation with buttons, typed look and waited
with Space. The oldest reply dropped out. Checked both map layouts,
Terminal and the 390 pixel phone layout. Resized from 40% to 61% with
the keyboard and mouse, scrolled each side independently and reset
with Home. Build, view vet, short view tests and all 13 page script
checks passed. No real screen reader or physical phone was tried.

### Button feedback and getting to work

Play, the top bar and the map controls now show a stronger edge on
hover and an inset edge while pressed. No click sound, moving targets
or changes to the map squares. A choice in the big map's nested menus
keeps its label in recent commands. While the game works out the reply,
the heading stays on the task instead of flashing “What's near me”.

In a separate copy of the Hard candy store town I waited outside until
10:50, chose Go to work and started at 10:51. Block one still ended at
11:54 and the shift still ended at 16:54. Finished blocks drop off the
plan. Contract pay checks whether you worked that day, then uses the
scheduled duration. There is no deduction per minute late. Leave that
decision with the owner. With animations off I saw a steady marker,
a stronger edge on hover and a deeper edge on press in Chromium.
Build, view vet, short view tests and 13 page script checks passed.

### Quiet moments while reading

The voices in a room are made together. There is no three-note sound
for each speaker. A little group and a crowd now share a pause. After
four to seven seconds the voices fade, leaving five to ten seconds
before another burst can start on a fresh report of nearby talk.
This keeps a busy shop from talking forever while you read. Captions
still say what you can hear. Text faces remain the default and stay
together on a line in Play and Terminal.

Build, view vet, short view tests and 14 page script checks passed.
Checked fading, the gap when the crowd changes, captions and restarting
with a test clock. Still needs a listen on speakers.

### A shift with three commands in view

In Chromium on Hard, large town seed 1, candy store clerk, I used
only Play from 10:27. The plan was already set, with a work game
in the second block. At 10:28 outside in a separate run, Go to work
gave two short wiggles. Reduced motion kept the marker still.
The reminder allows walking time and another 10 to 25 town minutes.

The game interrupted at 11:54. I let the character play. Jarrah
complimented me at lunch at 13:15. I thanked them, ended the talk
and chose Carry on with the day. Those three commands replaced the
earlier two one at a time. Lunch resumed and the next block kept
the same history. The menu briefly showed block three at 13:44,
then lunch again. It was looking ahead of the clock. Both Play
layouts now use the heading from the clock while work runs.
On a separate replay from a lunchtime save the heading changed
once at 13:46 and stayed on block three through 13:49.
Build, view vet, short view tests and 14 page script checks passed.

At flat out, with other checks running, the observed times were
about 62 seconds for block one, 62 for block two including the game
choice, 53 for lunch including the talk, 108 for block three and
102 for block four. The headings could change a minute or two early
before the fix. From pressing Start, including ten seconds before
work, it took 6 minutes 38 seconds to reach Finishing work at 16:54.
The same three choices remained. The timer stopped at scheduled close
before the final balance appeared. These are rough times under load.
Measure again with the computer free before changing the pace.

### New game checks

The previous storage and simulation short runs passed. The new game
button opens the same terminal used to type choices. It now says
Show terminal or Hide terminal and reports whether it is open.
Build, view vet, short view tests and 14 page script checks passed.

Appearance now uses canine tooth and canine teeth. The lexicon rebuild
and check try every combination within each appearance line, including
empty choices, leftover slots, double spaces and the confusing tooth
wording. The check caught the original line. All 23,091 combinations
passed after editing the lists. This cannot judge the sense of every
line or cover unrelated speech. Rebuild, SQL comparison, storage build,
vet and short tests passed.

### Timing work without other checks

Repeated the same Hard seed 1 shift in Play on two fresh copies of the
same save, with no other build, test or benchmark running. Left the
owner's programs open. The first run took 227 seconds. A separate
sample spent about 31% of processor time checking names. We now use
the known actor directly and search just the actors for uncertain names.
The second run took 134 seconds. Rough block times went from 33, 32,
60 and 67 seconds to 21, 23, 34 and 33. Both included lunch, the same
work game choice, Jarrah's compliment, returning to work and the same
$122.48 balance at 16:54. No turns skipped. Build, vet and simulation
short tests passed.

### Map powers and fight condition

Electric now has a button below the map. Pick a clear square and
choose Teleport here. The game checks sight, distance, occupancy
and recovery. Enter still takes the ordinary route. In flight the
picked square uses flight wording. Outdoor flying no longer adds
walking fatigue, exercise or footsteps. Power menus keep their place
on a map refresh without restoring an old attack confirmation. The
map shows the player's own fight condition during a Brawler fight.
Build, vet, 14 page checks, SQL comparison and all four affected
packages' short tests passed.

### Finding powers and seeing practice opponents

Movement powers comes first in Play outside a fight with Brawler
and Magic. Fight comes first during combat. Combat sports draws its
own participants and condition, with a Move menu for positioning.
Build, vet and focused short checks passed. In a disposable Hard
village the browser showed named opponents and the player's health
and shield in a five-a-side match. Move advanced the match and Leave
returned to town. Fly and Land worked from Movement powers.

### Room to pass

New main and side streets have three walking lanes, with doors off
the outer lanes. Existing streets keep their saved dimensions. Junctions
and building entrances still narrow to one square. Simulation build,
vet and short street shape, side street, town sheet and combat sport
checks passed.

### Flanking

Count awake fighters within melee reach of the target. Use the teams in
practice and connected recent blows in town. Outnumbered defenders are
flanked. In an even group, a lone attacker on a separate square has the
edge against a crowded target. Duels and two pairs on one square stay
even. Guard works from the opening round of practice. Simulation build,
vet and focused short checks passed, including 2:1, 3:1, 2:2 and a
third fighter joining from next door.

### Four people on a square

New towns (content 286) and practice use a four-person limit. Older
towns keep the movement rules they were generated with. Routes avoid
crowds. On a direct step into a full peaceful square, an available
townsperson can exchange places with you. Look for Excuse me under
Go somewhere or type `excuse me north` with the direction of travel.
An ongoing fight blocks entry. Step alongside to join. Group arrivals
spread to neighbouring floor space before the next view.

Build, vet and focused short checks passed in the simulation and game,
including full passage, refusing entry during a fight, street routes,
magic and practice.

### Where to strike

Fight includes offered moves and cover. Visible targets show direction
and straight-line distance at five feet per square. Spell range and
falloff, sight lines, crouching behind cover and melee reach already
affect resolution. The menu test that still expected powers mixed with
attacks now checks the separate lists and the same attack confirmations.
Build, vet and targeted game short checks passed. In a fresh five-a-side
browser game the target distances showed correctly, but the starting
formation blocked all the player's steps.

### Opening move in practice

Keep one neighbouring square clear when laying out the teams. Practice
figures have separate slots, team colours and named hover and screen
reader labels. Practice does not add streets to the real map memory.
Repeated the Hard village game with five a side. Move was available,
the nearest target changed from 5 ft north to 7 ft northwest and Leave
returned to town. Build, vet, focused combat checks and all 14 page
checks passed.

### Crossing a crowded threshold

Direct arrivals also check the destination. When you go in or out,
a person making room steps aside on their own floor. A fight on the
threshold blocks the crossing. Build, vet and focused short tests
passed, including the full exit and the same exit during a fight.

### Large town walking check

The wider town broke the page test's assumption that any duplicate
visible name offers a walk. Choose a seed with a grouped walk in
AvailableActions and verify the page still matches all the references.
View build, vet and the package's short tests passed. The overlapping
simulation and game short run was stopped during compilation to ease
memory pressure. Rerunning those packages serially, results pending.

### Hard five-a-side practice with Magic

The previous game's short checks passed in 132.6 seconds. The older
simulation run was still active when this check began.

In a disposable Hard village (seed 42, Brawler and Magic), the opposing
team won in eight rounds. After the player went down, Watch this round
let the last teammate finish. The practice log printed blows but missed
standalone power use. The nearest opponent was always the first choice.

For a repeatable comparison, TestPracticeTactics guards or watches in
ten Hard villages (42 and 1–9). All strikes, spells and movement powers
in these counts belong to townsfolk. Before changes, 78 of 479 attacks
had a flanking bonus. There were 336 casts, 72 magic changes, nine
teleports, nine flights and one use of speed. No street had an object
offering cover. All ten matches finished in 5–16 rounds.

The first positioning pass broke the opening pairs and left seed 7
stalled out of sight. Keep the opening assignments, then prefer a
visible flank. Close the gap if nobody is visible. Guard when a punch
would fail against flight. Show witnessed powers and flank steps in
practice. Build, vet and the targeted short tests passed. All ten
finished without a refused move, including seed 7 in eight rounds.
The earlier full simulation short run finished with five failures in
empty homes, overnight shelter, shift trades, fixed numbers and class
attendance. These need separate checks.

Practice now puts a crate near each team where the street has space.
Only the private match changes. Both teams can use the same cover.
A grounded fighter under ranged pressure can duck behind a nearby
crate when health or shield falls to half. Play offers Take cover
when the player can hide.

In the seed 42 browser replay I started the match by command, used
Take cover behind the red crate, attacked through Play and watched
after going down. Alejandro Diallo teleported, Seamus Herrera moved
to flank and Laura Vega ducked behind the crate. Our team won in ten
rounds. Different player actions mean this is not a balance comparison.

Repeating the ten guard/watch matches gave 127 flanking bonuses in
484 attacks (26% versus 16% before), 13 deliberate flank steps, 351
casts, 76 magic changes, ten teleports, ten flights and one use of
speed. All ten finished without a rejected move. Twenty crates were
available but townsfolk hid only twice. Check longer approaches for
speed and cover opportunities before changing their priorities again.
Build, vet and focused short checks passed for simulation and game.
The two package short runs started again in sequence.

### Earlier short test failures

Documented the four-person limit and its content version in fixed
numbers. TestEveryConstantHasAReason now passes. Four failures from
before this practice pass repeated twice each in isolation. In
TestAnEmptyHome nobody repaired their own door. In TestANightWithAHouseDown
only two of three slept at the shelter. TestTownsfolkTradeShifts never
reached the expected player request. TestTownsfolkComeToTheClass
reported an invalid archery player. These remain open.

### Cover, speed and flight decisions

The previous command package short run passed in 137.5 seconds. The
simulation run was still active during this pass. The name change in
8bdfb149 is still present. In a new CPU sample of TestAShiftFromBed
(4.8 seconds of samples), the old name checks did not register. Scene
observation took 15% and composing phrases took 12%, including 9% in
regional spelling. These costs overlap. This is a village test, not
another timed Hard candy store shift.

In town, residents use movement magic in a fight or to escape danger.
There is no decision to spend a power on a routine trip to work or a
shop. Flight protects against grounded punches outdoors. It does not
make travel faster or protect against spells.

Fire fighters compare estimated turns to reach a grounded rival,
including activation. A weak distant shot can justify closing even
for a caster. Racing flat out must save another turn and leave enough
heat to get there. The estimate uses direct distance, so detours can
change the outcome. Gas fighters consider flying when flanked.
Build, vet and focused short checks passed. Ten guard/watch matches
gave three speed uses, eleven flights and ten teleports with no
refusals. Previously those counts were one, ten and ten.

A resident fighting back in town now considers the same cover as a
practice fighter. When hurt or low on shield, prefer nearby cover
that breaks sight from a visible ranged threat. Partial cover still
improves defence against spells. If necessary, take one step to line
up a hiding place and check again on the next turn. Keep defending
at punching distance against a grounded foe.

In a fresh seed 42 browser replay, Dagny's double moved toward the red
crate in round five and hid behind it in round six. Laura used the
same crate. Alejandro teleported and Seamus stepped in to flank.
The player's team won in nine rounds.

Final comparison on the same ten Hard villages, guarding or watching:
24 hides (previously two), 15 steps toward cover, three Fire speed
uses, eleven flights and ten teleports. Of 492 attacks, 133 had a
flanking bonus. All ten matches finished with no refused moves.
These are actions, not unique fighters or proof that hiding improved
survival. Build, vet and focused short checks passed, including the
two-turn cover test. The earlier simulation package run was still
in progress at handover.

### Surprise me and missing combat packs

The reported save had no optional content. Surprise me discarded
explicit pack choices while drawing a new character and town. Keep
the selected packs and show the pack list in the town preview. Existing
saves retain their own selection. From Free time → Games and sport,
Brawler adds Combat sports. Add Magic as well for Movement powers.

Build, vet and focused game checks passed. TestSurpriseKeepsCombatPacks
selected Brawler and Magic, chose Surprise me, checked the preview,
created a disposable save and reopened it. Switching to Gas and
starting a 5v5 with spell choices worked after reload.

The browser check also ticked both packs, clicked Surprise me and
saw both names in the preview. After Begin, Movement powers appeared.
Free time → Games and sport → Combat sports → 5 against 5 opened the
match with Change magic. The reload check selects Water before Gas
so that a randomly drawn Gas character also has a real change to make.

Hard travel check on seed 42 saw three speed boosts, two teleports and one flight by tick 335. Build, vet and focused short tests passed.

Play hides empty Games and sport menus and redundant Home trips. Offers check willingness, including football and cricket. Build, vet and focused short tests passed. The earlier long run still failed in shift trading, repairs, shelter and archery.

### Three Surprise me choices

New game opens with three buttons. Each draws a fresh seed for the
remaining choices. 18+ includes every playable installed pack after
adult confirmation. Standard includes all non-adult packs. Wholesome
Surprise includes those same packs and turns fighting off for that town.
This choice applies to players and townsfolk and survives saving.
Character age has no effect on this rule. Returning from the preview
to manual setup keeps the selected rule until you change it. Use See the town for a custom
selection. The plain typed command “surprise me” retains chosen packs.

In disposable browser towns, Wholesome Surprise listed Bug Collector,
Building, Magic and Murder Mystery and confirmed fighting was off. The
18+ preview listed all ten packs. Free time → Games and sport → Combat
sports → 5 against 5 opened a match with Change magic available.

Build, vet and 48 focused short tests passed, including save and reload,
adult confirmation, manual setup, attack rules, keyboard and web controls.
No printout replays were run.

### Manual fighting choice

New game → How it plays → Fighting offers Fighting allowed (default)
and No fighting. Pick either independently of age, difficulty and packs,
including 18+ packs. No fighting blocks attacks and hostile spells for
everyone and removes boxing and combat sports. Brawler with Magic still
supports Fire speed, Gas flight and Electric teleportation. This setting
does not remove Murder Mystery or filter stories about violence.

Build, vet and 52 focused short tests passed. The browser preview confirmed
Brawler and Magic with fighting off. Movement powers opened with travel
hints. A save with all packs and fighting off retained Gas on reload.
GitHub rejected HTTPS and SSH authentication during the push check.

### Four failures after the street changes

All four failures reproduced together on 051bcb04. The evening class had
four attendees. The invalid archery player was a second participant two
steps from the field, outside the permitted one-step reach. On a full
square, passage could swap a passer-by with someone playing a game.
The simulation now skips active players when looking for someone to
make room. TestCrowdedPassage checks the exchange directly.

Build and vet passed. Both crowded passage tests and the evening class
simulation passed with contest validation intact.

The original householder had no day off to make repairs. The test now
chooses an adult owner without shifts. TestAnEmptyHome passed with the
door repaired on day two. No change to when townsfolk work or mend.

The last family member was due for bed at 12:53 am. The former cutoff
left seven minutes for the whole trip. Allow up to an hour past the
latest bedtime and check every wait succeeds. All three slept at the
shelter and none entered the rubble. All 27 focused short tests passed.

The seeded newcomer knew no eligible workers. The shift scenario now
records introductions and still lets the workers decide. It produced
49 agreements, 25 refusals and 15 requests to the player. Build, vet,
six shift checks and a repeat of the four failures plus two crowd tests
passed. No full suite or printout replays this pass.
