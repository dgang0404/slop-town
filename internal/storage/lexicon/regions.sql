-- Regions (owner, 21 December 2026, by the question tool): a town is English,
-- as before, or Midwest. A Midwest town calls its places by their Midwest
-- names; where a setting names a place for its time, the setting's name wins.
CREATE TABLE place_in_region (
    region TEXT NOT NULL,
    kind TEXT NOT NULL REFERENCES street_business(kind),
    name TEXT,
    job_name TEXT,
    PRIMARY KEY (region, kind)
) WITHOUT ROWID;

INSERT INTO place_in_region VALUES
 ('midwest','tea-room','diner','short-order cook'),
 ('midwest','bookshop','bookstore',NULL),
 ('midwest','greengrocer','grocery store','grocer'),
 ('midwest','florist','flower shop',NULL),
 ('midwest','tailor','tailor shop',NULL),
 ('midwest','hardware-shop','hardware store','clerk'),
 ('midwest','sweet-shop','candy store','candy maker'),
 ('midwest','cobbler','shoe repair shop','shoe repairer'),
 ('midwest','barber','barbershop',NULL),
 ('midwest','butcher','butcher shop',NULL),
 ('midwest','fishmonger','bait and tackle shop','bait shop owner'),
 ('midwest','pharmacy','drugstore',NULL),
 ('midwest','pub','tavern','bartender'),
 ('midwest','haberdasher','fabric store','fabric clerk'),
 ('midwest','stationer','stationery store',NULL),
 ('midwest','toyshop','toy store','clerk'),
 ('midwest','watchmaker','watch repair shop',NULL),
 ('midwest','jeweller','jewelry store','jeweler'),
 ('midwest','surgery','doctor''s office',NULL),
 ('midwest','cafe','coffee shop','barista'),
 ('midwest','milliner','hat shop',NULL),
 ('midwest','newsagent','newsstand','news vendor'),
 ('midwest','photographer','photo studio',NULL),
 ('midwest','locksmith','locksmith shop',NULL),
 ('midwest','optician','eye doctor''s','optometrist'),
 ('midwest','vet','vet clinic',NULL),
 ('midwest','chandler','general store','storekeeper'),
 ('midwest','cookhouse','supper club','cook'),
 ('midwest','builders-yard','lumberyard','builder'),
 ('midwest','carpenter','woodshop',NULL);
