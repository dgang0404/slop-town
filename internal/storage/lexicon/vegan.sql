-- Vegan-only towns (docs/plans/food-and-sleep.md): what their food is called
-- in place of the usual, the tasks that change with it, and the kinds of
-- place they don't have. vegan_name covers goods and wares by their name.
CREATE TABLE vegan_name (
    name TEXT PRIMARY KEY,
    vegan TEXT NOT NULL CHECK (length(vegan) BETWEEN 1 AND 40 AND vegan <> name)
) WITHOUT ROWID;
INSERT INTO vegan_name VALUES
 ('bacon sandwich','mushroom bacon sandwich'),
 ('bowl of stew','bowl of bean stew'),
 ('plate of eggs','plate of plant eggs'),
 ('plate of fish','plate of stuffed peppers'),
 ('bowl of soup','bowl of lentil soup'),
 ('pasty','vegetable pasty'),
 ('tray of eggs','tray of plant eggs'),
 ('cheese sandwich','nut cheese sandwich'),
 ('baked potato with butter','baked potato with chives'),
 ('plate of cauliflower cheese','plate of roast cauliflower'),
 ('plate of grapes and cheese','plate of grapes and nut cheese'),
 ('bowl of strawberries and cream','bowl of strawberries and mint'),
 ('gooseberry fool','bowl of stewed gooseberries'),
 ('bowl of oat and honey pudding','bowl of oat and syrup pudding'),
 ('slice of rye bread and butter','slice of rye bread and jam');
CREATE TABLE vegan_no_place (kind TEXT PRIMARY KEY REFERENCES street_business(kind)) WITHOUT ROWID;
INSERT INTO vegan_no_place VALUES ('butcher'),('fishmonger');
-- Only what differs; the rest of the task stays as it is in task_words.
CREATE TABLE vegan_task (
    place TEXT NOT NULL,
    action TEXT NOT NULL,
    thing TEXT NOT NULL,
    rough TEXT NOT NULL,
    good TEXT NOT NULL,
    PRIMARY KEY (place, action),
    FOREIGN KEY (place, action) REFERENCES task_words(place, action)
) WITHOUT ROWID;
INSERT INTO vegan_task VALUES
 ('cafe','cook','the plant eggs','You fry the plant eggs, but they catch on the pan.','You fry the plant eggs golden on both sides.'),
 ('pub','cook','the plant eggs','You fry the plant eggs, but they catch on the pan.','You fry the plant eggs golden on both sides.');
INSERT INTO pattern VALUES
 ('vegan-town','Everything eaten here is vegan, down to {~vg_eggs}.'),
 ('egg-name-hen-chickpea','chickpea nugget egg'),('egg-inside-hen-chickpea','chickpea nuggets'),
 ('egg-name-hen-cauliflower','cauliflower wing egg'),('egg-inside-hen-cauliflower','crisp cauliflower wings'),
 ('egg-name-hen-mushroom-pie','mushroom pie egg'),('egg-inside-hen-mushroom-pie','mushroom pot pie'),
 ('egg-name-cow-bean-burger','bean burger egg'),('egg-inside-cow-bean-burger','bean burger'),
 ('egg-name-cow-lentil-balls','lentil ball egg'),('egg-inside-cow-lentil-balls','lentil balls in gravy'),
 ('egg-name-cow-nut-loaf','nut loaf egg'),('egg-inside-cow-nut-loaf','nut loaf'),
 ('egg-name-pig-mushroom-bacon','mushroom bacon egg'),('egg-inside-pig-mushroom-bacon','rashers of smoky mushroom'),
 ('egg-name-pig-bean-sausages','bean sausage egg'),('egg-inside-pig-bean-sausages','bean sausages'),
 ('egg-name-pig-aubergine','aubergine steak egg'),('egg-inside-pig-aubergine','grilled aubergine steak'),
 ('egg-name-turkey-squash','stuffed squash egg'),('egg-inside-turkey-squash','stuffed squash'),
 ('egg-name-turkey-chestnut','chestnut roast egg'),('egg-inside-turkey-chestnut','slices of chestnut roast'),
 ('egg-name-duck-jackfruit','jackfruit pancake egg'),('egg-inside-duck-jackfruit','jackfruit pancakes'),
 ('egg-name-duck-tofu','crispy tofu egg'),('egg-inside-duck-tofu','crispy tofu'),
 ('egg-name-sheep-hotpot','vegetable hotpot egg'),('egg-inside-sheep-hotpot','vegetable hotpot'),
 ('egg-name-sheep-barley','barley stew egg'),('egg-inside-sheep-barley','barley stew');
