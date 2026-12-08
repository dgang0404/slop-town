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
