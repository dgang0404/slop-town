# How a Slop Town save fits together

Start with [the roadmap](../plans/depth.md#current-roadmap-3-december-2026) for planned changes. The current storage format is SQLite schema version 4. Its [migration](../../internal/storage/fixture.go) defines six tables.

| Table | Primary key | Contents |
| --- | --- | --- |
| smoke_fixture | seed | Smoke-test value |
| fixture_metadata | id | Singleton fixture world and timeline identifiers |
| timeline_state | world, timeline | Clock, last event sequence and serialized town in the bakery column |
| timeline_event | world, timeline, seq | Recorded event |
| request_receipt | world, timeline, actor, request | Result of a request, used when retrying |
| timeline_checkpoint | world, timeline, seq | Saved checkpoint and digest |

The dotted lines below follow shared world and timeline identifiers. The migration declares no foreign keys.

```mermaid
erDiagram
    timeline_state ||..o{ timeline_event : records
    timeline_state ||..o{ request_receipt : tracks
    timeline_state ||..o{ timeline_checkpoint : retains
    smoke_fixture
    fixture_metadata
```

## Proposed town model

This sketch describes the location design to test. Each location has an identity and a kind. Two places can both be bakeries, and a town can have none. People can move between places and carry objects. The physical save format for this design is still open.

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
| Initial world, residents and places | [BakerySetup.Generate](../../internal/simulation/bakery.go), [town.go](../../internal/simulation/town.go), [furnishing.go](../../internal/simulation/furnishing.go) |
| Businesses, streets and connected rooms | [business.go](../../internal/simulation/business.go), [street.go](../../internal/simulation/street.go), [workroom.go](../../internal/simulation/workroom.go) |
| Personal history and feelings | [history.go](../../internal/simulation/history.go), [mood_pace.go](../../internal/simulation/mood_pace.go) |
| Requests and narration | [quests.go](../../internal/simulation/quests.go), [narrator.go](../../internal/simulation/narrator.go) |
| Saving and replay | [timeline.go](../../internal/storage/timeline.go), [replay.go](../../internal/storage/replay.go) |
| Player commands | [play.go](../../cmd/sloptown/play.go) |
