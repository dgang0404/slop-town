// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

const spatialWordingVersion = 167

var spatialPhraseIDs = []string{
	"spatial-knock-on", "spatial-knock-unanswered", "spatial-hide-behind",
	"spatial-emerge-beside", "spatial-listen", "spatial-move", "spatial-set-state",
	"spatial-pause-walk", "spatial-lose-destination", "spatial-destination-moved",
}

func (b *Town) knockOnMessage(name string) string {
	return b.fillPhrase("spatial-knock-on", "You knock on the "+name+".", map[string]string{"name": name})
}

func (b *Town) knockUnansweredLine() string {
	return b.phrase("spatial-knock-unanswered", "Nobody answers.")
}

func (b *Town) hideBehindMessage(name string) string {
	return b.fillPhrase("spatial-hide-behind", "You crouch behind the "+name+".", map[string]string{"name": name})
}

func (b *Town) emergeBesideMessage(name string) string {
	return b.fillPhrase("spatial-emerge-beside", "You stand up beside the "+name+".", map[string]string{"name": name})
}

func (b *Town) listenMomentMessage() string {
	return b.phrase("spatial-listen", "You listen for a moment.")
}

func (b *Town) stepMoveMessage(dir Direction) string {
	d := string(dir)
	return b.fillPhrase("spatial-move", "You move "+d+".", map[string]string{"direction": d})
}

func (b *Town) setEntityOpenMessage(verb, name string) string {
	return b.fillPhrase("spatial-set-state", "You "+verb+" the "+name+".", map[string]string{"verb": verb, "name": name})
}

func (b *Town) walkPausedMessage() string {
	return b.phrase("spatial-pause-walk", "You pause your walk.")
}

func (b *Town) walkLostDestinationMessage() string {
	return b.phrase("spatial-lose-destination", "You lose sight of your destination.")
}

func (b *Town) walkDestinationMovedMessage() string {
	return b.phrase("spatial-destination-moved", "Your destination moved. You pause.")
}