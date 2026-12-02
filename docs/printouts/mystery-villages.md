# Printouts: three mystery villages

Made 1 and 2 December 2026, for the owner, who asked to read finished runs before playing. Each is a village of 10 made with the murder mystery mod, on medium, at content version 96. In each, the player goes into the bakery and then waits for about two and a half days, through the murder and the morning it's found. They don't investigate: a script can't steer them to the culprit without cheating. Solved mysteries are checked by the tests instead (`internal/simulation/plays_test.go`, `book_test.go`).

For each town:
- **The preview** is what the new-game screen shows.
- **The book** is the player's story, from what they knew (`sloptown book`).
- **The chronicle** is the whole town, its past included. It's a developer tool, so it shows what no player could know, such as who struck whom.
- **The census** lists who lives in town.

To make one: `go run ./cmd/sloptown bakery -second-table -town village -mod murder-mystery -seed N -play -db PATH`, then `go run ./cmd/sloptown book -db PATH` (and `chronicle`, `census`).

## What reading them showed, and what was fixed

The owner asked that a played town hang together, so the printouts and full playthroughs were read twice and everything found was fixed before these were made:
1. **The town's past didn't fit its families.** Parents “started walking out” after their children were born, and a married couple courted after moving in together. From version 94, a married couple who share a home court and marry before moving in, parents were married before the years the town recalls, and a household is named after a grown-up ([inner life, step 9](../plans/inner-life.md#step-9-history-before-day-1-1-december-2026)).
2. **The bakery's workers paced** between the shopfront and the prep area every fifteen minutes. From version 95, they keep each station for an hour.
3. **A smile at a death.** From version 95, news of a death wipes the smile from everyone who hears it.
4. **The widow went for a pastry** the morning her husband was found. From version 95, someone whose spirits have hit bottom stays in that day.
5. **The body pointed at the culprit.** In seed 7 the victim lay outside the culprit's own front door. From version 96, a street crime happens only once the victim reaches the quiet far end of the street, and the body is found “in the street at the far end of” it, not by anyone's door.
6. **Motives ignored the past.** From version 96, the mystery is drawn after the town's past, and its motive fits what happened between culprit and victim if anything did: an old quarrel, or a lie the victim told the culprit. A pack marks which past each motive fits; the murder mystery has one for each, and the rest fit anyone. The culprit is still the seed's pick, so an old quarrel between others is a false lead ([murder mystery](../plans/murder-mystery.md)).
7. **Requests repeated:** four people wanted a wooden spoon one morning. From version 96, nobody asks for what someone else is already asking for, and a morning's requests don't repeat.
8. **Long waits told every step through the doorway.** A long wait now tells where people ended up, once, not each step on the way.
9. **Waits stopped without saying why.** Some were stopped by the bakery's own workers stepping briefly out of view and back, and some by the porter checking on the baker within earshot, which play never mentioned. From version 96, the bakery's own people stepping in and out don't stop a wait. A wait stopped by voices says whose (“You stop waiting. You hear the porter talking with the baker.”), and their words go to the journal as before.

Still open:
- **A player who only waits has a thin book:** a quiet day, then the news of the death. The book fills with what the player does: meeting people, hearing and checking stories, accusing. These runs show the floor, not the ceiling.

## Seed 42: Honeysuckle Row

### The preview

```
A look at your town (seed 42)
  A village of 10 people on Honeysuckle Row, with the bakery, a bookshop and a greengrocer's.
  The year before the story, in spring: Wren Wickerby and Wren Briarwell start walking out together.
  The year before the story, in summer: Alder Teacombe tells Bramble Oakhollow a story that isn't true, and is found out.
  The year before the story, in winter: Bramble Oakhollow helps Tansy Mossgrove.
  Wren Briarwell: walking out with Wren Wickerby, lives at 5 Honeysuckle Row.
  Bramble Oakhollow: the greengrocer at the greengrocer's, lives at 2 Honeysuckle Row.
  Wren Wickerby: the bookseller at the bookshop, walking out with Wren Briarwell, lives at 8 Honeysuckle Row.
  You've just arrived in town, and nobody here knows you yet. You find yourself wondering who, in this town, you might come to love.
```

### The book

```
The Book of a Life
A stranger's days in a village of 10 on Honeysuckle Row, after Twelfth Night.

Chapter 1 — A stranger in town
“If music be the food of love, play on.” — Twelfth Night, Act 1, Scene 1

Day 1 of spring, year 1
The day passed quietly at the bakery.

Day 2 of spring, year 1
Word came that Alder Teacombe had died. The day passed quietly at the bakery.

Day 3 of spring, year 1, so far
The day passed quietly at the bakery.
```

### The chronicle

```
Before the story
Four years before the story, in summer: the household of Wren Briarwell moves into 5 Honeysuckle Row.
Four years before the story, in autumn: the household of Tansy Mossgrove moves into 4 Honeysuckle Row.
Three years before the story, in summer: the household of Alder Teacombe moves into 6 Honeysuckle Row.
Three years before the story, in autumn: the household of Wren Wickerby moves into 8 Honeysuckle Row.
Two years before the story, in spring: Alder Teacombe tells Wren Briarwell a story that isn't true, and is found out.
Two years before the story, in summer: the household of Cedric Puddlefoot moves into 7 Honeysuckle Row.
Two years before the story, in summer: Wren Briarwell helps Wren Wickerby.
Two years before the story, in autumn: the household of Bramble Oakhollow moves into 2 Honeysuckle Row.
Two years before the story, in autumn: Wren Wickerby tells Wren Briarwell a story that isn't true, and is found out.
Two years before the story, in winter: Wren Wickerby helps Cedric Puddlefoot.
Two years before the story, in winter: Alder Teacombe helps Bramble Oakhollow.
The year before the story, in spring: Wren Wickerby and Wren Briarwell start walking out together.
The year before the story, in spring: Cedric Puddlefoot helps Tansy Mossgrove.
The year before the story, in spring: Alder Teacombe helps Wren Wickerby.
The year before the story, in summer: Alder Teacombe tells Bramble Oakhollow a story that isn't true, and is found out.
The year before the story, in autumn: Bramble Oakhollow helps Tansy Mossgrove.
The year before the story, in autumn: Cedric Puddlefoot helps Wren Briarwell.
The year before the story, in winter: Bramble Oakhollow helps Tansy Mossgrove.

Day 1 of spring, year 1
“By the pricking of my thumbs, something wicked this way comes.” — Macbeth, Act 4, Scene 1
7:01  Bramble Oakhollow sets off from 2 Honeysuckle Row.
7:02  Bramble Oakhollow goes into the greengrocer's.
7:03  The player goes into the bakery.
7:50  Cedric Puddlefoot sets off from 7 Honeysuckle Row.
7:58  Cedric Puddlefoot goes into the bakery.
8:02  The baker bakes the day's bread. It turns out excellent.
8:32  Wren Wickerby sets off from 8 Honeysuckle Row.
8:32  Cedric Puddlefoot goes home.
8:35  Wren Wickerby goes into the bookshop.
15:40  Alder Teacombe sets off from 6 Honeysuckle Row.
15:47  Alder Teacombe goes into the bakery.
15:47  Wren Briarwell sets off from 5 Honeysuckle Row.
16:00  Bramble Oakhollow leaves the greengrocer's.
16:01  Bramble Oakhollow goes home.
16:10  Alder Teacombe goes home.
16:28  Tansy Mossgrove sets off from 4 Honeysuckle Row.
16:34  Tansy Mossgrove goes into the bakery.
17:00  Wren Wickerby leaves the bookshop.
17:03  Wren Wickerby goes home.
17:07  Tansy Mossgrove goes home.
17:19  Wren Briarwell goes out.
17:21  Wren Briarwell goes home.
20:37  Alder Teacombe sets off from 6 Honeysuckle Row.
20:38  Tansy Mossgrove sets off from 4 Honeysuckle Row.
20:40  Tansy Mossgrove strikes Alder Teacombe with the marble bookend. Nobody sees.
20:42  Tansy Mossgrove goes home.

Day 2 of spring, year 1
“One touch of nature makes the whole world kin.” — Troilus and Cressida, Act 3, Scene 3
6:46  Bramble Oakhollow sets off from 2 Honeysuckle Row.
6:47  Bramble Oakhollow goes into the greengrocer's.
7:00  The baker bakes the day's bread. It turns out good.
7:00  Word spreads along the street like a chill: Alder Teacombe has been found in the street at the far end of Honeysuckle Row, lying still.
8:00  The guest would like a wooden spoon.
8:42  Wren Wickerby sets off from 8 Honeysuckle Row.
8:45  Wren Wickerby goes into the bookshop.
12:54  Cedric Puddlefoot sets off from 7 Honeysuckle Row.
13:02  Cedric Puddlefoot goes into the bakery.
13:41  Cedric Puddlefoot goes home.
14:38  Wren Briarwell sets off from 5 Honeysuckle Row.
16:00  Bramble Oakhollow leaves the greengrocer's.
16:01  Bramble Oakhollow goes home.
16:39  Wren Briarwell goes home.
17:00  Wren Wickerby leaves the bookshop.
17:03  Wren Wickerby goes home.

Day 3 of spring, year 1
“The course of true love never did run smooth.” — A Midsummer Night's Dream, Act 1, Scene 1
6:44  Bramble Oakhollow sets off from 2 Honeysuckle Row.
6:45  Bramble Oakhollow goes into the greengrocer's.
7:00  The last of a sack of flour is used up.
7:00  The baker bakes the day's bread. It turns out good.
8:00  Bramble Oakhollow would like a mint sprig.
8:48  Wren Wickerby sets off from 8 Honeysuckle Row.
8:51  Wren Wickerby goes into the bookshop.
10:24  Wren Briarwell sets off from 5 Honeysuckle Row.
12:25  Wren Briarwell goes home.
13:46  Cedric Puddlefoot sets off from 7 Honeysuckle Row.
13:54  Cedric Puddlefoot goes into the bakery.
14:33  Cedric Puddlefoot goes home.
```

### The census

```
Census of bakery (timeline main): a village, with 10 residents
bakery/baker: baker, spends the day at the bakery
bakery/porter: porter, spends the day at the bakery
bakery/guest: guest, spends the day at the bakery
bakery/clerk: clerk, spends the day at the bakery
bakery/townsfolk-1: Alder Teacombe, lives in an apartment at 6 Honeysuckle Row; has died
bakery/townsfolk-2: Wren Wickerby, lives in an apartment at 8 Honeysuckle Row, works as a bookseller at the bookshop; dating Wren Briarwell
bakery/townsfolk-3: Cedric Puddlefoot, lives in an apartment at 7 Honeysuckle Row
bakery/townsfolk-4: Bramble Oakhollow, lives in an apartment at 2 Honeysuckle Row, works as a greengrocer at the greengrocer's
bakery/townsfolk-5: Tansy Mossgrove, lives in an apartment at 4 Honeysuckle Row
bakery/townsfolk-6: Wren Briarwell, lives in an apartment at 5 Honeysuckle Row; dating Wren Wickerby
```

## Seed 7: Willowbank Street

### The preview

```
A look at your town (seed 7)
  A village of 10 people on Willowbank Street, with the bakery and a sweet shop.
  Two years before the story, in summer: the household of Alder Briarwell moves into 2 Willowbank Street.
  The year before the story, in summer: Otto Mossgrove and Alder Briarwell quarrel.
  The year before the story, in autumn: Percy Buttonsworth helps Alder Briarwell.
  Alder Briarwell: married to Odette Briarwell, lives at 2 Willowbank Street.
  Odette Briarwell: married to Alder Briarwell, lives at 2 Willowbank Street.
  Percy Buttonsworth: lives at 4 Willowbank Street.
  You've just arrived in town, and nobody here knows you yet. You find yourself wondering who, in this town, you might come to love.
```

### The book

```
The Book of a Life
A stranger's days in a village of 10 on Willowbank Street, after Twelfth Night.

Chapter 1 — A stranger in town
“If music be the food of love, play on.” — Twelfth Night, Act 1, Scene 1

Day 1 of spring, year 1
The day passed quietly at the bakery.

Day 2 of spring, year 1
Word came that Alder Briarwell had died. The day passed quietly at the bakery.

Day 3 of spring, year 1, so far
The day passed quietly at the bakery.
```

### The chronicle

```
Before the story
Three years before the story, in winter: the household of Otto Mossgrove moves into 1 Willowbank Street.
Two years before the story, in spring: the household of Percy Buttonsworth moves into 4 Willowbank Street.
Two years before the story, in summer: the household of Alder Briarwell moves into 2 Willowbank Street.
Two years before the story, in autumn: Otto Mossgrove and Alder Briarwell quarrel.
The year before the story, in spring: Percy Buttonsworth helps Otto Mossgrove.
The year before the story, in summer: Otto Mossgrove and Alder Briarwell quarrel.
The year before the story, in autumn: Percy Buttonsworth helps Alder Briarwell.

Day 1 of spring, year 1
“If music be the food of love, play on.” — Twelfth Night, Act 1, Scene 1
7:03  The player goes into the bakery.
8:00  Rupert Briarwell would like a wooden spoon.
8:00  The clerk would like a mint sprig.
8:02  The baker bakes the day's bread. It turns out excellent.
9:47  Otto Mossgrove sets off from 1 Willowbank Street.
9:49  Otto Mossgrove goes into the sweet shop.
11:50  Rupert Briarwell sets off from 2 Willowbank Street.
11:55  Rupert Briarwell goes into the bakery.
12:22  Rupert Briarwell goes home.
13:22  Juniper Briarwell sets off from 2 Willowbank Street.
13:55  Juniper Briarwell goes home.
14:39  Alder Briarwell sets off from 2 Willowbank Street.
14:44  Alder Briarwell goes into the bakery.
14:58  Odette Briarwell sets off from 2 Willowbank Street.
15:02  Alder Briarwell goes home.
15:03  Odette Briarwell goes into the bakery.
15:22  Percy Buttonsworth sets off from 4 Willowbank Street.
15:28  Percy Buttonsworth goes into the bakery.
15:35  Odette Briarwell goes home.
16:04  Percy Buttonsworth goes home.
18:00  Otto Mossgrove leaves the sweet shop.
18:02  Otto Mossgrove goes home.
19:06  Alder Briarwell sets off from 2 Willowbank Street.
19:07  Percy Buttonsworth sets off from 4 Willowbank Street.
19:08  Percy Buttonsworth strikes Alder Briarwell with the rolling pin. Nobody sees.
19:09  Percy Buttonsworth goes home.

Day 2 of spring, year 1
“What's in a name? That which we call a rose by any other name would smell as sweet.” — Romeo and Juliet, Act 2, Scene 2
7:00  The baker bakes the day's bread. It turns out excellent.
7:00  Word spreads along the street like a chill: Alder Briarwell has been found in the street at the far end of Willowbank Street, lying still.
9:42  Otto Mossgrove sets off from 1 Willowbank Street.
9:44  Otto Mossgrove goes into the sweet shop.
18:00  Otto Mossgrove leaves the sweet shop.
18:02  Otto Mossgrove goes home.

Day 3 of spring, year 1
“The course of true love never did run smooth.” — A Midsummer Night's Dream, Act 1, Scene 1
7:00  The last of a sack of flour is used up.
7:00  The baker bakes the day's bread. It turns out excellent.
9:34  Otto Mossgrove sets off from 1 Willowbank Street.
9:36  Otto Mossgrove goes into the sweet shop.
12:13  Juniper Briarwell sets off from 2 Willowbank Street.
12:41  Juniper Briarwell goes home.
12:44  Rupert Briarwell sets off from 2 Willowbank Street.
12:48  Odette Briarwell sets off from 2 Willowbank Street.
12:49  Rupert Briarwell goes into the bakery.
```

### The census

```
Census of bakery (timeline main): a village, with 10 residents
bakery/baker: baker, spends the day at the bakery
bakery/porter: porter, spends the day at the bakery
bakery/guest: guest, spends the day at the bakery
bakery/clerk: clerk, spends the day at the bakery
bakery/townsfolk-1: Alder Briarwell, lives in a house at 2 Willowbank Street; married to Odette Briarwell; parent of Juniper Briarwell, Rupert Briarwell; has died
bakery/townsfolk-2: Percy Buttonsworth, lives in an apartment at 4 Willowbank Street
bakery/townsfolk-3: Juniper Briarwell, lives in a house at 2 Willowbank Street; child of Alder Briarwell and Odette Briarwell
bakery/townsfolk-4: Rupert Briarwell, lives in a house at 2 Willowbank Street; child of Alder Briarwell and Odette Briarwell
bakery/townsfolk-5: Otto Mossgrove, lives in an apartment at 1 Willowbank Street, works as a confectioner at the sweet shop
bakery/townsfolk-6: Odette Briarwell, lives in a house at 2 Willowbank Street; married to Alder Briarwell; parent of Juniper Briarwell, Rupert Briarwell
```

## Seed 19: Bramblewood Road

### The preview

```
A look at your town (seed 19)
  A village of 10 people on Bramblewood Road, with the bakery, a tea room and a tailor's.
  Two years before the story, in winter: the household of Ivy Hollyhock moves into 2 Bramblewood Road.
  The year before the story, in winter: Tobias Marrowby helps Ivy Hollyhock.
  Ivy Hollyhock: married to Odette Hollyhock, lives at 2 Bramblewood Road.
  Tobias Marrowby: the tea maker at the tea room, lives at 1 Bramblewood Road.
  Alder Thistlewood: the tailor at the tailor's, lives at 3 Bramblewood Road.
  You've just arrived in town, and nobody here knows you yet. You find yourself wondering what the people on the street make of you.
```

### The book

```
The Book of a Life
A stranger's days in a village of 10 on Bramblewood Road, after As You Like It.

Chapter 1 — A stranger in town
“All the world's a stage, and all the men and women merely players.” — As You Like It, Act 2, Scene 7

Day 1 of spring, year 1
The day passed quietly at the bakery.

Day 2 of spring, year 1
Word came that Tobias Marrowby had died. The day passed quietly at the bakery.
```

### The chronicle

```
Before the story
Four years before the story, in autumn: the household of Alder Thistlewood moves into 3 Bramblewood Road.
Three years before the story, in autumn: the household of Tobias Marrowby moves into 1 Bramblewood Road.
Two years before the story, in winter: the household of Ivy Hollyhock moves into 2 Bramblewood Road.
Two years before the story, in winter: Ivy Hollyhock helps Odette Hollyhock.
The year before the story, in spring: Odette Hollyhock helps Tobias Marrowby.
The year before the story, in summer: Alder Thistlewood helps Tobias Marrowby.
The year before the story, in winter: Tobias Marrowby helps Ivy Hollyhock.

Day 1 of spring, year 1
“How far that little candle throws his beams! So shines a good deed in a naughty world.” — The Merchant of Venice, Act 5, Scene 1
7:03  The player goes into the bakery.
7:31  Ivy Hollyhock sets off from 2 Bramblewood Road.
7:35  Ivy Hollyhock goes into the bakery.
7:45  Tobias Marrowby sets off from 1 Bramblewood Road.
7:48  Tobias Marrowby goes into the tea room.
8:02  The baker bakes the day's bread. It turns out excellent.
8:08  Ivy Hollyhock goes home.
8:34  Alder Thistlewood sets off from 3 Bramblewood Road.
8:36  Alder Thistlewood goes into the tailor's.
9:28  Odette Hollyhock sets off from 2 Bramblewood Road.
9:32  Odette Hollyhock goes into the bakery.
9:51  Odette Hollyhock goes home.
14:44  Jasper Hollyhock sets off from 2 Bramblewood Road.
15:07  Jasper Hollyhock goes home.
16:12  Clover Hollyhock sets off from 2 Bramblewood Road.
16:16  Clover Hollyhock goes into the bakery.
16:48  Clover Hollyhock goes home.
17:00  Tobias Marrowby leaves the tea room.
17:00  Alder Thistlewood leaves the tailor's.
17:02  Alder Thistlewood goes home.
17:03  Tobias Marrowby goes home.
20:32  Alder Thistlewood sets off from 3 Bramblewood Road.
20:35  Alder Thistlewood strikes Tobias Marrowby with the copper kettle. Nobody sees.
20:36  Alder Thistlewood goes out.
20:38  Alder Thistlewood goes home.

Day 2 of spring, year 1
“Fair is foul, and foul is fair.” — Macbeth, Act 1, Scene 1
7:00  The baker bakes the day's bread. It turns out excellent.
7:00  Word spreads along the street like a chill: Tobias Marrowby has been found in their home at 1 Bramblewood Road, lying still.
13:45  Jasper Hollyhock sets off from 2 Bramblewood Road.
14:06  Jasper Hollyhock goes home.
14:11  Clover Hollyhock sets off from 2 Bramblewood Road.
14:15  Clover Hollyhock goes into the bakery.
14:43  Ivy Hollyhock sets off from 2 Bramblewood Road.
14:47  Ivy Hollyhock goes into the bakery.
14:48  Clover Hollyhock goes home.
15:07  Ivy Hollyhock goes home.
15:50  Odette Hollyhock sets off from 2 Bramblewood Road.
15:54  Odette Hollyhock goes into the bakery.
16:26  Odette Hollyhock goes home.

Day 3 of spring, year 1
“How far that little candle throws his beams! So shines a good deed in a naughty world.” — The Merchant of Venice, Act 5, Scene 1
7:00  The last of a sack of flour is used up.
7:00  The baker bakes the day's bread. It turns out excellent.
8:05  Jasper Hollyhock sets off from 2 Bramblewood Road.
8:29  Jasper Hollyhock goes home.
9:18  Odette Hollyhock sets off from 2 Bramblewood Road.
9:22  Odette Hollyhock goes into the bakery.
9:23  Ivy Hollyhock sets off from 2 Bramblewood Road.
9:27  Ivy Hollyhock goes into the bakery.
9:48  Odette Hollyhock goes home.
10:01  Ivy Hollyhock goes home.
```

### The census

```
Census of bakery (timeline main): a village, with 10 residents
bakery/baker: baker, spends the day at the bakery
bakery/porter: porter, spends the day at the bakery
bakery/guest: guest, spends the day at the bakery
bakery/clerk: clerk, spends the day at the bakery
bakery/townsfolk-1: Jasper Hollyhock, lives in a house at 2 Bramblewood Road; child of Ivy Hollyhock and Odette Hollyhock
bakery/townsfolk-2: Tobias Marrowby, lives in an apartment at 1 Bramblewood Road, works as a tea maker at the tea room; has died
bakery/townsfolk-3: Ivy Hollyhock, lives in a house at 2 Bramblewood Road; married to Odette Hollyhock; parent of Jasper Hollyhock, Clover Hollyhock
bakery/townsfolk-4: Clover Hollyhock, lives in a house at 2 Bramblewood Road; child of Ivy Hollyhock and Odette Hollyhock
bakery/townsfolk-5: Alder Thistlewood, lives in an apartment at 3 Bramblewood Road, works as a tailor at the tailor's
bakery/townsfolk-6: Odette Hollyhock, lives in a house at 2 Bramblewood Road; married to Ivy Hollyhock; parent of Jasper Hollyhock, Clover Hollyhock
```
