// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

var spatialPhraseIDs = []string{
	"spatial-knock-on", "spatial-knock-unanswered", "spatial-hide-behind",
	"spatial-emerge-beside", "spatial-listen", "spatial-move", "spatial-stairs-up", "spatial-stairs-down", "spatial-climb-steps", "spatial-climb-lane", "spatial-descend-steps", "spatial-descend-lane", "spatial-set-state",
	"spatial-pause-walk", "spatial-lose-destination", "spatial-destination-moved",
	"spatial-take-item", "spatial-take-discreet", "spatial-put-item", "spatial-drop-item", "spatial-drop-quiet",
	"spatial-walk-toward", "spatial-go-into", "spatial-head-outside", "spatial-step-onto-street",
	"spatial-head-home-walking", "spatial-head-to-bed", "spatial-travel-making-way",
	"spatial-arrive-outside-home", "spatial-arrive-basement-stairs", "spatial-arrive-outside-workplace",
	"spatial-arrive-outside-place", "spatial-wait",
	"spatial-home-enter-house", "spatial-home-enter-apartment", "spatial-home-enter-van",
	"spatial-home-exit-van", "spatial-home-enter-basement", "spatial-home-exit-workplace-stairs",
	"spatial-home-enter-hosted-basement", "spatial-home-exit-up-street", "spatial-home-exit-street",
	"spatial-read-failed", "spatial-read-pages", "spatial-post-letter", "spatial-read-letter",
	"spatial-call-no-answer", "spatial-call-answered", "spatial-harvest-mint",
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
	switch dir {
	case Up:
		return b.phrase("spatial-stairs-up", "You climb the stairs.")
	case Down:
		return b.phrase("spatial-stairs-down", "You go down the stairs.")
	}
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

func (b *Town) takeItemMessage(name string, discreet bool) string {
	if discreet {
		return b.fillPhrase("spatial-take-discreet", "You discreetly take the "+name+".", map[string]string{"name": name})
	}
	return b.fillPhrase("spatial-take-item", "You take the "+name+".", map[string]string{"name": name})
}

func (b *Town) putItemMessage(item, container string) string {
	return b.fillPhrase("spatial-put-item", "You put the "+item+" in the "+container+".", map[string]string{"item": item, "container": container})
}

func (b *Town) dropItemMessage(name string, quiet bool) string {
	if quiet {
		return b.fillPhrase("spatial-drop-quiet", "You set the "+name+" down without a sound.", map[string]string{"name": name})
	}
	return b.fillPhrase("spatial-drop-item", "You drop the "+name+".", map[string]string{"name": name})
}

func (b *Town) walkTowardMessage(place string) string {
	return b.fillPhrase("spatial-walk-toward", "You walk toward "+place+".", map[string]string{"place": place})
}

func (b *Town) goIntoPlaceMessage(place string) string {
	return b.fillPhrase("spatial-go-into", "You go into "+place+".", map[string]string{"place": place})
}

func (b *Town) headOutsideMessage() string {
	return b.phrase("spatial-head-outside", "You head outside.")
}

func (b *Town) stepOntoStreetMessage() string {
	return b.phrase("spatial-step-onto-street", "You step out onto the street.")
}

func (b *Town) headHomeWalkingMessage() string {
	return b.phrase("spatial-head-home-walking", "You head home.")
}

func (b *Town) headToBedMessage() string {
	return b.phrase("spatial-head-to-bed", "You head to bed.")
}

func (b *Town) travelMakingWayMessage() string {
	return b.phrase("spatial-travel-making-way", "You make your way there.")
}

func (b *Town) arriveOutsideHomeMessage(kind string) string {
	return b.fillPhrase("spatial-arrive-outside-home", "You arrive outside your "+kind+".", map[string]string{"kind": kind})
}

func (b *Town) arriveBasementStairsMessage() string {
	return b.phrase("spatial-arrive-basement-stairs", "You arrive at the stairs down to the basement.")
}

func (b *Town) arriveOutsideWorkplaceMessage() string {
	// Whatever the workplace is: a confectionery, a cookhouse.
	return b.arriveOutsidePlaceMessage(b.placeName(b.InteriorID))
}

// arriveOutsidePlaceMessage is fast travel arriving at a place's door: "the
// post office".
func (b *Town) arriveOutsidePlaceMessage(place string) string {
	return b.fillPhrase("spatial-arrive-outside-place", "You arrive outside {place}.", map[string]string{"place": place})
}

func (b *Town) waitMessage() string {
	return b.phrase("spatial-wait", "You wait.")
}

func (b *Town) homeEnterMessage(home *Home) string {
	return b.homeEnterLine(home)
}

func (b *Town) homeExitMessage(home *Home) string {
	return b.homeExitLine(home)
}

func (b *Town) homeExitStreetMessage() string {
	return b.phrase("spatial-home-exit-street", goOutMessage)
}

func homeEnterPhraseID(b *Town, home *Home, style homeStyle) string {
	switch home.Kind {
	case houseHome, builtHome, builtTallHome:
		return "spatial-home-enter-house"
	case apartmentHome, flatHome:
		return "spatial-home-enter-apartment"
	case vanHome:
		return "spatial-home-enter-van"
	case basementHome:
		if style.underWorkplace {
			return "spatial-home-enter-basement"
		}
		if b.hostedIn(home) {
			return "spatial-home-enter-hosted-basement" // Whoever's it is (step 3, part 3).
		}
		return "spatial-home-enter-basement"
	}
	return ""
}

func homeExitPhraseID(b *Town, home *Home, style homeStyle) string {
	switch home.Kind {
	case houseHome, apartmentHome, flatHome:
		return "spatial-home-exit-street"
	case vanHome:
		return "spatial-home-exit-van"
	case basementHome:
		if style.underWorkplace {
			return "spatial-home-exit-workplace-stairs"
		}
		if b.hostedIn(home) || style.place == InHostedBasement {
			return "spatial-home-exit-up-street"
		}
		return "spatial-home-exit-workplace-stairs"
	}
	return ""
}

func (b *Town) readFailedMessage(name string) string {
	return b.fillPhrase("spatial-read-failed", "You try to read the "+name+", but the words won't come together.", map[string]string{"name": name})
}

func (b *Town) readPagesMessage(name string) string {
	return b.fillPhrase("spatial-read-pages", "You read a few pages of the "+name+".", map[string]string{"name": name})
}

func (b *Town) postLetterMessage(name, address string) string {
	fallback := "You post a letter to the " + name + " at " + address + "."
	return b.fillPhrase("spatial-post-letter", fallback, map[string]string{"name": name, "address": address})
}

func (b *Town) readLetterMessage(name, body string) string {
	fallback := "You read a letter from the " + name + ". “" + body + "”"
	return b.fillPhrase("spatial-read-letter", fallback, map[string]string{"name": name, "body": body})
}

func (b *Town) callNoAnswerMessage(name string) string {
	fallback := "You get no answer on the " + name + "’s line."
	return b.fillPhrase("spatial-call-no-answer", fallback, map[string]string{"name": name})
}

func (b *Town) callAnsweredMessage(name, question, reply string) string {
	fallback := "The " + name + " answers your call. You ask, “" + question + "” The " + name + " replies, “" + reply + "”"
	return b.fillPhrase("spatial-call-answered", fallback, map[string]string{"name": name, "question": question, "reply": reply})
}

func (b *Town) harvestMintSprigMessage(name string) string {
	return b.fillPhrase("spatial-harvest-mint", "You harvest a mint sprig from the "+name+".", map[string]string{"name": name})
}
