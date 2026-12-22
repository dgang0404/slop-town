// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"testing"

	"github.com/dgang0404/slop-town/internal/storage/lexicon"
)

// A town without packs draws its townsfolk's names from the word store and
// keeps them; a pack's names add to the word store's.
func TestTownsfolkNamesComeFromTheWordStore(t *testing.T) {
	t.Parallel()
	given, family := NamesFromWords(lexicon.Pattern)
	if len(given) <= len(givenNames) || len(family) <= len(familyNames) || len(given) > maxListEntries || len(family) > maxListEntries {
		t.Fatal("word store names", len(given), len(family))
	}
	b := townWith(t, 42, TownVillage, 0, -1, nil).town
	if b.Names == nil || len(b.givenNameList()) != len(given) || len(b.familyNameList()) != len(family) {
		t.Fatal("the town didn't keep the word store's names")
	}
	pack := Pack{Ref: PackRef{"more-names", 1}, GivenNames: &ListEdit[NameEntry]{Mode: ListAdd, Entries: []NameEntry{{ID: "wendell", Name: "Wendell"}}}}
	content, err := ComposeContentWithNames([]Pack{pack}, given, family)
	if err != nil || len(content.GivenNames) != len(given)+1 || !slices.ContainsFunc(content.GivenNames, func(n NameEntry) bool { return n.ID == "wendell" }) {
		t.Fatal("a pack's names on top of the word store's", err)
	}
	if g, f := NamesFromWords(nil); g != nil || f != nil {
		t.Fatal("names without a word store")
	}
}
