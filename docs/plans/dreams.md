# Dreams

Owner request, 14 December 2026: "npcs and players should have a chance to have a 1-4 sentence seeded dream. It's easy to forget the dream, and some npcs don't care about dreams, however others love dreams and want to hear about them." In the base game. Worked out in detail below ("The design in detail"). Not built yet.

## What it would be

- **A chance of a dream.** Each night's sleep ([food and sleep](food-and-sleep.md)) may bring a dream. The chance is seeded for each person and each night, and is a little likelier after a long or restless sleep.
- **One to four sentences, seeded.** The words come from the word database ([richer words](richer-words.md)), not from a list of whole dreams.
  - A dream mixes the dreamer's own life: a place they know, someone they've met, something from their day or their hopes ([inner life](inner-life.md)).
  - It mixes in dream-stuff: a door that opens onto the sea, the workplace full of snow, a letter they can't read.
  - Each dream is put together from fragments, so no two are the same. The fragments are packs' to add to.
- **Easy to forget.** On waking, the dreamer remembers it or not, by a seeded chance. A remembered dream fades over the morning. Telling it to someone, or writing it in the journal, keeps it.
  - The player sees it once on waking, if they remember it: "You dreamed that…". After that it's in the journal only if they keep it.
- **How people feel about dreams.** Everyone, the player too, loves dreams, doesn't think much of them, or is in between. It's seeded, leaned by their nature: curious people and warm people lean toward loving them. Each end has its strength:
  - **Loving dreams**, they remember their own dreams more often and keep them longer. They want to hear other people's, and ask "Did you dream last night?" Being told a dream warms them to the teller ([affection](../../internal/simulation/affection.go)).
  - **Not caring for dreams**, they're unbothered by a bad one and wake steady: a strange dream doesn't follow them into the day.
- **Telling.** While someone remembers a dream, they can tell it to anyone nearby: the player with `tell NAME your dream`, the townsfolk on their own. Someone who loves dreams listens, and may ask for more. Someone who doesn't care says so kindly, or changes the subject.
- **The same rules** for the player and the townsfolk.

## The owner's answers (14 December 2026)

1. **Nightmares, yes.** A nightmare lowers the dreamer's mood a little. Someone who doesn't care for dreams shrugs it off sooner (their strength).
2. **Only nightmares hint at something true, in a riddling way.** An ordinary dream is only a dream. A nightmare may carry a true thing, told slant. In a mystery town, a witness who heard the thud might dream of a door that won't stay shut, or a bookend that bleeds ink. It's never a name or a plain answer. It's a riddle the dreamer may not see the sense of, and neither may whoever they tell. The truth it hints at must be something the dreamer saw, heard or was told, so the clue stays fair.

## The design in detail (14 December 2026)

### What the code has now

- Sleep has a quality, 1 to 5, worked out as someone lies down from their day: hunger, tiredness, upset, grief, guilt and lateness (`sleep_quality.go`). Waking is in `night.go`.
- People's notebooks hold what they saw, heard and were told, each with its source. Their hopes are goals (`goals.go`).
- Nobody dreams yet.

### Dream-stuff as data

| Table | Columns | What it holds |
| --- | --- | --- |
| `dream_fragment` | id, part, tone, words | A piece of a dream. `part` is opening, turn or ending. `tone` is ordinary, odd, lovely or nightmare. `words` has slots for the dreamer's own life: {place}, {person}, {thing}, {hope}, {fear}. Example: "You were back at {place}, but the doors were all on the ceiling." |
| `dream_image` | kind, words | Images that stand in for something: for a weapon, a place, a sound, a person. Used by nightmares' riddles (below). Example: for a heavy thing, "a stone that kept getting heavier in your pocket". |
| `dream_setting` | fragment, setting | Fragments that only fit some settings: the colony dreams of open sky, the flood town of dry land. |

Packs add fragments and images, so a hedge-magic pack's dreams are full of its own strangeness.

### A night's dream

- **Whether there's a dream,** at waking:
  - a seeded chance per person per night;
  - a little likelier after a long sleep or a restless one (sleep quality 1 or 2).
- **What kind:**
  - a nightmare is likelier after a bad night, grief, a fright, guilt, or something seen that shook them, by the same causes sleep quality counts;
  - otherwise the dream is ordinary, odd or lovely, by mood and seed.
- **How it's built:**
  - one to four sentences: an opening, up to two turns, and sometimes an ending, picked by the seed from the fitting tone;
  - the slots are filled from the dreamer's own life: a place they know, someone they met lately or think of often, a thing from their day, a hope from their goals, a fear from what upset them.
  
  So two people's dreams on the same night are their own, and no two are alike.
- **Only nightmares hint at the truth** (owner, 14 December):
  - a nightmare may carry one true thing the dreamer saw, heard or was told: a sound in the night, a weapon, a place;
  - it carries it as an image from `dream_image`, never as a name or a plain answer;
  - the image comes only from the dreamer's own notebook, so it's fair;
  - a witness who heard a thud may dream "a door that wouldn't stay shut, banging and banging";
  - someone who saw the bookend may dream "a bookend that bled ink onto your hands".
  
  Whether the dreamer, or anyone they tell, makes sense of it is up to them.

