package parser

import (
	"slices"
	"strings"

	"github.com/dharmab/skyeye/pkg/brevity"
)

// pigeonsFillers are words which do not name a destination.
var pigeonsFillers = []string{"to", "for", "the", "my", "home", "plate", "base", "please", "over", "thanks"}

// parsePigeons parses a PIGEONS request. The destination is not checked here, because ships and airfields depend on the mission.
func parsePigeons(callsign string, args []string) *brevity.PigeonsRequest {
	destination := make([]string, 0, len(args))
	for _, word := range args {
		if !slices.Contains(pigeonsFillers, word) {
			destination = append(destination, word)
		}
	}
	return &brevity.PigeonsRequest{Callsign: callsign, Destination: strings.Join(destination, " ")}
}
