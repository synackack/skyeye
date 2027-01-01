package controller

import (
	"context"
	"time"

	"github.com/dharmab/skyeye/pkg/brevity"
	"github.com/dharmab/skyeye/pkg/encyclopedia"
	"github.com/dharmab/skyeye/pkg/missionstate"
	"github.com/dharmab/skyeye/pkg/spatial"
	"github.com/dharmab/skyeye/pkg/trackfiles"
	"github.com/rs/zerolog/log"
)

// destinationMother is the brevity word for the ship that the player took off from.
const destinationMother = "mother"

// SetMissionStateFile sets the path of the file that the mission script writes. PIGEONS and DIVERT are unavailable without
// it. It should be called before Run.
func (c *Controller) SetMissionStateFile(path string) {
	c.missionStateFile = path
}

// loadMissionState reads the mission state file. It tries more than once, because the mission script could be replacing the file.
func (c *Controller) loadMissionState() (*missionstate.State, bool) {
	if c.missionStateFile == "" {
		return nil, false
	}
	const attempts = 3
	var err error
	for range attempts {
		var state *missionstate.State
		state, err = missionstate.Load(c.missionStateFile)
		if err == nil {
			return state, true
		}
		time.Sleep(50 * time.Millisecond)
	}
	log.Warn().Err(err).Msg("mission state is unavailable")
	return nil, false
}

// HandlePigeons handles a PIGEONS request by reporting the bearing and range to the place where the player took off, or to a
// ship or airfield that the player named.
func (c *Controller) HandlePigeons(ctx context.Context, request *brevity.PigeonsRequest) {
	log.Debug().Str("callsign", request.Callsign).Type("type", request).Msg("handling request")
	response, trackfile, state := c.preparePigeons(ctx, request.Callsign)
	if state != nil {
		c.answerPigeons(&response, trackfile, state, request.Destination)
	}
	c.calls <- NewCall(ctx, response)
}

// HandleDivert handles a DIVERT request by reporting the bearing and range to the nearest friendly place where the
// player's aircraft can land.
func (c *Controller) HandleDivert(ctx context.Context, request *brevity.DivertRequest) {
	log.Debug().Str("callsign", request.Callsign).Type("type", request).Msg("handling request")
	response, trackfile, state := c.preparePigeons(ctx, request.Callsign)
	if state != nil {
		c.answerDivert(&response, trackfile, state)
	}
	c.calls <- NewCall(ctx, response)
}

// preparePigeons finds the player and the mission state. The state is nil if the response is already complete.
func (c *Controller) preparePigeons(ctx context.Context, callsign string) (brevity.PigeonsResponse, *trackfiles.Trackfile, *missionstate.State) {
	foundCallsign, trackfile, ok := c.findCallsign(ctx, callsign)
	if !ok {
		return brevity.PigeonsResponse{Callsign: callsign, Status: brevity.PigeonsNegativeContact}, nil, nil
	}
	response := brevity.PigeonsResponse{Callsign: foundCallsign, Status: brevity.PigeonsUnavailable}
	state, ok := c.loadMissionState()
	if !ok {
		return response, nil, nil
	}
	return response, trackfile, state
}

func (c *Controller) answerPigeons(response *brevity.PigeonsResponse, trackfile *trackfiles.Trackfile, state *missionstate.State, destination string) {
	if destination != "" && destination != destinationMother {
		place, ok := state.Find(destination, c.coalition)
		if !ok {
			response.Status = brevity.PigeonsUnknownDestination
			return
		}
		c.setPigeons(response, trackfile, place, brevity.PigeonsHome)
		return
	}

	home, ok := state.Home(trackfile.Contact.Name)
	if !ok || destination == destinationMother && home.Kind != missionstate.Ship {
		response.Status = brevity.PigeonsNoHomePlate
		return
	}
	if home.Lost {
		response.LostHomePlate = home.SpokenName()
		c.answerDivert(response, trackfile, state)
		return
	}
	c.setPigeons(response, trackfile, home, brevity.PigeonsHome)
}

func (c *Controller) answerDivert(response *brevity.PigeonsResponse, trackfile *trackfiles.Trackfile, state *missionstate.State) {
	landing := encyclopedia.GetLanding(trackfile.Contact.ACMIName)
	place, isShort, ok := state.Divert(trackfile.LastKnown().Point, c.coalition, landing)
	if !ok {
		response.Status = brevity.PigeonsNoDivert
		return
	}
	log.Info().Str("aircraft", trackfile.Contact.ACMIName).Str("field", place.Name).Bool("short", isShort).Msg("selected divert field")
	response.IsShortRunway = isShort
	c.setPigeons(response, trackfile, place, brevity.PigeonsDivert)
}

func (c *Controller) setPigeons(response *brevity.PigeonsResponse, trackfile *trackfiles.Trackfile, place missionstate.Place, status brevity.PigeonsStatus) {
	origin := trackfile.LastKnown().Point
	bearing := spatial.TrueBearing(origin, place.Point()).Magnetic(c.scope.Declination(origin))
	response.Status = status
	response.Name = place.SpokenName()
	response.Vector = brevity.NewVector(bearing, spatial.Distance(origin, place.Point()))
}
