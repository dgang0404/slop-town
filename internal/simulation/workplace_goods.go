// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

// From workplaceGoodsVersion talk of the day's batch names what the
// workplace actually bakes. Every starting workplace bakes at its bench, and
// a confectionery's chef was asked “How's the bread today?” (found reading
// the seed-28 printout). The catalog says what each kind turns out; a
// confectionery bakes cake. Towns that bake bread read as before.
const workplaceGoodsVersion = 231

var workplaceGoodsPhraseIDs = []string{"talk-goods", "reply-goods-plain", "chronicle-goods-baked"}

// goods is what the workplace bakes when it isn't bread, or "".
func (b *Town) goods() string {
	if b.ContentVersion < workplaceGoodsVersion || b.WorkplaceGoods == "bread" {
		return ""
	}
	return b.WorkplaceGoods
}
