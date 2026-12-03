CREATE TABLE choice(role TEXT, pos TEXT, lemma TEXT, PRIMARY KEY(role,lemma),
 FOREIGN KEY(pos,lemma) REFERENCES word(pos,lemma)) WITHOUT ROWID;
INSERT INTO choice VALUES
 ('source','noun','basket'),('source','noun','cart'),('source','noun','stand'),
 ('food','noun','apple'),('food','noun','pear'),('food','noun','carrot'),
 ('material','adjective','wooden'),('material','adjective','painted'),
 ('offer','verb','take'),('offer','verb','choose'),
 ('manner','adverb','freely');
CREATE TABLE pattern(id TEXT PRIMARY KEY, body TEXT NOT NULL) WITHOUT ROWID;
INSERT INTO pattern VALUES ('source','{material} food {source}'),('detail','A sign reads: {offer} {manner}.');
