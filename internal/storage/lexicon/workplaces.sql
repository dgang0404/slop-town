-- The existing work routine needs a place equipped for baking.
INSERT INTO choice VALUES
 ('baking-workplace','noun','bakery'),('baking-workplace','noun','bakeshop'),
 ('baking-workplace','noun','confectionery'),('baking-workplace','noun','cookhouse'),
 ('baking-workplace','noun','restaurant'),('entrance','noun','door');
INSERT INTO pattern VALUES ('workplace-entrance','{material} {entrance}');

CREATE TABLE workplace_staff (
    workplace TEXT NOT NULL,
    shift_order INTEGER NOT NULL CHECK (shift_order > 0),
    role TEXT NOT NULL,
    station TEXT NOT NULL,
    pos TEXT NOT NULL DEFAULT 'noun' CHECK (pos = 'noun'),
    PRIMARY KEY (workplace, shift_order),
    FOREIGN KEY (pos, workplace) REFERENCES word(pos, lemma),
    FOREIGN KEY (pos, role) REFERENCES word(pos, lemma)
) WITHOUT ROWID;
INSERT INTO workplace_staff(workplace, shift_order, role, station) VALUES
 ('bakery', 1, 'baker', 'inside'), ('bakery', 2, 'porter', 'street'),
 ('bakeshop', 1, 'cook', 'inside'), ('bakeshop', 2, 'steward', 'street'),
 ('confectionery', 1, 'chef', 'inside'), ('confectionery', 2, 'salesperson', 'street'),
 ('cookhouse', 1, 'cook', 'inside'), ('cookhouse', 2, 'steward', 'street'),
 ('restaurant', 1, 'chef', 'inside'), ('restaurant', 2, 'server', 'street');

CREATE TABLE work_task (
 action TEXT PRIMARY KEY, equipment TEXT NOT NULL
) WITHOUT ROWID;
CREATE TABLE task_practice (
 action TEXT REFERENCES work_task(action), stat TEXT NOT NULL,
 PRIMARY KEY(action,stat)
) WITHOUT ROWID;
CREATE TABLE workplace_job (
 workplace TEXT NOT NULL, role TEXT NOT NULL, start_minute INTEGER NOT NULL,
 end_minute INTEGER NOT NULL, starting_skill TEXT NOT NULL,
 prep_action TEXT NOT NULL REFERENCES work_task(action),
 front_action TEXT NOT NULL REFERENCES work_task(action),
 PRIMARY KEY(workplace,role)
) WITHOUT ROWID;
INSERT INTO work_task VALUES ('bake','bench'),('restock','supplies'),('serve','entrance'),('watch','entrance');
INSERT INTO task_practice VALUES ('bake','strength'),('bake','coordination'),('restock','strength'),('serve','charm'),('watch','perception');
INSERT INTO workplace_job VALUES
 ('bakery','baker',420,1080,'baking','bake','serve'),
 ('bakery','porter',420,1080,'','restock','watch'),
 ('bakeshop','cook',420,1080,'baking','bake','serve'),
 ('bakeshop','steward',420,1080,'','restock','watch'),
 ('confectionery','chef',420,1080,'baking','bake','serve'),
 ('confectionery','salesperson',420,1080,'','restock','watch'),
 ('cookhouse','cook',420,1080,'baking','bake','serve'),
 ('cookhouse','steward',420,1080,'','restock','watch'),
 ('restaurant','chef',420,1080,'baking','bake','serve'),
 ('restaurant','server',420,1080,'','restock','watch');

CREATE TABLE job_experience (
 workplace TEXT NOT NULL, role TEXT NOT NULL, stat TEXT NOT NULL,
 PRIMARY KEY(workplace,role,stat),
 FOREIGN KEY(workplace,role) REFERENCES workplace_job(workplace,role)
) WITHOUT ROWID;
INSERT INTO job_experience VALUES
 ('bakery','baker','strength'),('bakery','baker','coordination'),('bakery','baker','intellect'),
 ('bakery','porter','strength'),('bakery','porter','charm'),
 ('bakeshop','cook','strength'),('bakeshop','cook','coordination'),('bakeshop','cook','intellect'),
 ('bakeshop','steward','strength'),('bakeshop','steward','charm'),
 ('confectionery','chef','strength'),('confectionery','chef','coordination'),('confectionery','chef','intellect'),
 ('confectionery','salesperson','strength'),('confectionery','salesperson','charm'),
 ('cookhouse','cook','strength'),('cookhouse','cook','coordination'),('cookhouse','cook','intellect'),
 ('cookhouse','steward','strength'),('cookhouse','steward','charm'),
 ('restaurant','chef','strength'),('restaurant','chef','coordination'),('restaurant','chef','intellect'),
 ('restaurant','server','strength'),('restaurant','server','charm');

