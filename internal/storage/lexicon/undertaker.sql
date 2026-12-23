-- SPDX-License-Identifier: CC0-1.0
-- Original words for the undertaker and visitors.
INSERT INTO pattern VALUES
 ('undertaker-names','twenties=undertaker''s/funeral parlour|colony=memorial room/remembrance hall|garden-town=memorial cottage/house of remembrance|after-the-floods=memorial room/funeral parlour|*=undertaker''s/funeral home'),
 ('undertaker-role','undertaker'),('undertaker-bench','joinery bench'),
 ('undertaker-thing','the coffin lid'),
 ('undertaker-rough','You plane the lid, but one corner still {~u_catches}.'),
 ('undertaker-good','The last shaving curls away and the lid fits {~u_snug}.'),
 ('undertaker-wait','There is nothing to arrange here {~wa_now}.'),
 ('undertaker-pending','The family have yet to {~ut_set} for the funeral.'),
 ('undertaker-today','today'),
 ('undertaker-prepare','You take the particulars from the ward and get the coffin {~ut_ready}.'),
 ('undertaker-certify','You certify the death and {~ut_word} to the undertaker.'),
 ('undertaker-sign','You leave your name on a card for {~ut_family}.'),
 ('undertaker-quiet','The ward has sent word. The funeral arrangements {~ut_need}.'),
 ('undertaker-notice','The mourners are {~u_gathering} now.'),
 ('undertaker-led','You say {~u_words} and let the silence settle.');
INSERT INTO command_hint(prefix,hint) VALUES
 ('funeral','Check the arrangements or leave a card. Staff can see to the funeral on duty.');
