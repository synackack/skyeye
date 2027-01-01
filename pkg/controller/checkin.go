package controller

import (
	"context"

	"github.com/dharmab/skyeye/pkg/brevity"
	"github.com/rs/zerolog/log"
)

// HandleCheckIn handles a CHECK IN. If check in is enabled, the player will receive threat calls within the requested
// range. Otherwise, the CHECK IN is ambiguous, and the player is asked to clarify their call.
func (c *Controller) HandleCheckIn(ctx context.Context, request *brevity.CheckInRequest) {
	log.Debug().Str("callsign", request.Callsign).Type("type", request).Msg("handling request")
	foundCallsign, trackfile, ok := c.findCallsign(ctx, request.Callsign)
	if !ok {
		c.calls <- NewCall(ctx, brevity.NegativeRadarContactResponse{Callsign: request.Callsign})
		return
	}
	if !c.IsCheckInEnabled() {
		c.calls <- NewCall(ctx, brevity.CheckInResponse{Callsign: foundCallsign})
		return
	}
	threatRange := request.Range
	if threatRange == 0 {
		threatRange = c.defaultCheckInRange
	}
	threatRange = min(max(threatRange, minCheckInRange), maxCheckInRange)
	c.checkIns.add(trackfile.Contact.ID, threatRange)
	c.calls <- NewCall(ctx, brevity.ThreatCheckInResponse{
		Callsign: foundCallsign,
		Location: trackfile.Bullseye(c.scope.Bullseye(trackfile.Contact.Coalition)),
		Range:    threatRange,
	})
}

// IsCheckInEnabled returns true if CHECK IN starts automatic calls for the player.
func (c *Controller) IsCheckInEnabled() bool {
	return c.checkIns != nil
}

// HandleCheckOut handles a CHECK OUT by ending the player's automatic calls.
func (c *Controller) HandleCheckOut(ctx context.Context, request *brevity.CheckOutRequest) {
	log.Debug().Str("callsign", request.Callsign).Type("type", request).Msg("handling request")
	foundCallsign, trackfile, ok := c.findCallsign(ctx, request.Callsign)
	if !ok {
		c.calls <- NewCall(ctx, brevity.NegativeRadarContactResponse{Callsign: request.Callsign})
		return
	}
	if c.checkIns != nil {
		c.checkIns.remove(trackfile.Contact.ID)
	}
	c.calls <- NewCall(ctx, brevity.CheckOutResponse{Callsign: foundCallsign})
}
