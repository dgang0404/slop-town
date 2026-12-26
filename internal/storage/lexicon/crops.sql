-- SPDX-License-Identifier: CC0-1.0
-- Crops (docs/plans/growing.md; owner, 25 December 2026: "about 40,
-- hand-checked"). Real crops, each read by hand, with the climates it grows
-- in (cold, temperate, hot, dry, wet), the season it's sown or planted in,
-- the seasons it's picked, how many days it keeps once picked, and where it
-- goes: the mill (grain), the press (apples, pears, grapes) or the
-- greengrocer and the kitchens (the rest). Facts from Wikidata (CC0) and
-- common gardening knowledge, in our own words. rarity: 1 common in the
-- towns it suits, 2 less often grown, 3 a town's speciality.
CREATE TABLE crop (
    id TEXT PRIMARY KEY,
    kind TEXT NOT NULL CHECK (kind IN ('grain', 'root', 'vegetable', 'orchard', 'vine', 'soft-fruit', 'nut')),
    name TEXT NOT NULL,
    yield TEXT NOT NULL CHECK (length(yield) <= 40),
    climates TEXT NOT NULL,
    sown TEXT NOT NULL CHECK (sown IN ('spring', 'summer', 'autumn', 'winter')),
    harvest TEXT NOT NULL,
    keeps INTEGER NOT NULL CHECK (keeps BETWEEN 1 AND 400),
    goes_to TEXT NOT NULL CHECK (goes_to IN ('mill', 'press', 'greengrocer')),
    rarity INTEGER NOT NULL CHECK (rarity BETWEEN 1 AND 3)
) WITHOUT ROWID;
INSERT INTO crop(id, kind, name, yield, climates, sown, harvest, keeps, goes_to, rarity) VALUES
 -- Grain, for the mill.
 ('wheat', 'grain', 'wheat', 'sack of wheat', 'temperate dry cold', 'autumn', 'summer', 365, 'mill', 1),
 ('barley', 'grain', 'barley', 'sack of barley', 'temperate cold dry', 'spring', 'summer', 365, 'mill', 1),
 ('oats', 'grain', 'oats', 'sack of oats', 'temperate cold wet', 'spring', 'summer', 365, 'mill', 1),
 ('rye', 'grain', 'rye', 'sack of rye', 'cold temperate', 'autumn', 'summer', 365, 'mill', 2),
 ('maize', 'grain', 'maize', 'sack of maize', 'hot temperate wet', 'spring', 'autumn', 300, 'mill', 1),
 ('rice', 'grain', 'rice', 'sack of rice', 'hot wet', 'spring', 'autumn', 365, 'mill', 1),
 ('millet', 'grain', 'millet', 'sack of millet', 'hot dry', 'spring', 'summer', 365, 'mill', 2),
 ('sorghum', 'grain', 'sorghum', 'sack of sorghum', 'hot dry', 'spring', 'autumn', 365, 'mill', 2),
 -- Roots.
 ('potato', 'root', 'potatoes', 'sack of potatoes', 'temperate cold wet', 'spring', 'summer autumn', 150, 'greengrocer', 1),
 ('carrot', 'root', 'carrots', 'crate of carrots', 'temperate cold wet', 'spring', 'summer autumn', 60, 'greengrocer', 1),
 ('turnip', 'root', 'turnips', 'crate of turnips', 'cold temperate', 'summer', 'autumn winter', 60, 'greengrocer', 1),
 ('swede', 'root', 'swedes', 'crate of swedes', 'cold temperate', 'spring', 'autumn winter', 90, 'greengrocer', 2),
 ('beetroot', 'root', 'beetroot', 'crate of beetroot', 'temperate cold', 'spring', 'summer autumn', 60, 'greengrocer', 1),
 ('parsnip', 'root', 'parsnips', 'crate of parsnips', 'temperate cold', 'spring', 'autumn winter', 60, 'greengrocer', 2),
 ('onion', 'root', 'onions', 'string of onions', 'temperate dry cold', 'spring', 'summer', 180, 'greengrocer', 1),
 ('garlic', 'root', 'garlic', 'string of garlic', 'temperate dry hot', 'autumn', 'summer', 180, 'greengrocer', 2),
 ('sweet-potato', 'root', 'sweet potatoes', 'sack of sweet potatoes', 'hot wet', 'spring', 'autumn', 90, 'greengrocer', 1),
 ('cassava', 'root', 'cassava', 'sack of cassava', 'hot wet', 'spring', 'winter', 4, 'greengrocer', 2),
 -- Vegetables.
 ('cabbage', 'vegetable', 'cabbages', 'crate of cabbages', 'temperate cold wet', 'spring', 'summer autumn winter', 30, 'greengrocer', 1),
 ('kale', 'vegetable', 'kale', 'basket of kale', 'cold temperate', 'spring', 'autumn winter', 7, 'greengrocer', 2),
 ('leek', 'vegetable', 'leeks', 'bundle of leeks', 'temperate cold wet', 'spring', 'autumn winter', 14, 'greengrocer', 1),
 ('pea', 'vegetable', 'peas', 'basket of peas', 'temperate cold', 'spring', 'summer', 5, 'greengrocer', 1),
 ('broad-bean', 'vegetable', 'broad beans', 'basket of broad beans', 'temperate cold', 'autumn', 'summer', 5, 'greengrocer', 2),
 ('runner-bean', 'vegetable', 'runner beans', 'basket of runner beans', 'temperate wet', 'spring', 'summer autumn', 5, 'greengrocer', 1),
 ('spinach', 'vegetable', 'spinach', 'basket of spinach', 'temperate cold wet', 'spring', 'spring summer', 5, 'greengrocer', 2),
 ('cauliflower', 'vegetable', 'cauliflowers', 'crate of cauliflowers', 'temperate', 'spring', 'autumn', 14, 'greengrocer', 2),
 ('tomato', 'vegetable', 'tomatoes', 'crate of tomatoes', 'hot dry temperate', 'spring', 'summer', 7, 'greengrocer', 1),
 ('pumpkin', 'vegetable', 'pumpkins', 'cart of pumpkins', 'temperate hot', 'spring', 'autumn', 120, 'greengrocer', 2),
 ('cucumber', 'vegetable', 'cucumbers', 'crate of cucumbers', 'hot temperate wet', 'spring', 'summer', 7, 'greengrocer', 2),
 ('okra', 'vegetable', 'okra', 'basket of okra', 'hot wet dry', 'spring', 'summer', 4, 'greengrocer', 2),
 ('chickpea', 'vegetable', 'chickpeas', 'sack of chickpeas', 'dry hot', 'winter', 'spring', 365, 'greengrocer', 2),
 -- Orchards.
 ('apple', 'orchard', 'apples', 'basket of apples', 'temperate cold', 'winter', 'autumn', 90, 'press', 1),
 ('pear', 'orchard', 'pears', 'basket of pears', 'temperate', 'winter', 'autumn', 30, 'press', 1),
 ('plum', 'orchard', 'plums', 'basket of plums', 'temperate', 'winter', 'summer', 5, 'greengrocer', 1),
 ('cherry', 'orchard', 'cherries', 'basket of cherries', 'temperate cold', 'winter', 'summer', 5, 'greengrocer', 2),
 ('apricot', 'orchard', 'apricots', 'basket of apricots', 'dry hot', 'winter', 'summer', 5, 'greengrocer', 2),
 ('peach', 'orchard', 'peaches', 'basket of peaches', 'hot temperate', 'winter', 'summer', 5, 'greengrocer', 2),
 ('orange', 'orchard', 'oranges', 'crate of oranges', 'hot', 'spring', 'winter', 30, 'greengrocer', 1),
 ('lemon', 'orchard', 'lemons', 'crate of lemons', 'hot dry', 'spring', 'winter spring', 30, 'greengrocer', 2),
 ('fig', 'orchard', 'figs', 'basket of figs', 'dry hot', 'winter', 'summer autumn', 3, 'greengrocer', 2),
 ('olive', 'orchard', 'olives', 'barrel of olives', 'dry hot', 'winter', 'autumn winter', 300, 'greengrocer', 2),
 ('date', 'orchard', 'dates', 'crate of dates', 'dry hot', 'spring', 'autumn', 180, 'greengrocer', 3),
 ('banana', 'orchard', 'bananas', 'stem of bananas', 'hot wet', 'spring', 'spring summer autumn winter', 7, 'greengrocer', 2),
 -- Vines.
 ('grape', 'vine', 'grapes', 'basket of grapes', 'temperate dry hot', 'winter', 'autumn', 7, 'press', 2),
 -- Soft fruit.
 ('strawberry', 'soft-fruit', 'strawberries', 'tray of strawberries', 'temperate cold', 'autumn', 'summer', 3, 'greengrocer', 1),
 ('raspberry', 'soft-fruit', 'raspberries', 'tray of raspberries', 'temperate cold', 'winter', 'summer', 3, 'greengrocer', 1),
 ('blackcurrant', 'soft-fruit', 'blackcurrants', 'tray of blackcurrants', 'temperate cold', 'winter', 'summer', 5, 'greengrocer', 2),
 ('gooseberry', 'soft-fruit', 'gooseberries', 'tray of gooseberries', 'temperate cold', 'winter', 'summer', 7, 'greengrocer', 2),
 ('blueberry', 'soft-fruit', 'blueberries', 'tray of blueberries', 'cold wet', 'winter', 'summer', 10, 'greengrocer', 2),
 -- Nuts.
 ('hazelnut', 'nut', 'hazelnuts', 'sack of hazelnuts', 'temperate cold', 'winter', 'autumn', 300, 'greengrocer', 2),
 ('walnut', 'nut', 'walnuts', 'sack of walnuts', 'temperate dry', 'winter', 'autumn', 300, 'greengrocer', 2),
 ('almond', 'nut', 'almonds', 'sack of almonds', 'dry hot', 'winter', 'summer', 300, 'greengrocer', 2);

-- Named varieties, well known and old enough for any era's town.
CREATE TABLE crop_variety (
    crop TEXT NOT NULL REFERENCES crop(id),
    name TEXT NOT NULL,
    PRIMARY KEY (crop, name)
) WITHOUT ROWID;
INSERT INTO crop_variety(crop, name) VALUES
 ('apple', 'Bramley'), ('apple', 'Cox''s Orange Pippin'), ('apple', 'russet'), ('apple', 'Worcester Pearmain'), ('apple', 'Granny Smith'),
 ('pear', 'Conference'), ('pear', 'Williams'), ('pear', 'Comice'),
 ('plum', 'Victoria'), ('plum', 'damson'), ('plum', 'greengage'),
 ('cherry', 'Morello'), ('cherry', 'Stella'),
 ('potato', 'King Edward'), ('potato', 'Maris Piper'), ('potato', 'Pink Fir Apple'),
 ('wheat', 'spelt'), ('wheat', 'emmer'),
 ('tomato', 'Moneymaker'), ('tomato', 'Alicante'),
 ('grape', 'Muscat'), ('grape', 'Riesling'), ('grape', 'Pinot Noir'),
 ('strawberry', 'Royal Sovereign'),
 ('orange', 'Seville'), ('orange', 'Valencia'),
 ('olive', 'Kalamata'),
 ('carrot', 'Chantenay'), ('carrot', 'Nantes'),
 ('onion', 'Ailsa Craig'),
 ('runner-bean', 'Scarlet Emperor'),
 ('pea', 'Kelvedon Wonder');
