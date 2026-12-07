// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

const epigraphWordingVersion = 158

var epigraphPhraseIDs []string

func init() {
	for _, e := range epigraphs {
		epigraphPhraseIDs = append(epigraphPhraseIDs, "epigraph-"+e.ID+"-text", "epigraph-"+e.ID+"-source")
	}
}

func (b *Town) catalogEpigraph(e Epigraph) Epigraph {
	if b.ContentVersion < epigraphWordingVersion || b.Phrases == nil {
		return e
	}
	e.Text = b.phrase("epigraph-"+e.ID+"-text", e.Text)
	e.Source = b.phrase("epigraph-"+e.ID+"-source", e.Source)
	return e
}
