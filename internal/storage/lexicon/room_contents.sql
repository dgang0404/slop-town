-- Fixed furnishings for generated locations. The simulation copies names,
-- details and placements into the town snapshot at creation.
INSERT INTO choice VALUES
 ('work-bench','noun','bench'),
 ('shop-counter','noun','counter'),('shop-counter','noun','shelf'),('shop-counter','noun','table');
INSERT INTO pattern VALUES
 ('bench-detail','floury boards, worn smooth where the dough is kneaded'),
 ('bench-detail-sugar','a cool marble slab, sugar dusted into its corners'),
 ('bench-detail-board','a scarred chopping board, scrubbed pale'),
 ('counter-detail','its top scuffed from daily use'),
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
 subtle_pattern TEXT NOT NULL DEFAULT '', -- Found only by looking closer (version 199).
 quiet_pattern TEXT NOT NULL DEFAULT '', -- Caught only by listening closely (version 200).
 PRIMARY KEY (location, fixture_order) -- noun_role names a choice role, whose words are WordNet's.
) WITHOUT ROWID;
INSERT INTO room_fixture(location, fixture_order, fixture_id, entity_kind, noun_role, detail_pattern, name_pattern, placement) VALUES
 ('*shop', 1, 'counter', 'bench', 'shop-counter', 'counter-detail', 'fixture-name', 'shop-front');

-- Each staffed workplace kind's own things (full-town-cleanup.md, step 3,
-- part 5): the bench, the supplies with a tool inside, and the phone. Each
-- placement is a slot on the workplace's drawn floor (workplace_floor.go),
-- and a kind needs all four. A pack's workplace brings rows of its own.
INSERT INTO choice VALUES ('workplace-phone','noun','phone'),('workplace-phone','noun','telephone');
INSERT INTO pattern VALUES ('phone-detail','its cord coiled and kinked from use');
INSERT INTO room_fixture(location, fixture_order, fixture_id, entity_kind, noun_role, detail_pattern, name_pattern, placement) VALUES
 ('bakery', 1, 'bench', 'bench', 'work-bench', 'bench-detail', 'bench-name', 'bench'),
 ('bakery', 2, 'supplies', 'container', 'supply-container', 'container-detail', 'fixture-name', 'supplies'),
 ('bakery', 3, 'tool', 'item', 'tool-bakery', 'utensil-detail', 'fixture-name', 'tool'),
 ('bakery', 4, 'phone', 'telephone', 'workplace-phone', 'phone-detail', 'fixture-name', 'phone'),
 ('bakeshop', 1, 'bench', 'bench', 'work-bench', 'bench-detail', 'bench-name', 'bench'),
 ('bakeshop', 2, 'supplies', 'container', 'supply-container', 'container-detail', 'fixture-name', 'supplies'),
 ('bakeshop', 3, 'tool', 'item', 'tool-bakeshop', 'utensil-detail', 'fixture-name', 'tool'),
 ('bakeshop', 4, 'phone', 'telephone', 'workplace-phone', 'phone-detail', 'fixture-name', 'phone'),
 ('confectionery', 1, 'bench', 'bench', 'work-bench', 'bench-detail-sugar', 'bench-name', 'bench'),
 ('confectionery', 2, 'supplies', 'container', 'supply-container', 'container-detail', 'fixture-name', 'supplies'),
 ('confectionery', 3, 'tool', 'item', 'tool-confectionery', 'utensil-detail', 'fixture-name', 'tool'),
 ('confectionery', 4, 'phone', 'telephone', 'workplace-phone', 'phone-detail', 'fixture-name', 'phone'),
 ('cookhouse', 1, 'bench', 'bench', 'work-bench', 'bench-detail', 'bench-name', 'bench'),
 ('cookhouse', 2, 'supplies', 'container', 'supply-container', 'container-detail', 'fixture-name', 'supplies'),
 ('cookhouse', 3, 'tool', 'item', 'tool-cookhouse', 'utensil-detail', 'fixture-name', 'tool'),
 ('cookhouse', 4, 'phone', 'telephone', 'workplace-phone', 'phone-detail', 'fixture-name', 'phone'),
 ('restaurant', 1, 'bench', 'bench', 'work-bench', 'bench-detail-board', 'bench-name', 'bench'),
 ('restaurant', 2, 'supplies', 'container', 'supply-container', 'container-detail', 'fixture-name', 'supplies'),
 ('restaurant', 3, 'tool', 'item', 'tool-restaurant', 'utensil-detail', 'fixture-name', 'tool'),
 ('restaurant', 4, 'phone', 'telephone', 'workplace-phone', 'phone-detail', 'fixture-name', 'phone');

