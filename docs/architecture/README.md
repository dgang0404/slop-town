# How a Slop Town save fits together

Start with [the roadmap](../plans/depth.md#current-roadmap-3-december-2026) for planned changes. The current storage format is SQLite schema version 5. Its [migration](../../internal/storage/fixture.go) creates the original six tables and calls the [town-row migration](../../internal/storage/town_rows.go) for three more.

| Table | Primary key | Contents |
| --- | --- | --- |
| smoke_fixture | seed | Smoke-test value |
| fixture_metadata | id | Singleton fixture world and timeline identifiers |
| timeline_state | world, timeline | Clock, last event sequence and serialized town in the town column |
| timeline_event | world, timeline, seq | Recorded event |
| request_receipt | world, timeline, actor, request | Result of a request, used when retrying |
| timeline_checkpoint | world, timeline, seq | Saved checkpoint and digest |
| location | world, timeline, id | Location kind |
| person | world, timeline, id | Actor name, location and coordinates |
| item | world, timeline, id | Item name, location, coordinates and immediate holder |

[locations.go](../../internal/simulation/locations.go) supplies the places in a town and maps entity positions to their containing location. SQLite writes those IDs when saving and when upgrading older saves.

The snapshot supplies the full state on load. These three tables are inspection copies refreshed in the same save transaction. Opening an older save for play populates them. For example, use `SELECT id, kind FROM location ORDER BY kind, id;`.

The dotted lines below follow shared world and timeline identifiers. The migration declares no foreign keys.

```mermaid
erDiagram
    timeline_state ||..o{ timeline_event : records
    timeline_state ||..o{ request_receipt : tracks
    timeline_state ||..o{ timeline_checkpoint : retains
    timeline_state ||..o{ location : contains
    location ||..o{ person : hosts
    location ||..o{ item : holds
    smoke_fixture
    fixture_metadata
```

## Names

The simulation type is `Town`. A new game's world id is `town`, and the snapshot JSON key and SQLite column are `town`. People and objects use that prefix, such as `town/player`. A workplace kind such as workplace, cookhouse or restaurant is a row in the content catalog, not the world's name. `sloptown town` starts a game. `sloptown town` is the older command name and runs the same code.

## Generation content

The word catalog's tables and how they relate are drawn in [the catalog ERD](catalog-erd.md).

The offline [content catalog](../../internal/storage/lexicon/README.md) supplies WordNet vocabulary, food and furnishing choices, examination details and phrase patterns. This catalog is a separate SQLite database shared by all new games. The save tables above record the resulting instances.

## Proposed town model

This sketch describes the location design to test. Each location has an identity and a kind. Two places can be the same kind, and a town can have none. People can move between places and carry objects. Schema 5 exposes location rows. Since content version 115, a new shop has an ID such as `town/location/shop-2`. The prefix identifies the world, the number identifies the individual shop, and the separate kind column can hold `bookshop` for several rows.

```mermaid
erDiagram
    Town ||--o{ Location : contains
    Location ||--o{ Room : contains
    Room |o--o{ Item : holds
    Town ||--o{ Person : hosts
    Person |o--o{ Item : carries
```

## Finding code by subject

| Subject | Where to start |
| --- | --- |
| Initial world, residents and places | [TownSetup.Generate](../../internal/simulation/world.go), [town.go](../../internal/simulation/town.go), [furnishing.go](../../internal/simulation/furnishing.go) |
| Businesses, streets and connected rooms | [business.go](../../internal/simulation/business.go), [street.go](../../internal/simulation/street.go), [workroom.go](../../internal/simulation/workroom.go) |
| Personal history and feelings | [history.go](../../internal/simulation/history.go), [mood_pace.go](../../internal/simulation/mood_pace.go) |
| Requests and narration | [quests.go](../../internal/simulation/quests.go), [narrator.go](../../internal/simulation/narrator.go) |
| Saving and replay | [timeline.go](../../internal/storage/timeline.go), [replay.go](../../internal/storage/replay.go) |
| Player commands | [play.go](../../cmd/sloptown/play.go) |

Starting with version 120, the first workplace also has an instance ID. For example, in the seed-42 world named `town`, its `location` row has ID `town/workplace-1`. The kind column is whatever workplace the seed drew, such as `workplace` or `cookhouse`. Join people and items to the location by world, timeline and ID.

Version 121 adds `workplace_staff` to the offline content catalog. Its primary key is the workplace kind and shift order. Each row names a job and its starting station. Both workplace and job are nouns in the WordNet `word` table. A new town copies the ordered rows into its saved workplace roster. See [the catalog schema](../../internal/storage/lexicon/workplaces.sql).

From version 122, multiple posts may have the same role. For example, two porter posts can point to `town/person-2` and `town/person-3` in the save's `person` table. The snapshot stores the local part of each ID in `Staff[].PersonID`. The entity, notebook owner, relationship target and event use the world-scoped ID.

Version 123 adds job definitions to the offline catalog. `workplace_job` identifies a job by workplace kind and role. It supplies shift times (minutes after midnight), a starting skill and a task at each station. `job_experience` lists prior experience by stat. Each `work_task` specifies its equipment, and `task_practice` lists the stats it exercises. `business_task` selects the duty at a street business entrance. The simulation copies the assignments into the new town’s snapshot so later catalog edits apply to future starts. [Catalog schema](../../internal/storage/lexicon/workplaces.sql)

Version 193 reads street businesses from `street_business`. Each row is a place that exists in the WordNet `word` table, the job of whoever works there, and its hours. A new sized town copies those rows and assigns careers only from the places it actually generated. Content packs can still replace the list. [Catalog schema](../../internal/storage/lexicon/workplaces.sql)

Version 125 adds multiple rows to the `baking-workplace` choice role. The seed picks one kind per town, such as `bakeshop` or `confectionery`, and loads that kind’s staff and job rows. Each kind keeps its own entrance pattern fill and the same bench, supplies and entrance equipment the baking routine expects.
