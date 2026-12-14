# Sound

Owner requests, 14 December 2026. The ambience steps are below; music is worked out in "Music in detail". Not built. The game is played in words today; sound is an addition that must never be needed to play, and must work offline with no paid dependency.

## Ambient sound from the seed

A town that sounds like itself: birds, footsteps, murmuring, animals, transport and weather, all made by the game, not recorded.
- **Made, not sampled.** A small synthesizer built into the game makes each sound from a few seeded numbers: a bird's call is a short run of pitches and a rhythm, footsteps a soft knock at a walking pace, murmuring a shifting blur of voice-like tones, rain a hiss with drops in it. MIDI suits the music; the ambience needs the synthesizer's own noises as well. Free recordings (public domain or CC0) could be added by a pack, each with its source recorded.
- **Seeded.** Each town has its own birds (a seeded few, from a list of call shapes), its own church bell or clock, its own transport (a tram's bell, a cart's wheels, a bus) and animals fitting its era: the same town always sounds the same, and two towns differ.
- **Only what the character could hear.** Sound follows the same rules as the words: what's within earshot of the player's character, nothing else. Murmuring grows with the people nearby; footsteps are those of people actually walking near; birds sing more at dawn and in spring and fall quiet in rain; the street goes still at night. It never gives away what the character couldn't know.
- **The weather** (richer words, step 1) sounds too: rain, wind, the hush of snow. The harsh weather pack adds storms.
- **Settings.** Sound on or off, and its loudness, saved with the player's settings. Off by default in a plain terminal, where the game may not be able to play sound at all.

## Music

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
3. **Playing it.** Sound out of the speakers, from the terminal and the window, on or off and a volume in the player's settings, quiet under a screen reader. This needs one audio library (the only new dependency): a free, open-source Go one that runs on Linux, Windows and macOS without a C compiler. To be agreed with the owner before it's added.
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
- **In the terminal,** the audio library from the ambience steps (to be agreed with the owner) plays it.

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

### Steps

1. **The music table** and a first set of openly licensed pieces, each credited.
2. **Music in the web view** through the browser's audio, starting with the game window.
3. **The synthesizer plays MIDI** in the terminal, once the audio library is agreed.
4. **Played by people:** skill in timing and wrong notes, heard within earshot.
5. **Music at places and occasions:** the bandstand, the pub piano, showings, funerals.

Each step keeps sound optional: with sound off, the words say what plays.
