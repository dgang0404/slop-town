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


-- Each street kind's own station, supplies and tool (full-town-cleanup.md,
-- step 3, part 4, piece 3). A shop's things are the shared counter (*shop)
-- and its kind's rows (*shop/<kind>), each on its spot of the shop's drawn
-- floor (shop_floor.go); the tool starts inside the supplies. A pack's kind
-- with no rows of its own has the counter alone. street_station says what
-- work the station is for: making at a bench, keeping at a desk, tending at
-- a chair (job_duty.go).
CREATE TABLE street_station (
 kind TEXT PRIMARY KEY REFERENCES street_business(kind),
 equipment TEXT NOT NULL CHECK (equipment IN ('bench','desk','chair'))
) WITHOUT ROWID;
INSERT INTO street_station VALUES
 ('bank','desk'),
 ('barber','chair'),
 ('bindery','bench'),
 ('bookshop','desk'),
 ('brewery','bench'),
 ('butcher','bench'),
 ('cafe','bench'),
 ('carpenter','bench'),
 ('chandler','bench'),
 ('cobbler','bench'),
 ('fishmonger','bench'),
 ('florist','bench'),
 ('greengrocer','bench'),
 ('haberdasher','bench'),
 ('hardware-shop','bench'),
 ('jeweller','bench'),
 ('library','desk'),
 ('locksmith','bench'),
 ('milliner','bench'),
 ('museum','desk'),
 ('newsagent','desk'),
 ('optician','bench'),
 ('pawnshop','desk'),
 ('pharmacy','bench'),
 ('photographer','bench'),
 ('post-office','desk'),
 ('pottery','bench'),
 ('print-shop','bench'),
 ('pub','bench'),
 ('school','desk'),
 ('smithy','bench'),
 ('stationer','desk'),
 ('surgery','chair'),
 ('sweet-shop','bench'),
 ('tailor','bench'),
 ('tea-room','bench'),
 ('toyshop','bench'),
 ('upholsterer','bench'),
 ('vet','chair'),
 ('watchmaker','bench');
