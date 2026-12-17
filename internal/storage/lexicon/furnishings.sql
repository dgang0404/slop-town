INSERT INTO choice VALUES
 ('supply-container','noun','chest'),('supply-container','noun','cabinet'),('supply-container','noun','cupboard'),
-- Each workplace kind's tool, kept in its supplies (full-town-cleanup.md,
-- step 3, part 4, piece 3). WordNet writes two words with an underscore;
-- the catalog shows a space.
 ('tool-bakery','noun','rolling_pin'),('tool-bakery','noun','scraper'),('tool-bakery','noun','peel'),
 ('tool-bakeshop','noun','rolling_pin'),('tool-bakeshop','noun','scraper'),('tool-bakeshop','noun','wooden_spoon'),
 ('tool-confectionery','noun','palette_knife'),('tool-confectionery','noun','spatula'),('tool-confectionery','noun','whisk'),
 ('tool-cookhouse','noun','ladle'),('tool-cookhouse','noun','masher'),('tool-cookhouse','noun','wooden_spoon'),
 ('tool-restaurant','noun','whisk'),('tool-restaurant','noun','ladle'),('tool-restaurant','noun','skimmer');
INSERT INTO pattern VALUES ('container-detail','its hinges freshly oiled'),('utensil-detail','its handle worn smooth from use');
