-- SPDX-License-Identifier: CC0-1.0
-- What each ware is for, so townsfolk shop by need (internal/simulation/shop_needs.go;
-- owner, 24 December 2026). A ware left blank counts as a treat if it's food, and
-- useful if not. Loaded after every file that adds wares.
ALTER TABLE shop_ware ADD COLUMN use TEXT NOT NULL DEFAULT '' CHECK (use IN ('', 'staple', 'treat', 'gift', 'useful', 'hobby'));
ALTER TABLE shop_ware ADD COLUMN hobby TEXT NOT NULL DEFAULT '' CHECK (hobby IN ('', 'yo-yo', 'music', 'dancing', 'whittling', 'painting') AND (hobby = '') = (use <> 'hobby'));
UPDATE shop_ware SET use = 'staple' WHERE name IN ('loaf of bread', 'pasty', 'string of sausages', 'pork pie', 'pair of kippers', 'dressed crab', 'bag of apples', 'bunch of carrots');
UPDATE shop_ware SET use = 'treat' WHERE name IN ('currant bun', 'slice of cake', 'iced bun', 'scone', 'bag of sweets', 'bar of toffee', 'stick of rock', 'pot of tea', 'cup of coffee', 'pint of ale', 'bottle of ale', 'bag of crisps', 'punnet of strawberries', 'bacon sandwich', 'bowl of stew', 'plate of eggs', 'plate of fish', 'bowl of soup', 'magazine', 'calming tea');
UPDATE shop_ware SET use = 'gift' WHERE name IN ('bunch of tulips', 'single rose', 'spray of heather', 'potted fern', 'silver ring', 'pair of earrings', 'woollen scarf', 'pair of gloves', 'glazed mug', 'fruit bowl', 'wooden top', 'kite', 'jigsaw puzzle', 'novel', 'book of poems', 'leather notebook', 'bookmark', 'picture frame', 'photograph of the town', 'felt hat', 'straw hat', 'cushion', 'box of cards', 'pocket watch', 'second-hand clock', 'fountain pen', 'glasses case');
UPDATE shop_ware SET use = 'hobby', hobby = 'painting' WHERE name = 'tin of paint';
UPDATE shop_ware SET use = 'hobby', hobby = 'music' WHERE name = 'old fiddle';
UPDATE shop_ware SET use = 'hobby', hobby = 'yo-yo' WHERE name = 'ball of string';
UPDATE shop_ware SET use = 'hobby', hobby = 'whittling' WHERE name = 'length of timber';
UPDATE shop_ware SET use = 'useful' WHERE use = '' AND food = 0;
INSERT INTO pattern(id, body) VALUES
 ('gift-received','{who} gives you a {item}. “I saw it and thought of you.”');
