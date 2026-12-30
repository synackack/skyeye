package controller

import (
	"testing"
	"time"

	"github.com/dharmab/skyeye/pkg/bearings"
	"github.com/dharmab/skyeye/pkg/brevity"
	"github.com/dharmab/skyeye/pkg/coalitions"
	"github.com/dharmab/skyeye/pkg/spatial"
	"github.com/martinlindhe/unit"
	"github.com/paulmach/orb"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var playerPoint = orb.Point{30.1, 40.1}

// northOf returns the point at the given range north of the given point.
func northOf(point orb.Point, nm float64) orb.Point {
	return spatial.PointAtBearingAndDistance(point, bearings.NewTrueBearing(0), unit.Length(nm)*unit.NauticalMile)
}

func newCheckInHarness(t *testing.T) *controllerTestHarness {
	t.Helper()
	h := newControllerTestHarness(t, nil)
	h.ctrl.EnableCheckIn(25 * unit.NauticalMile)
	h.ctrl.enableThreatMonitoring = true
	return h
}

func (h *controllerTestHarness) checkIn(t *testing.T, callsign string, _range unit.Length) brevity.ThreatCheckInResponse {
	t.Helper()
	h.ctrl.HandleCheckIn(h.ctx, &brevity.CheckInRequest{Callsign: callsign, Range: _range})
	response, ok := h.expectResponse(t).(brevity.ThreatCheckInResponse)
	require.True(t, ok)
	return response
}

func (h *controllerTestHarness) expectThreat(t *testing.T, callsigns ...string) brevity.Group {
	t.Helper()
	call, ok := h.expectResponse(t).(brevity.ThreatCall)
	require.True(t, ok)
	assert.Equal(t, callsigns, call.Callsigns)
	return call.Group
}

func TestCheckIn_Range(t *testing.T) {
	t.Parallel()
	h := newCheckInHarness(t)
	h.insertAircraft(t, "Eagle 1-1 | Reaper", acmiF15C, coalitions.Blue, playerPoint)
	for _, test := range []struct{ requested, expected unit.Length }{
		{0, 25}, {40, 40}, {2, 5}, {400, 100}, {0, 25},
	} {
		response := h.checkIn(t, "eagle 1 1", test.requested*unit.NauticalMile)
		assert.Equal(t, "eagle 1 1", response.Callsign)
		assert.NotNil(t, response.Location)
		assert.InDelta(t, float64(test.expected), response.Range.NauticalMiles(), 0.01)
	}
}

func TestPersonalThreats_NoCheckInNoCall(t *testing.T) {
	t.Parallel()
	h := newCheckInHarness(t)
	h.insertAircraft(t, "Eagle 1-1", acmiF15C, coalitions.Blue, playerPoint)
	h.insertAircraft(t, "Flanker", acmiSu27, coalitions.Red, northOf(playerPoint, 15))
	h.ctrl.broadcastThreats(h.ctx)
	h.expectNoCall(t)
}

func TestPersonalThreats_OnlyWithinPlayersRange(t *testing.T) {
	t.Parallel()
	h := newCheckInHarness(t)
	h.insertAircraft(t, "Eagle 1-1", acmiF15C, coalitions.Blue, playerPoint)
	h.insertAircraft(t, "Viper 2-1", acmiF16C, coalitions.Blue, northOf(playerPoint, -1))
	h.insertAircraft(t, "Flanker", acmiSu27, coalitions.Red, northOf(playerPoint, 35))
	h.checkIn(t, "eagle 1 1", 0)
	h.checkIn(t, "viper 2 1", 40*unit.NauticalMile)

	h.ctrl.broadcastThreats(h.ctx)
	group := h.expectThreat(t, "viper 2 1")
	require.NotNil(t, group.BRAA())
	assert.InDelta(t, 36, group.BRAA().Range().NauticalMiles(), 1)
	assert.True(t, group.Threat())
	h.expectNoCall(t)
}

func TestPersonalThreats_CalledOnceUntilThreatLeavesAndReturns(t *testing.T) {
	t.Parallel()
	h := newCheckInHarness(t)
	h.insertAircraft(t, "Eagle 1-1", acmiF15C, coalitions.Blue, playerPoint)
	h.insertAircraft(t, "Flanker", acmiSu27, coalitions.Red, northOf(playerPoint, 20))
	h.checkIn(t, "eagle 1 1", 0)
	threat := h.nextID
	sweepAt := func(nm float64) {
		h.moveAircraft(t, threat, northOf(playerPoint, nm), 20000*unit.Foot)
		h.ctrl.broadcastThreats(h.ctx)
	}

	sweepAt(20)
	h.expectThreat(t, "eagle 1 1")
	sweepAt(18)
	h.expectNoCall(t)
	// Crossing the edge of the range does not repeat the call.
	sweepAt(27)
	sweepAt(24)
	h.expectNoCall(t)
	sweepAt(35)
	h.expectNoCall(t)
	sweepAt(24)
	h.expectThreat(t, "eagle 1 1")
}

func TestPersonalThreats_FlightSharesOneCall(t *testing.T) {
	t.Parallel()
	h := newCheckInHarness(t)
	h.insertAircraft(t, "Eagle 1-1", acmiF15C, coalitions.Blue, playerPoint)
	h.insertAircraft(t, "Eagle 1-2", acmiF15C, coalitions.Blue, northOf(playerPoint, 0.3))
	h.insertAircraft(t, "Flanker", acmiSu27, coalitions.Red, northOf(playerPoint, 20))
	h.checkIn(t, "eagle 1 1", 0)
	h.checkIn(t, "eagle 1 2", 0)
	h.ctrl.broadcastThreats(h.ctx)
	assert.NotNil(t, h.expectThreat(t, "eagle 1 flight").BRAA())
	h.expectNoCall(t)
}

func TestPersonalThreats_Filters(t *testing.T) {
	t.Parallel()
	for _, test := range []struct {
		name, player, threat string
		expected             bool
	}{
		{"helicopter does not threaten a jet", acmiF15C, acmiKa50, false},
		{"unarmed aircraft is not a threat", acmiF15C, "An-26B", false},
		{"jet threatens a helicopter", acmiKa50, acmiMiG21, true},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			h := newCheckInHarness(t)
			h.insertAircraft(t, "Eagle 1-1", test.player, coalitions.Blue, playerPoint)
			h.insertAircraft(t, "Bandit", test.threat, coalitions.Red, northOf(playerPoint, 15))
			h.checkIn(t, "eagle 1 1", 0)
			h.ctrl.broadcastThreats(h.ctx)
			if test.expected {
				h.expectThreat(t, "eagle 1 1")
			}
			h.expectNoCall(t)
		})
	}
}

