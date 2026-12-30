# Sound

Owner requests, 14 December 2026. The ambience steps are below; music is worked out in "Music in detail". Playback exists. See [playability repairs](playability.md) for the current sound pass. The game is played in words today; sound is an addition that must never be needed to play, and must work offline with no paid dependency.

## Ambient sound from the seed

A town that sounds like itself: birds, footsteps, murmuring, animals, transport and weather, all made by the game, not recorded.
- **Made, not sampled.** A small synthesizer built into the game makes each sound from a few seeded numbers: a bird's call is a short run of pitches and a rhythm, footsteps a soft knock at a walking pace, murmuring a shifting blur of voice-like tones, rain a hiss with drops in it. MIDI suits the music; the ambience needs the synthesizer's own noises as well. Free recordings (public domain or CC0) could be added by a pack, each with its source recorded.
- **Seeded.** Each town has its own birds (a seeded few, from a list of call shapes), its own church bell or clock, its own transport (a tram's bell, a cart's wheels, a bus) and animals fitting its era: the same town always sounds the same, and two towns differ.
- **Only what the character could hear.** Sound follows the same rules as the words: what's within earshot of the player's character, nothing else. Murmuring grows with the people nearby; footsteps are those of people actually walking near; birds sing more at dawn and in spring and fall quiet in rain; the street goes still at night. It never gives away what the character couldn't know.
- **The weather** (richer words, step 1) sounds too: rain, wind, the hush of snow. The harsh weather pack adds storms.
- **Settings.** Sound on or off, and its loudness, saved with the player's settings. Off by default in a plain terminal, where the game may not be able to play sound at all.

## Music

**Music plays at its own speed over everything, and never holds the town up** (owner, 28 December 2026: "ok, let's drop it", of the town waiting for the music). By hand, in a block and on a server alike, a piece lasts as long as it lasts while the game goes on as usual. If the town gets to its end first, the rest still plays. This takes the place of every earlier answer about music making time real: it made players wait for nothing, needed an exception for blocks, for servers and for neighbours' music, and changed nothing in the town.

- **Sheet music as MIDI**, played well or badly by whoever plays it, the player or townsfolk: the arts pack ([mods](mods.md)).
- **The player's own sound files** as records, tapes or CDs: the arts pack.

## Accessibility

Every sound has a line of words, so nothing is only heard. Sound can help a screen-reader player (where people are, rain starting) but must not get in the way of the screen reader: it stays quiet under speech.

## The owner's answers (14 December 2026)

1. **Ambient sound is in the base game.**
2. **The arts pack is on by default**: ticked when a new game starts, and the player unticks it to play without. So the music comes with a new game too.

3. **Ambience first**, then music, in whatever order suits.

## Ambience: the steps (planned 14 December 2026)

Ownership: what can be heard, and how loud, is the simulation's (`internal/simulation`, from what the character perceives, like the words); turning that into sound is a new display package (`internal/sound`), used by the terminal and the window. The simulation never makes noise itself, so it stays embeddable.

1. **What can be heard.** Each turn, the character's observation gets a short list of sounds within earshot: kind (bird, footsteps, voices, transport, animal, rain, wind, bell), how near, how many, and a seed for each. Birds by season, time and weather; footsteps from people actually walking near; voices from the people near and whether they're talking; weather from the day's weather. Tested like any observation; no sound yet. Every sound also has its line of words, shown when sound is off.
2. **The synthesizer.** `internal/sound` makes each kind from its seed as audio: a bird call as a few seeded chirps, footsteps as soft knocks at the walker's pace, murmuring as filtered voice-like noise, rain and wind as shaped noise. Tested by rendering to files offline and checking they're repeatable and quiet enough.
3. **Playing it.** Sound out of the speakers, from the terminal and the window, on or off and a volume in the player's settings, quiet under a screen reader. This needs one audio library (the only new dependency, approved by the owner on 16 December 2026): a free, open-source Go one that runs on Linux, Windows and macOS without a C compiler. To be agreed with the owner before it's added.
4. **The town's own sounds.** The seeded bell or clock, transport fitting the era, animals; and the harsh weather pack's storms.

Each step is played on seed 42 in a large town, listening at dawn, midday, evening and night, and in rain.

