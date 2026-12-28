-- Identities and attractions for grown people. A draw uses the person's id,
-- never their name, personality or pronouns. Women, men, nonbinary people,
-- trans people and gender fluid people are all in the list. Attraction is a
-- separate draw.
CREATE TABLE person_identity (
 id TEXT NOT NULL PRIMARY KEY,
 label TEXT NOT NULL,
 phrase TEXT NOT NULL
) WITHOUT ROWID;
INSERT INTO person_identity(id, label, phrase) VALUES
 ('woman','woman','a woman'),
 ('man','man','a man'),
 ('nonbinary','nonbinary person','a nonbinary person'),
 ('trans-woman','trans woman','a trans woman'),
 ('trans-man','trans man','a trans man'),
 ('trans-nonbinary','trans nonbinary person','a trans nonbinary person'),
 ('gender-fluid','gender fluid person','a gender fluid person');

CREATE TABLE person_attraction (
 id TEXT NOT NULL PRIMARY KEY,
 phrase TEXT NOT NULL
) WITHOUT ROWID;
INSERT INTO person_attraction(id, phrase) VALUES
 ('women','women'),
 ('men','men'),
 ('nonbinary','nonbinary people'),
 ('any','people of any gender'),
 ('none','no one');