INSERT INTO pattern VALUES ('station-detail','worn by years of the same work');
INSERT INTO choice VALUES
 ('station-bank','noun','desk'),('station-bank','noun','writing_desk'),
 ('tool-bank','noun','ledger'),('tool-bank','noun','pen'),('tool-bank','noun','rubber_stamp'),
 ('station-barber','noun','barber_chair'),('station-barber','noun','chair'),
 ('tool-barber','noun','razor'),('tool-barber','noun','comb'),('tool-barber','noun','strop'),
 ('station-bindery','noun','workbench'),('station-bindery','noun','press'),
 ('tool-bindery','noun','awl'),('tool-bindery','noun','bodkin'),('tool-bindery','noun','needle'),
 ('station-bookshop','noun','desk'),('station-bookshop','noun','lectern'),
 ('tool-bookshop','noun','bookmark'),('tool-bookshop','noun','pencil'),('tool-bookshop','noun','duster'),
 ('station-brewery','noun','vat'),('station-brewery','noun','tun'),
 ('tool-brewery','noun','paddle'),('tool-brewery','noun','dipper'),('tool-brewery','noun','scoop'),
 ('station-butcher','noun','chopping_block'),('station-butcher','noun','butcher_block'),
 ('tool-butcher','noun','cleaver'),('tool-butcher','noun','knife'),('tool-butcher','noun','steel'),
 ('station-cafe','noun','stove'),('station-cafe','noun','range'),
 ('tool-cafe','noun','kettle'),('tool-cafe','noun','teapot'),('tool-cafe','noun','coffeepot'),
 ('station-carpenter','noun','workbench'),('station-carpenter','noun','lathe'),
 ('tool-carpenter','noun','plane'),('tool-carpenter','noun','chisel'),('tool-carpenter','noun','saw'),
 ('station-chandler','noun','workbench'),('station-chandler','noun','vat'),
 ('tool-chandler','noun','ladle'),('tool-chandler','noun','mould'),('tool-chandler','noun','knife'),
 ('station-cobbler','noun','workbench'),('station-cobbler','noun','bench'),
 ('tool-cobbler','noun','awl'),('tool-cobbler','noun','hammer'),('tool-cobbler','noun','last'),
 ('station-fishmonger','noun','slab'),('station-fishmonger','noun','chopping_block'),
 ('tool-fishmonger','noun','knife'),('tool-fishmonger','noun','scale'),('tool-fishmonger','noun','scoop'),
 ('station-florist','noun','workbench'),('station-florist','noun','table'),
 ('tool-florist','noun','knife'),('tool-florist','noun','watering_can'),('tool-florist','noun','trowel'),
 ('station-greengrocer','noun','barrow'),('station-greengrocer','noun','table'),
 ('tool-greengrocer','noun','scale'),('tool-greengrocer','noun','scoop'),('tool-greengrocer','noun','sack'),
 ('station-haberdasher','noun','trestle_table'),('station-haberdasher','noun','table'),
 ('tool-haberdasher','noun','tape_measure'),('tool-haberdasher','noun','pincushion'),('tool-haberdasher','noun','thimble'),
 ('station-hardware-shop','noun','workbench'),('station-hardware-shop','noun','vise'),
 ('tool-hardware-shop','noun','hammer'),('tool-hardware-shop','noun','screwdriver'),('tool-hardware-shop','noun','wrench'),
 ('station-jeweller','noun','workbench'),('station-jeweller','noun','bench'),
 ('tool-jeweller','noun','loupe'),('tool-jeweller','noun','file'),('tool-jeweller','noun','caliper'),
 ('station-library','noun','desk'),('station-library','noun','reading_desk'),
 ('tool-library','noun','rubber_stamp'),('tool-library','noun','pencil'),('tool-library','noun','stamp'),
 ('station-locksmith','noun','workbench'),('station-locksmith','noun','vise'),
 ('tool-locksmith','noun','file'),('tool-locksmith','noun','pick'),('tool-locksmith','noun','blank'),
 ('station-milliner','noun','table'),('station-milliner','noun','workbench'),
 ('tool-milliner','noun','hatpin'),('tool-milliner','noun','needle'),('tool-milliner','noun','thimble'),
 ('station-museum','noun','desk'),('station-museum','noun','display_case'),
 ('tool-museum','noun','magnifier'),('tool-museum','noun','duster'),('tool-museum','noun','catalog'),
 ('station-newsagent','noun','desk'),('station-newsagent','noun','rack'),
 ('tool-newsagent','noun','pencil'),('tool-newsagent','noun','knife'),('tool-newsagent','noun','ledger'),
 ('station-optician','noun','workbench'),('station-optician','noun','bench'),
 ('tool-optician','noun','loupe'),('tool-optician','noun','screwdriver'),('tool-optician','noun','lens'),
 ('station-pawnshop','noun','desk'),('station-pawnshop','noun','table'),
 ('tool-pawnshop','noun','loupe'),('tool-pawnshop','noun','ledger'),('tool-pawnshop','noun','scale'),
 ('station-pharmacy','noun','workbench'),('station-pharmacy','noun','table'),
 ('tool-pharmacy','noun','mortar'),('tool-pharmacy','noun','pestle'),('tool-pharmacy','noun','spatula'),
 ('station-photographer','noun','tripod'),('station-photographer','noun','easel'),
 ('tool-photographer','noun','camera'),('tool-photographer','noun','plate'),('tool-photographer','noun','lens'),
 ('station-post-office','noun','desk'),('station-post-office','noun','table'),
 ('tool-post-office','noun','rubber_stamp'),('tool-post-office','noun','scale'),('tool-post-office','noun','pen'),
 ('station-pottery','noun','potter''s_wheel'),('station-pottery','noun','kiln'),
 ('tool-pottery','noun','rib'),('tool-pottery','noun','wire'),('tool-pottery','noun','sponge'),
 ('station-print-shop','noun','printing_press'),('station-print-shop','noun','press'),
 ('tool-print-shop','noun','roller'),('tool-print-shop','noun','mallet'),('tool-print-shop','noun','type'),
 ('station-pub','noun','bar'),('station-pub','noun','tap'),
 ('tool-pub','noun','tankard'),('tool-pub','noun','cloth'),('tool-pub','noun','corkscrew'),
 ('station-school','noun','desk'),('station-school','noun','blackboard'),
 ('tool-school','noun','ruler'),('tool-school','noun','pointer'),('tool-school','noun','duster'),
 ('station-smithy','noun','anvil'),('station-smithy','noun','forge'),
 ('tool-smithy','noun','hammer'),('tool-smithy','noun','punch'),('tool-smithy','noun','chisel'),
 ('station-stationer','noun','desk'),('station-stationer','noun','table'),
 ('tool-stationer','noun','ruler'),('tool-stationer','noun','pencil'),('tool-stationer','noun','guillotine'),
 ('station-surgery','noun','couch'),('station-surgery','noun','bed'),
 ('tool-surgery','noun','stethoscope'),('tool-surgery','noun','thermometer'),('tool-surgery','noun','bandage'),
 ('station-sweet-shop','noun','stove'),('station-sweet-shop','noun','slab'),
 ('tool-sweet-shop','noun','candy_thermometer'),('tool-sweet-shop','noun','scoop'),('tool-sweet-shop','noun','ladle'),
 ('station-tailor','noun','trestle_table'),('station-tailor','noun','sewing_machine'),
 ('tool-tailor','noun','tape_measure'),('tool-tailor','noun','thimble'),('tool-tailor','noun','needle'),
 ('station-tea-room','noun','stove'),('station-tea-room','noun','range'),
 ('tool-tea-room','noun','teapot'),('tool-tea-room','noun','kettle'),('tool-tea-room','noun','strainer'),
 ('station-toyshop','noun','workbench'),('station-toyshop','noun','table'),
 ('tool-toyshop','noun','paintbrush'),('tool-toyshop','noun','chisel'),('tool-toyshop','noun','gouge'),
 ('station-upholsterer','noun','workbench'),('station-upholsterer','noun','trestle'),
 ('tool-upholsterer','noun','tack_hammer'),('tool-upholsterer','noun','needle'),('tool-upholsterer','noun','mallet'),
 ('station-vet','noun','table'),('station-vet','noun','operating_table'),
 ('tool-vet','noun','stethoscope'),('tool-vet','noun','thermometer'),('tool-vet','noun','bandage'),
 ('station-watchmaker','noun','workbench'),('station-watchmaker','noun','bench'),
 ('tool-watchmaker','noun','loupe'),('tool-watchmaker','noun','screwdriver'),('tool-watchmaker','noun','caliper');
