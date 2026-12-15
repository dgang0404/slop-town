# The word catalog's tables

The word catalog (`internal/storage/lexicon/words.sqlite3`) is the read-only database every new town is made from: its words, phrases, businesses, settings, jobs, wares and creatures. The save is a separate database ([how a save fits together](README.md)). This diagram is generated from the catalog's own schema by `scripts/catalog-erd.py`: every table, its columns (`PK` marks the primary key) and its declared foreign keys. Tables with no line to another stand alone. The simulation joins some of them by matching kinds in code, for example `shop_ware.kind` and the supply links in `supply_chains.go`.

```mermaid
erDiagram
    attribution {
        TEXT notice
    }
    bug {
        TEXT id PK
        TEXT kind
        TEXT name
        TEXT place
        TEXT time
        TEXT seasons
        INTEGER rarity
        INTEGER wet
    }
    bug_detail {
        INTEGER list_order PK
        TEXT word
    }
    business_task {
        TEXT station PK
        TEXT action
    }
    choice {
        TEXT role PK
        TEXT pos
        TEXT lemma PK
    }
    command_hint {
        TEXT prefix PK
        TEXT hint
    }
    flavour_place {
        TEXT flavour PK
        INTEGER list_order PK
        TEXT kind
    }
    flavour_setting {
        TEXT flavour PK
        TEXT setting PK
    }
    job_experience {
        TEXT workplace PK
        TEXT role PK
        TEXT stat PK
    }
    law_office {
        INTEGER list_order PK
        TEXT kind
        TEXT place
        TEXT job
        TEXT name
        TEXT job_name
        TEXT number
        INTEGER opens
        INTEGER closes
        TEXT pos
    }
    pattern {
        TEXT id PK
        TEXT body
    }
    person_attraction {
        TEXT id PK
        TEXT phrase
    }
    person_identity {
        TEXT id PK
        TEXT label
        TEXT phrase
    }
    place_in_setting {
        TEXT setting PK
        TEXT kind PK
        TEXT name
        TEXT job_name
    }
    place_role {
        TEXT kind PK
        INTEGER list_order PK
        TEXT role
        INTEGER least
        INTEGER most
    }
    player_role {
        TEXT id PK
        TEXT label
    }
    player_role_ability {
        TEXT role_id PK
        TEXT ability PK
        INTEGER delta
    }
    pronoun_set {
        TEXT id PK
        TEXT subject
        TEXT object
        TEXT possessive
    }
    room_fixture {
        TEXT location PK
        INTEGER fixture_order PK
        TEXT fixture_id
        TEXT entity_kind
        TEXT noun_role
        TEXT detail_pattern
        TEXT name_pattern
        TEXT placement
        TEXT pos
        TEXT subtle_pattern
        TEXT quiet_pattern
    }
    setting {
        TEXT id PK
        TEXT era
        TEXT name
        INTEGER oldest_least
        INTEGER oldest_most
    }
    shop_ware {
        TEXT kind PK
        INTEGER list_order PK
        TEXT name
        INTEGER least
        INTEGER most
        INTEGER food
    }
    street_business {
        INTEGER list_order PK
        TEXT kind
        TEXT place
        TEXT job
        TEXT name
        TEXT job_name
        INTEGER opens
        INTEGER closes
        TEXT pos
    }
    task_practice {
        TEXT action PK
        TEXT stat PK
    }
    town_flavour {
        TEXT id PK
        TEXT name
    }
    word {
        TEXT pos PK
        TEXT lemma PK
    }
    work_task {
        TEXT action PK
        TEXT equipment
    }
    workplace_goods {
        TEXT workplace PK
        TEXT goods
    }
    workplace_hand {
        TEXT workplace PK
        TEXT role PK
        TEXT job_name
        TEXT station
        TEXT pos
    }
    workplace_job {
        TEXT workplace PK
        TEXT role PK
        INTEGER start_minute
        INTEGER end_minute
        TEXT starting_skill
        TEXT prep_action
        TEXT front_action
    }
    workplace_staff {
        TEXT workplace PK
        INTEGER shift_order PK
        TEXT role
        TEXT station
        TEXT pos
    }
    work_task ||--o{ business_task : "action"
    word ||--o{ choice : "pos"
    street_business ||--o{ flavour_place : "kind"
    town_flavour ||--o{ flavour_place : "id"
    setting ||--o{ flavour_setting : "id"
    town_flavour ||--o{ flavour_setting : "id"
    workplace_job ||--o{ job_experience : "workplace"
    word ||--o{ law_office : "pos"
    street_business ||--o{ place_in_setting : "kind"
    setting ||--o{ place_in_setting : "id"
    street_business ||--o{ place_role : "kind"
    word ||--o{ room_fixture : "pos"
    street_business ||--o{ shop_ware : "kind"
    word ||--o{ street_business : "pos"
    work_task ||--o{ task_practice : "action"
    word ||--o{ workplace_hand : "pos"
    workplace_goods ||--o{ workplace_hand : "workplace"
    work_task ||--o{ workplace_job : "action"
    word ||--o{ workplace_staff : "pos"
```

30 tables, 19 declared relationships.
