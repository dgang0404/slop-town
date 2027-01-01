# The simulation's fixed numbers

Roadmap step 9, the [full-town clean-up](full-town-cleanup.md)'s step 5, 19 December 2026. Every constant in `internal/simulation` that isn't a word is listed here once, under why it is fixed. `TestEveryConstantHasAReason` reads this page: a new constant without a place here, or a name here that is gone from the code, fails it.

**A new tuning number is not a constant.** Write it as a `seededNumber` (`seeded_number.go`): a least and a most, drawn by `b.number` for the town or `b.numberOf` for one person, place or thing. A constant needs a reason below.

**A pack's to change:** none of these. The numbers packs change are already data: activities and their needs, what people care about, wares, weapons, goals, lists of places and their hours ([content packs](../content-packs.md)), and no pack number is left as a constant.

## Structural: the clock and the calendar

How a day and a week are put together. Places, meals and evenings hang from these, and each person's own minute is drawn around them.

`minutesPerDay`, `dayStartMinute`, `noonMinute`, `eveningMinute`, `latestBlock`, `daysPerSeason`, `longestShort`, `RealSeason`, `monthsPerSeason`, `weekLength`, `seasonsPerYear`, `seasonMinutes`, `openingMinute`, `closingMinute`, `layingMinute`, `breakfastLatest`, `nightEndMinute`, `lateBed`, `lateBedEnd`, `closeFrom`, `showFrom`, `showWaitMost`, `publicNightUntil`, `footballEveningFrom`, `footballEveningUntil`, `tripLatest`, `foundMinute`, `disposeFrom`, `crimeGivesUp`, `pullFeltFrom`, `needCheck`, `handsWeek`, `jobGap`, `fullNight`, `overslept`

## Structural: the top, the middle and the steps of a scale

Every stat, trait and feeling runs on one scale, and its named steps (introverted, warm, deft) mean the same for everyone. Where a person stands on the scale is what the seed varies.

`maxAffection`, `roughBackLevel`, `roughFoulLevel`, `toyWantLevel`, `likedLevel`, `trustedLevel`, `maxCharm`, `smoothingLevel`, `firstImpressionLvl`, `charmBold`, `charmTimid`, `maxCoordination`, `maxWalking`, `coupleAdds`, `notFriends`, `aFriend`, `goodFriend`, `closeFriend`, `superClose`, `closestFriend`, `deepCounted`, `middleWalking`, `middleStrides`, `strongStrides`, `startsWalking`, `walkingSpread`, `middleCoordination`, `deftLevel`, `stealthPerLevel`, `maxEmotionalEndurance`, `maxIntellect`, `thoughtfulLevel`, `quickLearnerLevel`, `recipeBookLevel`, `maxPerception`, `keenEarsLevel`, `sharpEyesLevel`, `maxOutgoing`, `introvertedLevel`, `outgoingLevel`, `middleOutgoing`, `maxStrength`, `maxStat`, `maxFighting`, `teachFrom`, `fitForLaw`, `handNeed`, `showSkill`, `learnedLevel`, `traitMiddle`, `focusedLevel`, `calmLevel`, `maxMood`, `moodShown`, `moodBluntBelow`, `moodSoftFrom`, `moodAnxiousAt`, `maxFeeling`, `maxFelt`, `keptFrom`, `maxValue`, `heldValue`, `strongNeed`, `maxDrawn`, `drawnAskFloor`, `drawnAskCeil`, `talkOverLevel`, `bugSkillMost`, `bugLoveAt`, `bugCreepAt`, `bugQuickEye`, `sleepWorst`, `sleepBest`, `fatigueLimit`, `downAt`, `mostHurt`, `admiration`, `hardship`, `control`, `fault`, `extremes`, `flare`, `denial`, `shadowCount`, `Unsatisfactory`, `Satisfactory`, `BeyondSatisfactory`, `mishap`, `poor`, `partial`, `sound`, `fine`, `denseBatch`, `plainBatch`, `goodBatch`, `excellentBatch`

## Structural: the brawler's battle rules

The rules of a fight, agreed in the plan ([mods](mods.md), "Shared battle rules") and the same for everyone in every town, as the squares of a board are. What varies by the seed is the people: their hands, eyes, strength and practice, and the roll.

