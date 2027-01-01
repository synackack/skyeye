package battlefield

import (
	"fmt"
	"strings"
)

// promptMarker is a phrase of the prompt that no pilot says. See [Parser.Parse].
const promptMarker = "pilot callsign"

// facPromptMarker is the same for [FACPrompt].
const facPromptMarker = "attack calls"

// FACPrompt constructs a prompt for speech recognition models, for calls to forward air controllers.
func FACPrompt(names []string) string {
	return fmt.Sprintf("%s. %s such as 'CHECKING IN' 'READY FOR NINE-LINE' 'GOOD COPY' 'IP INBOUND' 'IN FROM THE NORTH' 'OFF' 'TALLY' 'NO JOY' 'REQUEST SMOKE' 'LASER ON' 'CEASE LASER' 'LASER CODE 1688' 'SAY AGAIN NINE-LINE' 'SAY AGAIN SALTA' 'ABORT' 'CHECKING OUT' 'RADIO CHECK'.", strings.Join(names, ", "), strings.ToUpper(facPromptMarker))
}

// Prompt constructs a prompt for speech recognition models, so that they expect the words pilots use with this controller.
func Prompt(callsign string, sectors []string) string {
	s := fmt.Sprintf("%s, %s, DIGITS, one of 'REQUEST TASKING' 'SAY TASKING' 'CANCEL TASKING' 'SAY NEAREST TARGET' 'REQUEST JAMMING SUPPORT' 'REQUEST SMOKE' 'REQUEST NINE-LINE' 'CHECKING IN FOR TIC' 'RADIO CHECK' 'SAY AGAIN', ARGUMENTS such as STRIKE, SEAD, CLOSE AIR SUPPORT, CONVOY, AIR PATROL, SUPPLIES, RESCUE.", callsign, strings.ToUpper(promptMarker))
	if len(sectors) > 0 {
		s += " Sectors: " + strings.Join(sectors, ", ") + "."
	}
	return s
}
