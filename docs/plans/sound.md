# Sound

Owner requests, 14 December 2026. Not designed in detail or built. The game is played in words today; sound is an addition that must never be needed to play, and must work offline with no paid dependency.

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
