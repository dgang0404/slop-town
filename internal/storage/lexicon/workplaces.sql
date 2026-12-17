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
    station TEXT NOT NULL CHECK (station IN ('prep', 'front')), -- Where they work: by the bench, or by the door.
    pos TEXT NOT NULL DEFAULT 'noun' CHECK (pos = 'noun'),
    PRIMARY KEY (workplace, shift_order),
    FOREIGN KEY (pos, workplace) REFERENCES word(pos, lemma),
    FOREIGN KEY (pos, role) REFERENCES word(pos, lemma)
) WITHOUT ROWID;
INSERT INTO workplace_staff(workplace, shift_order, role, station) VALUES
 ('bakery', 1, 'baker', 'prep'), ('bakery', 2, 'porter', 'front'),
 ('bakeshop', 1, 'cook', 'prep'), ('bakeshop', 2, 'steward', 'front'),
 ('confectionery', 1, 'chef', 'prep'), ('confectionery', 2, 'salesperson', 'front'),
 ('cookhouse', 1, 'cook', 'prep'), ('cookhouse', 2, 'steward', 'front'),
 ('restaurant', 1, 'chef', 'prep'), ('restaurant', 2, 'server', 'front');

-- Each task's kind is one of the six kinds of work (workplaces-and-economy.md,
-- "How a shift plays"): making at a bench, carrying from the supplies,
-- serving and watching at the door, keeping at a desk, tending someone.
CREATE TABLE work_task (
 action TEXT PRIMARY KEY, equipment TEXT NOT NULL,
 kind TEXT NOT NULL CHECK (kind IN ('making','carrying','serving','keeping','tending','watching'))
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
INSERT INTO work_task VALUES ('make','bench','making'),('restock','supplies','carrying'),('serve','entrance','serving'),('watch','entrance','watching');
INSERT INTO task_practice VALUES ('make','strength'),('make','coordination'),('restock','strength'),('serve','charm'),('watch','perception');
INSERT INTO workplace_job VALUES
 ('bakery','baker',420,1080,'baking','make','serve'),
 ('bakery','porter',420,1080,'','restock','watch'),
 ('bakeshop','cook',420,1080,'baking','make','serve'),
 ('bakeshop','steward',420,1080,'','restock','watch'),
 ('confectionery','chef',420,1080,'baking','make','serve'),
 ('confectionery','salesperson',420,1080,'','restock','watch'),
 ('cookhouse','cook',420,1080,'baking','make','serve'),
 ('cookhouse','steward',420,1080,'','restock','watch'),
 ('restaurant','chef',420,1080,'baking','make','serve'),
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

-- The words of each task at each kind of workplace (full-town-cleanup.md,
-- step 3, part 4, piece 3): the verb and its forms, the thing worked, the two
-- ways it turns out, how long a session takes, and how long before another
-- teaches the hands anything new (the dough rising, the icing setting). Times
-- are ranges in minutes; the seed picks within them for each town. Every
-- task a workplace's jobs do has a row here.
-- place is a kind of workplace (workplace_goods) or of street business
-- (street_business); the catalog's reader refuses any other.
CREATE TABLE task_words (
 place TEXT NOT NULL,
 action TEXT NOT NULL REFERENCES work_task(action),
 verb TEXT NOT NULL, doing TEXT NOT NULL, done TEXT NOT NULL, thing TEXT NOT NULL,
 rough TEXT NOT NULL, good TEXT NOT NULL,
 minutes_least INTEGER NOT NULL CHECK (minutes_least > 0),
 minutes_most INTEGER NOT NULL CHECK (minutes_most >= minutes_least),
 rest_least INTEGER NOT NULL CHECK (rest_least > 0),
 rest_most INTEGER NOT NULL CHECK (rest_most >= rest_least),
 PRIMARY KEY (place, action)
) WITHOUT ROWID;
INSERT INTO task_words VALUES
 ('bakery','make','knead','kneading','kneaded','the dough','You knead the dough into a dense loaf.','You knead the dough until it feels light and springy.',4,6,50,70),
 ('bakeshop','make','knead','kneading','kneaded','the dough','You knead the dough into a dense loaf.','You knead the dough until it feels light and springy.',4,6,50,70),
 ('cookhouse','make','knead','kneading','kneaded','the dough','You knead the dough, but it stays heavy and tight.','You knead the dough until it''s smooth and springs back.',4,6,50,70),
 ('confectionery','make','pipe','piping','piped','the icing','You pipe the icing, but it slumps in uneven blobs.','You pipe the icing in neat, even swirls.',4,8,40,60),
 ('restaurant','make','whisk','whisking','whisked','the sauce','You whisk the sauce, but it splits and turns grainy.','You whisk the sauce until it''s glossy and smooth.',3,6,30,60),
 ('bakery','restock','fetch','fetching','fetched','the flour','You fetch the flour, spilling a little on the way.','You fetch the flour and stack the sacks neatly.',5,10,50,80),
 ('bakeshop','restock','fetch','fetching','fetched','the flour','You fetch the flour, and a sack splits at the corner.','You fetch the flour and set the sacks square by the bench.',5,10,50,80),
 ('cookhouse','restock','fetch','fetching','fetched','the potatoes','You fetch the potatoes, and a few roll under the shelves.','You fetch the potatoes and tip them neatly into the bin.',5,10,50,80),
 ('confectionery','restock','fetch','fetching','fetched','the sugar','You fetch the sugar, leaving a gritty trail behind you.','You fetch the sugar and line the jars up along the shelf.',4,8,40,70),
 ('restaurant','restock','fetch','fetching','fetched','the linen','You fetch the linen, creasing half of it on the way.','You fetch the linen and fold it in crisp, even stacks.',4,8,40,70),
 ('bakery','serve','serve','serving','served','a customer','You serve a customer, fumbling the change.','You serve a customer briskly, and they leave pleased.',2,5,20,40),
 ('bakeshop','serve','serve','serving','served','a customer','You serve a customer, but the bag tears as you hand it over.','You serve a customer, wrapping their loaf just so.',2,5,20,40),
 ('cookhouse','serve','serve','serving','served','a customer','You serve a customer, slopping a little over the rim.','You serve a customer a full, hot plate without a drop spilled.',2,5,20,40),
 ('confectionery','serve','serve','serving','served','a customer','You serve a customer, but lose count of the sweets twice.','You serve a customer, and their eyes light up at the box.',2,5,20,40),
 ('restaurant','serve','serve','serving','served','a table','You serve a table, muddling who ordered what.','You serve a table, each plate set down in its proper place.',2,5,20,40),
 ('bakery','watch','watch','watching','watched','the door','You watch the door, but your mind keeps wandering.','You watch the door, and nothing comes or goes unnoticed.',5,15,40,70),
 ('bakeshop','watch','watch','watching','watched','the door','You watch the door, half asleep on your feet.','You watch the door, nodding to everyone who passes.',5,15,40,70),
 ('cookhouse','watch','watch','watching','watched','the door','You watch the door, distracted by the smell from the kitchen.','You watch the door, keeping an eye on every coming and going.',5,15,40,70),
 ('confectionery','watch','watch','watching','watched','the door','You watch the door, but a child slips past to the jars.','You watch the door, and the little hands keep off the jars.',5,15,40,70),
 ('restaurant','watch','watch','watching','watched','the room','You watch the room, and miss a raised hand at the back.','You watch the room, catching every glance before it becomes a call.',5,15,40,70);

-- The crafts' making work (full-town-cleanup.md, step 3, part 4, piece 4):
-- each craft's own task at its station's bench, with the stats it trains,
-- and its words and timings in task_words under the craft's kind.
INSERT INTO work_task VALUES
 ('arrange','bench','making'),
 ('forge','bench','making'),
 ('stitch','bench','making'),
 ('throw','bench','making'),
 ('set-type','bench','making'),
 ('resole','bench','making'),
 ('plane','bench','making'),
 ('bind','bench','making'),
 ('mash','bench','making'),
 ('dip','bench','making'),
 ('trim','bench','making'),
 ('upholster','bench','making'),
 ('regulate','bench','making'),
 ('polish','bench','making'),
 ('cut-key','bench','making'),
 ('boil-sugar','bench','making'),
 ('brew-tea','bench','making'),
 ('grind-coffee','bench','making'),
 ('carve','bench','making'),
 ('develop','bench','making'),
 ('compound','bench','making'),
 ('grind-lens','bench','making');
INSERT INTO task_practice VALUES
 ('arrange','coordination'),('arrange','perception'),
 ('forge','strength'),('forge','coordination'),
 ('stitch','coordination'),('stitch','perception'),
 ('throw','strength'),('throw','coordination'),
 ('set-type','perception'),('set-type','intellect'),
 ('resole','strength'),('resole','coordination'),
 ('plane','strength'),('plane','coordination'),
 ('bind','coordination'),('bind','perception'),
 ('mash','strength'),('mash','perception'),
 ('dip','coordination'),('dip','perception'),
 ('trim','coordination'),('trim','perception'),
 ('upholster','strength'),('upholster','coordination'),
 ('regulate','coordination'),('regulate','perception'),
 ('polish','coordination'),('polish','perception'),
 ('cut-key','coordination'),('cut-key','intellect'),
 ('boil-sugar','perception'),('boil-sugar','coordination'),
 ('brew-tea','perception'),('brew-tea','charm'),
 ('grind-coffee','strength'),('grind-coffee','perception'),
 ('carve','coordination'),('carve','perception'),
 ('develop','perception'),('develop','intellect'),
 ('compound','intellect'),('compound','perception'),
 ('grind-lens','coordination'),('grind-lens','perception');
INSERT INTO task_words VALUES
 ('florist','arrange','arrange','arranging','arranged','the flowers','You arrange the flowers, but the stems lean every which way.','You arrange the flowers into a full, even posy.',5,8,40,60),
 ('smithy','forge','hammer','hammering','hammered','the iron','You hammer the iron, but it cools crooked and pitted.','You hammer the iron into a clean, true shape.',4,7,50,70),
 ('tailor','stitch','stitch','stitching','stitched','the seam','You stitch the seam, but it puckers along its length.','You stitch the seam small and straight.',6,10,40,60),
 ('pottery','throw','throw','throwing','thrown','the clay','You throw the clay, but the pot slumps to one side.','You throw the clay into a pot with thin, even walls.',5,8,50,70),
 ('print-shop','set-type','set','setting','set','the type','You set the type, but a line comes out jumbled.','You set the type, every letter square in its line.',6,10,40,60),
 ('cobbler','resole','mend','mending','mended','the boot','You mend the boot, but the new sole sits askew.','You mend the boot with a sole that sits snug and even.',5,8,40,60),
 ('carpenter','plane','plane','planing','planed','the board','You plane the board, but it comes out ridged and uneven.','You plane the board smooth and true.',4,7,50,70),
 ('bindery','bind','bind','binding','bound','the book','You bind the book, but its pages sit unevenly in the cover.','You bind the book tight and square.',6,10,40,60),
 ('brewery','mash','stir','stirring','stirred','the mash','You stir the mash, but it clumps and sticks.','You stir the mash smooth and even.',4,7,50,70),
 ('chandler','dip','dip','dipping','dipped','the candles','You dip the candles, but they come out lumpy and lopsided.','You dip the candles slim, smooth and straight.',5,8,40,60),
 ('milliner','trim','trim','trimming','trimmed','the hat','You trim the hat, but the ribbon sits crooked.','You trim the hat neatly, its ribbon just so.',5,8,40,60),
 ('upholsterer','upholster','pad','padding','padded','the seat','You pad the seat, but it comes out lumpy.','You pad the seat firm and even.',6,9,50,70),
 ('watchmaker','regulate','clean','cleaning','cleaned','the movement','You clean the movement, but it still ticks unevenly.','You clean the movement until it ticks clear and even.',6,10,40,60),
 ('jeweller','polish','polish','polishing','polished','the ring','You polish the ring, but it stays dull and scratched.','You polish the ring until it gleams.',4,7,40,60),
 ('locksmith','cut-key','file','filing','filed','the key','You file the key, but it sticks in the lock.','You file the key until it turns sweetly in the lock.',4,7,40,60),
 ('sweet-shop','boil-sugar','boil','boiling','boiled','the sugar','You boil the sugar, but it catches and turns bitter.','You boil the sugar to a clear, glassy amber.',5,8,40,60),
 ('tea-room','brew-tea','brew','brewing','brewed','the tea','You brew the tea, but it comes out stewed.','You brew the tea to a clear, bright amber.',3,5,30,50),
 ('cafe','grind-coffee','grind','grinding','ground','the coffee','You grind the coffee, but it comes out coarse and uneven.','You grind the coffee fine and even.',3,5,30,50),
 ('toyshop','carve','carve','carving','carved','the toy','You carve the toy, but its face comes out lopsided.','You carve the toy neat and smooth, with a cheerful face.',6,10,40,60),
 ('photographer','develop','develop','developing','developed','the plates','You develop the plates, but the pictures come out cloudy.','You develop the plates, every picture sharp and clear.',6,10,40,60),
 ('pharmacy','compound','grind','grinding','ground','the powders','You grind the powders, but they stay gritty.','You grind the powders fine and smooth.',4,7,40,60),
 ('optician','grind-lens','grind','grinding','ground','the lens','You grind the lens, but it comes out cloudy at the edge.','You grind the lens clear and true.',6,10,40,60);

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

-- What each street business sells (money step 2, docs/plans/money.md). name is
-- how the thing is called; least and most bound its price in the town's
-- currency, from which the seed picks; food is 1 for something to eat or
-- drink. A business with no rows sells nothing: a school, a library.
CREATE TABLE shop_ware (
    kind TEXT NOT NULL REFERENCES street_business(kind),
    list_order INTEGER NOT NULL CHECK (list_order > 0),
    name TEXT NOT NULL,
    least INTEGER NOT NULL CHECK (least > 0),
    most INTEGER NOT NULL CHECK (most >= least),
    food INTEGER NOT NULL DEFAULT 0 CHECK (food IN (0, 1)),
    PRIMARY KEY (kind, list_order)
) WITHOUT ROWID;
INSERT INTO shop_ware(kind, list_order, name, least, most, food) VALUES
 ('tea-room', 1, 'pot of tea', 3, 5, 1),
 ('tea-room', 2, 'slice of cake', 3, 6, 1),
 ('tea-room', 3, 'scone', 2, 4, 1),
 ('bookshop', 1, 'novel', 8, 16, 0),
 ('bookshop', 2, 'book of poems', 6, 12, 0),
 ('bookshop', 3, 'guidebook', 6, 10, 0),
 ('greengrocer', 1, 'bag of apples', 2, 4, 1),
 ('greengrocer', 2, 'bunch of carrots', 1, 3, 1),
 ('greengrocer', 3, 'punnet of strawberries', 3, 5, 1),
 ('florist', 1, 'bunch of tulips', 6, 12, 0),
 ('florist', 2, 'potted fern', 8, 14, 0),
 ('florist', 3, 'single rose', 2, 4, 0),
 ('tailor', 1, 'woollen scarf', 12, 24, 0),
 ('tailor', 2, 'pair of gloves', 10, 18, 0),
 ('hardware-shop', 1, 'box of nails', 2, 4, 0),
 ('hardware-shop', 2, 'tin of paint', 8, 14, 0),
 ('hardware-shop', 3, 'ball of string', 1, 3, 0),
 ('sweet-shop', 1, 'bag of sweets', 1, 3, 1),
 ('sweet-shop', 2, 'bar of toffee', 1, 2, 1),
 ('sweet-shop', 3, 'stick of rock', 1, 3, 1),
 ('cobbler', 1, 'tin of polish', 2, 4, 0),
 ('cobbler', 2, 'pair of laces', 1, 2, 0),
 ('barber', 1, 'bottle of hair oil', 4, 8, 0),
 ('butcher', 1, 'string of sausages', 4, 7, 1),
 ('butcher', 2, 'pork pie', 3, 5, 1),
 ('fishmonger', 1, 'pair of kippers', 3, 6, 1),
 ('fishmonger', 2, 'dressed crab', 6, 10, 1),
 ('pharmacy', 1, 'bottle of tonic', 4, 8, 0),
 ('pharmacy', 2, 'tin of throat sweets', 2, 3, 0),
 ('post-office', 1, 'book of stamps', 3, 5, 0),
 ('post-office', 2, 'postcard', 1, 2, 0),
 ('pub', 1, 'pint of ale', 3, 5, 1),
 ('pub', 2, 'bag of crisps', 1, 2, 1),
 ('haberdasher', 1, 'reel of thread', 1, 2, 0),
 ('haberdasher', 2, 'card of buttons', 2, 4, 0),
 ('haberdasher', 3, 'length of ribbon', 2, 4, 0),
 ('stationer', 1, 'notebook', 3, 6, 0),
 ('stationer', 2, 'fountain pen', 10, 20, 0),
 ('stationer', 3, 'box of envelopes', 2, 4, 0),
 ('toyshop', 1, 'wooden top', 3, 6, 0),
 ('toyshop', 2, 'kite', 8, 14, 0),
 ('toyshop', 3, 'jigsaw puzzle', 6, 10, 0),
 ('watchmaker', 1, 'pocket watch', 60, 120, 0),
 ('watchmaker', 2, 'watch strap', 6, 10, 0),
 ('jeweller', 1, 'silver ring', 40, 90, 0),
 ('jeweller', 2, 'pair of earrings', 30, 70, 0),
 ('pottery', 1, 'glazed mug', 5, 9, 0),
 ('pottery', 2, 'fruit bowl', 10, 18, 0),
 ('smithy', 1, 'iron hook', 2, 4, 0),
 ('smithy', 2, 'fire poker', 8, 14, 0),
 ('carpenter', 1, 'wooden spoon', 2, 4, 0),
 ('carpenter', 2, 'small shelf', 12, 20, 0),
 ('cafe', 1, 'cup of coffee', 2, 4, 1),
 ('cafe', 2, 'bacon sandwich', 4, 6, 1),
 ('milliner', 1, 'felt hat', 18, 34, 0),
 ('milliner', 2, 'straw hat', 12, 22, 0),
 ('newsagent', 1, 'newspaper', 1, 2, 0),
 ('newsagent', 2, 'magazine', 2, 4, 0),
 ('photographer', 1, 'picture frame', 6, 12, 0),
 ('photographer', 2, 'photograph of the town', 4, 8, 0),
 ('locksmith', 1, 'spare key', 3, 6, 0),
 ('locksmith', 2, 'padlock', 6, 10, 0),
 ('print-shop', 1, 'printed poster', 4, 8, 0),
 ('print-shop', 2, 'box of cards', 5, 9, 0),
 ('brewery', 1, 'bottle of ale', 3, 5, 1),
 ('brewery', 2, 'crate of ale', 20, 32, 0),
 ('optician', 1, 'pair of reading glasses', 20, 40, 0),
 ('optician', 2, 'glasses case', 4, 8, 0),
 ('vet', 1, 'bag of dog biscuits', 3, 6, 0),
 ('vet', 2, 'cat collar', 3, 5, 0),
 ('pawnshop', 1, 'second-hand clock', 10, 30, 0),
 ('pawnshop', 2, 'old fiddle', 20, 50, 0),
 ('upholsterer', 1, 'cushion', 8, 14, 0),
 ('upholsterer', 2, 'footstool', 20, 34, 0),
 ('bindery', 1, 'leather notebook', 10, 18, 0),
 ('bindery', 2, 'bookmark', 1, 3, 0),
 ('chandler', 1, 'box of candles', 3, 6, 0),
 ('chandler', 2, 'tin of lamp oil', 4, 7, 0);

-- What each kind of workplace takes in, from which kind of place on the
-- street, and who takes what its bench makes (full-town-cleanup.md, step 3,
-- part 4, piece 3). Each is a supply chain's link, carried by the supplier's
-- helpers or the workplace's hands (supply_chains.go). No meat: the base
-- game's meat is the coop's eggs.
CREATE TABLE workplace_input (
 workplace TEXT NOT NULL REFERENCES workplace_goods(workplace),
 list_order INTEGER NOT NULL CHECK (list_order > 0),
 supplier TEXT NOT NULL REFERENCES street_business(kind),
 goods TEXT NOT NULL CHECK (length(goods) <= 40),
 PRIMARY KEY (workplace, list_order)
) WITHOUT ROWID;
INSERT INTO workplace_input VALUES
 ('bakery',1,'chandler','sack of flour'),('bakery',2,'greengrocer','tray of eggs'),('bakery',3,'brewery','jar of barm'),
 ('bakery',4,'smithy','box of baking tins'),('bakery',5,'pottery','crate of mixing bowls'),
 ('bakeshop',1,'chandler','sack of flour'),('bakeshop',2,'greengrocer','tray of eggs'),('bakeshop',3,'brewery','jar of barm'),
 ('bakeshop',4,'pottery','crate of mixing bowls'),
 ('confectionery',1,'chandler','sack of sugar'),('confectionery',2,'greengrocer','basket of fruit'),
 ('confectionery',3,'smithy','box of cake tins'),('confectionery',4,'pottery','crate of mixing bowls'),
 ('cookhouse',1,'chandler','sack of flour'),('cookhouse',2,'greengrocer','sack of potatoes'),
 ('cookhouse',3,'fishmonger','basket of fish'),('cookhouse',4,'pottery','crate of plates'),
 ('restaurant',1,'greengrocer','crate of vegetables'),('restaurant',2,'fishmonger','basket of fish'),
 ('restaurant',3,'brewery','barrel of ale'),('restaurant',4,'pottery','crate of plates'),
 ('restaurant',5,'chandler','box of candles');
CREATE TABLE workplace_customer (
 workplace TEXT NOT NULL REFERENCES workplace_goods(workplace),
 customer TEXT NOT NULL REFERENCES street_business(kind),
 PRIMARY KEY (workplace, customer)
) WITHOUT ROWID;
INSERT INTO workplace_customer VALUES
 ('bakery','cafe'),('bakery','tea-room'),('bakery','pub'),('bakery','school'),
 ('bakeshop','cafe'),('bakeshop','tea-room'),('bakeshop','school'),
 ('confectionery','sweet-shop'),('confectionery','tea-room'),('confectionery','cafe'),
 ('cookhouse','pub'),('cookhouse','school'),
 ('restaurant','pub');

-- Each workplace kind's stock (full-town-cleanup.md, step 3, part 4, piece
-- 3): what the crate starts with and a strong enough hand fetches in again
-- once it's gone, how heavy it is, and how many days of the bench's work
-- it lasts. Ranges; the seed picks within each for a town.
CREATE TABLE workplace_stock (
 workplace TEXT PRIMARY KEY REFERENCES workplace_goods(workplace),
 name TEXT NOT NULL CHECK (length(name) <= 40),
 weight_least INTEGER NOT NULL CHECK (weight_least > 0),
 weight_most INTEGER NOT NULL CHECK (weight_most >= weight_least AND weight_most <= 10),
 days_least INTEGER NOT NULL CHECK (days_least > 0),
 days_most INTEGER NOT NULL CHECK (days_most >= days_least)
) WITHOUT ROWID;
INSERT INTO workplace_stock VALUES
 ('bakery','sack of flour',5,7,2,4),
 ('bakeshop','sack of flour',5,7,2,4),
 ('confectionery','sack of sugar',4,6,3,5),
 ('cookhouse','sack of potatoes',6,8,1,3),
 ('restaurant','crate of vegetables',5,7,1,2);

