-- SPDX-License-Identifier: CC0-1.0
-- Savings at the bank (internal/simulation/bank.go).
INSERT INTO pattern(id, body) VALUES
 ('bank-saved','The teller counts out {amount} and writes it in your book. You''ve {saved} saved.'),
 ('bank-taken','The teller counts {amount} into your hand. You''ve {saved} left saved.'),
 ('fail-bank','You can do that at the bank, while it''s open.'),
 ('fail-bank-how','Say how much: bank save 10, or bank take out 10.'),
 ('fail-bank-too-much','You have only {amount} on you.'),
 ('fail-bank-nothing-saved','You have nothing saved here.'),
 ('money-saved','You''ve {amount} saved at the bank.'),
 ('bank-command-note','put money in at the bank, or take it out; there''s no interest, and it''s safe there');
INSERT INTO command_hint(prefix,hint) SELECT 'bank',body FROM pattern WHERE id='bank-command-note';