### Remembering and forgetting

- **On waking,** they remember it or not, by a seeded chance raised by loving dreams.
- **A remembered dream fades** over the morning: by midday it's gone, unless it's told to someone, or the player keeps it (`keep the dream`, which puts it in the journal).
- **Nightmares** are remembered more often, and lower mood a step, a little longer for someone who loves dreams. Someone who doesn't care for dreams shrugs it off by breakfast.
- **The player:**
  - sees the dream once, on waking, if their character remembers it ("You dreamed that…"). Nothing is shown if they don't remember it;
  - `dream` shows it again while it's still remembered.

### How people feel about dreams

- **A seeded leaning per person,** from loving dreams to not caring, leaned by nature (curious and warm people lean toward loving them).
- **Each end has its strength:**
  - loving dreams: they remember more, keep them longer, and are warmed by hearing others' dreams;
  - not caring: they wake steady, whatever the night brought.

### Remembering, by the seed, from never to never forgetting (owner, 14 December 2026)

"Some people maybe never have a dream they can remember, and some people have dreams they can never forget. It's all from a seed, even the player. But the dream person can help you dream if you don't dream, or if you want to have a memorable, vivid dream, and take advantage of nightmares."

- **Dream recall is a seeded trait per person, the player too,** across the whole range:
  - at one end, someone who never remembers a dream: they wake each morning with nothing, and say so if asked;
  - at the other, someone who remembers vividly, for whom now and then a dream is unforgettable: kept for life like a big memory, told for years, maybe the start of a hope or a fear;
  - most people are in between.
  
  The remembering chance in "Remembering and forgetting" above is scaled by it, and an unforgettable dream skips the fading.
- **Dreamwork, a skill like any other,** grows by practice:
  - keeping dreams in the journal;
  - telling them;
  - trying the dream person's ways (below).
  
  It moves someone's recall up a little over time, never past a seeded ceiling, so a never-rememberer can learn to catch a dream now and then.
- **The dream person:**
  - a townsperson the seed picks who loves dreams and has high dreamwork;
  - their role fits the setting: the apothecary, a fortune teller at the fair, a retired nurse, an old neighbour, the colony's sleep tech;
  - in a big town there may be two.
  - **On easy and medium, they're known:** the default mentor can point you to them.
  - **On hard, you find them,** by hearing people talk about dreams.
- **What the dream person can do,** asked in talk, by the same rules as [mentors](mentors.md) (they help if they like you well enough):
  - **Help you dream at all:** they teach a way of waking slowly and holding still. Practising it raises your dreamwork, so you remember more often.
  - **A vivid night:** a calming tea from the apothecary, a quiet evening, an early night. The next night's dream is likelier, longer (up to four sentences) and likelier to stick. Seeded per person: it doesn't always work.
  - **Taking advantage of nightmares:**
    - they help you sit with a nightmare you remember and turn its image over;
    - with them, a nightmare's riddle is told a little more plainly: not the answer, but which of your own memories it came from ("It's the night you couldn't sleep, isn't it? The door banging…");
    - this stays fair: it only points back at something you already knew, never at anything new.
  - **Townsfolk ask them too.** A dream-lover visits the dream person, and someone troubled by nightmares may go for help.
- **The same for the player:** the player's recall is seeded at a new game. A player who never remembers can change that with practice and the dream person's help, or leave it. Not dreaming is a quiet strength: those nights are always peaceful.

### Telling dreams

- **Anyone who remembers a dream can tell it:** the player with `tell NAME your dream`, townsfolk by their own choice in talk.
- **How the listener takes it:**
  - someone who loves dreams listens, asks a question back, may tell one of their own, and warms to the teller;
  - someone who doesn't care says so kindly, or changes the subject;
  - a told dream is kept by the listener for a while too, as something told.
- **Asking:** dream-lovers ask people they're close to, "Did you dream last night?", so a remembered dream gets told.
- **Overhearing:** a dream told aloud can be overheard, like any talk.
- **A nightmare's riddle, told on,** passes to the listener as an image they were told, not as a clue. It's fair game for a detective to think about, and gives no answer by itself.

### Steps

1. **Dreams on waking:** fragments, the dreamer's own life in the slots, tones, remembering and fading.
   - Test: across a hundred nights in a town, everyone dreams sometimes and not always; no two dreams match; every slot is filled from the dreamer's own knowledge.
2. **Nightmares and their riddles.**
   - Test: a nightmare's image always comes from something the dreamer knew; nightmares follow bad nights and frights more often; nobody dreams the culprit's name.
3. **Recall from never to unforgettable, dreamwork, and the dream person:** learning to remember, a vivid night, sitting with a nightmare.
   - Test: recall spans the whole range across a town; an unforgettable dream never fades; practice raises recall up to its ceiling; the dream person's help with a nightmare points only to the dreamer's own memory.
4. **Feeling about dreams, and telling them.**
   - Test: dream-lovers remember more and are warmed by being told; someone who doesn't care wakes steady after a nightmare.
5. **Asking and overhearing.** Played live in a mystery town, reading the base-game printout.
