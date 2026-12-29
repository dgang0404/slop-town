# The town's calendar, and lives that move on

Proposed 14 December 2026, when the owner asked what's missing that would make the town feel broken without it. Agreed the same day (answers below), and worked out in detail in "The design in detail". Not built.

Two gaps:
1. **Every day is the same day.** People have seeded days off ([days off](../../internal/simulation/days_off.go)), but the town has no named weekdays (the council already meets on a seeded day of a seven-day cycle, `council_meeting.go`, which the calendar's weekdays take over), no quiet Sunday, no market day, no festivals and no birthdays. After a week of play the days blur together.
2. **Nobody's life moves on.** Nobody has an age that changes. Children don't grow up, nobody is born, grows old or moves in. Over a season or two the town feels frozen.

## The calendar

- **Named days and a week.** Seven named days. Shops keep their own hours by day, from the catalog: most shut or open late on the quiet day, and the market town's stalls come out on market day. Which day is quiet follows the setting, the seed and the faith pack if it's on.
- **The town's own days,** seeded from a list by setting and flavour:
  - a harvest supper, a regatta in a harbour, a well-dressing day;
  - the colony's Landing Day, the flood town's High Water Night, the garden town's seed swap;
  - the council's open day ([council and care](council-and-care.md)).
  
  Each brings stalls, bunting, music, people out of doors, and things to do, such as games and contests, joined like the sports.
- **Seasons that are felt:** the first frost, the longest day, school holidays when the children are about all day.
- **A pass on what each season brings to do** (owner, 22 December 2026: "we should have bon fiers and fier places and stuff like that for winter … we might need a sesola activity pass"). Not designed in detail or built. **When:** right after the building and materials packs, at the end of roadmap step 19 (owner, 22 December 2026). The base game gets a seasonal activity pass so every season has things people do out of doors and in, by era and setting, for the player and townsfolk alike:
  - **Winter:** bonfires out of doors (a bonfire night, or burning the garden clippings), fireplaces, stoves and hearths at home and in the pub and inn, where people gather to warm up and talk; sledging, snowball fights and skating where the town freezes; carol singing and a midwinter feast.
  - **Spring, summer and autumn,** in the same pass: planting days and spring cleaning; swimming and outdoor water, picnics and long evenings out ([pastimes](pastimes.md), all water is base game); harvest, apple picking, conkers and kite flying.
  - **Fire follows the same rules as everything:** warmth from the [materials](materials.md) plan, wood and coal from [gathering](gathering.md), and someone has to lay and tend it. A fire left alone can go out, or spread in the harsh weather pack.
- **Birthdays.** Everyone has one, player included. Friends remember, or forget, by their nature and how close they are. A card in the post, a cake from the workplace, a small gathering.
  - **Presents** (owner, 27 December 2026; built the same day, presents.go): "I have something for you" gives somebody you know a thing as a present, by `gift ITEM to NAME` or `i have something for NAME`. It pleases them, once a day. On their birthday it pleases them more, and whoever gave it has a little more charm for a week. Townsfolk who like someone, and know their birthday, may remember it and buy something, for the player too.
- **Everyone knows it:** the paper prints what's coming up ([town news](town-news.md)), people talk about it beforehand, and remember it after.

## Lives that move on

- **Ages.** Everyone has an age, and it grows on their birthday, once a year.
- **Children grow up:** a child becomes a young person, finishes at the school, and looks for work (applying, as in [workplaces](workplaces-and-economy.md), step 4).
- **New people:** babies born to couples who want them, and newcomers moving in. The town is cut off ([why nobody leaves](procedural-towns.md)), so newcomers come by the one way in: a seeded reason, and a stir when they arrive.
- **Growing old:** the old slow down, retire from work, and in time die of old age, with the funeral the town already has.
- **The same for the player:** their birthday, and in a long game their age.

## Order

Suggested: the calendar right after workplaces, because shop hours by day and market days build on it. Lives that move on after the mystery's finishing, because it uses deaths, funerals and the paper.

## The owner's answers (14 December 2026)

1. **The order is right:** the calendar after workplaces, lives that move on after the mystery's finishing. "As long as it will be good for development. I don't want to create roadblocks for ourselves."
2. **Season length is chosen, not fixed** (correcting an earlier answer): "let's do a range like everything else. At the beginning of a new game the player sets it." The seven-day season came from an early default in [the town clock](town-clock.md), not from the owner.
   - **A new-game choice:** how long a season lasts, from a range, from a week of days to about three months, in steps such as a week, a fortnight, a month or a real season. If the player doesn't choose, the seed picks within the range. A server sets it the same way.
   - **A year is four seasons,** and people age a year each game year. So a town with month-long seasons sees children grow up over months of play, and a town with real seasons ages as life does.
   - **A day is always 24 hours** on the minute clock.
   - **Anything that assumes seven-day seasons is moved to the chosen length:** the dates, the bugs by season, the weather words, birthdays and festivals, and the years in the town's history.
   - **When nobody chooses** (owner, 16 December 2026): a real season, about 91 days, so a game year is a real year. Shorter or longer seasons are still a choice at the new game.
   - **No roadblock:** it goes in as one step with its own content version, and saves from before it keep seven-day seasons until the old-save clean-up.

## Paid time off (owner, 28 December 2026)

"Let's give everyone 6 weeks of vacation in the base game … so townsfolk aren't working all the time. You can't take more than 5 business days off in a row."

- **Six weeks a year for everyone who works,** the player and townsfolk alike, paid. It's the council's rule. At five working days a week that's 30 working days in a year of real seasons.
- **It needs the longer year.** The year is still 28 days (step 1 below isn't built), too short to hold six weeks. Asked about that, the owner said years can be longer now that there are blocks, which is what "when nobody chooses" already says: a real season, a 365-day year. In a town set to shorter seasons the days off shrink with the year, to the nearest day (ours).
- **Five working days in a row at most.** The usual free days either side don't count towards the five.
- **A place's only worker waits their turn** (by the question tool): they go when somebody else can cover, so they may not get all their days. Trading shifts, below, is one way to get the cover.
- **Townsfolk choose their own days** by nature: a few long breaks or many single days, near birthdays, festivals and good weather. They spend them as free days are spent now, and talk about them before and after.
- **The player** asks for theirs at work, and can take a day off from the day's plan.

**Built, 28 December 2026** (`time_off.go`):

- **Townsfolk's days** come from the seed and their nature, spread over the year: the curious go off for longer, others take a day here and there, and one break falls round their birthday. In a large town (seed 7) people got 18 of their 30 days on average, and 18 of 81 workers had nobody to cover for them all year. Festivals and the weather aren't part of the choice yet.
- **The player** types `time off` for what's left, and `time off Thursday`, `time off 3 days from 14 July` or `cancel time off Thursday`; it's under Work in the menu too. It can be asked from anywhere, not only at work, to make it easy (ours). Next year's days can't be asked for yet.
- **Cover** is anybody else on the place's own staff working that day. Trading shifts will add to it.
- **Pay** comes at the hour the shift would have ended.
- **Talk:** people mention time off that's coming in the next week, and that's just been.

## Trading shifts, and up to three careers (owner, 28 December 2026)

**When:** with the longer year and paid time off, right after the music and what's left of the building pack, before step 14 (owner, by the question tool, 28 December 2026).

"You should be able to give people stuff for taking your shift, and get things for taking other people's shifts. This is how people can work at different places and have multiple careers. Let's say you can only do up to 3."

- **Trade a shift** face to face: ask somebody to take yours for something (money, a thing, a favour, or one of their shifts in return), or take theirs for what they offer. They can say no, or ask for more, by a check: how fond they are of you, how tired they are, what's offered, and their nature. The same for townsfolk among themselves and with the player.
- **Whoever works the shift does the work** and gets its pay and its practice. What was agreed changes hands once it's done. Not turning up after agreeing costs you with both the other person and the place.
- **Up to three jobs at once.** Two are built (`SecondJob`, `week.go`), on alternate days. A third needs the week shared between them, with no two shifts at the same time.
- **Anyone can cover, but skill shows** (by the question tool, the same day): a beginner makes more mistakes and gets less for it. Police and doctors still have to be trained.
- **Covering is a way in:** somebody who has covered well at a place is likelier to be taken on there.

**Trading shifts is built, 28 December 2026** (`shift_trade.go`):

- **What to type:** `ask NAME to take my shift Thursday for 5` (or `for a favour`, `for your shift Friday`, `for` a thing you're carrying, or nothing), `take NAME's shift Thursday`, and `call off the shift Thursday`. `shift` lists what's agreed and who owes whom a favour. It's in the talk menu, and under Work as *Trade shifts*.
- **Their answer** is one roll for each shift, so asking again only helps with a better offer. If money would change their mind, they name the sum. Taking a shift of theirs, they say what they'd give you, unless you name it first.
- **A favour** is owed until it's called in for another shift.
- **What was agreed** changes hands when the two next meet after the shift, or is left at the door two days on. Somebody who hasn't got it any more is trusted less.
- **One shift a day.** A shift can be taken on a free day, or two people can swap theirs on the same day, an early for a late. A week ahead is the furthest (ours).
- **A few townsfolk in a hundred don't turn up,** the careless more than the careful. Whoever they let down likes and trusts them less, and the place remembers it when they ask for work there. Each shift covered helps by as much, up to a point.
- **A beginner** gets part of the wage until they've some skill at the work.
- **Townsfolk ask each other and the player,** mostly for days off they couldn't get because nobody could cover. The workplace's own staff can have shifts covered, but don't take others', since their posts there are fixed (ours).

**Up to three jobs is built, 29 December 2026** (`week.go`):

- **A day for each in turn,** over the working days of the week, so every job has its own days and no two shifts overlap. `shift` lists which days are which.
- **The player** keeps the jobs they have when they take another, and leaves any of them at the job centre. A fourth has to wait until one's left.
- **Townsfolk** keep an old job beside a new one by their nature, and more often when they're short of money.

## How much people work is up to them (owner, 28 December 2026)

"Townsfolk can do more, and if they can take other shifts they can get gifts, and there should be tips for a lot of jobs … So townsfolk can be homeless, eat free food and play the arcade all day, or only work 30 days, or work 10 days and stop showing up, or work more and get more money."

- **Every way of living works,** for the player and townsfolk alike: no job, a bed at the shelter, free meals and the arcade all day; a few weeks' work a year; ten days and then not turning up again; or every shift they can get. The town looks after everyone either way ([money](money.md)), and nobody's scolded into another way. People differ in it by nature and by what they want money for.
- **Not turning up** has its consequences at the place, as attendance has now, and the post goes to somebody else in the end.
- **Tips in a lot of jobs:** the pub, the café, the restaurant, the hairdresser, deliveries, the inn, music in the street. From a customer who's pleased, by how the work went, what they can spare and their nature. Performers' tips are built (`tip NAME`).
- **Things worth earning for.** With food and a bed free, money goes on extras: better ways to get about, music, clothes, home and building things, and potions.
- **Potions cost a lot,** since carrying ten into the Underslop makes a big difference. They're sold where they'd naturally be, at the apothecary, or a café that does a tonic. They come with the packs that use them ([mods](mods.md)), and the carrying limit there stands.
- **Night work, and sleep.** Some shifts are at night, such as the pub's. Somebody up since half past five who works from ten at night to three in the morning is far more tired than somebody who got up at eleven. So tiredness goes by the hours since they woke and slept, people on late shifts sleep in to suit, and somebody trading an early shift for a late one the same day feels it.

**Tips at work are built, 29 December 2026** (`job_tips.go`): in the pub, café, tea room, restaurant, cookhouse, manor dining room, park pavilion, inn, barber's and ice-cream parlour, and for a delivery. Each customer decides once a day, by how good whoever's serving is, how their last task went, how much they like them, and their own warmth and purse. The player's told of each one, and `shift` gives the day's total. The player can `tip NAME` anybody serving, as well as performers.

**Night work and sleep is built, 29 December 2026** (`long_day.go`):

- **By the hours since they woke.** After about sixteen hours up, by the person, they're worse at everything they try, and worse still three hours on. A whole day awake exhausts them, as before. A nap puts it off. The player's told: "You've been up since half past five, and it's starting to tell."
- **Townsfolk sleep in** for a shift that starts after noon.
- **Early for late** needs no rule of its own: whoever got up for the early shift has been up longer.
- **No place in town has a shift past ten at night yet,** so the owner's ten till three waits until one does.

## A town that goes on for years (owner question, 14 December 2026)

"How long can the town last? Can we go years? What if a server loves the town and wants it to keep on going?"
- **Nothing ends a town.** It has no last day: the clock just keeps going, and people keep living. A server could keep a town for as long as people play in it.
- **What it needs to stay healthy over years, not yet tested past a few game weeks:**
  - **The save stays small.** Every event is recorded, so the save grows. Old events need folding into checkpoints and summaries ([the save](../architecture/README.md)), keeping what people remember and the town's history, and dropping the step-by-step detail.
  - **Memories fade.** People's notebooks keep the important and the recent and let the rest go, as people do ([inner life](inner-life.md)).
  - **The town renews itself:** births, newcomers, the old dying, children growing up and taking jobs. Without that, a town of years would empty out or grow stale.
  - **Speed holds.** A turn takes as long in year five as on day one.
- **A long-run test:** a town run headless for a game year or more, checking the save's size, the turn's speed, the population and the economy at each season's end. That shows whether a town can go on for years, and what breaks first.


## The design in detail (14 December 2026)

### What the code has now

- Before step 1, `calendar.go` turned a day number into a date with a fixed seven days a season and four seasons a year (`daysPerSeason = 7`). About a dozen files use the date: the weather, the bugs by season, the town's history and story, the journal and lies.
- `days_off.go` gives everyone one or two free days in each seven, but the seven days have no names.
- Shops have one opening and closing hour for every day (`street_business.opens/closes`).
- Nobody has an age. A child is someone with parents (`family.go`), and the oldest are known only by how long they've lived in town (`setting.oldest_least/most`).

### The calendar as data

Everything that names or counts days comes from the catalog, so a pack can change it. The colony may have a ten-day week named for its ships.

| Table | Columns | What it holds |
| --- | --- | --- |
| `week` | setting, position, name, quiet | The days of the week in each setting, in order. Seven in the historical and present settings, by their own names. `quiet` marks the day most places shut. A setting with no row uses the base week. |
| `season` | setting, position, name, light_from, light_to | The four seasons, with how long the days are, for dawn and dusk. The colony's can be named for its orbit. |
| `season_length` | id, days_least, days_most, label | The new-game choices: "a week" (7), "a fortnight" (14), "a month" (28 to 31), "a real season" (91, so a game year is 365 days, as life is), and longer still: "half a year" (182) and "a whole year" (365), for towns meant to live slowly for a long time. The seed picks inside each choice's range. A pack or a server can add lengths. |
| `town_day` | id, setting, flavour, season, name, kind, words | The town's own days: a harvest supper, a regatta, Landing Day. `kind` says what it brings: market, fair, supper, service, contest. |
| `shop_day` | kind, weekday_rule, opens, closes | Hours by day for each kind of place: "quiet day: shut", "market day: opens early". A place with no row keeps its everyday hours. |

### In the simulation

- **The date** (`calendar.go`; built, 28 December 2026):
  - Dates are the normal ones, by month: "Tuesday 14 July", and a birthday is "14 July" (owner, 28 December 2026: 365 days in a year "like normal"). "Day 4 of summer" goes.
  - `Town.SeasonDays`, set once at a new game from the chosen length (`year` in the menu, or `-year`), a real season if nobody picks. A year is four seasons.
  - A real season is three real months, so 1 March to 28 February is 365 days, and the year goes up on New Year's Day. The first day is a Monday.
  - **Shorter years have four months** (ours): a season is one month, named for the middle of it, so April, July, October and January. The choices are a week, a fortnight and a month to a season. Half a year and a whole year to a season were dropped: they don't fit dates "like normal".
  - **The time of year it starts** (`starts`, or `-starts`; ours, by the owner's rule that there's always a choice): spring unless the player picks another season, or leaves it to the seed. With a real year, a town that always began in spring would hardly ever see another season.
  - A birthday is picked by month and day. In a short year it's the nearest day there is.
  - `dateAt(tick)` gives the date with the weekday's name.
  - Every place that assumed seven days asks `seasonDays()` instead: the bugs, the weather, the history, the journal's dates.
- **The week:**
  - `weekday(day)` is the day's position in the setting's week; day one is seeded, so not every town starts on the same day.
  - Days off move onto named days, so someone's free days are, say, Tuesday and the quiet day.
  - A place's only worker keeps the quiet day off once the week has one. That ends the workaround in `days_off.go`.
- **Shop hours by day** (`business.go`):
  - `openAt` checks the day's row in `shop_day`, then the everyday hours;
  - the quiet day shuts most shops, but the pub, the café and the police station stay open;
  - market day brings stalls to the market hall or the street.
- **The town's own days** (`town_days.go`, new):
  - at a new game, the seed picks two to five from `town_day` by setting and flavour and places each on a seeded day in its season;
  - on the day, the setting changes for everyone the same way: stalls, bunting and music are in the words; people's outings go to it, by nature (outgoing people stay longer, introverted ones look in and leave); shops near it do more trade;
  - there are things to join: contests like the sports, a fair's stalls ([pastimes](pastimes.md)), a supper with seats and talk;
  - people talk about it for days before and after, by what they heard and saw.
- **Birthdays** (`birthdays.go`, begun):
  - **built first, 27 December 2026** (owner: the page should say your name, age, birthday and street address): every grown-up has a seeded birthday and an age from 18 to 70 that goes up on the day, and the page shows the player their own by the clock and the weather, with their address. The player can choose their age, season and day in the new game (owner, the same day: there should always be a choice), and the seed fills in what's left blank. Nobody else's shows: a townsperson tells you theirs when asked, or would rather not (`born_talk.go`), a close look then says what you know, and the Creep Sheet has everyone's. The rest below, and children's ages, wait for this step;
  - everyone has a seeded birthday on a day of the year, the player included;
  - on the day, people who know it can remember it or not, by closeness and nature: a card in the post, a cake from the worker's, a gathering at home, or nothing;
  - being forgotten by a close friend stings a little, and being remembered warms;
  - the player sees only what reaches them: cards they get, wishes said to them, a gathering they're invited to.
- **Seasons that are felt:**
  - first frost, the longest and shortest days, and school holidays when the children are about all day are lines in the day's words and in what people do;
  - the length of daylight comes from the season's row.

### New game, and the player

- The new-game menu ([roadmap](roadmap.md), G1) offers season length, with "let the seed choose".
- `calendar` (the command) shows the date, the day's name, what's on today, and anything the character knows is coming: a town day, a birthday they've been told of. It shows nothing they don't know.

### Years, and thinking big (owner, 14 December 2026)

"Can we do years? We don't need to think so small. I think this game will scale."

- **A town counts years without end.** The year number has no limit, and nothing in the calendar, the history or the save assumes a town is young.
- **Season length runs up to a year a season,** so on the slowest setting a game year is four real years of game days. With a real season, a game year is 365 days, and ages grow as in life.
- **Years show in the town:**
  - people age, children grow up and have children of their own, and a town of many years has grandparents who were children in it;
  - shops change hands when keepers retire or die, and a shop can close and another open in its place;
  - houses change hands as families move or end;
  - the town's history, told in the story and the paper, grows from what really happened in it: "the winter the mill flooded, in year three".
- **Memory over years:**
  - people remember the big things for life (a death, a wedding, the day they met) and let the small things go;
  - the town remembers through the paper's old copies, the graveyard and its stories;
  - a long-past event is told as history, not as news.
- **Built to scale:**
  - the save folds old events into summaries, so year five isn't five times the size of year one;
  - turn time stays within budget (roadmap G2);
  - the long-run test runs a town headless for several game years, not one, and checks population, economy, save size and speed at each year's end.

### Steps

1. **Built, 28 December 2026.** **Season length as a new-game choice**, and every seven-day assumption moved onto it.
   - Test: towns of each length keep dates, bugs, weather and history consistent over a year.
   - Saves from before it keep seven, until the old-save clean-up.
2. **The week:** named days, days off on named days, shop hours by day, the quiet day.
   - Test: across eight seeds, most shops are shut on the quiet day; someone's days off fall on the same named days each week; a place's only worker gets the quiet day.
3. **The town's own days**, with one kind built fully first: the market day.
   - Then a supper and a contest.
   - Test: the day happens on its date, people go by nature, and it's talked about before and after.
4. **Birthdays.**
   - Test: everyone has one, close friends remember more often than acquaintances, and the player is told only of their own and of birthdays they've learned.

Each step is played live in a large town and the base-game printout is read.

### Lives that move on, in detail

(After the mystery's finishing, as agreed.)
- **Ages as data:**
  - everyone gets an age at a new game: grown-ups from 18 to the setting's oldest, children by their parents' ages, all seeded;
  - the age grows on their birthday;
  - the stages and their names are in a table, so packs and settings can change them: child, young person, grown-up, older, elderly.
- **Each stage changes what people do:**
  - children go to school on school days;
  - young people look for work (applying, from workplaces step 4);
  - older people may retire, seeded by nature and work;
  - the elderly slow down: fewer outings, shorter walks.
- **Births:**
  - a couple who want children may have one, with seeded chances and a seeded wait;
  - the town hears, people call with gifts, and the child grows up over the years.
- **Newcomers** come in by the town's one way in, at a seeded rate, more when the town is small. Each has a reason for coming and causes a stir.
- **Old age:**
  - the elderly may die of old age, seeded and rare, never during the mystery's own days;
  - the funeral, the mourners and the grief are the ones the town already has.
- **Test:** a town run for five game years keeps its population within a seeded band, with births, newcomers and deaths all occurring, shops changing hands, and the save and turn time staying within budget (G2).
