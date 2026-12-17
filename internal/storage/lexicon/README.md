# Offline content catalog

The game reads `words.sqlite3` locally. The `word` table contains lemma and part-of-speech pairs from the four Princeton WordNet 3.1 index files. Underscores in multiword lemmas retain WordNet’s spelling. The import covers the word indexes only. The upstream copyright and permission notice is in [LICENSE-WordNet](LICENSE-WordNet) and the database’s attribution table.

Game-authored rows in [food.sql](food.sql), [furnishings.sql](furnishings.sql) (the words a workplace's supplies and tool are drawn from) and [workplaces.sql](workplaces.sql) assign words to compatible roles and supply phrase patterns. These roles keep a generated food source usable and its description coherent. The simulation uses independent seed draws for each role, then saves the resulting objects. The catalog is bundled separately from town saves.

The `workplace_staff` table lists each building kind’s jobs in shift order and the starting station for each job. The catalog supplies the roster when a town is generated. Its save keeps the assigned posts across restarts.

The `room_fixture` table furnishes generated places by location key: each staffed workplace kind (`bakery`, `confectionery` and so on, with its bench, supplies, the tool kept in them and its phone, each placement a slot on the workplace's floor), `*shop` and, from version 198, the player's home (`*home-house`, `*home-apartment`, `*home-basement`). Each row draws a noun from a `choice` role and a detail pattern for a closer look. From version 199, `subtle_pattern` names a smaller detail found only by looking closer, by perception. From version 200, `quiet_pattern` names a quiet sound only a careful listener catches. From version 205, `*home-resident` rows furnish a townsperson's flat; their houses use `*home-house`.

The `street_business` table lists the places a sized town may put on its street. Each row is a WordNet place, the job of whoever works there, and its opening hours. New towns assign those careers only for shops they generated. Any town picks its places by seed from those of its setting, one of them its workplace (full-town clean-up, step 3 part 4 and step 4).

The `law_office` table lists a town's possible law, of which the seed picks one: the place its officers work from, what they're called, the number that rings there, and the station's hours, each place and job a WordNet noun. The base game has one row, the police station and its police constables on 999 (version 262). A pack can bring its own list instead, such as the hedge-magic pack's warden's lodge.

Each task in `work_task` has its kind, one of the six kinds of work (making, carrying, serving, keeping, tending, watching). The `task_words` table gives every task a workplace kind's jobs do its own words there: the verb and its forms (knead, kneading, kneaded), the thing worked (the dough, the flour, a customer), the two ways a session turns out, and two ranges in minutes, the seed picking within each for a town: how long a session takes, and how long before another one teaches anything (the dough rising, the icing setting). Every task a workplace's jobs do must have a row ([full-town clean-up](../../../docs/plans/full-town-cleanup.md), step 3, part 4, piece 3).

The `workplace_input` table gives each workplace kind what it takes in and from which kind of place on the street (a bakery's sack of flour from the chandler, a restaurant's basket of fish from the fishmonger), and `workplace_customer` the kinds of place that take what its bench makes. Each row is a supply chain's link for a town whose workplace is that kind. A pack that replaces the supply links replaces these too.

Each kind of shop on the street has its own things in `room_fixture`, at the location `*shop/<kind>`: its station (a smith's anvil, a librarian's desk, a barber's chair), its supplies, and its tool inside them (the `station-<kind>` and `tool-<kind>` choice roles). Every shop also has the shared counter at `*shop`. `street_station` says what the station is for: making at a `bench`, keeping at a `desk`, tending at a `chair`. A pack's kind with no rows has its counter alone.

The `workplace_hand` table lists roles each workplace kind hires hands for in a big town besides its staff's own, such as an apprentice or a cashier, each a WordNet noun with how it's written and its station: `prep` by the bench or `front` by the door (version 258).

To reproduce the database, download [Princeton’s WordNet 3.1 dictionary](https://wordnetcode.princeton.edu/wn3.1.dict.tar.gz). Its SHA-256 is `3f7d8be8ef6ecc7167d39b10d66954ec734280b5bdcd57f7d9eafe429d11c22a`. From this directory run the following with a fresh output path.

```sh
python3 build.py /path/to/wn3.1.dict.tar.gz /tmp/words.sqlite3
```

The game's own tables come from the `.sql` files here, which build.py runs in order. Change a table by changing its `.sql` file, then rebuild the database's game tables from them. The WordNet words are kept, so no download is needed:

```sh
python3 rebuild.py          # rebuild words.sqlite3 from the .sql files
python3 rebuild.py --check  # only say whether they match
```

Git can't merge words.sqlite3, because it's a binary file, but the `.sql` files merge like code. After a merge, or a conflict on the database, take either side's words.sqlite3 and run `python3 rebuild.py`. A test fails if the database and the `.sql` files don't match.

Inspect `choice` to see which words currently participate in food generation. The full vocabulary is available for subsequent content systems.