-- The food places join the street (full-town-cleanup.md, step 3, part 4,
-- piece 6): bakery, bakeshop, confectionery, cookhouse and restaurant are
-- street kinds like the rest, so any town can have them; the street leaves
-- out the player's workplace's own kind.
INSERT INTO street_business(list_order, kind, place, job, name, job_name, opens, closes) VALUES
 (41, 'bakery', 'bakery', 'baker', 'bakery', 'baker', 6, 15),
 (42, 'bakeshop', 'bakeshop', 'cook', 'bakeshop', 'cook', 7, 16),
 (43, 'confectionery', 'confectionery', 'chef', 'confectionery', 'chef', 9, 17),
 (44, 'cookhouse', 'cookhouse', 'cook', 'cookhouse', 'cook', 11, 20),
 (45, 'restaurant', 'restaurant', 'chef', 'restaurant', 'chef', 12, 22);
INSERT INTO shop_ware(kind, list_order, name, least, most, food) VALUES
 ('bakery', 1, 'loaf of bread', 2, 4, 1), ('bakery', 2, 'currant bun', 1, 2, 1),
 ('bakeshop', 1, 'loaf of bread', 2, 4, 1), ('bakeshop', 2, 'pasty', 3, 5, 1),
 ('confectionery', 1, 'slice of cake', 3, 6, 1), ('confectionery', 2, 'iced bun', 1, 3, 1),
 ('cookhouse', 1, 'bowl of stew', 3, 6, 1), ('cookhouse', 2, 'plate of eggs', 3, 5, 1),
 ('restaurant', 1, 'plate of fish', 8, 14, 1), ('restaurant', 2, 'bowl of soup', 4, 7, 1);
