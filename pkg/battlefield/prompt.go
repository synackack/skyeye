package battlefield

import (
	"fmt"
	"strings"
)

// promptMarker is a phrase of the prompt that no pilot says. See [Parser.Parse].
const promptMarker = "pilot callsign"

// Prompt constructs a prompt for speech recognition models, so that they expect the words pilots use with this controller.
func Prompt(callsign string, sectors []string) string {
	s := fmt.Sprintf("%s, %s, DIGITS, one of 'REQUEST TASKING' 'SAY TASKING' 'CANCEL TASKING' 'SAY NEAREST TARGET' 'REQUEST JAMMING SUPPORT' 'REQUEST SMOKE' 'RADIO CHECK' 'SAY AGAIN', ARGUMENTS such as STRIKE, SEAD, CLOSE AIR SUPPORT, CONVOY, AIR PATROL, SUPPLIES, RESCUE.", callsign, strings.ToUpper(promptMarker))
	if len(sectors) > 0 {
		s += " Sectors: " + strings.Join(sectors, ", ") + "."
	}
	return s
}
