# Dreams

Owner request, 14 December 2026: "npcs and players should have a chance to have a 1-4 sentence seeded dream. It's easy to forget the dream, and some npcs don't care about dreams, however others love dreams and want to hear about them." In the base game. Not built yet.

## What it would be

- **A chance of a dream.** Each night's sleep ([food and sleep](food-and-sleep.md)) may bring a dream. The chance is seeded for each person and each night, and is a little likelier after a long or restless sleep.
- **One to four sentences, seeded.** The words come from the word database ([richer words](richer-words.md)), not from a list of whole dreams.
  - A dream mixes the dreamer's own life: a place they know, someone they've met, something from their day or their hopes ([inner life](inner-life.md)).
  - It mixes in dream-stuff: a door that opens onto the sea, the bakery full of snow, a letter they can't read.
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