func TestCheckOut(t *testing.T) {
	t.Parallel()
	h := newCheckInHarness(t)
	h.insertAircraft(t, "Eagle 1-1", acmiF15C, coalitions.Blue, playerPoint)
	h.insertAircraft(t, "Flanker", acmiSu27, coalitions.Red, northOf(playerPoint, 20))
	h.checkIn(t, "eagle 1 1", 0)
	h.ctrl.HandleCheckOut(h.ctx, &brevity.CheckOutRequest{Callsign: "eagle 1 1"})
	assert.Equal(t, brevity.CheckOutResponse{Callsign: "eagle 1 1"}, h.expectResponse(t))
	h.ctrl.broadcastThreats(h.ctx)
	h.expectNoCall(t)

	h.ctrl.HandleCheckOut(h.ctx, &brevity.CheckOutRequest{Callsign: "ford 9 9"})
	assert.Equal(t, brevity.NegativeRadarContactResponse{Callsign: "ford 9 9"}, h.expectResponse(t))
}

func TestCheckIn_EndsWhenAircraftIsRemoved(t *testing.T) {
	t.Parallel()
	h := newCheckInHarness(t)
	h.insertAircraft(t, "Eagle 1-1", acmiF15C, coalitions.Blue, playerPoint)
	player := h.nextID
	h.checkIn(t, "eagle 1 1", 0)
	require.True(t, h.ctrl.wantsCalls(player))
	h.ctrl.remove(player)
	assert.False(t, h.ctrl.wantsCalls(player))
}

func TestCheckIn_EndsAfterLanding(t *testing.T) {
	t.Parallel()
	h := newCheckInHarness(t)
	h.insertAircraft(t, "Eagle 1-1", acmiF15C, coalitions.Blue, playerPoint)
	h.insertAircraft(t, "Flanker", acmiSu27, coalitions.Red, northOf(playerPoint, 20))
	player := h.nextID - 1
	now := time.Now()

	// Checking in on the ramp is fine, but there are no calls until the player is in flight.
	h.moveAircraft(t, player, playerPoint, 2*unit.Meter)
	h.checkIn(t, "eagle 1 1", 0)
	h.ctrl.broadcastPersonalThreats(h.ctx, now)
	h.ctrl.broadcastPersonalThreats(h.ctx, now.Add(time.Hour))
	h.expectNoCall(t)
	require.True(t, h.ctrl.wantsCalls(player))

	now = now.Add(time.Hour)
	h.moveAircraft(t, player, playerPoint, 5000*unit.Foot)
	h.ctrl.broadcastPersonalThreats(h.ctx, now)
	h.expectThreat(t, "eagle 1 1")

	h.moveAircraft(t, player, playerPoint, 2*unit.Meter)
	h.ctrl.broadcastPersonalThreats(h.ctx, now)
	h.ctrl.broadcastPersonalThreats(h.ctx, now.Add(time.Minute))
	require.True(t, h.ctrl.wantsCalls(player), "a short stop does not end the check in")
	h.ctrl.broadcastPersonalThreats(h.ctx, now.Add(3*time.Minute))
	assert.False(t, h.ctrl.wantsCalls(player))
}

func TestWantsCalls_WithoutCheckInEnabled(t *testing.T) {
	t.Parallel()
	assert.True(t, newControllerTestHarness(t, nil).ctrl.wantsCalls(1))
}

func TestMergedCall_OnlyForCheckedInPlayers(t *testing.T) {
	t.Parallel()
	h := newCheckInHarness(t)
	h.insertAircraft(t, "Eagle 1-1", acmiF15C, coalitions.Blue, playerPoint)
	h.insertAircraft(t, "Viper 2-1", acmiF16C, coalitions.Blue, playerPoint)
	h.insertAircraft(t, "Flanker", acmiSu27, coalitions.Red, northOf(playerPoint, 1))
	h.checkIn(t, "viper 2 1", 0)
	h.ctrl.broadcastMerges(h.ctx)
	call, ok := h.expectResponse(t).(brevity.MergedCall)
	require.True(t, ok)
	assert.Equal(t, []string{"viper 2 1"}, call.Callsigns)
	// A merged threat needs no threat call.
	h.ctrl.broadcastThreats(h.ctx)
	h.expectNoCall(t)
}