INSERT INTO room_fixture(location, fixture_order, fixture_id, entity_kind, noun_role, detail_pattern, name_pattern, placement) VALUES
 ('*shop/bank', 1, 'station', 'bench', 'station-bank', 'station-detail', 'fixture-name', 'station'),
 ('*shop/bank', 2, 'supplies', 'container', 'supply-container', 'container-detail', 'fixture-name', 'shop-supplies'),
 ('*shop/bank', 3, 'tool', 'item', 'tool-bank', 'utensil-detail', 'fixture-name', 'shop-tool'),
 ('*shop/barber', 1, 'station', 'bench', 'station-barber', 'station-detail', 'fixture-name', 'station'),
 ('*shop/barber', 2, 'supplies', 'container', 'supply-container', 'container-detail', 'fixture-name', 'shop-supplies'),
 ('*shop/barber', 3, 'tool', 'item', 'tool-barber', 'utensil-detail', 'fixture-name', 'shop-tool'),
 ('*shop/bindery', 1, 'station', 'bench', 'station-bindery', 'station-detail', 'fixture-name', 'station'),
 ('*shop/bindery', 2, 'supplies', 'container', 'supply-container', 'container-detail', 'fixture-name', 'shop-supplies'),
 ('*shop/bindery', 3, 'tool', 'item', 'tool-bindery', 'utensil-detail', 'fixture-name', 'shop-tool'),
 ('*shop/bookshop', 1, 'station', 'bench', 'station-bookshop', 'station-detail', 'fixture-name', 'station'),
 ('*shop/bookshop', 2, 'supplies', 'container', 'supply-container', 'container-detail', 'fixture-name', 'shop-supplies'),
 ('*shop/bookshop', 3, 'tool', 'item', 'tool-bookshop', 'utensil-detail', 'fixture-name', 'shop-tool'),
 ('*shop/brewery', 1, 'station', 'bench', 'station-brewery', 'station-detail', 'fixture-name', 'station'),
 ('*shop/brewery', 2, 'supplies', 'container', 'supply-container', 'container-detail', 'fixture-name', 'shop-supplies'),
 ('*shop/brewery', 3, 'tool', 'item', 'tool-brewery', 'utensil-detail', 'fixture-name', 'shop-tool'),
 ('*shop/butcher', 1, 'station', 'bench', 'station-butcher', 'station-detail', 'fixture-name', 'station'),
 ('*shop/butcher', 2, 'supplies', 'container', 'supply-container', 'container-detail', 'fixture-name', 'shop-supplies'),
 ('*shop/butcher', 3, 'tool', 'item', 'tool-butcher', 'utensil-detail', 'fixture-name', 'shop-tool'),
 ('*shop/cafe', 1, 'station', 'bench', 'station-cafe', 'station-detail', 'fixture-name', 'station'),
 ('*shop/cafe', 2, 'supplies', 'container', 'supply-container', 'container-detail', 'fixture-name', 'shop-supplies'),
 ('*shop/cafe', 3, 'tool', 'item', 'tool-cafe', 'utensil-detail', 'fixture-name', 'shop-tool'),
 ('*shop/carpenter', 1, 'station', 'bench', 'station-carpenter', 'station-detail', 'fixture-name', 'station'),
 ('*shop/carpenter', 2, 'supplies', 'container', 'supply-container', 'container-detail', 'fixture-name', 'shop-supplies'),
 ('*shop/carpenter', 3, 'tool', 'item', 'tool-carpenter', 'utensil-detail', 'fixture-name', 'shop-tool'),
 ('*shop/chandler', 1, 'station', 'bench', 'station-chandler', 'station-detail', 'fixture-name', 'station'),
 ('*shop/chandler', 2, 'supplies', 'container', 'supply-container', 'container-detail', 'fixture-name', 'shop-supplies'),
 ('*shop/chandler', 3, 'tool', 'item', 'tool-chandler', 'utensil-detail', 'fixture-name', 'shop-tool'),
 ('*shop/cobbler', 1, 'station', 'bench', 'station-cobbler', 'station-detail', 'fixture-name', 'station'),
 ('*shop/cobbler', 2, 'supplies', 'container', 'supply-container', 'container-detail', 'fixture-name', 'shop-supplies'),
 ('*shop/cobbler', 3, 'tool', 'item', 'tool-cobbler', 'utensil-detail', 'fixture-name', 'shop-tool'),
 ('*shop/fishmonger', 1, 'station', 'bench', 'station-fishmonger', 'station-detail', 'fixture-name', 'station'),
 ('*shop/fishmonger', 2, 'supplies', 'container', 'supply-container', 'container-detail', 'fixture-name', 'shop-supplies'),
 ('*shop/fishmonger', 3, 'tool', 'item', 'tool-fishmonger', 'utensil-detail', 'fixture-name', 'shop-tool'),
 ('*shop/florist', 1, 'station', 'bench', 'station-florist', 'station-detail', 'fixture-name', 'station'),
 ('*shop/florist', 2, 'supplies', 'container', 'supply-container', 'container-detail', 'fixture-name', 'shop-supplies'),
 ('*shop/florist', 3, 'tool', 'item', 'tool-florist', 'utensil-detail', 'fixture-name', 'shop-tool'),
 ('*shop/greengrocer', 1, 'station', 'bench', 'station-greengrocer', 'station-detail', 'fixture-name', 'station'),
 ('*shop/greengrocer', 2, 'supplies', 'container', 'supply-container', 'container-detail', 'fixture-name', 'shop-supplies'),
 ('*shop/greengrocer', 3, 'tool', 'item', 'tool-greengrocer', 'utensil-detail', 'fixture-name', 'shop-tool'),
 ('*shop/haberdasher', 1, 'station', 'bench', 'station-haberdasher', 'station-detail', 'fixture-name', 'station'),
 ('*shop/haberdasher', 2, 'supplies', 'container', 'supply-container', 'container-detail', 'fixture-name', 'shop-supplies'),
 ('*shop/haberdasher', 3, 'tool', 'item', 'tool-haberdasher', 'utensil-detail', 'fixture-name', 'shop-tool'),
 ('*shop/hardware-shop', 1, 'station', 'bench', 'station-hardware-shop', 'station-detail', 'fixture-name', 'station'),
 ('*shop/hardware-shop', 2, 'supplies', 'container', 'supply-container', 'container-detail', 'fixture-name', 'shop-supplies'),
 ('*shop/hardware-shop', 3, 'tool', 'item', 'tool-hardware-shop', 'utensil-detail', 'fixture-name', 'shop-tool'),
 ('*shop/jeweller', 1, 'station', 'bench', 'station-jeweller', 'station-detail', 'fixture-name', 'station'),
 ('*shop/jeweller', 2, 'supplies', 'container', 'supply-container', 'container-detail', 'fixture-name', 'shop-supplies'),
 ('*shop/jeweller', 3, 'tool', 'item', 'tool-jeweller', 'utensil-detail', 'fixture-name', 'shop-tool'),
 ('*shop/library', 1, 'station', 'bench', 'station-library', 'station-detail', 'fixture-name', 'station'),
 ('*shop/library', 2, 'supplies', 'container', 'supply-container', 'container-detail', 'fixture-name', 'shop-supplies'),
 ('*shop/library', 3, 'tool', 'item', 'tool-library', 'utensil-detail', 'fixture-name', 'shop-tool'),
 ('*shop/locksmith', 1, 'station', 'bench', 'station-locksmith', 'station-detail', 'fixture-name', 'station'),
 ('*shop/locksmith', 2, 'supplies', 'container', 'supply-container', 'container-detail', 'fixture-name', 'shop-supplies'),
 ('*shop/locksmith', 3, 'tool', 'item', 'tool-locksmith', 'utensil-detail', 'fixture-name', 'shop-tool'),
 ('*shop/milliner', 1, 'station', 'bench', 'station-milliner', 'station-detail', 'fixture-name', 'station'),
 ('*shop/milliner', 2, 'supplies', 'container', 'supply-container', 'container-detail', 'fixture-name', 'shop-supplies'),
 ('*shop/milliner', 3, 'tool', 'item', 'tool-milliner', 'utensil-detail', 'fixture-name', 'shop-tool'),
 ('*shop/museum', 1, 'station', 'bench', 'station-museum', 'station-detail', 'fixture-name', 'station'),
 ('*shop/museum', 2, 'supplies', 'container', 'supply-container', 'container-detail', 'fixture-name', 'shop-supplies'),
 ('*shop/museum', 3, 'tool', 'item', 'tool-museum', 'utensil-detail', 'fixture-name', 'shop-tool'),
 ('*shop/newsagent', 1, 'station', 'bench', 'station-newsagent', 'station-detail', 'fixture-name', 'station'),
 ('*shop/newsagent', 2, 'supplies', 'container', 'supply-container', 'container-detail', 'fixture-name', 'shop-supplies'),
 ('*shop/newsagent', 3, 'tool', 'item', 'tool-newsagent', 'utensil-detail', 'fixture-name', 'shop-tool'),
 ('*shop/optician', 1, 'station', 'bench', 'station-optician', 'station-detail', 'fixture-name', 'station'),
 ('*shop/optician', 2, 'supplies', 'container', 'supply-container', 'container-detail', 'fixture-name', 'shop-supplies'),
 ('*shop/optician', 3, 'tool', 'item', 'tool-optician', 'utensil-detail', 'fixture-name', 'shop-tool'),
 ('*shop/pawnshop', 1, 'station', 'bench', 'station-pawnshop', 'station-detail', 'fixture-name', 'station'),
 ('*shop/pawnshop', 2, 'supplies', 'container', 'supply-container', 'container-detail', 'fixture-name', 'shop-supplies'),
 ('*shop/pawnshop', 3, 'tool', 'item', 'tool-pawnshop', 'utensil-detail', 'fixture-name', 'shop-tool'),
 ('*shop/pharmacy', 1, 'station', 'bench', 'station-pharmacy', 'station-detail', 'fixture-name', 'station'),
 ('*shop/pharmacy', 2, 'supplies', 'container', 'supply-container', 'container-detail', 'fixture-name', 'shop-supplies'),
 ('*shop/pharmacy', 3, 'tool', 'item', 'tool-pharmacy', 'utensil-detail', 'fixture-name', 'shop-tool'),
 ('*shop/photographer', 1, 'station', 'bench', 'station-photographer', 'station-detail', 'fixture-name', 'station'),
 ('*shop/photographer', 2, 'supplies', 'container', 'supply-container', 'container-detail', 'fixture-name', 'shop-supplies'),
 ('*shop/photographer', 3, 'tool', 'item', 'tool-photographer', 'utensil-detail', 'fixture-name', 'shop-tool'),
 ('*shop/post-office', 1, 'station', 'bench', 'station-post-office', 'station-detail', 'fixture-name', 'station'),
 ('*shop/post-office', 2, 'supplies', 'container', 'supply-container', 'container-detail', 'fixture-name', 'shop-supplies'),
 ('*shop/post-office', 3, 'tool', 'item', 'tool-post-office', 'utensil-detail', 'fixture-name', 'shop-tool'),
 ('*shop/pottery', 1, 'station', 'bench', 'station-pottery', 'station-detail', 'fixture-name', 'station'),
 ('*shop/pottery', 2, 'supplies', 'container', 'supply-container', 'container-detail', 'fixture-name', 'shop-supplies'),
 ('*shop/pottery', 3, 'tool', 'item', 'tool-pottery', 'utensil-detail', 'fixture-name', 'shop-tool'),
 ('*shop/print-shop', 1, 'station', 'bench', 'station-print-shop', 'station-detail', 'fixture-name', 'station'),
 ('*shop/print-shop', 2, 'supplies', 'container', 'supply-container', 'container-detail', 'fixture-name', 'shop-supplies'),
 ('*shop/print-shop', 3, 'tool', 'item', 'tool-print-shop', 'utensil-detail', 'fixture-name', 'shop-tool'),
 ('*shop/pub', 1, 'station', 'bench', 'station-pub', 'station-detail', 'fixture-name', 'station'),
 ('*shop/pub', 2, 'supplies', 'container', 'supply-container', 'container-detail', 'fixture-name', 'shop-supplies'),
 ('*shop/pub', 3, 'tool', 'item', 'tool-pub', 'utensil-detail', 'fixture-name', 'shop-tool'),
 ('*shop/school', 1, 'station', 'bench', 'station-school', 'station-detail', 'fixture-name', 'station'),
 ('*shop/school', 2, 'supplies', 'container', 'supply-container', 'container-detail', 'fixture-name', 'shop-supplies'),
 ('*shop/school', 3, 'tool', 'item', 'tool-school', 'utensil-detail', 'fixture-name', 'shop-tool'),
 ('*shop/smithy', 1, 'station', 'bench', 'station-smithy', 'station-detail', 'fixture-name', 'station'),
 ('*shop/smithy', 2, 'supplies', 'container', 'supply-container', 'container-detail', 'fixture-name', 'shop-supplies'),
 ('*shop/smithy', 3, 'tool', 'item', 'tool-smithy', 'utensil-detail', 'fixture-name', 'shop-tool'),
 ('*shop/stationer', 1, 'station', 'bench', 'station-stationer', 'station-detail', 'fixture-name', 'station'),
 ('*shop/stationer', 2, 'supplies', 'container', 'supply-container', 'container-detail', 'fixture-name', 'shop-supplies'),
 ('*shop/stationer', 3, 'tool', 'item', 'tool-stationer', 'utensil-detail', 'fixture-name', 'shop-tool'),
 ('*shop/surgery', 1, 'station', 'bench', 'station-surgery', 'station-detail', 'fixture-name', 'station'),
 ('*shop/surgery', 2, 'supplies', 'container', 'supply-container', 'container-detail', 'fixture-name', 'shop-supplies'),
 ('*shop/surgery', 3, 'tool', 'item', 'tool-surgery', 'utensil-detail', 'fixture-name', 'shop-tool'),
 ('*shop/sweet-shop', 1, 'station', 'bench', 'station-sweet-shop', 'station-detail', 'fixture-name', 'station'),
 ('*shop/sweet-shop', 2, 'supplies', 'container', 'supply-container', 'container-detail', 'fixture-name', 'shop-supplies'),
 ('*shop/sweet-shop', 3, 'tool', 'item', 'tool-sweet-shop', 'utensil-detail', 'fixture-name', 'shop-tool'),
 ('*shop/tailor', 1, 'station', 'bench', 'station-tailor', 'station-detail', 'fixture-name', 'station'),
 ('*shop/tailor', 2, 'supplies', 'container', 'supply-container', 'container-detail', 'fixture-name', 'shop-supplies'),
 ('*shop/tailor', 3, 'tool', 'item', 'tool-tailor', 'utensil-detail', 'fixture-name', 'shop-tool'),
 ('*shop/tea-room', 1, 'station', 'bench', 'station-tea-room', 'station-detail', 'fixture-name', 'station'),
 ('*shop/tea-room', 2, 'supplies', 'container', 'supply-container', 'container-detail', 'fixture-name', 'shop-supplies'),
 ('*shop/tea-room', 3, 'tool', 'item', 'tool-tea-room', 'utensil-detail', 'fixture-name', 'shop-tool'),
 ('*shop/toyshop', 1, 'station', 'bench', 'station-toyshop', 'station-detail', 'fixture-name', 'station'),
 ('*shop/toyshop', 2, 'supplies', 'container', 'supply-container', 'container-detail', 'fixture-name', 'shop-supplies'),
 ('*shop/toyshop', 3, 'tool', 'item', 'tool-toyshop', 'utensil-detail', 'fixture-name', 'shop-tool'),
 ('*shop/upholsterer', 1, 'station', 'bench', 'station-upholsterer', 'station-detail', 'fixture-name', 'station'),
 ('*shop/upholsterer', 2, 'supplies', 'container', 'supply-container', 'container-detail', 'fixture-name', 'shop-supplies'),
 ('*shop/upholsterer', 3, 'tool', 'item', 'tool-upholsterer', 'utensil-detail', 'fixture-name', 'shop-tool'),
 ('*shop/vet', 1, 'station', 'bench', 'station-vet', 'station-detail', 'fixture-name', 'station'),
 ('*shop/vet', 2, 'supplies', 'container', 'supply-container', 'container-detail', 'fixture-name', 'shop-supplies'),
 ('*shop/vet', 3, 'tool', 'item', 'tool-vet', 'utensil-detail', 'fixture-name', 'shop-tool'),
 ('*shop/watchmaker', 1, 'station', 'bench', 'station-watchmaker', 'station-detail', 'fixture-name', 'station'),
 ('*shop/watchmaker', 2, 'supplies', 'container', 'supply-container', 'container-detail', 'fixture-name', 'shop-supplies'),
 ('*shop/watchmaker', 3, 'tool', 'item', 'tool-watchmaker', 'utensil-detail', 'fixture-name', 'shop-tool');