## Music in the game window (owner, 14 December 2026)

While the game window is open, a seeded classical work plays as MIDI ([pastimes](pastimes.md)).
- **MIDI files must be openly licensed in their own right** (CC0, public domain, CC BY or CC BY-SA), or made by us from public-domain scores. The work being old isn't enough.
- **Pieces are listed as data,** with composer, title, file, licence, credit, and mood tags (lively for the arcade, calm for cards and chess). A pack can add pieces.
- **Controls:** `music off` and a volume control, quiet under a screen reader.

## Music in detail (14 December 2026)

### Where the music comes from

- **Scores, not recordings.** Classical works are long out of copyright, but recordings and most MIDI files are not.
  - We take public-domain or openly licensed scores (for example the Mutopia Project's typeset scores, each marked public domain, CC BY or CC BY-SA) and turn them into MIDI ourselves, crediting the score's licence.
  - Or we use MIDI files that are themselves CC0 or public domain.
  - Every piece's licence is recorded ([decision 0004](../decisions/0004-free-and-open-content.md)).
- **A `music` table:** id, composer, title, file, licence, credit, moods (lively, calm, solemn, merry), eras, instruments.
  - The game window, the bandstand, a showing's score, the pub piano and a funeral all pick from it by mood and era, seeded.
  - Packs add pieces.

### How it's played

- **The same built-in synthesizer as the ambience** plays MIDI with simple made instruments: a plucked string, a soft organ, a brass tone, a piano-like strike. No sampled sound bank is needed, so nothing unlicensed creeps in. A pack can add an openly licensed sound bank for richer instruments.
- **In the web view, no new dependency at all:** the page's own browser audio plays the same notes, so sound can come there first.
- **In the terminal,** the audio library from the ambience steps plays it.

### Played by people

- When a townsperson or the player plays music (the bandstand, the pub piano, a busker, the arts pack's sheet music), it's the same piece played by them.
- Their skill decides how well: a beginner's timing wavers and a wrong note slips in, by a seeded chance that falls as skill grows; a skilled player adds a little expression.
- It's heard by everyone within earshot, by the hearing rules, and told in words too ("Someone is playing the piano, haltingly").
- **Practice** improves it, as any skill.

### Where music plays

| Where | What | When |
| --- | --- | --- |
| The game window | Lively pieces for the arcade, calm ones for cards and chess | While the window is open |
| The bandstand | Marches and tunes, played by the band | Sunday afternoons |
| The pub, the café, the dance hall | Whoever's at the piano, or a band, by era | Evenings |
| A showing | A score of fitting moods, by scene | During the film or play |
| A funeral, a wedding, a town day | Solemn, joyful or merry pieces | At the occasion |
| At home | The player's own records (arts pack), or practising an instrument | When chosen |

### The music shop, and things to play music on (owner, 14 December 2026)

"There should be some kind of store where you get sheet music or records or CDs or whatever fits the era, but it's always classical MIDI unless someone has the arts mod on and people are uploading their own music that they created and own. And there could be items to play the sheet music, like an instrument, or a CD player to play the CD."

- **A music shop in every town of fitting size,** named and stocked by era:

  | Setting | The shop | What it sells | What plays it |
  | --- | --- | --- | --- |
  | The twenties | music seller's | sheet music, gramophone records | a piano, fiddle, flute; a wind-up gramophone |
  | The fifties | music shop and record shop | sheet music, records | instruments; a record player or radiogram |
  | Present day | music shop | sheet music, CDs, records again | instruments; a CD player, a record player |
  | The colony | the archive kiosk | sheet music on slates, music chips | instruments; a chip player |
  | After the floods | the swap stall | salvaged sheet music, old records | salvaged instruments; a hand-cranked player |
  | Garden town | the music library | sheet music to borrow | instruments; a shared player at the hall |

  The shop is a street business with its roles (a seller, and in a big town a tuner or repairer), wares and settings, like any other ([workplaces](workplaces-and-economy.md)).
- **What's on them is always a classical piece from the `music` table,** played as MIDI:
  - a record, CD or chip is a thing with a piece (or a seeded few) on it, its label in seeded words fitting the era: "a shellac record of a waltz", "a CD of piano sonatas";
  - sheet music is a thing that holds a piece's score.
- **Unless the arts pack is on,** and the player has added music they made and own themselves (arts pack, [mods](mods.md)):
  - their pieces can be on records and CDs too, and in the shop if they choose;
  - only the player's own work, with their say-so;
  - nothing anyone else made unless it's openly licensed ([decision 0004](../decisions/0004-free-and-open-content.md)).
- **Things to play music on:**
  - **Instruments,** bought at the shop or made ([materials](materials.md), crafting):
    - `play SHEET on the piano` plays the piece with the player's own skill for that instrument, wrong notes and all, getting better with practice (above, "Played by people");
    - without sheet music, someone can only play what they've learned by heart, which grows with practice.
  - **Players for records and CDs,** by era: gramophone, record player, CD player, chip player.
    - `play RECORD` on one plays the piece, as recorded, so there are no wrong notes;
    - a wind-up gramophone runs down and needs winding.
  - Both are things with materials, condition and worth: a scratched record skips, and a worn player crackles.
- **Who hears it:** everyone within earshot, by the hearing rules, and the words say it ("A gramophone is playing a waltz next door"). Music at home lifts the mood of those who like it, by nature. Neighbours who don't like it, at night, may knock.
- **Townsfolk buy and play too,** by taste: a seeded liking for some moods and instruments, a few records at home, someone practising scales in the evening, the pub's piano player. A record you know someone loves is a gift that suits them.
- **The music in the game window** (above) and the shop's stock come from the same `music` table, so a piece you hear at the arcade may be one you can buy.

### Three songs of your own, and a player (owner, 27 December 2026)

- **Three songs in a new game.** The player picks three out of a great many openly licensed classical pieces, all MIDI, or leaves them to the seed. They start with the three, and with something of the town's era to play them on, from the table above: a wind-up gramophone, a record player, a CD player.
- **More music comes from the town:** from the shop, as presents, and by borrowing and swapping. Townsfolk have their own, by taste.
- **Putting a song on doesn't change time** (dropped, owner, 28 December 2026; above).
- **First person is real time too,** with or without music.
- **A fight while a song is on** (owner, 27 December 2026, by the question tool):
  - Fights stay turn by turn with a song on. A turn timer was to come with real time, and went with it (ours: it only made sense together).
  - **A calm song can stop a fight:** before it starts, somebody who likes the song has a better roll to back down.
  - **A lively song helps:** somebody who likes the one playing gets a small bonus to hit, player and townsfolk alike.
  - **The player can get broken:** a fight in the same room can knock it over, by the wear and breaking already built.
  - To settle when it's built: how long a turn is on each difficulty, and more time, or none, for anyone who needs it, such as with a screen reader.
- **Other people's music is heard too** (owner, 28 December 2026: "if someone is playing music out of a player u should hear it, or singing in the town square"): a record player or somebody singing is heard by everyone near enough, louder the closer they are, whoever put it on, a townsperson or another player.
  - Suggested, not yet agreed: everybody hears the same piece at the same point in it; on a server a song plays at its own speed for whoever's near, while the shared clock goes on as it was ([town clock](town-clock.md)); listening is what those people are doing for that time.
- **Anybody's music within earshot makes time real,** not only a song the player put on (owner, 28 December 2026: "if another townsfolk plays music it should slow down time"). How that goes with one shared clock on a server is to settle with multiplayer ([town clock](town-clock.md)).

### Music comes first now (owner, 28 December 2026)

"We should add music now to figure out the bugs now." Brought forward from step 24; the ambience stays there. The owner's picks, by the question tool:

- **Your own songs and player first:** three songs picked in a new game, something of the era to play them on, and something to hear while getting on. Music around town comes after.
- **Music plays at its own speed** by hand and in a block (owner, 28 December 2026; above).
- **Off until it's turned on.** The words say what's playing either way.
- **On a server** the clock is steady and music doesn't slow it (owner, 28 December 2026, settled; [town clock](town-clock.md)). It plays at its own speed for whoever's near. A song is only its piece, place and starting time, and each player's own computer plays it.
- **Shared with the arcade:** its instruments, its six pieces and its way of turning scores into notes ([arcade Underslop](arcade-underslop.md), step 8), so there's one music maker and one list of pieces.

**Sounds too, now** (owner, 28 December 2026): "we should do sounds now so I have time to test it while we build other stuff. Music needs to be tested in real time, it's hard to write a unit test for it, you kinda have to feel it."

**Built so far** (28 December 2026):
- `internal/sound`: nineteen sounds of a town, made from a seed (birds, dawn, crickets, three kinds of footstep, voices, rain, wind, a bell, a tram, a cart, a motor, a dog, hammering, a door, water).
- `internal/music`: the arcade's six pieces as notes, and its four instruments, made into sound files in memory. The arcade still has its own copy until its branch is merged; then it uses this one.
- `sloptown listen`: a page with all of them on it, each numbered, alone or together, with a button for another town's sounds.
- **Waiting for the owner's ear:** which sounds are wrong, too loud or too much alike.
- **Not built:** any of it in the game. Next are what can be heard from where the character is, your three songs and the player, and time going real.

**Real time while a song plays was built and taken out the same day** (owner, 28 December 2026; above). It was never in a version pushed to the game.

**Built** (28 December 2026; `internal/simulation/songs.go`, `cmd/sloptown/songs.go`, `internal/view/web/sound.js`):
- **Three songs in a new game,** with a button to hear each first. A kind and a mood narrow the list, it shows 20 at a time, and any title can be typed. What isn't picked is the seed's.
- **Something of the time to play them on,** in the player's own home: a wind-up gramophone, a record player or radiogram, a CD player, a chip player, a hand-cranked one. In a van it stands on the box.
- **`play song NAME` and `stop the music`,** and a Music choice in the menu while there's something here to play. A song ends by itself.
- **Heard** in the same room, from the next room, and along the street within three squares of the door.
- **The clock** takes no notice. The page plays a piece to its end even when the town has got there first, and stops it when it's turned off or out of hearing.
- **`sound on`** has the page play it. It's off until then, and the words say what's playing either way.
- **Other people's music** (`internal/simulation/neighbours_music.go`): some households have a piece or a few on of an evening, on about two evenings in five, more often where somebody's outgoing or plays. It's heard in their home, and faintly in the street by their door; it's off when nobody there is up; and it isn't yours to turn off. The page finishes one piece before going on to the next.
- **Not yet:** records as things to buy, give and swap; townsfolk talking about what's on, or putting it on for a guest; a wind-up running down; how people feel about it; and any of it in a terminal with no page.

**The town's own sounds, the first part built** (28 December 2026; `internal/simulation/sounds.go`, `cmd/sloptown/town_sounds.go`). With `sound on`, the page plays what the character can hear, and says it in words too ("You hear: …"), under any music:
- rain and wind, faint indoors; birds by day, louder at first light in spring and summer and faint in winter, quiet in rain, fog and snow; crickets on summer nights;
- footsteps of people who've just moved nearby, changed by snow, wet and the trail; talk, and a busy room; hammering where somebody's building; a bath running; a dog, now and then, where there is one;
- all by the same rule of hearing as the words, so a closed door stops it. Which bird it is isn't said: that's for listening to find out.
- **Not yet:** the town's bell or clock, what goes by in the street, doors, work inside shops and workshops, other animals, and sounds during a walk made in one go, where the page hears only where it ends.

### The library so far (28 December 2026)

- **640 pieces** by 184 composers, counting "traditional" as one, in 2.6 MB (`internal/music/library.tsv` and `pieces.bin`), from the Mutopia Project's openly licensed scores. `internal/music/convert` adds more. Each says when it's from, how it feels, who's to be thanked, and **who it takes to play it**: a piano's two hands are one part, and a quartet is four. So pieces in parts are ready for townsfolk to play together.
- Left out: hymns (for the [faith pack](mods.md)), exercises, anything perhaps still in copyright, and licences the game doesn't use.
- The moods are worked out from how busy a piece is and whether its key is minor, and nobody has checked them by ear.
- **Eleven instruments** now: harpsichord, organ, pipe, reed, brass, voice and music box besides the first four.
- **58 town sounds**, 39 of them new: animals, weather, work, the house, and a few for future towns.
- **Thin so far:** jazz (20) and folk (34), and hardly anything from outside Europe and America but Japan.

### Taking up music (owner, 28 December 2026)

After hearing the listening page: "I love the sound. We need tons of music and a place to get more."

- **Tons of music:** many more pieces, all from openly licensed or out-of-copyright scores, each credited.
- **Where it comes from, by era:** the shops in the table above, with a music-box shop too, and in future towns a shop that sells downloads and the little player they go on (a made-up one, not a real product).
- **Playing yourself:** you take up an instrument, learn scores and practise them. How well a piece goes is a roll with your skill in it, and you get better. The plan's rules for this are above ("Played by people").
- **Pieces in parts:** a piece for more than one instrument needs somebody for each part. You can ask townsfolk who know theirs, and play it together.
- **Where to play:** busking, the town square, a bar.
- **Townsfolk too:** they take up instruments, practise and get good, and play together without you. Same rules for both.
- **Music in a fight:** somebody can play while others fight, or set a music box going. Perhaps a street gang that does just that. Goes with "A fight while a song is on", above, and [the brawler's pack](mods.md).
- **They half notice:** now and then a townsperson says something like "time goes differently when there's music on", in their own way by their nature. A small wink at the player, never an explanation of the game.

**The owner's answers** (28 December 2026, by the question tool):
- **The first instrument:** somebody whose hobby is music starts with one, which the player picks in a new game. Anyone else buys one, or is given or lent one. The same for townsfolk.
- **How well it goes is a roll with your skill,** not a game of pressing keys in time. How well you know the piece and how you feel count too, and the wrong notes are heard.
- **Learning a piece:** get the sheet music and play from it at once, badly at first. Practised enough, it's known by heart and needs no sheet. Harder pieces take longer. Learning by ear was offered and not chosen.
- **Playing in the street** can bring all four: tips from people who like it, somebody asking to join in where the piece has a part for them, grumbles for bad playing or late nights (and a word from the law if it's kept up), and people dancing to lively pieces.

- **Playing together** (28 December 2026, by the question tool):
  - **A part nobody has isn't heard.** Two players are enough to begin. It sounds thinner, and people like it less.
  - **Getting people, all three ways:** ask somebody ("Will you play this with me?"), who says yes or no by how they like you, their nature and whether they're free; musicians nearby join in by themselves, and you can join in with them; or agree a time and place, and they turn up, some late and a few not at all.
  - **Bands, with a name you pick.** The same people playing together get better together, the town gets to know the band, and tips are shared out. Townsfolk have them too.
  - **How bands go** (28 December 2026, by the question tool):
    - **Starting:** once you've played with somebody a few times, you can ask them to start one. They say yes or no by how they like you and how it's gone. You pick the name, and can change it later.
    - **Where they play:** at home, in the street, pubs and cafés (you ask whoever runs it, who goes by how well known the band is, for a fee and tips), a Sunday afternoon at the bandstand (no fee, but many hear it), and dances, fairs and weddings once people know the band and ask for it.
    - **Leaving:** townsfolk leave for reasons you can see: falling out, never practising, or somebody who keeps not turning up. They say so first, so it can be put right. You can leave, or ask somebody to go, and they'll mind.
    - **One band at a time.** Anybody can still play with anybody.
  - Built in that order: asking, joining in, a time to meet, bands.

**The order it's built in** (ours): instruments, sheets and playing a piece, heard with its wrong notes; the shop; playing in the street; playing together; then townsfolk's half noticing.

**Instruments and playing, built** (28 December 2026; `internal/simulation/playing_music.go`, `internal/music/playing.go`):
- **Eight to take up:** piano, guitar, koto, violin, cello, flute, clarinet and trumpet. Whoever's hobby is music has one at home and two to four pieces that suit their skill. A new game has a choice of instrument under Your music. A piano stays at home; the rest can be carried and played anywhere.
- **`play piece NAME`,** or Music in the menu, which says how hard each piece is. A piece takes the minutes it lasts, and leaving off early stops it.
- **How it goes** is a die with skill, how well they know it and the state they're in, against how hard it is. On average, out of a hundred, a beginner at a hard piece slips 50, somebody skilled 21, and the beginner who knows it by heart 32. Slips are heard: wrong, late and missed notes, and a wandering pace.
- **By heart** after a number of times that's each person's own, more for hard pieces. Somebody with no hobby of music, and room for one, takes it up by playing.
- **Townsfolk** play at home of an evening, and are heard from the street like any music.
- 404 of the 640 pieces can be played by one person. Another 222 take two or more.
- **The music shop** (`internal/simulation/music_shop.go`): every big town has one, under its era's name: a music seller's in the twenties, a music and record shop in the fifties, an archive kiosk in the colony. A smaller town's music is sold in one of its other shops. It has three to five kinds of instrument, seven to eleven scores and four to seven records (or CDs, or music chips), picked by the seed. A score is yours to play from then on; a record goes with the ones at home. Townsfolk buy there too: an instrument if they've none, and scores they can play. You can try an instrument at the counter.
- **Playing in the street** (`internal/simulation/busking.go`; the owner chose all four, 28 December 2026): play out of doors, or somewhere people sit, and everyone in earshot makes up their own mind, once a set. Some tip, and tips are taxed like any income. Some dance, some hum, clap or sing along, and some grumble. It goes by their nature and hobbies, how well it's going, whether they like you, and the hour: late at night nearly everyone grumbles. Some townsfolk take a light instrument about with them and play a few pieces to the street of an afternoon, by the same rules.
- **They half notice** (`internal/simulation/music_noticed.go`): with music on beside you, somebody now and then remarks that time goes oddly with it, or that there's always a tune about when you are. How they put it is by their nature, and nobody says it again for days.
- **Playing together: asking** (`internal/simulation/playing_together.go`, 28 December 2026): a piece in parts needs two people or more, each with something to play a part on.
  - **`ask NAME to play PIECE`,** or Music in the menu, which lists who near you has something to play it on. Yes or no goes by how they like you, their nature, how good they are, the hour and whether they're at work. A no holds for a few hours. A yes keeps them by you, ready, for about half an hour, and playing the piece starts you all.
  - **Each part is played by whoever has it,** on their own instrument and with their own slips. A part nobody has isn't heard, and counts against how it's liked. When whoever began it leaves off, it's over for everybody.
  - **In the street** what's in the case is shared out evenly, and what won't divide goes to whoever began it.
  - **The music:** a musician's first sheets have one in parts where there's one they could play, and the shop has three to six more. 222 pieces are open to two players or more, 118 of them with two parts. How hard one is goes by its hardest part.
  - **Townsfolk ask each other,** at home of an evening and in the street, by the same rules. They don't ask the player yet.
  - **Joining in:** a townsperson near with something to play a missing part on can come in by themselves, and is heard from then on. They make up their mind once a piece: harder for somebody they don't know, or who's playing badly. **`join in with NAME`** does the same for you, with anybody playing a piece that has a part for you.
  - **A time to meet** (`internal/simulation/meet_to_play.go`): `meet NAME to play PIECE tonight at home`. It can be three this afternoon or seven tonight, or the same times tomorrow, at home or where you are. In the menu it's under the person and under Music, for anybody you've reason to know plays. Whoever agrees fetches their instrument from home and comes to the door. About four in five come or better, more if they're careful; some are late; a few don't come, and you're told once you've waited long enough. You're reminded half an hour before. Coming when you said earns trust, and not being there loses it, for you as well. Nobody can bring a piano, or agree to a time they're working.
  - **Townsfolk arrange evenings with each other,** at whoever asked's home, when they're beside somebody they know plays.
  - **A knock at your own door** (`door_knock.go`; owner, 28 December 2026: "You're told, and you pick"). Your front door was never opened to a townsperson who knocked, so whoever came to see you went away. Now you're told who it is, or that it's nobody you know, and it stops a block. `let them in` or `leave the door`, first in the menu while they wait. They wait four to nine minutes, then go, and some mind. Somebody asked round to play is let straight in.
- **Bands, built** (`internal/simulation/bands.go`):
  - **Starting one:** after two to four pieces with somebody (it depends on who), `start a band with NAME called ANYTHING`. The menu offers three names and one of your own. They answer by how they like you, how much you've played together, and their nature; after a no, they aren't asked for a few days. `ask NAME to join the band`, up to five people. `name the band`, `leave the band`, or `tell NAME to leave the band`, who minds.
  - **Better together:** a band's rough edges go as it plays more pieces together, and bandmates say yes to playing more readily.
  - **Known in town:** who's heard them is counted, and somebody who's heard them before tips more readily.
  - **Townsfolk's own:** about one band to seventy people in a new town, more started by themselves after playing together, and a practice some evenings at the home of whoever has the music.
- **A band's evenings, built** (`internal/simulation/gigs.go`): `ask NAME for a gig`, to somebody at work in a pub, a café or anywhere else people sit to eat. It's a die against how well known the band is, how practised, and how they like whoever asks. A yes is the next free evening, or afternoon where they shut early. The band comes by itself, two to four pieces make the evening, and the place pays a fee shared between whoever came, taxed, besides tips. If nobody plays, they won't have the band back for two to four weeks. Townsfolk's bands find evenings by themselves, and people who know a band, or play themselves, go to hear it.
- **The bandstand and the dance, built** (`internal/simulation/bandstand.go`): a bigger town has a bandstand on its street. Beside it, `take the bandstand` puts the band down for the next free Sunday afternoon: no fee, but whoever's about hears it and can tip. The village hall asks the band the town knows best to play the week's dance, the day before, once it's known well enough: `play the dance` or `turn down the dance`. Townsfolk's bands do both. Weddings wait until they're an occasion people go to (step 16).
- **Leaving a band, built** (`internal/simulation/band_leaving.go`): a townsperson leaves over a row or lost trust, a band that hasn't played for two to four weeks, or somebody who keeps not turning up. They say so first, to your face or by a note, and go five to ten days later unless it's put right.
- **Music to carry, built** (`internal/simulation/carried_music.go`; the owner asked why they couldn't carry their music, 28 December 2026): the shop that sells music sells something to play it on that goes with you, by the town's time. "Depend on what it is" decides who hears it: a small one is heard by whoever carries it and nobody else, a big one by everybody near, who like it or mind it by their nature, and more late at night. The twenties have only the big one, a suitcase gramophone. It plays the songs you have at home. Townsfolk who like music buy them and play them out of doors.
- **Sound starts on** (the owner, 28 December 2026), until it's turned off in Settings. With it off, the game says so when music starts where you are.
- **The owner's answers**, by the question tool, 28 December 2026:
  - **Lending and giving** (**built**, 28 December 2026: `internal/simulation/music_passed.go`; townsfolk borrow from each other and ask you, and bring a piece to your door, or leave it on the mat): give a piece for good, or lend it. You're without it while it's out. Most people bring it back in a few days; some forget and need asking, by their nature. You can borrow the same way, and they mind if you don't return it.
  - **New pieces at the shop** (**built**, 28 December 2026: `internal/simulation/music_orders.go`; type `order the music for PIECE` or `order the record of PIECE` in the shop, or pick from everything there is by who wrote it; a note says it's come, and it's handed to you there): a few new ones each week, common ones often and rare ones now and then; you can order any piece and it comes in a few days; and townsfolk who like music mention what they've seen there.
  - **Singing** (**built**, 28 December 2026: `internal/simulation/singing.go` and `internal/music/singing.go`; type `sing`, `sing PIECE`, `sing along with NAME` or `stop singing`, and you carry on with what you're doing; a bandmate with no instrument sings; each person's voice is their own, high or low, humming or *la la la*): you can sing anywhere, and people near react as they do to playing; a band can have a singer, and you can sing along with somebody playing; townsfolk sing by themselves, at work, on the way home and in the pub, by their nature. The voice is made by the computer: humming and *la la la*, no words sung.

### Steps

1. **The music table** and a first set of openly licensed pieces, each credited.
2. **Music in the web view** through the browser's audio, starting with the game window.
3. **The synthesizer plays MIDI** in the terminal, with the audio library (approved by the owner, 16 December 2026).
4. **Played by people:** skill in timing and wrong notes, heard within earshot.
5. **Music at places and occasions:** the bandstand, the pub piano, showings, funerals.
6. **The music shop and things to play music on:** sheet music, records and CDs by era; instruments and players; the arts pack's own music.
   - Test: every setting's shop sells what fits it; a record plays its piece with no wrong notes; sheet music on an instrument follows the player's skill; with the arts pack off, every piece is from the `music` table.

Each step keeps sound optional: with sound off, the words say what plays.
