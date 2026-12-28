# Content pack manifests

Bundled packs live under `content/<id>/`. Reserve `mods/<id>/` for locally installed third-party packs. To check the [bundled example](../content/smoke/manifest.json) from the repository root, run:

```sh
go run ./cmd/packcheck ./content/smoke
```

The checker reads one regular file named `manifest.json` from the chosen directory. Use a UTF-8 JSON object up to 64 KiB in size, with each of the following fields present once. Unknown fields and trailing data cause an error.

| Field | Meaning in version 1 |
| --- | --- |
| `manifest_version` | Integer `1` selects this metadata format. |
| `content_api` | Integer `1` identifies the compatible host content contract. |
| `id` | Stable pack ID. Start with a lowercase ASCII letter. Use lowercase letters, digits and single hyphens between segments. |
| `version` | Positive integer pack revision. Increment it when publishing changed content. |
| `dependencies` | Array of other pack IDs. Use `[]` for a standalone pack. Each ID must be unique and different from this pack's ID. |
| `goes_with` | Optional. IDs of packs yours is good with. The new-game screen says so; nothing is loaded for it. |
| `clashes_with` | Optional. IDs of packs yours doesn't suit, such as another climate. The screen warns whoever ticks both, and lets them. Saying it in one of the two is enough. |
| `opens` | Optional. What there is only when other packs are on too: `[{"with": ["other-pack"], "gives": "a few words"}]`. The screen says it beside the pack, and again when the last of them is ticked. |
| `adult` | Optional. `true` marks the pack as for adults. Absent or `false` means it is not. It is never on by default. The game asks once to confirm the player is 18 or over, and asks again when a save that names the pack is opened on a new machine. `packcheck -release` refuses an adult pack, and so does a pack found in `content/`. |

## Lists

A pack can also change the game's procedural lists with an optional `lists.json` beside its manifest (built 30 November 2026). The [example pack](../content/example-lists/lists.json) shows all three lists:

```json
{
  "basement_reasons": {"mode": "add", "entries": [{"id": "lost-bet", "story": "You lost a friendly bet ..., and the {host} took you in ..."}]},
  "keepsakes": {"mode": "add", "entries": [{"id": "brass-spyglass", "name": "brass spyglass", "use": "You spend a minute looking through ..."}]},
  "quest_wants": {"mode": "change", "entries": [{"id": "wooden-spoon", "item": "recipe book"}]}
}
```

