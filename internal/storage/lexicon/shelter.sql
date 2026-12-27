-- SPDX-License-Identifier: CC0-1.0
-- The council's shelter (docs/plans/council-and-care.md), in our own words.
INSERT INTO pattern VALUES
 ('shelter-names','twenties=night shelter/hostel|fifties=night shelter/hostel|colony=bunkroom/open bunkhouse|garden-town=guest house/open house|after-the-floods=dry house/dry house|*=night shelter/shelter'),
 ('shelter-role','warden'),('shelter-desk','front desk'),
 ('shelter-work','the beds'),
 ('shelter-rough','You make up the beds, but come out a blanket short.'),
 ('shelter-good','You make up the beds with clean sheets, corners tucked.'),
 ('shelter-look','A bed here is free to anyone, and so is a hot meal at midday and in the evening. Nobody asks why you''ve come.'),
 ('shelter-mat','Every bed is taken, so a mat is unrolled for you by the wall.'),
 ('fail-sleep-or-shelter','You can sleep in your own bed at home, or in a free one at the {place}.');
