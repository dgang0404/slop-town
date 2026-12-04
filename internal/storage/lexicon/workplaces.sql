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
    FOREIGN KEY (pos, workplace) REFERENCES word(pos, lemma),
    FOREIGN KEY (pos, role) REFERENCES word(pos, lemma)
) WITHOUT ROWID;
INSERT INTO workplace_staff(workplace, shift_order, role, station) VALUES
 ('bakery', 1, 'baker', 'inside'), ('bakery', 2, 'porter', 'street');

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
 ('bakery','porter',420,1080,'','restock','watch');

CREATE TABLE job_experience (
 workplace TEXT NOT NULL, role TEXT NOT NULL, stat TEXT NOT NULL,
 PRIMARY KEY(workplace,role,stat),
 FOREIGN KEY(workplace,role) REFERENCES workplace_job(workplace,role)
) WITHOUT ROWID;
INSERT INTO job_experience VALUES
 ('bakery','baker','strength'),('bakery','baker','coordination'),('bakery','baker','intellect'),
 ('bakery','porter','strength'),('bakery','porter','charm');

-- Street businesses provide a staffed entrance during their listed hours.
CREATE TABLE business_task (station TEXT PRIMARY KEY, action TEXT NOT NULL REFERENCES work_task(action)) WITHOUT ROWID;
INSERT INTO business_task VALUES ('entrance','serve');