| List | Entry fields | Used for |
| --- | --- | --- |
| `basement_reasons` | `id`, `story` (up to 300 characters; `{host}` is replaced by the host's name, and no other braces are allowed) | Why the player is staying in someone's basement, from super hard up |
| `keepsakes` | `id`, `name` (up to 40), `use` (up to 300) | The quest reward that shows its owner their own hidden numbers |
| `given_names`, `family_names` | `id`, `name` (one word, up to 40) | The names of the townsfolk in a town the player sized ([procedural towns](plans/procedural-towns.md)). Each townsperson gets one of each, and no two share both. The base lists are in the word store (`internal/storage/lexicon/names.sql`: 329 first names and 271 family names, owner 22 December 2026); a pack adds to, changes or replaces them |
| `street_names` | `id`, `name` (up to 40) | The name of the street in a town the player sized; the seed picks one |
| `setting` | `id`, `kind` (`world` or `origin`), `text` (up to 300), `settings` (optional: the eras it suits, by ID) | The town's setting, told first in its opening. A `world` line gives the era, genre and feel, with `{place}` for village or town: “Present day. An ordinary {place}, where everyone knows the worker's hours.” An `origin` line tells how the street began, with `{street}` for its name. The seed picks one of each. Replace the list to change the world, as hedge magic does for folk fantasy. Optional SQLite row `setting-{id}` overrides the pack text on a new sized town when present The town's era is the seed's pick from the catalog's settings (present day, the nineteen-twenties, the nineteen-fifties, a colony town, a town rebuilt after the floods, a green garden town), and a line naming eras is told only in those. A line naming none suits any era, unless the base lines for the town's era are there. |
| `businesses` | `id`, `name`, `job` (up to 40 each), `opens`, `closes` (hours, 5 to 22, open at least two hours) | The businesses besides the workplace in a town the player sized, each with a townsperson working there |
| `wares` | `id`, `kind` (a business kind), `name` (up to 40), `least`, `most` (the price range), `use` (optional: `staple`, `treat`, `gift`, `useful`, `hobby` or `toy`) | What a pack's shops sell, added to the catalog's. A ware with use `toy` is bought only by a grown-up whose nature wants one |
| `materials` | `id`, `name`, `family` (wood, metal, stone, glass, clay, cloth, leather, paper, plant, wax, resin, or your own), `density` (1 to 5), `looks` (up to 80 each, to follow “It's made of”), and optionally `also` (words in a name that say it's this), `only` and `not` (settings, by ID) | What things can be made of ([materials](plans/materials.md)) |
| `thing_kinds` | `id`, `names` (whole names, or the last words of longer ones), `size` (1 to 5), `made_of` (material IDs; empty for what grows), `craft` (the trade that makes and mends it) | The kinds of thing. The seed picks each thing's material from `made_of`, and its weight is size times density over 5 |
| `supply_links` | `id`, `customer`, `supplier` (kinds of business, such as `pub` and `brewery`, or `workplace` for the town's own workplace, as either), `goods` (up to 40; empty from the workplace, which sends what its bench turns out) | Which businesses supply which in a large town, one chain each ([supply chains](plans/supply-chains.md)). The supplier's helpers carry, and the seed picks one supplier for each business among the links that fit. The base game has 53, such as the brewery's cask of ale for the pub; `replace` gives a town only the pack's |
| `values` | `id`, `name` (up to 40), `lean` (−3 to +3) | What people care about in a town the player sized, and the town's culture: each household leans the way `lean` says, give or take a step. The base game has honesty, family, hard work, neighbourliness, tradition, privacy, craft and leisure, leaning gently toward neighbourliness and hard work. Honesty, family and privacy guide what people do; other values are kept for later rules ([inner life](plans/inner-life.md)) |
| `goals` | `id`, `name` (up to 80), `need` (a need's id, or empty), `hope`, `pull`, `done` (up to 200 each), `lines` (up to 8 epigraph ids, kept but not shown), `touches` (kinds of story beat, such as `met` or `lie-found`) | What people hope for in life, in a town the player sized. `hope` is how someone tells it, `pull` how the player feels it, `done` how they remember it coming true, `need` the need it leans on, `lines` the quoted lines that would suit its story (not shown), and `touches` the kinds of moment that weigh more in the story of someone who hopes for it ([narration engine](plans/narration-engine.md)). The base game's goals are finding someone to love, being well liked, being trusted by the whole street and becoming learned. A goal the game has no rule for never comes true ([inner life](plans/inner-life.md)). On a new sized town, optional SQLite rows `goal-{id}-hope`, `goal-{id}-pull` and `goal-{id}-done` override the pack text when present; otherwise the saved `hope`, `pull` and `done` strings are used ([depth plan](plans/depth.md)) |
| `plays` | `id`, `name` (up to 80), `themes` (mod themes it needs), `stages`: each with a `title` (up to 80), the `beats` that reach it (a kind such as `met`, or `felt:pleased`), `same` (true if it must be with the same person as the stage before) and its own `lines` (`id`, `text`, `source`) | Shakespeare's plays as story shapes, in a town the player sized. The narrator notices which play a character's days resemble. It opens a journal chapter titled by each stage reached and draws some days' lines from that stage. The base game has Twelfth Night, As You Like It, Much Ado About Nothing and The Tempest, and Hamlet, Othello and Romeo and Juliet for towns with death ([narration engine](plans/narration-engine.md)) |
| `epigraphs` | `id`, `text` (up to 300), `source` (up to 80) | Quoted lines a pack may carry, kept for a possible Shakespearean voice later. Nothing shows them: the base game quotes nothing and has no lines of its own (the owner, 14 and 21 December 2026). The same holds for the `lines` of a play's stages and of a goal. |
| `weapons` | `id`, `name` (up to 40), `harm`, `trace` (up to 120 each) | A murder mystery's weapons; needs the `mystery` theme, and at least three |
| `motives` | `id`, `text` (up to 200; `{victim}` only) | Why someone in a murder mystery might have done it |
| `mystery_narration` | `id` (`found`, `wrong`, `solved` or `escaped`), `text` (up to 300) | A murder mystery's own narrator lines, one for each moment. `found` may use `{victim}` and `{place}`, `wrong` `{accused}`, `solved` `{culprit}`, `{victim}`, `{place}`, `{weapon}` and `{motive}`, and `escaped` `{culprit}` and `{motive}`. `{motive}` is the motive's text with its victim named, told only when the mystery ends. Optional SQLite row `mystery-narration-{id}` overrides the pack text on a new sized town when present |
| `quest_wants` | `id`, `item` (up to 40) | What the resident with the keepsake asks for. A want is only chosen if the town has an item by that name, or a planter for a mint sprig |

- **Sizes.** A list holds 1 to 420 entries once the packs are applied (`maxListEntries`; raised from 200 by the owner, 21 December 2026).
- **Modes.** `add` (the default) appends entries with new IDs. `change` swaps base entries by ID. `replace` sets the whole list. This follows the owner's decision that a mod adds to the base by default and can change the base as an option.
- **Checks.** Every list is optional, but a list given needs at least one entry, and a town's list holds at most 200. IDs follow the pack ID rules. Text is one line of printable characters with no leading or trailing space. Unknown lists or fields, repeated IDs and trailing data are errors. `lists.json` must be a regular file of at most 256 KiB.
- **Themes.** `"themes": ["death"]` switches on content that belongs only in mods, as the [Phase 6 boundary](plans/phase-6.md#base-game-food-and-community-realism-mods) says. The town saves the themes. There are two so far, both for the [murder mystery](plans/murder-mystery.md) (`content/murder-mystery`). `death` lets a townsperson die. `mystery` needs `death`, and requires the weapons, motives and mystery narration lists. `rough-talk` lets grown-ups use the rough word lists. `close-company` lets grown-ups share a private evening, with the telling cut away unless the player asks otherwise. What each likes in bed, how hard, holding, and going again are part of that evening; likes are compatibility, and stamina follows earned strength, walking, deft hands and tiredness. A grown-up may also touch themselves alone at home or in a room, or with someone in a private evening; it is not done in public. `agreed-play` lets two grown-ups agree beforehand what they are up for; a safeword ends it at once. `stage-show` lets grown-ups put on a show; being on the stage is not consent to anything else. `night-places` lets a pack add a cabaret, a club or an inn; being there is not consent to anything. `sex-toys` lets a pack add a sex shop and toys; whether a grown-up wants and uses them follows their nature, and a child is left out. `open-company` lets two grown-ups stay together even when other grown-ups are nearby; a child is kept far, and if a child comes within earshot or close enough to be on the screen the two stop. When a grown-up catches them, nature decides among looking away, telling people, and calling the law. Unknown themes are errors.
- **Voice.** `"voice": {"reply-no-news": "Nothing. I've kept my head down."}` tells catalog lines in the pack's own words, by line ID ([details](plans/depth.md#packs-tell-the-game-in-their-own-voice-version-222-8-december-2026)). A line may keep or drop the placeholders it fills, such as `{name}` or `{reply}`, but may not add new ones. Lines can have several lines of their own (`\n`) and are at most 240 characters. An empty line leaves out a voice or a gesture, an ID with `~` such as `reply-no-news~chatty` or `gesture-help-no~plain`, which then falls back to the plain words. A later pack's line replaces an earlier one's. An ID the game doesn't tell is an error when a town is made. The everyday small-talk lines are the ones written to be voiced:
  - replies `reply-greet-known`, `reply-no-news`, `help-no` and `check-in-fine`, and their voices `~curt`, `~warm`, `~chatty` and `~brief`;
  - gestures `gesture-ID~VOICE`, with VOICE `plain`, `curt`, `warm`, `chatty` or `brief`;
  - retold questions `retold-TOPIC`;
  - how talk is told: `dialogue-say-reply`, `dialogue-ask-reply`, `dialogue-say-gesture`, `dialogue-ask-gesture`, `dialogue-retold-reply` and `dialogue-retold-gesture`.
- **A way of talking.** `"speech": "Dockside"` beside the `voice` makes it some people's way of talking, not everybody's. With one such pack, all the townsfolk talk that way; with several, each person talks in one, drawn by the seed, and about 2 in 100 use two. Where theirs has no line, they say the town's. The player picks theirs on the new-game screen. Give it only lines that somebody says out loud, and leave none empty.
- **Lines of its own.** `"lines": {"plain-hello": "A quiet hello."}` brings lines the catalog does not already have. Each id follows the pack id rules, and each line is checked like a voice line: printable text, no leading or trailing space, at most 240 characters. An id the game already tells is an error; reword that line with `voice` instead. The town saves the lines, so a save reads the same without the pack files.
- **Order.** Packs apply in dependency order, each to the result of the ones before; packs that don't depend on each other apply in ID order.

To start a new save with packs, run the game with `-mod PACK_DIRECTORY`, once for each pack, including every pack the others depend on. The save keeps the lists it ended up with and which packs and versions made them, so later visits need no `-mod` and replay exactly even if the pack files change or disappear. `difficulty` names the packs a save was made with. `packcheck` also checks a pack's lists; a pack that depends on others has its entries checked when it is loaded with them.

Who owns what: `internal/content` reads pack files from disk and orders packs by their dependencies; `internal/simulation` decides what a pack may do to a list and what an entry may say (`ComposeContent`), and checks the saved lists again whenever a save opens.

## Making a mod

Built 1 December 2026, so that anyone can make a mod and mods stack neatly.

1. **Start one.** `go run ./cmd/sloptown newmod my-mod` makes `mods/my-mod/` with three files:
   - a `manifest.json`;
   - an empty `lists.json` to fill in;
   - a `README.md` with an example.

   Mods you make or install live in `mods/`, which version control ignores. The game's own packs live in `content/`.
2. **Fill it in.** Add the lists you want to change to `lists.json`, from the table under “Lists” above. Each list adds to the base game's by default, or `change`s entries by ID, or `replace`s the list.
3. **Check it.** `go run ./cmd/packcheck my-mod` names the first problem it finds, or says the pack is valid.
4. **Play it.** `-mod my-mod` starts a new game with it.
   - A pack is named by its ID, found in `mods/` first and then `content/`, or by its directory.
   - `go run ./cmd/sloptown mods` lists every pack the game can find: its version, what it needs, and what it changes.

**Stacking mods.**
- **Several packs:** repeat `-mod` (`-mod a -mod b`).
- **Bundles:** a bundle is one name for packs that go well together. `go run ./cmd/sloptown newbundle my-bundle` starts `mods/my-bundle.bundle.json`: its `name`, an `about` line for the kind of town it makes, and its `packs`, each after whatever it needs.
  - `-mod my-bundle` starts a game with all of them, and the new-game screen offers it among the packs.
  - `go run ./cmd/packcheck my-bundle` checks that every pack is there and loads, that none comes before what it needs, that no two say they clash, and that three towns made with it are sound and can be saved and opened. A bundle that passes can be shared.
  - A shipped bundle holds no adult pack.
- **Building on another pack:** put that pack's ID in your manifest's `dependencies`. It is found and loaded first, without being named.
- **Load order:** packs load in dependency order, and otherwise in ID order. Each changes the lists as the ones before left them, so a pack can `change` an entry another pack added.
- **Clashes:** two packs that add the same ID clash, and the game names the pack and the list rather than guessing. To build on another pack's entry, depend on it and use `change`.
- **The save:** it keeps the finished lists and every pack's ID and version, so a game replays exactly even if the packs change later.


Treat mod files as untrusted data. The checker opens a directory selected by the caller and reads the manifest under that root. It rejects linked manifests and treats dependency IDs as names. The loader reads each pack's files from inside its own directory, rejects linked files, resolves dependencies among the chosen packs, and stops on a missing dependency or a cycle. Packs don't reference other files yet; when they do, those must stay within the pack root too.

The fixture contains only metadata. Validation runs offline and requires no credentials. Keep service keys in user-controlled settings outside both the pack and version control. For third-party material, include the source, author, license and required notices alongside the files before distributing a pack. The repository's [license notes](../README.md#license) cover project code and documentation.

Community realism packs may replace the foundation’s food-egg supply chain and introduce adult intimacy or character death. This is a design boundary for future mods. [Base-game rules](plans/phase-6.md#base-game-food-and-community-realism-mods)

## A pack's own lines get word slots (owner, 21 December 2026)

Every line a pack adds that a player reads in play is written as a template with word slots, the same as the base game's, not as one fixed sentence. A line seen often gets a longer list, 8 to 12 words; a rare line can do with 3 or 4. Each list must read right in every line that uses it, filled with each of its words, and the check `TestEverySlottedLineReads` writes them all out to read. A pack's list names start with the pack's own short prefix, so they don't clash with the base game's or another pack's. Commands, help text, names, sport rules and the choices a player types stay plain. A pack's README lists its lines and lists, and says they were read filled.

## A bar or a brace in a word (owner, 24 December 2026)

A list's words are parted by bars, `|`, and a line's slots are written in braces, `{~list}` and `{name}`. A word that needs to show one of these releases it with a backslash, as the release character does in EDI messages:

| Write | To show |
|---|---|
| `\|` | a bar, `|` |
| `\{` and `\}` | a brace, `{` or `}` |
| `\\` | a backslash, `\` |

So the shrug face is written `¯\\_(ツ)_/¯`, and a face with bars in it, `乁\| ･ 〰 ･ \|ㄏ`. A backslash before any other character just shows that character.

**A brace that isn't released is read as a slot.** Code shown in play, `if x \{ y() \}`, must release every brace, or the game tries to fill it. A released brace is never read as a slot however often its line is filled, because the town holds it as a stand-in from Unicode's private use area (U+E000 for `{`, U+E001 for `}`) until the words leave it. Every screen gives the stand-ins back as braces with `simulation.Released`, as the last step before the reader sees the text: the terminal does this in one writer, nearest the screen. A new screen or adapter must do the same, or players see the stand-ins. `TestReleasedCharactersInWords` checks all of this.

## A word list of the pack's own (owner, 24 December 2026)

A line whose id is `words-` and a list's name, such as `words-emoji_close`, is a word list the pack brings, its words parted by bars (`"😏|😊|😈"`), for a list the base game doesn't have. As with any pack line, it can't replace a list the game already has. The grown-up pack brings `emoji_close` and `face_close` this way: the emojis and text faces for a warm close-company line, a yes or a staying, never a check, a stop, a safeword or a no. Without the pack those lines carry none.

## Adding words to slots

In `lists.json` add a top-level `words` array. Each row supplies one spelling. Packs stack in load order and the town saves the combined lists. For example,

```json
{
  "words": [
    {"role":"exclamation","word":"Goodness","tags":{"era":"present"}},
    {"role":"verb","list":"walk","word":"amble"},
    {"role":"verb-ing","list":"walk","word":"ambling"},
    {"role":"verb-past","list":"walk","word":"ambled"},
    {"role":"adjective","word":"ghastly","tags":{"mood":"frustrated"}}
  ]
}
```

Write `{role}` for a general word or `{role:list}` for one particular list. The JSON `role` includes the form. Each row adds one complete spelling to an existing role and list pair. There is no automatic inflection. A base verb and its other forms are separate draws. For example, `{verb:walk}`, `{verb-ing:walk}` and `{verb-past:walk}` use three rows with the same `list` of `walk`.

For the rough-talk theme, add words to the named `rough` lists (`{exclamation:rough}`, `{adjective:rough}`, and the other forms), so ordinary lines stay as they are. Fit the grammar of the frame and leave punctuation to it.

| Slot | JSON role | Example frame |
| --- | --- | --- |
| `{verb}` | `verb` | Don’t {verb} it. |
| `{verb-ing}` | `verb-ing` | This is {verb-ing} my whole day. |
| `{verb-past}` | `verb-past` | My day’s {verb-past}. |
| `{adjective}` | `adjective` | That’s {adjective}. |
| `{noun}` | `noun` | What a {noun}. |
| `{exclamation}` | `exclamation` | {exclamation}! |

An `a` or `an` written straight before a role slot follows the word picked, so one list can hold both an owl and a wren. Words are added without their article.

Use a named list for an adverb or phrase, such as `{adverb:really}` or `{phrase:grumble}`. Some phrase lists contain complete sentences with punctuation. Follow the other entries in the list. The bare `{phrase}` holds an observed fact. A supplied fact such as a task’s `{verb}` also takes priority. Older `{~list}` slots still read the pipe-separated `words-list` phrase.

All supplied tags must match. Omit tags for general use. Use a catalog ID for `place` or `setting`, or `street` or `home` for place. Other choices are

- `era` — historical, present, future
- `season` — spring, summer, autumn, winter
- `weather` — clear, cloud, rain, wind, fog, snow, frost
- `nature` — introverted, outgoing, warm, prickly
- `mood` — neutral, grieving, ashamed, frustrated, weary, lonely, anxious, sad, flat, warm, at-ease, cheerful, buoyant, content

The catalog's `slot_word` table gives the available role and list pairs. Run `go run ./cmd/packcheck PACK` to check the rows. Marked sessions show the chosen spelling and slot together, for example `{ambling ← verb-ing:walk}`.

A lasting object or place description has no current season, weather or speaker. For a lasting detail with at least two entries specific to its place, the seed chooses among the local entries. For a line of speech the speaker’s nature and mood guide the pick. A tag filters the available words. It does not control how often someone speaks or how other people react.

### Adjusting the seven leanings

An optional top-level `shadow` object in `lists.json` replaces the distribution as a whole. A later pack with its own distribution takes precedence. Start with the JSON in `internal/storage/lexicon/shadow.sql`. Each number in `counts` is a possible number of noticeable leanings, from zero to seven. The seed draws that many distinct keys from `pool`. Repeating a key adds weight, and all seven must be present. The selected keys draw their initial levels from `strong`, the others from `quiet`. Both lists allow zero through ten. The positive integers `rest` and `triggered` are the denominators for showing a leaning. `change` is the denominator for a one-step change after a qualifying event. Smaller denominators make the rolls more likely to succeed.

Use ordinary words for each behaviour. The seven internal keys are `admiration`, `hardship`, `control`, `fault`, `extremes`, `flare` and `denial`. Examples of lists that give them a voice are `credit`, `burden`, `order`, `grumble`, `dismiss`, `scene` and `disown`, all with role `phrase`. A pack can add words without changing the distribution.