-- The food places join the street (full-town-cleanup.md, step 3, part 4,
-- piece 6): bakeshop, confectionery, cookhouse and restaurant are
-- street kinds like the rest, so any town can have them; the street leaves
-- out the player's workplace's own kind.
INSERT INTO street_station VALUES
 ('bakery','bench'),
 ('bakeshop','bench'),
 ('confectionery','bench'),
 ('cookhouse','bench'),
 ('restaurant','bench');
INSERT INTO choice VALUES
 ('station-bakery','noun','oven'),('station-bakery','noun','workbench'),
 ('station-bakeshop','noun','oven'),('station-bakeshop','noun','workbench'),
 ('station-confectionery','noun','slab'),('station-confectionery','noun','workbench'),
 ('station-cookhouse','noun','range'),('station-cookhouse','noun','stove'),
 ('station-restaurant','noun','range'),('station-restaurant','noun','stove');
INSERT INTO room_fixture(location, fixture_order, fixture_id, entity_kind, noun_role, detail_pattern, name_pattern, placement) VALUES
 ('*shop/bakery', 1, 'station', 'bench', 'station-bakery', 'station-detail', 'fixture-name', 'station'),
 ('*shop/bakery', 2, 'supplies', 'container', 'supply-container', 'container-detail', 'fixture-name', 'shop-supplies'),
 ('*shop/bakery', 3, 'tool', 'item', 'tool-bakery', 'utensil-detail', 'fixture-name', 'shop-tool'),
 ('*shop/bakeshop', 1, 'station', 'bench', 'station-bakeshop', 'station-detail', 'fixture-name', 'station'),
 ('*shop/bakeshop', 2, 'supplies', 'container', 'supply-container', 'container-detail', 'fixture-name', 'shop-supplies'),
 ('*shop/bakeshop', 3, 'tool', 'item', 'tool-bakeshop', 'utensil-detail', 'fixture-name', 'shop-tool'),
 ('*shop/confectionery', 1, 'station', 'bench', 'station-confectionery', 'station-detail', 'fixture-name', 'station'),
 ('*shop/confectionery', 2, 'supplies', 'container', 'supply-container', 'container-detail', 'fixture-name', 'shop-supplies'),
 ('*shop/confectionery', 3, 'tool', 'item', 'tool-confectionery', 'utensil-detail', 'fixture-name', 'shop-tool'),
 ('*shop/cookhouse', 1, 'station', 'bench', 'station-cookhouse', 'station-detail', 'fixture-name', 'station'),
 ('*shop/cookhouse', 2, 'supplies', 'container', 'supply-container', 'container-detail', 'fixture-name', 'shop-supplies'),
 ('*shop/cookhouse', 3, 'tool', 'item', 'tool-cookhouse', 'utensil-detail', 'fixture-name', 'shop-tool'),
 ('*shop/restaurant', 1, 'station', 'bench', 'station-restaurant', 'station-detail', 'fixture-name', 'station'),
 ('*shop/restaurant', 2, 'supplies', 'container', 'supply-container', 'container-detail', 'fixture-name', 'shop-supplies'),
 ('*shop/restaurant', 3, 'tool', 'item', 'tool-restaurant', 'utensil-detail', 'fixture-name', 'shop-tool');

-- The arcade keeps its takings at a desk (job_cabinet.go).
INSERT INTO street_station VALUES ('arcade','desk');
INSERT INTO choice VALUES
 ('station-arcade','noun','counter'),('station-arcade','noun','desk'),
 ('tool-arcade','noun','cashbox'),('tool-arcade','noun','spanner'),('tool-arcade','noun','key');
INSERT INTO room_fixture(location, fixture_order, fixture_id, entity_kind, noun_role, detail_pattern, name_pattern, placement) VALUES
 ('*shop/arcade', 1, 'station', 'bench', 'station-arcade', 'station-detail', 'fixture-name', 'station'),
 ('*shop/arcade', 2, 'supplies', 'container', 'supply-container', 'container-detail', 'fixture-name', 'shop-supplies'),
 ('*shop/arcade', 3, 'tool', 'item', 'tool-arcade', 'utensil-detail', 'fixture-name', 'shop-tool');
