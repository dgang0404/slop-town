-- The existing work routine needs a place equipped for baking.
INSERT INTO choice VALUES ('baking-workplace','noun','bakery'),('entrance','noun','door');
INSERT INTO pattern VALUES ('workplace-entrance','{material} {entrance}');

CREATE TABLE workplace_staff (
    workplace TEXT NOT NULL,
    shift_order INTEGER NOT NULL CHECK (shift_order > 0),
    role TEXT NOT NULL,
    station TEXT NOT NULL,
    pos TEXT NOT NULL DEFAULT 'noun' CHECK (pos = 'noun'),
    PRIMARY KEY (workplace, shift_order),
    UNIQUE (workplace, role),
    FOREIGN KEY (pos, workplace) REFERENCES word(pos, lemma),
    FOREIGN KEY (pos, role) REFERENCES word(pos, lemma)
) WITHOUT ROWID;
INSERT INTO workplace_staff(workplace, shift_order, role, station) VALUES
 ('bakery', 1, 'baker', 'inside'), ('bakery', 2, 'porter', 'street');
