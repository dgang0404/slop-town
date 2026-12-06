-- Fixed furnishings for generated locations. The simulation copies names,
-- details and placements into the town snapshot at creation.
INSERT INTO choice VALUES
 ('work-bench','noun','bench'),
 ('shop-counter','noun','counter'),('shop-counter','noun','shelf'),('shop-counter','noun','table');
INSERT INTO pattern VALUES
 ('bench-detail','floury boards, worn smooth where the dough is kneaded'),
 ('counter-detail','The top is scuffed from daily use.'),
 ('bench-name','prep {noun}'),
 ('fixture-name','{noun}');

CREATE TABLE room_fixture (
 location TEXT NOT NULL,
 fixture_order INTEGER NOT NULL CHECK (fixture_order > 0),
 fixture_id TEXT NOT NULL,
 entity_kind TEXT NOT NULL,
 noun_role TEXT NOT NULL,
 detail_pattern TEXT NOT NULL,
 name_pattern TEXT NOT NULL,
 placement TEXT NOT NULL,
 pos TEXT NOT NULL DEFAULT 'noun' CHECK (pos = 'noun'),
 PRIMARY KEY (location, fixture_order),
 FOREIGN KEY (pos, noun_role) REFERENCES word(pos, lemma)
) WITHOUT ROWID;
INSERT INTO room_fixture(location, fixture_order, fixture_id, entity_kind, noun_role, detail_pattern, name_pattern, placement) VALUES
 ('*workplace', 1, 'prep-bench', 'bench', 'work-bench', 'bench-detail', 'bench-name', 'prep'),
 ('*shop', 1, 'counter', 'bench', 'shop-counter', 'counter-detail', 'fixture-name', 'shop-front');