-- The player's home (version 198). Furniture is plain to see; its detail
-- shows only on a closer look.
INSERT INTO choice VALUES
 ('home-seat','noun','armchair'),('home-seat','noun','sofa'),('home-seat','noun','settee'),
 ('home-picture','noun','picture'),('home-picture','noun','painting'),('home-picture','noun','photograph'),
 ('home-bedside','noun','dresser'),('home-bedside','noun','lamp'),
 ('worn-seat','noun','stool'),('worn-seat','noun','chair'),('worn-seat','noun','footstool');
INSERT INTO pattern VALUES
 ('home-seat-detail','its cushion flattened where someone always sits'),
 ('home-picture-detail','a faded view of the sea, hung a little crooked'),
 ('home-bedside-detail','a ring on the top where a cup once stood'),
 ('worn-seat-detail','one leg mended with string');
INSERT INTO room_fixture(location, fixture_order, fixture_id, entity_kind, noun_role, detail_pattern, name_pattern, placement) VALUES
 ('*home-house', 1, 'seat', 'bench', 'home-seat', 'home-seat-detail', 'fixture-name', 'living-seat'),
 ('*home-house', 2, 'picture', 'bench', 'home-picture', 'home-picture-detail', 'fixture-name', 'living-wall'),
 ('*home-house', 3, 'bedside', 'bench', 'home-bedside', 'home-bedside-detail', 'fixture-name', 'bedside'),
 ('*home-apartment', 1, 'seat', 'bench', 'home-seat', 'home-seat-detail', 'fixture-name', 'seat'),
 ('*home-basement', 1, 'seat', 'bench', 'worn-seat', 'worn-seat-detail', 'fixture-name', 'seat'),
 ('*home-resident', 1, 'seat', 'bench', 'home-seat', 'home-seat-detail', 'fixture-name', 'seat'),
 ('*home-resident', 2, 'picture', 'bench', 'home-picture', 'home-picture-detail', 'fixture-name', 'wall');

-- Smaller details found only by looking closer, by perception (version 199).
INSERT INTO pattern VALUES
 ('home-seat-subtle','a hairpin lost down the side of the cushion'),
 ('home-picture-subtle','a date pencilled faintly in one corner'),
 ('home-bedside-subtle','a folded note tucked underneath'),
 ('worn-seat-subtle','initials scratched into the underside');
UPDATE room_fixture SET subtle_pattern = 'home-seat-subtle' WHERE noun_role = 'home-seat';
UPDATE room_fixture SET subtle_pattern = 'home-picture-subtle' WHERE noun_role = 'home-picture';
UPDATE room_fixture SET subtle_pattern = 'home-bedside-subtle' WHERE noun_role = 'home-bedside';
UPDATE room_fixture SET subtle_pattern = 'worn-seat-subtle' WHERE noun_role = 'worn-seat';

-- Quiet sounds caught only by listening closely, by perception (version 200).
INSERT INTO pattern VALUES
 ('home-seat-quiet','a spring settling in the {noun}'),
 ('home-bedside-quiet','a faint tick from the {noun}'),
 ('worn-seat-quiet','the {noun} creaking as the cold gets into it'),
 ('bench-quiet','flour sifting down between the boards'),
 ('counter-quiet','the {noun} creaking under its load');
UPDATE room_fixture SET quiet_pattern = 'home-seat-quiet' WHERE noun_role = 'home-seat';
UPDATE room_fixture SET quiet_pattern = 'home-bedside-quiet' WHERE noun_role = 'home-bedside';
UPDATE room_fixture SET quiet_pattern = 'worn-seat-quiet' WHERE noun_role = 'worn-seat';
UPDATE room_fixture SET quiet_pattern = 'bench-quiet' WHERE noun_role = 'work-bench';
UPDATE room_fixture SET quiet_pattern = 'counter-quiet' WHERE noun_role = 'shop-counter';

