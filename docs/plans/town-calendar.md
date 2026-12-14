# The town's calendar, and lives that move on

Proposed 14 December 2026, when the owner asked what's missing that would make the town feel broken without it. Not built. For the owner to agree.

Two gaps:
1. **Every day is the same day.** People have seeded days off ([days off](../../internal/simulation/days_off.go)), but the town has no weekdays, no quiet Sunday, no market day, no festivals and no birthdays. After a week of play the days blur together.
2. **Nobody's life moves on.** Nobody has an age that changes. Children don't grow up, nobody is born, grows old or moves in. Over a season or two the town feels frozen.

## The calendar

- **Named days and a week.** Seven named days. Shops keep their own hours by day, from the catalog: most shut or open late on the quiet day, and the market town's stalls come out on market day. Which day is quiet follows the setting, the seed and the faith pack if it's on.
- **The town's own days,** seeded from a list by setting and flavour:
  - a harvest supper, a regatta in a harbour, a well-dressing day;
  - the colony's Landing Day, the flood town's High Water Night, the garden town's seed swap;
  - the council's open day ([council and care](council-and-care.md)).
  
  Each brings stalls, bunting, music, people out of doors, and things to do, such as games and contests, joined like the sports.
- **Seasons that are felt:** the first frost, the longest day, school holidays when the children are about all day.
- **Birthdays.** Everyone has one, player included. Friends remember, or forget, by their nature and how close they are. A card in the post, a cake from the bakery, a small gathering.
- **Everyone knows it:** the paper prints what's coming up ([town news](town-news.md)), people talk about it beforehand, and remember it after.

## Lives that move on

- **Ages.** Everyone has an age, and it grows on their birthday, once a year.
- **Children grow up:** a child becomes a young person, finishes at the school, and looks for work (applying, as in [workplaces](workplaces-and-economy.md), step 4).
- **New people:** babies born to couples who want them, and newcomers moving in. The town is cut off ([why nobody leaves](procedural-towns.md, so newcomers come by the one way in: a seeded reason, and a stir when they arrive.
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
   - **No roadblock:** it goes in as one step with its own content version, and saves from before it keep seven-day seasons until the old-save clean-up.

## A town that goes on for years (owner question, 14 December 2026)

"How long can the town last? Can we go years? What if a server loves the town and wants it to keep on going?"
- **Nothing ends a town.** It has no last day: the clock just keeps going, and people keep living. A server could keep a town for as long as people play in it.
- **What it needs to stay healthy over years, not yet tested past a few game weeks:**
  - **The save stays small.** Every event is recorded, so the save grows. Old events need folding into checkpoints and summaries ([the save](../architecture/README.md)), keeping what people remember and the town's history, and dropping the step-by-step detail.
  - **Memories fade.** People's notebooks keep the important and the recent and let the rest go, as people do ([inner life](inner-life.md)).
  - **The town renews itself:** births, newcomers, the old dying, children growing up and taking jobs. Without that, a town of years would empty out or grow stale.
  - **Speed holds.** A turn takes as long in year five as on day one.
- **A long-run test:** a town run headless for a game year or more, checking the save's size, the turn's speed, the population and the economy at each season's end. That shows whether a town can go on for years, and what breaks first.

