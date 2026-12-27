-- Talk about crime (internal/simulation/crime_talk.go), used only with the
-- brawler's pack. Each word follows “I saw Ana Lopez …”. The slang is tagged
-- by era or setting, for those who'd use it (slang.go). Ordinary words only.
INSERT INTO pattern VALUES
 ('observed-robbery','{who} {verb:rob_pockets} {whose} pockets'),
 ('observed-pick','{who} {verb:pick_pocket} {whose} pocket'),
 ('observed-break-in','{who} {verb:force_door} {whose}'),
 ('observed-demand','{who} {verb:demand_money} {whom} for money'),
 ('observed-smash','{who} {verb:smash_shop} the shop with {whom} at the counter');
INSERT INTO slot_word(role,list,word) VALUES
 ('verb','rob_pockets','go through'),
 ('verb','rob_pockets','empty'),
 ('verb','rob_pockets','turn out'),
 ('verb','pick_pocket','pick'),
 ('verb','pick_pocket','slip a hand into'),
 ('verb','pick_pocket','help themselves from'),
 ('verb','force_door','break into'),
 ('verb','force_door','force the door at'),
 ('verb','force_door','get in by force at'),
 ('verb','demand_money','lean on'),
 ('verb','demand_money','press'),
 ('verb','demand_money','threaten'),
 ('verb','smash_shop','smash up'),
 ('verb','smash_shop','break things in'),
 ('verb','smash_shop','wreck');
INSERT INTO slot_word(role,list,word,tags) VALUES
 ('verb','rob_pockets','clean out','{"register":"slang","setting":"twenties"}'),
 ('verb','rob_pockets','frisk','{"register":"slang","setting":"fifties"}'),
 ('verb','rob_pockets','strip out','{"register":"slang","era":"present"}'),
 ('verb','rob_pockets','drain','{"register":"slang","era":"future"}'),
 ('verb','pick_pocket','dip','{"register":"slang","setting":"twenties"}'),
 ('verb','pick_pocket','dip into','{"register":"slang","setting":"fifties"}'),
 ('verb','pick_pocket','go dipping in','{"register":"slang","era":"present"}'),
 ('verb','pick_pocket','skim','{"register":"slang","era":"future"}'),
 ('verb','force_door','crack','{"register":"slang","setting":"twenties"}'),
 ('verb','force_door','bust into','{"register":"slang","setting":"fifties"}'),
 ('verb','force_door','do over','{"register":"slang","era":"present"}'),
 ('verb','force_door','pop the lock at','{"register":"slang","era":"future"}'),
 ('verb','demand_money','put the squeeze on','{"register":"slang","setting":"twenties"}'),
 ('verb','demand_money','put the bite on','{"register":"slang","setting":"fifties"}'),
 ('verb','demand_money','shake down','{"register":"slang","era":"present"}'),
 ('verb','demand_money','wring','{"register":"slang","era":"future"}'),
 ('verb','smash_shop','bust up','{"register":"slang","setting":"twenties"}'),
 ('verb','smash_shop','rough up','{"register":"slang","setting":"fifties"}'),
 ('verb','smash_shop','trash','{"register":"slang","era":"present"}'),
 ('verb','smash_shop','scrap','{"register":"slang","era":"future"}');