-- What each workplace's bench turns out, for talk of the day's batch.
CREATE TABLE workplace_goods (workplace TEXT PRIMARY KEY, goods TEXT NOT NULL) WITHOUT ROWID;
INSERT INTO workplace_goods VALUES
 ('bakery','bread'),('bakeshop','bread'),('confectionery','cake'),('cookhouse','bread'),('restaurant','bread');

-- Street businesses provide a staffed entrance during their listed hours.
CREATE TABLE business_task (station TEXT PRIMARY KEY, action TEXT NOT NULL REFERENCES work_task(action)) WITHOUT ROWID;
INSERT INTO business_task VALUES ('entrance','serve');

-- Careers on the street come from these places. kind is the saved ID; place
-- and job are WordNet nouns. name and job_name are the player-facing words.
CREATE TABLE street_business (
    list_order INTEGER PRIMARY KEY CHECK (list_order > 0),
    kind TEXT NOT NULL UNIQUE,
    place TEXT NOT NULL,
    job TEXT NOT NULL,
    name TEXT NOT NULL,
    job_name TEXT NOT NULL,
    opens INTEGER NOT NULL CHECK (opens >= 5),
    closes INTEGER NOT NULL CHECK (closes <= 22 AND closes >= opens + 2),
    pos TEXT NOT NULL DEFAULT 'noun' CHECK (pos = 'noun'),
    FOREIGN KEY (pos, place) REFERENCES word(pos, lemma),
    FOREIGN KEY (pos, job) REFERENCES word(pos, lemma)
) WITHOUT ROWID;
INSERT INTO street_business(list_order, kind, place, job, name, job_name, opens, closes) VALUES
 (1, 'tea-room', 'tearoom', 'tea_maker', 'tea room', 'tea maker', 8, 17),
 (2, 'bookshop', 'bookshop', 'bookseller', 'bookshop', 'bookseller', 9, 17),
 (3, 'greengrocer', 'greengrocer', 'greengrocer', 'greengrocer''s', 'greengrocer', 7, 16),
 (4, 'florist', 'florist', 'florist', 'florist''s', 'florist', 9, 16),
 (5, 'tailor', 'tailor', 'tailor', 'tailor''s', 'tailor', 9, 17),
 (6, 'hardware-shop', 'hardware_store', 'shopkeeper', 'hardware shop', 'shopkeeper', 8, 17),
 (7, 'sweet-shop', 'candy_store', 'confectioner', 'sweet shop', 'confectioner', 10, 18),
 (8, 'cobbler', 'cobbler', 'cobbler', 'cobbler''s', 'cobbler', 8, 16),
 (9, 'barber', 'barber', 'barber', 'barber''s', 'barber', 9, 17),
 (10, 'library', 'library', 'librarian', 'library', 'librarian', 9, 17);

-- From version 257 a town bigger than the town size draws from all of these;
-- smaller towns keep to the first ten (docs/plans/big-town.md, step 2).
INSERT INTO street_business(list_order, kind, place, job, name, job_name, opens, closes) VALUES
 (11, 'butcher', 'butcher_shop', 'butcher', 'butcher''s', 'butcher', 7, 17),
 (12, 'fishmonger', 'fishmonger', 'fishmonger', 'fishmonger''s', 'fishmonger', 7, 15),
 (13, 'pharmacy', 'pharmacy', 'pharmacist', 'pharmacy', 'pharmacist', 9, 18),
 (14, 'post-office', 'post_office', 'postmaster', 'post office', 'postmaster', 9, 17),
 (15, 'pub', 'pub', 'publican', 'pub', 'publican', 11, 22),
 (16, 'haberdasher', 'haberdashery', 'haberdasher', 'haberdasher''s', 'haberdasher', 9, 17),
 (17, 'stationer', 'stationery', 'stationer', 'stationer''s', 'stationer', 9, 17),
 (18, 'toyshop', 'toyshop', 'shopkeeper', 'toyshop', 'shopkeeper', 9, 17),
 (19, 'watchmaker', 'watchmaker', 'watchmaker', 'watchmaker''s', 'watchmaker', 9, 17),
 (20, 'jeweller', 'jewelry_store', 'jeweler', 'jeweller''s', 'jeweller', 10, 17),
 (21, 'pottery', 'pottery', 'potter', 'pottery', 'potter', 9, 17),
 (22, 'smithy', 'smithy', 'blacksmith', 'smithy', 'blacksmith', 7, 16),
 (23, 'carpenter', 'workshop', 'carpenter', 'carpenter''s workshop', 'carpenter', 7, 16),
 (24, 'school', 'school', 'schoolteacher', 'school', 'schoolteacher', 8, 16),
 (25, 'surgery', 'surgery', 'doctor', 'doctor''s surgery', 'doctor', 8, 18),
 (26, 'cafe', 'cafe', 'waiter', 'café', 'waiter', 7, 16),
 (27, 'milliner', 'millinery', 'milliner', 'milliner''s', 'milliner', 9, 17),
 (28, 'bank', 'bank', 'teller', 'bank', 'teller', 9, 16),
 (29, 'newsagent', 'newsagent', 'newsagent', 'newsagent''s', 'newsagent', 6, 18),
 (30, 'photographer', 'studio', 'photographer', 'photographer''s studio', 'photographer', 10, 17),
 (31, 'museum', 'museum', 'curator', 'museum', 'curator', 10, 17),
 (32, 'locksmith', 'locksmith', 'locksmith', 'locksmith''s', 'locksmith', 8, 17),
 (33, 'print-shop', 'print_shop', 'printer', 'print shop', 'printer', 8, 17),
 (34, 'brewery', 'brewery', 'brewer', 'brewery', 'brewer', 7, 16),
 (35, 'optician', 'optician', 'optician', 'optician''s', 'optician', 9, 17),
 (36, 'vet', 'clinic', 'veterinarian', 'vet''s', 'vet', 8, 17),
 (37, 'pawnshop', 'pawnshop', 'pawnbroker', 'pawnshop', 'pawnbroker', 10, 17),
 (38, 'upholsterer', 'workshop', 'upholsterer', 'upholsterer''s', 'upholsterer', 9, 17),
 (39, 'bindery', 'bindery', 'bookbinder', 'bindery', 'bookbinder', 9, 17),
 (40, 'chandler', 'chandlery', 'chandler', 'chandler''s', 'chandler', 9, 17);

