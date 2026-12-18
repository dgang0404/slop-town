// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "strings"

var workplaceGoodsPhraseIDs = []string{"talk-goods", "reply-goods-plain", "chronicle-work-completed"}

// Use the task itself when there is no product, including host-supplied work.
func (b *Town) goods() string {
	if b.WorkplaceGoods != "" {
		return b.WorkplaceGoods
	}
	return strings.TrimPrefix(b.making().Thing, "the ")
}
