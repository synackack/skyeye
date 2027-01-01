package recognizer

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/dharmab/skyeye/pkg/callsigns"
)

// prompt constructs a prompt for OpenAI's audio transcription models. See https://platform.openai.com/docs/guides/speech-to-text#prompting
func prompt(callsign string, locations []string) string {
	s := fmt.Sprintf("Either ANYFACE or %s, PILOT CALLSIGN, DIGITS, one of 'RADIO' 'ALPHA' 'BOGEY' 'PICTURE' 'DECLARE' 'SNAPLOCK' 'SPIKED' 'CHECK IN' 'CHECK OUT' 'PIGEONS' 'DIVERT', ARGUMENTS such as BULLSEYE, BRAA, numbers or digits.", callsign)
	if len(locations) > 0 {
		s += " Locations: " + strings.Join(locations, ", ") + "."
	}
	return s
}

// maxSpeakerLength is the longest callsign that goes into a prompt. Players can choose any name.
const maxSpeakerLength = 32

// speakerPrompt tells the model the callsign of the player who is talking. With an accent, callsigns are often misheard
// without it. It is the last part of the prompt, because models drop the start of a prompt that is too long.
func speakerPrompt(name string) string {
	callsign, ok := callsigns.ParsePilotCallsign(name)
	if !ok || len(callsign) > maxSpeakerLength {
		return ""
	}
	first, size := utf8.DecodeRuneInString(callsign)
	return fmt.Sprintf(" Pilot: %c%s.", unicode.ToUpper(first), callsign[size:])
}