-- Roles a big town's workplace hires hands for besides its staff's own
-- (version 257). Each names a WordNet noun and how it's written.
CREATE TABLE workplace_hand (
    workplace TEXT NOT NULL,
    role TEXT NOT NULL,
    job_name TEXT NOT NULL,
    station TEXT NOT NULL CHECK (station IN ('prep', 'front')), -- Where they work: by the bench, or by the door (version 258).
    pos TEXT NOT NULL DEFAULT 'noun' CHECK (pos = 'noun'),
    PRIMARY KEY (workplace, role),
    FOREIGN KEY (workplace) REFERENCES workplace_goods(workplace),
    FOREIGN KEY (pos, role) REFERENCES word(pos, lemma)
) WITHOUT ROWID;
INSERT INTO workplace_hand(workplace, role, job_name, station) VALUES
 ('bakery', 'apprentice', 'apprentice', 'prep'),
 ('bakery', 'shop_assistant', 'shop assistant', 'front'),
 ('bakery', 'cashier', 'cashier', 'front'),
 ('bakery', 'courier', 'courier', 'front'),
 ('bakeshop', 'apprentice', 'apprentice', 'prep'),
 ('bakeshop', 'shop_assistant', 'shop assistant', 'front'),
 ('bakeshop', 'dishwasher', 'dishwasher', 'prep'),
 ('confectionery', 'pastry_cook', 'pastry cook', 'prep'),
 ('confectionery', 'shop_assistant', 'shop assistant', 'front'),
 ('confectionery', 'cashier', 'cashier', 'front'),
 ('cookhouse', 'dishwasher', 'dishwasher', 'prep'),
 ('cookhouse', 'apprentice', 'apprentice', 'prep'),
 ('cookhouse', 'courier', 'courier', 'front'),
 ('restaurant', 'waiter', 'waiter', 'front'),
 ('restaurant', 'dishwasher', 'dishwasher', 'prep'),
 ('restaurant', 'cashier', 'cashier', 'front');

-- The town's law (version 262): the place its officers work from, what they
-- are called, and the number that rings its phone. Each names a WordNet
-- noun and how it's written. A pack can replace the list: a warden's lodge
-- for hedge magic, say. The seed picks one.
CREATE TABLE law_office (
    list_order INTEGER PRIMARY KEY CHECK (list_order > 0),
    kind TEXT NOT NULL UNIQUE,
    place TEXT NOT NULL,
    job TEXT NOT NULL,
    name TEXT NOT NULL,
    job_name TEXT NOT NULL,
    number TEXT NOT NULL CHECK (length(number) BETWEEN 2 AND 6),
    opens INTEGER NOT NULL CHECK (opens >= 5),
    closes INTEGER NOT NULL CHECK (closes <= 22 AND closes >= opens + 2),
    pos TEXT NOT NULL DEFAULT 'noun' CHECK (pos = 'noun'),
    FOREIGN KEY (pos, place) REFERENCES word(pos, lemma),
    FOREIGN KEY (pos, job) REFERENCES word(pos, lemma)
) WITHOUT ROWID;
INSERT INTO law_office(list_order, kind, place, job, name, job_name, number, opens, closes) VALUES
 (1, 'police-station', 'police_station', 'police_constable', 'police station', 'police constable', '999', 8, 18);