`seenNoteMost`, `tailFar`, `tailNear`, `tailSight`, `tailNotice`, `tailHard`, `tailTell`, `tailLooks`, `tailListens`, `tailGrudge`, `glassesBonus`, `weakEyesMiss`, `eyeTestTakes`, `earliestInnBreakfast`, `hearsChest`, `chestCarry`, `chestSturdy`, `chestOpened`, `urgent`, `carryOnShown`, `closeShot`, `shotReach`, `shieldGuard`, `swordGuard`, `armsNoticed`, `armsNeed`, `ringPurse`, `ringStops`, `ringSoft`, `ringMost`, `ringNamed`, `brawlHealth`, `heavyHarder`, `guardAdds`, `flankAdds`, `unseenHarder`, `hiderHard`, `glanceWithin`, `doubleFrom`, `spellHealth`, `fullShield`, `steadyShield`, `shieldRests`, `powerLasts`, `powerWaits`, `effectLasts`, `chillHarder`, `blastReach`, `teleportReach`, `mostMagic`, `untrainedMagic`. How rough a town is, by the player's own choice at the start: `badDayCalm`, `badDayRowdy`, `badDayWild`, `middlingTemper`. The owner's notches for fighting beside someone: `besideReach`, `partyMost`. The scale of bad blood between gangs: `mostBlood`, `bloodPerBlow`; `turfReach`, their corner's size; and `mostInGang`, five and the player. The rolls for a hand in a pocket: `pickTarget`, `feltBy`, `coverHelps`, `crowdOf`, `pickSight`, `seesPickFrom`, `mostFingers`. And for a burglary: `seesBreakFrom`, `findsFrom`, `mostFinds`, `lootWeight`, `keptBurglary`. And for locks: `pickQuiet`, `pickSnaps`, `strongLock`, `lockLevels`, `lockStep`, `flimsyLock`, `picksLeast`, `picksMost`, `picksWeight`. And for a protection racket: `racketWeek`, `smashMost`, `smashedAdd`, `racketStays`. And for the quiet trade: `seesDealFrom`, `informHarm`, `mostPackets`. And for tips at a performance: `skillTips`. And for learning: `mostHobbies`. And for favourite places: `likesKind`, `likesDraw`, `eveningEnd`. And for ages: `YoungestAge` and `OldestAge`, the ends of what a player can ask for, and `bornSays`; and `gangSays`, for asking about the gangs. And `mostTrialRounds`, where a developer's trial of a fight (`sloptown fights`) gives up on it ever ending. And `bodyArtSeen`, how many tattoos or piercings others are told of before they're told there are more. And for even starts: `startTotal`, seven abilities that are each about average, and `startsLeast` and `startsMost`, the ends of the seed's own draws. And for songs: `SongsOfYourOwn`, the owner's three; `musicCarries`, how far along the street music's heard; and `MusicFaint`, `MusicNextRoom` and `MusicHere`, names for how near it is, not amounts. `airsKept`, how many pieces the town's homes choose from. And for playing an instrument: `pieceEase`, `pieceSlip`, `pieceByHeart`, `noticeableSlip`, `badSlip`, `playingCarries`. And for playing together: `handsReach`, `joinLeast`, `workWithin`, `thinPart`, `readyAgain`, `lateToPlay`, `askerGoesOn`, `strangerPlay`, `setOffBefore`, `remindBefore`, `waitsForHost`, `missedAfter`, `stayToPlay`, `leastNotice`, `afternoonPlay`, `eveningPlay`. And for bands: `bandMost`, `bandTightest`, `bandKnownBonus`, `bandPeople`, `bandNameLong`, `bandNamesOffered`, `bandmateBonus`, `practiceAsked`, `practiceDue`. And for music lent: `musicSettled`, `musicBackFrom`, `musicBackTo`, `musicGrace`, `musicAskFor`. And for a band's evenings: `gigLasts`, `gigEarly`, `mostKnown`, `gigFeeStep`, `sunday`, `danceKnown`. And for the town's sounds: `closeBy`, the squares within which a sound's as loud as it gets; `busyRoom`, the people in hearing who make a room busy; `talkLasts`, the minutes a talk's still heard after something's said; and `barks`, how often a dog does. For music that's carried: `carriedClear` and `carriedCarries`, the squares a big player's heard plainly and just heard over, and `carriedPut`, the minutes after a song's end that it's put away. For new music at the shop: `newMusicTalk` (one thread in this many, from somebody who's seen a new piece), `newMusicFor` (days a piece is new for), `scoresKept` and `recordsKept` (what the shelf holds at most), and `arrivesAt` (the minute of the morning music comes in). For paid time off, the owner's `timeOffYear` and `timeOffInRow`; `backLately`, the days somebody's just back for; and `timeOffTalk`, one thread in this many from somebody with time off to talk of. The owner's `mostJobs`, three. For a long day awake: `wornHours`, the minutes past somebody's usual day until it's worse, and `lateShift`, the minute from which a shift's a late one. For tips at work, in a hundred: `wellServed`, `badlyServed`, and `warmTips` for each step of a customer's warmth. For trading shifts: `mostWorth`, what the best offer adds to a check; `coverAhead`, the days ahead one can be traded; `coverAskFor`, the minutes somebody waits for an answer; `coverLeftDoor`, the days until what's owed is left at the door; `mostCovered` and `coverRecordTo`, the most a place's opinion of somebody's covering can be, and the most it counts for when they ask for work; and `fullWage`, a hundred in the hundred. For singing: `singCarries`, the squares it's just heard over, and `singTops`, the most, out of a hundred, that one listener's chance of minding it can be.

## Structural: the size of one step

One step of trust, liking or practice, and what counts as a bigger one. How often a step comes, and how long it lasts, is seeded.

`overheardWrong`, `lieCost`, `passCost`, `kinStep`, `answeredUp`, `admittedUp`, `aloneInGarden`, `trainedBouts`, `trainedSessions`, `strengthPracticeGap`, `averageAbility`, `heavyForYouWithin`, `lightestTrainingLift`, `napWorth`, `reliefDuration`, `weightDuration`, `socialStepMinutes`, `mailTurns`, `searchHarder`

## Structural: distance

Squares within reach, earshot and sight. They fit one another and the size of a room, so one can't move alone.

`shoutReach`, `conversationReach`, `fragmentReach`, `murmurReach`, `quietReach`, `childFar`, `nearDoor`, `closeWatch`, `closeEnough`, `regularReach`, `smallTalkReach`, `smallTalkNeighbours`, `sharpEyesReach`, `footballSeeReach`, `footballHearReach`, `roomWidth`, `roomHeight`, `headWidth`

`buildingDepth` is how many squares back from its door a house or shop is drawn out of doors (building_fronts.go): only what the map shows, not where anything is. Two rows give a front and a roof behind it without running into the next street.

## Structural: how often the town looks

The grain of a check that runs every so many minutes, or what a chance is out of. The chance itself is seeded or comes from the people.

`regularEvery`, `metGrain`, `visitWarmEvery`, `noticeOutOf`, `passerOutOf`, `outingWindow`, `leastLeft`

## Structural: the rules of a game or a story's shape

A game's own rules, how many people a story needs, and how the narrator weighs a moment. Changing one makes it another game, or leaves a story that can't be told. The dominoes pair is the double-six deal; the bingo pair is the 90-ball card; the bingo hours are the evening.

`euchreHigh`, `skittleHands`, `matesFit`, `downsMost`, `downYards`, `driveFrom`, `fieldYards`, `touchdown`, `fieldGoal`, `kickBehind`, `kickWorth`, `kickAsAPlay`, `strikesOut`, `ballsWalk`, `outsChange`, `throwHard`, `throwCurve`, `throwWide`, `swingFence`, `swingMeet`, `swingHold`, `movePage`, `footballPlayersMax`, `spareReserve`, `spareStake`, `minWeapons`, `purposePeople`, `settledYears`, `wellLikedBy`, `matteredWeight`, `hopeWeight`, `firstWeight`, `maxStages`, `heldForGood`, `togetherDone`, `famishedFrom`, `coopAnimals`, `dominoHand`, `dominoSet`, `bingoHigh`, `bingoCard`, `bingoFrom`, `bingoTill`, `bingoSeats`, `crossSteps`

The jobs' mini-games (job_games.go) have fixed shapes, so a board reads the same each time and the five games are fair against the roll: `jobLine` (20, the line to fill to in making, and the scale tending moves on), `jobPourLeast` and `jobPourMost` (2 and 4, what one go adds), `jobNudge` (3, how far a tending move sets it), `jobGridWide` and `jobGridHigh` (7 by 5, the carrying map). What's on each board comes from the seed.

The trail out of town (trail.go): `trailStretch` (6) is how many squares of the path share one line of what's beside it, so a walk out reads as going somewhere without a new line every step.

The weekly dance (hall_dance.go). These weigh the same for everyone; the people bring the rest:
- `danceAgreeAt` (9) is the number to beat for somebody to say yes.
- `danceGoesAt` (11) is the number to beat to dance it without a stumble.
- `danceHobbyAdds` (4) is what loving to dance adds to either.

The swimming baths (swimming.go). These weigh the same for everyone; the people bring the rest:
- `diveGoesAt` (11) is the number to beat to go in cleanly.
- `raceAgreeAt` (8) is the number to beat for somebody to say yes to a race.

The observatory (night_sky.go): `starsGoesAt` (9) and `starsAgreeAt` (8) are what the checks to find something, and for somebody to come and look too, have to reach; `planetIn` (2): a planet is up in one season of two.

Stories and songs at the inn (fireside.go). These weigh the same for everyone; the people bring the rest:
- `firesideFrom` is six in the evening.
- `fireFairAt` (7) and `fireWellAt` (13) are the numbers to beat for a turn to go well enough, and to have them all listening.
- `fireLikedAt` (9) is the number to beat for one listener to like it, with `fireWellAdds` (4) more after a good turn and as much less after a flat one, and `fireTasteAdds` (2) for the sort they like best.
- `fireNerveAt` (12) is the number to beat for a townsperson to take a turn.

Speech mods (speech_mods.go): `twoWaysIn` (50) is the owner's "about 2 in 100" who talk in two ways and not one.

Parts of a supply chain (chain_parts.go):
- `partTarget` (10) is what packing or putting out has to beat, even odds for somebody ordinary.
- `partsMost` (3) is the most parts anybody has in a shift, the owner's number.

What a shift offers (shift_list.go), the owner's numbers:
- One optional work game per working day across all jobs, by the owner's work-block decision.
- `shiftTalksMost` (3) is the most people it offers to talk to at once.

Breaking and mending buildings (building_parts.go). These are the same for everyone; the people bring the rest:
- `glassHolds` (5), `woodHolds` (12), `metalHolds` (16) and `stoneHolds` (18) are the numbers a blow has to beat on a window, a wooden door, a metal door and a wall.
- `heavyHelps` (3) is what an axe, a pick, a hammer, a crowbar or a spade adds.
- `unaskedAt` (9) is the number to beat for somebody to be glad you mended theirs without asking.

Plots to build on (building_plots.go):
- `mostDesigns` (3) is how many drawings the hall has up, few enough to read at a glance.
- `fewestRooms` (1) and `mostRoom` (5) are the sizes a house can be planned.
- `plotsKept` (2) is how few free plots make the council careful with them.

Putting a house up (building_site.go):
- `houseGoes` (16), `roomGoes` (4) and `porchGoes` (2) are how many goes a house takes: the owner chose sixteen for one room.
- `floorGoes` (8) is how many more each floor put on top takes: the owner chose about eight (28 December 2026).
- `buildAt` (10) and `buildBadAt` (2) are what a go has to beat, to be right and to stay up at all.
- `weatherSlip` (2) is what rain, wind, snow or frost takes off.
- `siteToolFor` (3) is what a tool of the craft adds: a trowel, spade, shovel, pick or hammer for a mason, and a hammer, saw, plane, chisel or mallet for a carpenter.
- `siteLoads` (2) is what the council sends of a morning, and `mostLoads` (6) all a plot has room for. Alone, a small house takes about eight days on those.
- `flawsToPart` (3) is how many flaws leave a part of the finished house worn (building_home.go).
- `siteOpens` (6) and `siteCloses` (21) are the hours there's light to build by.

Building days (building_day.go):
- `dayOpens` (10) and `dayCloses` (14) are the hours people come for: three or four goes each.
- `daysAhead` (3) is as far off as one can be asked for.
- `siteHandsMost` (8) is as many as there's room for, and `comesAt` (12) is what somebody has to beat to give up the morning.
- `handsSeen` (3) is how many are named before it's "and others".
- `siteUndone`, `siteFlawed`, `siteSound` and `siteFirst` only number how a go went.

Taking a building down (building_ruin.go):
- `downAtBeat` (9) is what a go has to beat to bring some of it down, `savesAt` (14) to save a good piece as well, and `fallsAt` (3) is where it comes down on you.
- `downHalf` (2) is the owner's: half as many goes as putting one up.
- `angerSteps` (3) is how much further those who lived there turn against whoever did it.

Empty buildings (building_neglect.go):
- `badWeatherWears` (2) is how many times sooner something goes at one on a day of rain, wind, snow or frost.

Townsfolk building on their own (building_own.go):
- `wantsAt` (14) is what somebody has to beat to make up their mind to build, with their need, their nature and their skill to help.
- `needsBetter` (5) and `fullHouse` (3) are what sleeping at the shelter or the inn, and a home with children in it, add to that.

Sheds, porches and walls (building_extras.go):
- `wallHolds` (3) is what a garden wall adds to getting through the front door.
- `shedSooner` (10) takes one part in ten off a garden's growing.
- `behindWall` (1) and `pastTheWall` (2) are the steps from the door that a wall takes in, and how near somebody has to be to see or hear over it.
- `wantsExtra` (14) is what a townsperson has to beat to begin one.

Extra rooms (building_room.go):
- `roomRows` (3) is the new room's two rows of floor and the wall beyond.
- `studyHelps` (10) gives one minute more for every ten read in a study.

Friends pulling a building down (building_down_help.go):
- `longestRuinName`, `downHandAt` (10) is what a friend beside you has to beat to join in, and `downMinded` (4) is what's taken off when it's somebody's home or work.
- `downHandNear` (2) is how many squares off they can be.

Talk of buildings (building_talk.go):
- `buildingTalk` (10) makes one conversation thread in ten about a house going up or an empty one, while there is any.

Building being heard (building_noise.go):
- `hammerCarries` (6) is how many squares along the street an hour's hammering reaches somebody's front door.
- `sleepsThrough` (11) is what a light sleeper has to beat to sleep through it, so about half of them wake.

Cellars (building_cellar.go):
- `cellarDeep` (2) is a cellar's rows of squares, under the whole width of the house.
- `dampNear` (4) is how many squares from the river the ground is too wet to dig.

Your own rooms (building_inside.go):
- `insideWide` (4) and `insideDeep` (3) are a house's squares across and front to back, with one more of each for every room, so one room is 5 by 4 and five are 9 by 8.
- `insideInRow` (3) keeps the rooms of a ready-made layout from being too narrow to turn round in.

Roofs and chimneys (building_roof.go):
- `oldHurts` (2) makes weather that many times likelier to get at a roof or a chimney that's worn already.

Sites that stall (building_stall.go):
- `weatherTakesIn` (3): one bad day in three costs an idle site a go's work, so it wears slowly.
- `idleTwice` (2): anybody can take a site over after twice as long as it takes to look left, which is six to ten days by the seed.

The market hall (market.go):
- `marketCropLeast` and `marketCropMost` (1 and 2) are what a bag of the town's own crop costs there, so it's never dearer than the greengrocer's.
- `marketNewsOutgoing` (one above introverted) is how outgoing somebody is before they share their news there: all but the quietest.

A stall of your own (market_stall.go). These weigh the same for everyone; the people bring the rest:
- `stallCheapShare` (70) and `stallDearShare` (140) are what cheap and dear mean, in a hundred of a fair price.
- `stallCheapAt` (9), `stallFairAt` (12) and `stallDearAt` (15) are the numbers to beat for somebody to buy, with `stallMinded` (3) more while only the keeper minds it.
- `stallHolds` (8) is how many things one stall has room for.
- `stallPlain` (2) is a fair price for something no shop sells.

Clean and dirty clothes (laundry.go). The same for everyone; what happens to them, and when they mind, is each person's own:
- `freshCharm` (1) is the owner's: just-washed clothes add 1 to charm, and very dirty ones take 1 off.
- `freshLasts` is a day, also the owner's.
- `soilOfDay` (1) and `soilOfWork` (2) weigh a day's wear, rain or soil against messy work, and `soilMost` (20) is where dirt stops counting.
- `soiledByWear`, `soiledByWork`, `soiledByRain` and `soiledByEarth` are names for the four causes, kept as one bit each.
- `launderOwn` (1) is the coins to wash them there yourself, and `launderDone` (1) what leaving them adds.

Materials (materials.go). What each thing is made of is drawn by the seed; these only say what a pack may bring and how a weight is worked out:
- `materialMost` (5) is the biggest a size or a density can be, so both are small counts anyone can judge.
- `weightDivisor` (5) turns size times density into a weight: a cup is 1, a hammer 2, a length of oak 3.
- `materialTexts` (80) is the longest a material's name or look may be, so it fits in a sentence.

Wear and mending (condition.go). When each thing is harmed is drawn by the seed; these are the rule everything shares:
- `conditionWhole`, `conditionWorn`, `conditionDamaged` and `conditionBroken` (0 to 3) are the four states, not amounts.
- `harmOutOf` (15) is what a material's harm is out of, so china at 5 breaks one drop in three, as the owner chose.
- `usesPerHarm` (3) makes a day's use a third as hard as a drop, so a tool lasts weeks.
- `mendAt` (9) is the number to beat to mend something worn, with `mendHarder` (2) more for each step worse and for doing it at home.
- `mindEven` (10) is the number to beat to laugh it off when somebody breaks a thing of yours.

Gathering (gathering.go). How long it takes, how often a day and how each go turns out are drawn by the seed; these are the rule everyone shares:
- `gatherAt` (10) is the number to beat with bare hands, and `gatherTool` (4) is what the right tool adds.
- `gatherTwo` (14) is the number to beat, with a tool, for a second one.
- `rawPays` (2) is the coins a trade gives for each point of weight, and `rawNeeded` (150) is how much of that, in a hundred, it gives on a day its delivery didn't come.

Making things (crafting.go). How long it takes, which choices come up and how it turns out are drawn by the seed; these are the rule everyone shares:
- `makeAt` (9) is the number to beat for it not to come out rough, and `makeFineAt` (17) the number for fine.
- `finishPlain` (0), `finishRough` (1) and `finishFine` (2) are only names for the three ways it can turn out.
- `makingNeed` (4) is how much a crafty person who means to give a present wants something to make it from, beside the other needs in shops (shop_needs.go).
- `madeAt` (9) is the number to beat for a present to warm somebody once more because whoever gave it made it, with `madeFine` (3) to the good for fine work.
- `makeAsks` (2) is how many choices come up on the way.
- `roughWorth` (60) and `fineWorth` (150) are what rough and fine work sells for, in a hundred of the usual price.

Teeth (teeth.go). The same for everyone; whose tooth aches, who's scared and how long they put it off are each person's own:
- `alongAt` (9) is the number to beat for somebody scared to let another person come along, with `alongFriend` (4) to the good from someone they like.
- `checkUpCosts` (1) is the coins for a check-up. Being out of pain is free.
- `checkedFactor` (3) is how many times rarer toothache is after a check-up.

The evening class (hall_class.go): `classFrom` (seven o'clock), `classJoinTill` (a quarter to eight, the latest anyone's let in) and `classTill` (half past eight) are its hours.

The jumble sale (hall_jumble.go): `jumbleTill` (one o'clock) is when it packs up, and `jumbleShare` (3) makes something handed in a third of its price new.

Getting lost on a hike (hiking.go). These numbers set how hard it is to keep the path, and weigh the same for everyone:
- `hikesKnown` (5) is how many finished hikes count toward knowing the way, worth up to +2.
- `lostFog` (9) is the number to beat in fog on easy and medium.
- `lostHard` (5) is the number to beat on hard in clear weather.
- `lostLevelStep` (2) is added for each level harder than hard.
- `hikerAt` (9) is how keen someone must be to hike on their days off, on a scale of a 1 to 10 draw plus strength, curiosity and fitness.
- `hikeDiehard` (12) is how keen they must be to go in mud, snow, frost or fog.
- The growing places (`farms.go`) take no more than a third of the spare grown-ups before the shops hire, and each has one or two hands (no more than its role allows), so the town still works at about two in three.
- `cropKeepsThrough` (120 days): a crop that keeps this long once picked counts as in store all year, so the farm can send it out of season (`farms.go`).

The cabinet's high scores (job_cabinet.go): `cabinetPip` (5) is the points each pip of die and modifiers is worth, so a perfect game by a practised hand comes to about a hundred; it only sets the scale, since the player and townsfolk score by the same sum.

Harder work (work_check.go): `harderBy` (2) is how much the boss's harder jobs raise the check's target once someone is skilled; small, so a skilled worker still mostly does it well, and the extra practice is worth it.

Taxes (taxes.go): `taxLeast` and `taxMost` (5 and 15) bound the seeded rate, in a hundred, of every wage and sale paid to the council's budget; `taxStep` (2) is how far a council vote moves it, `taxFloor` (1) and `taxCeiling` (25) the furthest it goes. Rates a reader would call ordinary, and a vote's change small enough to argue about.

Swearing habits (rough_habits.go): `roughFavourites` (2) is how many favourite words each person has for each kind of word, and `roughPickedMost` (4) how many picked up from others they keep for each; a few, so a habit shows without one word crowding out the rest.

A business in trouble (trouble.go): `troubleShort`, `troubleAsked` and `troubleClosed` (1 to 3) name its stages, in order; on short time a wage is three in four of what it was (`troubleShareOf`, 4), a cut someone would feel without it being ruin.

## Structural: limits

`squareLimit` keeps at most four people on a square, including in a fight, so a crowded doorway can block passage.

The most or the least something may be: for checking a save or a pack, for keeping a search short, for what fits on a screen, or for keeping a seeded chance from becoming never or always.

`maxListEntries`, `longestPackLine`, `longestVoiceLine`, `longestSpeechName`, `maxSaidLen`, `maxGoalLines`, `goalLineLimit`, `maxKept`, `maxOwnValues`, `maxChildren`, `maxWaitMinutes`, `spareMost`, `introBackWithin`, `shortestPractice`, `interiorTries`, `maxDraws`, `firstNameTries`, `mostVariants`, `roundSearchDays`, `mostMapTags`, `mostOnATile`, `waresOnATile`, `shelfMost`, `mostShopsNamed`, `previewPeople`, `limitedWitness`, `recapBeats`, `shortMenuSize`, `mostHands`, `mostBalancedHelpers`, `diningStaff`, `fewestOnDuty`, `mainStreetRows`, `mostSideStreets` (about how many side streets a town has before they grow longer instead, side_streets.go), `mostDeep` and `mostOffSideStreet` (how far side streets branch off each other, side_streets.go), `MinPopulation`, `MaxPopulation`, `pullCap`, `seekHomeMax`, `fondSeekMost`, `breakFloor`, `maxWordFit` (the most the words of one line count for or against how it lands, careful_words.go), `markTries` (draws for a second thing people notice that isn't the first, looks.go), `councilPeoplePerSeat` (townsfolk that add a council seat beyond the seeded few, council.go), `councilMeetingLength` (minutes a council meeting lasts, council_meeting.go), `shiftHandWait` (minutes a coworker waits on an answer for a hand, shift_moments.go), `shiftHandTarget` and `shiftCatchTarget` (the numbers to beat, on a d20, to give a coworker a hand and to catch their slip), `shiftJokeFond` (how much two must like each other for a running joke), `shiftMomentEvery` (minutes between looks for a shift moment at each place; the chance is scaled to match, so the cast's size costs a tenth as much), `lunchOutTarget` (the number to beat, on a d20, to go out for lunch, lunch_out.go), `errandTarget` (the number to beat, on a d20, to buy something on a visit to a shop), `wildWatchGap` (minutes a wildlife watch keeps, wildlife_watch.go), `wildKeepTrack` (the number to beat, on a d20, to keep track of an animal), `wildHauntHelp` (what knowing an animal's haunt adds to spotting it there), `mostHaunts` (haunts anyone keeps), `wildBugLess`, `bugLookHelp` (what looking for anything wild takes off finding a bug, beside looking for bugs), `wildNewsDays` (town days a wildlife sighting stays worth telling), `slotDepth` (how many word lists deep a slot's word may hold slots of its own), `threadTarget` (the d20 target for a warm reply in a conversation thread, or asking more), `threadFondBonus` (what being fond of the one talking adds to a warm reply in a thread, or being cool toward them takes off twice over, threads.go), `threadFresh` (minutes a thread the player opened stays open), `feelBackAfter` (minutes before asking after someone who said they were low), `loopMost` (turns a conversation loop goes round at most), `loopTarget` (the d20 target for an open answer in a loop), `loopDeep` (good answers that settle a loop: deep enough to bring two closer, or made up), `rowDays` (town days a falling-out stays to be made up), `rowEdge` (what being confronted takes off answering an argument calmly), `catchUpDays` (town days without small talk before two catch up), `haggleOff` (per cent off a ware each time a seller gives a little), `dishLikedIn` (of this many foods, all but one are to someone's taste, dish_back.go), `debateLean` (how strongly someone must lean on a council matter to argue it, debate.go), `debateSway` (how far being talked round moves a lean), `debateMost` (the most being talked round moves a lean, either way), `councilMatterMinutes` (minutes each matter takes, raised, spoken to and voted on, council_meeting.go), `councilMatters` (the most matters one meeting takes up, council_meeting.go), `councilWageTenths` (a council wage step is a tenth of the wage, council_meeting.go), `councilWageSteps` (the most steps the council moves wages from where the seed set them, council_meeting.go), `councilCarriersMost` (the most carriers the council adds to one business's chain, council_meeting.go), `councilBreaksToRaise` (bad delivery days in a week that make a chain a council matter, council_meeting.go), `lookMost` (the most lines one part of a look can have, owner, 20 December 2026, looks.go), `wildSpotReach` (squares away an animal may be seen from, so the map shows it near, sightings.go), `overheardMost` (exchanges between two others told in one turn, so a crowd doesn't drown it, overheard_talk.go), `followUpsMost` (questions someone keeps in mind at once, so old ones give way to new, follow_ups.go), `liesHeardMost` (made-up sightings someone keeps in mind at once, lies_told.go), `liesOfferedMost` (made-up sightings offered at once, so the Lie act is never a wall, lies_told.go), `secretsMost` (secrets someone keeps at once, confidences.go), `fondLevel` (affection from which a fondness is a secret to confide, on the 1 to 10 scale, confidences.go), `secretTellOutOf` (a day's chance to tell on a secret is the teller's outgoing level in this many, confidences.go), `lieTellOutOf` (a day's chance to pass on a lie believed is the teller's outgoing level in this many, lies_told.go), `secretPromised` (what breaking the promise to keep a secret adds to its betrayal's trust cost, one step, confidences.go), `warningsMost` (warnings someone keeps in mind at once, warnings.go), `warnedMost` (people one can warn about, offered at once, warnings.go), `warnTurned` (steps of trust since a warning that show it right or wrong, warnings.go), `maudlinOutOf` (a drinker is maudlin, finding nothing funny, one day in this many, drunk_humour.go), `townsfolkActOutOf` (a day's chance of a townsperson warning, lying or promising is their own measure in this many, townsfolk_acts.go), `freeLineLen` (characters in a free line at most, owner, 22 December 2026, free_lines.go), `freeMost` (free lines in a town day at most, owner, 22 December 2026, free_lines.go), `drinkLaugh` (what a drink adds to finding a joke funny, or a drinker's tease takes off for the sober, drunk_humour.go), `faceStrong` (how strong a feeling must be for a stranger to see it on someone's face, owner, 23 December 2026, faces.go), `wrongFresh` (minutes after seeing a face that someone may still ask about it, wrong.go), `wrongTarget` (the d20 target for telling what's behind a feeling, wrong.go), `faceClueReach` (squares away the person behind a feeling may be for a face to glance at them, wrong.go), `faceClueOutOf` (a face comes with its glance one hour in this many, wrong.go), `incomerOutOf` (in a town where most talk its way, one in this many grew up in another region, region.go), `yeahNoHabit` (a Midwest speaker's seeded habit, 0 to 10 with two more for outgoing and two for anxious, at which they say "yeah, no", region.go), `endTalkRecent` (minutes since two last spoke for a townsperson to close the talk with a goodbye, talk_acts.go), `changeTarget` (the d20 target for a townsperson to change the subject of a talk going badly, talk_acts.go), `danceTarget`, `closeTalkTarget`, `pillowWithin` (the d20 target for a yes to a dance, night_talk.go), `musicFrom` (the minute of the day a night place's band starts by, night_talk.go), `kindJustNow` (minutes within which a kindness was "just now", in the same talk, kindness.go), `nightBusyCount` (grown-ups in, besides the keeper, for a night place to be packed, night_talk.go), `greetLook` (minutes between looks at who is still together since a hello, talk_acts.go), `greetSight` (squares on one floor within which two are still in each other's sight, so hello waits, talk_acts.go), `closeMostSteps`, `publicSeveral` (the most steps a pack can give a private evening told in full, close_company.go)

## Structural: names and versions

`crowdVersion` is the first town version with four-person squares and room to pass on wider streets.

Not amounts: marks, states and the numbers a save is checked against.

`releaseChar`, `releasedOpen` and `releasedClose` are characters, not amounts: the backslash that releases the next character in a word, and the stand-ins a released brace is held as (word_slots.go).

`InBusiness`, `Thud`, `upMark`, `seekGoing`, `seekFound`, `seekMissed`, `contractVersion`, `notebookContentVersion`, `personalityContentVersion`, `practiceContentVersion`, `relationshipContentVersion`, `groupConversationVersion`, `affectionVersion`, `trustVersion`, `fadeVersion`, `traitsVersion`, `tuningVersion`, `latestTableVersion`, `townVersion`, `latestContentVersion`, `oldestSaveVersion`, `closeBedVersion`, `selfTouchVersion`, `bodyFitVersion`, `typedWordsVersion`, `routineOnTownTime`, `longActionsOnTownTime`, `plantsOnTownTime`, `mailOnTownTime`, `openingHours`, `bakingOnTownTime`, `fatigueOnTownTime`, `feelingsOnTownTime`, `latestClockRules`

Brawler follows the arcade's timing. `manaPoint` divides a point into
sixteenths so a partial turn counts. `manaRate` restores three points
in four turns and `guardRate` triples that while defending. Fire lasts
`fireLasts` turns and racing spends `flatCost` ordinary turns per turn.
`switchWait` keeps the same delay after casting and changing kind.

## Seeded ranges

Each is the least, the most or the spread of something the seed draws.

`leastSidePlots`, `mostSidePlots`, `leastBends`, `mostBends`, `leastDown`, `mostDown`, `leastSide`, `mostSide`, `mostLeave`, `decisionLeast`, `decisionMost`, `reopenLeast`, `reopenMost`, `reopenAgainLeast`, `reopenAgainMost`, `wordEarliest`, `wordMorning`, `missedSoonest`, `missedLatest`, `toldSoonest`, `toldLatest`, `bugsLeast`, `bugsMost`, `bugPaceLeast`, `bugPaceMost`, `workLead`, `tableLeavesFrom`, `tableLeavesRange`, `maxDailyErrands`, `chatWarmMin`, `chatWarmMax`, `drawnAskLeast`, `drawnAskMost`, `cricketBallsMin`, `cricketBallsMax`, `secondOutFrom`, `secondOutSpread`, `likingFadeMin`, `likingFadeMax`, `trustFadeMin`, `trustFadeMax`, `footballMinutesMin`, `footballMinutesMax`, `footballExchangesMin`, `footballExchangesMax`, `funeralSoonest`, `funeralLatest`, `funeralEarliest`, `funeralLatestAt`, `reckonSoonest`, `reckonLatest`, `trustedShareMin`, `trustedShareMax`, `settlesSoonest`, `settlesLatest`, `minLossStep`, `maxLossStep`, `heartFrom`, `heartSpread`, `heartLeast`, `heartMost`, `fewestYears`, `mostYears`, `tripFrom`, `tripSpread`, `tripStayMin`, `tripStayMax`, `bearerSoonest`, `bearerLatest`, `dueLeast`, `dueMost`, `formsFrom`, `formsWindow`, `danceFrom`, `breakfastSpread`, `purseLeast`, `purseMost`, `pocketLeast`, `pocketMost`, `fundLeast`, `fundMost`, `wageLeast`, `wageMost`, `crimeEarliest`, `crimeLatest`, `outingEarliest`, `outingLatest`, `shortestVisit`, `longestVisit`, `morningLeast`, `morningMost`, `afternoonLeast`, `afternoonMost`, `roundMissLeast`, `roundMissMost`, `pullRestMin`, `pullRestMax`, `pullStartMin`, `pullStartMax`, `pullGrowthMin`, `pullGrowthMax`, `regularAfterMin`, `regularAfterMax`, `stockLeast`, `stockMost`, `restockLeast`, `restockMost`, `dearerLeast`, `dearerMost`, `deliveryLeast`, `deliveryMost`, `napShortest`, `napLongest`, `nightShortest`, `nightLongest`, `smallTalkGapMin`, `smallTalkGapMax`, `togetherMin`, `togetherMax`, `leastRiver`, `mostRiver`, `leastWide`, `mostWide`, `leastHill`, `mostHill`, `leastRise`, `mostRise`, `leastTurn`, `mostTurn`, `leastReach`, `mostReach`, `leastDepth`, `mostDepth`, `breakLeast`, `breakMost`, `lateLeast`, `lateMost`, `dropLeast`, `dropMost`, `missedLeast`, `missedMost`, `betterWayLeast`, `betterWayMost`, `soonerLeast`, `soonerMost`, `handsLeast`, `handsMost`, `villageLargest`, `townLargest`, `largeLeast`, `largeMost`, `cityLeast`, `cityMost`, `storyPerLeast`, `storyPerMost`, `togetherTrustMin`, `togetherTrustMax`, `visitWarmMin`, `visitWarmMax`, `weatherLeast`, `weatherMost`

## Changed in this sweep

56 constants that nothing used were removed: old version numbers, and three counts. 72 fixed tuning numbers became seeded ranges around what they were:

| Number | Least | Most | File |
|---|---|---|---|
| wrongCost | 1 | 3 | `accuse.go` |
| answerFor | 20 | 40 | `alarm.go` |
| pursueFor | 2 * 60 | 4 * 60 | `arrest.go` |
| mostServed | 8 * 60 | 16 * 60 | `arrest.go` |
| lawDefence | 4 | 8 | `arrest.go` |
| brawlerStarts | 4 | 6 | `brawl.go` |
| pocketShare | 15 | 45 | `brawl_town.go` |
| punchOutOf | 40 | 90 | `brawl_town.go` |
| robsUnder | 25 | 60 | `brawl_town.go` |
| holdsOn | 10 | 20 | `brawl_hand.go` |
| peoplePerGang | 45 | 75 | `brawl_gangs.go` |
| gangSize | 3 | 5 | `brawl_gangs.go` |
| peoplePerBurglar | 60 | 100 | `brawl_burglars.go` |
| peoplePerFence | 120 | 200 | `brawl_burglars.go` |
| lockHolds | 9 | 15 | `brawl_burglars.go` |
| homesPerChest | 5 | 9 | `brawl_chests.go` |
| shopsPerChest | 3 | 6 | `brawl_chests.go` |
| chestShare | 40 | 75 | `brawl_chests.go` |
| doneOver | 8 | 16 | `brawl_burglars.go` |
| burglesEvery | 4 | 10 | `brawl_burglars.go` |
| burglesFrom | 600 | 840 | `brawl_burglars.go` |
| tinShare | 10 | 35 | `brawl_burglars.go` |
| fencePays | 30 | 55 | `brawl_burglars.go` |
| leansOn | 1 | 3 | `brawl_rackets.go` |
| standsFirm | 7 | 13 | `brawl_rackets.go` |
| racketShare | 6 | 14 | `brawl_rackets.go` |
| racketWaits | 3 | 6 | `brawl_rackets.go` |
| tellsAnyway | 12 | 16 | `brawl_rackets.go` |
| tailsOften | 3 | 12 | `brawl_tails.go` |
| tailLasts | 20 | 60 | `brawl_tails.go` |
| tailShaken | 4 | 8 | `brawl_tails.go` |
| sinksFor | 45 | 80 | `brawl_dying.go` |
| killingServed | 2880 | 5760 | `brawl_dying.go` |
| gangArmed | 20 | 50 | `brawl_arms.go` |
| wantsArms | 20 | 60 | `brawl_arms.go` |
| drawsOut | 30 | 80 | `brawl_arms.go` |
| toldAgain | 3 | 6 | `brawl_arms.go` |
| ringStarts | 1170 | 1215 | `brawl_ring.go` |
| ringWord | 720 | 1020 | `brawl_ring.go` |
| ringCalled | 6 | 10 | `brawl_ring.go` |
| ringWaits | 15 | 25 | `brawl_ring.go` |
| ringLasts | 12 | 20 | `brawl_ring.go` |
| ringDraws | 5 | 30 | `brawl_ring.go` |
| ringBets | 20 | 80 | `brawl_ring.go` |
| lawMinds | 1 | 3 | `crime_talk.go` |
| grownAge | 18 | 70 | `birthdays.go` |
| fenceAsks | 130 | 200 | `brawl_locks.go` |
| peoplePerThief | 40 | 70 | `brawl_pockets.go` |
| thiefFingers | 3 | 6 | `brawl_pockets.go` |
| pickOutOf | 60 | 150 | `brawl_pockets.go` |
| missesMoney | 15 | 90 | `brawl_pockets.go` |
| pickShare | 20 | 60 | `brawl_pockets.go` |
| letsIn | 11 | 16 | `brawl_join.go` |
| takesUp | 15 | 40 | `brawl_join.go` |
| hasEnough | 60 | 150 | `brawl_join.go` |
| gangStarts | 20 | 50 | `brawl_join.go` |
| walkedOut | 3 | 5 | `brawl_join.go` |
| feudOutOf | 200 | 500 | `brawl_gangs.go` |
| leansFor | 10 | 20 | `brawl_beside.go` |
| snatches | 10 | 30 | `brawl_hand.go` |
| makerBusy | 2 | 4 | `brawl_trade.go` |
| makerLot | 8 | 16 | `brawl_trade.go` |
| makerFrom | 600 | 900 | `brawl_trade.go` |
| runnerLoad | 6 | 12 | `brawl_trade.go` |
| packetPrice | 30 | 60 | `brawl_trade.go` |
| dealerShare | 30 | 50 | `brawl_trade.go` |
| triesFirst | 10 | 25 | `brawl_trade.go` |
| ambush | 3 | 8 | `brawl_trade.go` |
| findsOut | 25 | 60 | `brawl_trade.go` |
| quietAnswers | 660 | 780 | `brawl_trade.go` |
| decisionMinute | 19 * 60 | 21*60 + 30 | `big_decision.go` |
| bugLookChanceIn | 8 | 16 | `bugs.go` |
| bugHides | 16 | 20 | `bugs.go` |
| helperWarmthIn | 15 | 25 | `chain_helpers.go` |
| errandsMorning | 7*60 + 30 | 9 * 60 | `changes.go` |
| wiltMinutes | 18 * 60 | 30 * 60 | `changes.go` |
| errandDays | 2 | 4 | `changes.go` |
| chatWarmWarm | 5 | 15 | `chat_warmth.go` |
| wearChance | 3 | 5 | `complaint.go` |
| talkOverStart | 2 | 4 | `cut_in.go` |
| crowdSize | 3 | 5 | `emotional_endurance.go` |
| reactFor | 8 | 15 | `fight.go` |
| keepFights | 45 | 90 | `fight.go` |
| healEvery | 90 | 150 | `fight.go` |
| pantryEggs | 2 | 4 | `food_eggs.go` |
| reckonUnburied | 5 | 9 | `funeral.go` |
| gatherBefore | 30 | 50 | `funeral.go` |
| funeralLength | 35 | 60 | `funeral.go` |
| fetchBefore | 75 | 110 | `funeral.go` |
| pullEvery | 2 | 4 | `goals.go` |
| tripPractiseOneIn | 6 | 10 | `hobby_trip.go` |
| practiceSeenFor | 90 | 3 * 60 | `hobby_trip.go` |
| patrolLeg | 15 | 30 | `law.go` |
| rumorChance | 10 | 16 | `lies.go` |
| passChance | 1 | 3 | `lies.go` |
| livedInLeg | 45 | 75 | `livedin.go` |
| lessonMinutes | 25 | 40 | `master.go` |
| mealCompanyWithin | 45 | 75 | `meals.go` |
| breakfastTime | 5 | 15 | `meals.go` |
| keptSettles | 5 * minutesPerDay | 9 * minutesPerDay | `memories.go` |
| moodHiddenCareful | 45 | 65 | `mood_words.go` |
| moodHidden | 20 | 40 | `mood_words.go` |
| needLowAfter | 18 * 60 | 30 * 60 | `needs.go` |
| needFelt | 6 * 60 | 10 * 60 | `needs.go` |
| roomsOpenUntil | 9 * 60 | 11 * 60 | `night_rooms.go` |
| passerKnown | 3 | 5 | `passing_by.go` |
| passerDear | 7 | 9 | `passing_by.go` |
| postCollect | 20 | 40 | `post_round.go` |
| regularWarm | 5 | 15 | `regulars.go` |
| gestureOdds | 2 | 4 | `reply_gestures.go` |
| residentMindOdds | 2 | 4 | `resident_follow_up.go` |
| seekHomeStep | 10 | 20 | `seek.go` |
| seekHomeBase | 15 | 25 | `seek.go` |
| seekTalkEvery | 20 | 40 | `seek.go` |
| fondSeekOutgoing | 30 | 50 | `seek.go` |
| fondSeekMiddling | 18 | 32 | `seek.go` |
| fondSeekIntrovert | 8 | 16 | `seek.go` |
| gameNotedAgain | 2 * 60 | 4 * 60 | `shared_events.go` |
| shopperKeeps | 10 | 30 | `shops.go` |
| shopperBuysIn | 2 | 4 | `shops.go` |
| groggyFor | 2 * 60 | 4 * 60 | `sleep_length.go` |
| groggyDull | 3 | 5 | `sleep_length.go` |
| lieHolds | 13 | 17 | `slips.go` |
| smallTalkGoOver | 2 | 5 | `small_talk.go` |
| togetherFor | 2 * 60 | 4 * 60 | `small_talk.go` |
| shiftOverlap | 40 | 80 | `staff.go` |
| quietGap | 2 * 60 | 4 * 60 | `story.go` |
| helpSteadies | 2 | 4 | `supply_chains.go` |
| deliveryShiftLead | 10 | 20 | `supply_chains.go` |
| deliveryBeforeEnd | 75 | 105 | `supply_chains.go` |
| deliveryAfterOpen | 20 | 40 | `supply_chains.go` |
| talkPause | 4 | 7 | `talk_pause.go` |
| toiletTakes | 2 | 4 | `toilet.go` |
| togetherWatchful | 45 | 75 | `trust_earned.go` |
| visitWarmWarm | 15 | 25 | `visit_warmth.go` |
| larderShort | 25 | 45 | `council_kitchen.go` |
| rationsMade | 5 | 10 | `council_kitchen.go` |
| tipsAnyway | 5 | 30 | `hobby_earnings.go` |
| houseFee | 2 | 5 | `hobby_earnings.go` |
| tipsWithin | 8 | 15 | `hobby_earnings.go` |
| lessonFee | 2 | 5 | `coaching.go` |
| wantsLesson | 15 | 50 | `coaching.go` |
| teacherSkill | 8 | 9 | `teaching_places.go` |
| sportsKeen | 5 | 20 | `teaching_places.go` |
| seenKept | 2 | 4 | `seen_where.go` |
| favouriteDays | 35 | 65 | `favourite_places.go` |
| favouriteEvenings | 50 | 80 | `favourite_places.go` |
| alongEvenings | 20 | 50 | `favourite_places.go` |

## Short field games

An archery end has three arrows. The target has ten scoring rings. A hockey shootout allows five attempts per side. Rounders uses four posts and counts in halves so reaching second can score half a rounder. These define the short formats. The seed picks the number of ends and deliveries and the difficulty of each check.

## Dated species observations

The calendar groups twelve months into the game's four seasons, with March as the start of spring. An observed species takes the middle sampling weight on the existing three-step scale. A single record cannot establish rarity. The number of species sampled uses the existing seeded town range.

## Home gardens

Small leaves show after a quarter of the seeded growing time. Weeds appear halfway through it. These are stages of the crop, so they scale with its growing time.

## Wildlife

At least one kind lives in town when the setting has an eligible kind. The catalog supplies the active times and the number of stages in each round. The seed picks how long each stage lasts.

## Flower arrangements

ActionFlowers identifies the single-turn command for arranging and caring for flowers. Birthdays and the town's festival go by the town's own calendar. A garden harvest provides one spare cutting alongside the grower's own plant.

ActionHerbs names a single action at the bench, at the counter or with a carried remedy. A shop preparing a batch needs a portion of each ingredient and keeps one portion for sale. A sleeping draught can bring a poor night up to the middle of the existing sleep scale.

ActionDrill names the command for one step of a practice drill. Each successful pass moves one bucket.

ActionYard identifies one turn of learning, taking a work order, travelling or fitting one piece at the address. A teacher shows one step at a time.

ActionCare identifies a ward request. A staffed town ward has a doctor, a nurse and a porter before the seed draws extra nurses. A village starts with one post. The bed is beside the entrance on the fixed public floor.

ActionJobs identifies a turn at the employment board. The two exchange posts cover the desk and the notices when there are enough residents.

ActionFuneral names one request about the arrangements, from certifying a death to leading the burial. It uses the funeral's existing dates and duration.

Public hiring leaves at least one resident available if there is one left, so a village can have an applicant. People supplied at setup also need an unassigned place each.

## Four work blocks

The owner's example divides a long shift at one fifth, two fifths, one half and three quarters. The middle interval is lunch. Four equal parts cover a shorter shift without that scheduled break. These fractions preserve the shape of the example across different working hours. The existing long-shift rule still decides who gets a scheduled meal.

## Ambient playback gaps

The page uses real milliseconds so turns processed in a hurry cannot pile up sounds. Seeded footsteps last 1.2–2.2 seconds with 8–16 seconds before the next burst. Seeded birdsong lasts 3–6 seconds with 20–40 seconds of quiet. The shorter steps leave room for nearby conversation. The longer bird gaps leave room for music. These are initial listening values.
