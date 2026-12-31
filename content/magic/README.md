# magic

The magical mod: a village where magic is part of everyday life ([mods plan](../../docs/plans/mods.md#a-magical-mod)). It began as hedge magic, a pack of words and lists, and is now the one magic mod (owner, 24 December 2026). On its own it changes the town’s words and lists. With the Brawler pack it also enables combat magic for players and townsfolk. See [the Brawler guide](../../adult/brawler/README.md).

## Playing it

```
go run ./cmd/sloptown town -second-table -town village -mod magic -play
```

It stacks with the murder mystery:

```
go run ./cmd/sloptown town -second-table -town village -mod magic -mod murder-mystery -play
```

## What's in the pack

`lists.json` changes these lists ([content packs](../../docs/content-packs.md#lists)):

- **`basement_reasons`**, `replace`: on super hard, the player lodges in a basement for a magical reason, a house turned into a teapot or a shadow lost at cards, as the mods plan asks.
- **`street_names`**, `replace`: Wychwood Lane, Moonwell Row or Hollyhock Hollow.
- **`setting`**, `replace`: the town opens as folk fantasy in the present day, “a village where hedge witches sell charms, and nobody thinks it strange”, on a street that grew up around a wishing well or a moonlit herb market.
- **`given_names`, `family_names`**, `add`: names such as Rowan, Juniper, Ember, Thornbury and Silverleaf join the base lists, so a town mixes the two.
- **`businesses`**, `add`: an apothecary and a charm shop, each with someone working there.
- **`keepsakes`**, `add`: a scrying glass and a talking locket, which show their owner their own hidden numbers.
- **`goals`**, `add`: “learning the old charms”. Nothing makes it come true yet, so it is a hope people tell and the narrator weighs.
- **`epigraphs`**, `add`: lines from The Tempest and A Midsummer Night's Dream, kept for a possible Shakespearean voice later; the game shows no quotes (owner, 21 December 2026).
- **`voice`**: everyday small talk reads folksy: “Well met again!”, “Not a whisper, I'm afraid.”, “Bless you, no. Not today.”, and someone beams or pats your arm. With the murder mystery too, the mystery's voice wins where both voice the same line.
- **`plays`**, `add`: A Midsummer Night's Dream as a story shape, “Into the wood”, “Strangers met”, “A favour done” and “All mended”. A day of meeting people and doing someone a favour is told after it.

## Not yet

Magic that does something (a charm that works, a potion that changes a level, as the grown-up mod plans for drink) needs rules in the simulation, and would get its own plan first. Shops hold nothing yet, the charm shop included.
