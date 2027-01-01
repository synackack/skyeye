package composer

import (
	"fmt"

	"github.com/dharmab/skyeye/pkg/brevity"
)

// ComposePigeonsResponse constructs natural language brevity for responding to a PIGEONS or DIVERT request.
func (c *Composer) ComposePigeonsResponse(response brevity.PigeonsResponse) NaturalLanguageResponse {
	reply := NaturalLanguageResponse{}
	reply.WriteBoth(c.composeCallsigns(response.Callsign) + ", ")
	divert := "divert"
	noDivert := "unable, no divert field."
	if response.LostHomePlate != "" {
		reply.WriteBoth("negative " + response.LostHomePlate + ". ")
		divert = "Divert"
		noDivert = "No divert field."
	}

	switch response.Status {
	case brevity.PigeonsHome:
		reply.WriteBoth("pigeons " + response.Name + " ")
		reply.WriteResponse(composeBearingAndRange(response.Vector))
	case brevity.PigeonsDivert:
		reply.WriteBoth(divert + " " + response.Name + ", ")
		reply.WriteResponse(composeBearingAndRange(response.Vector))
		if response.IsShortRunway {
			reply.WriteBoth(" Caution, short runway.")
		}
	case brevity.PigeonsNoDivert:
		reply.WriteBoth(noDivert)
	case brevity.PigeonsNoHomePlate:
		reply.WriteBoth("unable, no home plate.")
	case brevity.PigeonsUnknownDestination:
		reply.WriteBoth("unable, say again destination.")
	case brevity.PigeonsNegativeContact:
		reply.WriteBoth("negative contact.")
	case brevity.PigeonsUnavailable:
		reply.WriteBoth("unable.")
	}
	return reply
}

func composeBearingAndRange(vector *brevity.Vector) NaturalLanguageResponse {
	distance := int(vector.Range().NauticalMiles())
	return NaturalLanguageResponse{
		Subtitle: fmt.Sprintf("%s/%d.", vector.Bearing(), distance),
		Speech:   fmt.Sprintf("%s, %d.", pronounceBearing(vector.Bearing()), distance),
	}
}
