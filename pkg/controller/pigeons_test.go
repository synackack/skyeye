package controller

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/dharmab/skyeye/pkg/brevity"
	"github.com/dharmab/skyeye/pkg/coalitions"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPigeonsAndDivert(t *testing.T) {
	t.Parallel()
	h := newControllerTestHarness(t, nil)
	path := filepath.Join(t.TempDir(), "state.json")
	h.ctrl.SetMissionStateFile(path)
	h.insertAircraft(t, "Eagle 1-1", acmiF15C, coalitions.Blue, playerPoint)
	h.insertAircraft(t, "Uzi 1-1", acmiF14B, coalitions.Blue, playerPoint)
	h.insertAircraft(t, "Dodge 1-1", acmiA10C, coalitions.Blue, playerPoint)
	h.insertAircraft(t, "Viper 1-1", acmiF16C, coalitions.Blue, playerPoint)

	pigeons := func(callsign, destination string) brevity.PigeonsResponse {
		h.ctrl.HandlePigeons(h.ctx, &brevity.PigeonsRequest{Callsign: callsign, Destination: destination})
		response, ok := h.expectResponse(t).(brevity.PigeonsResponse)
		require.True(t, ok)
		return response
	}
	assert.Equal(t, brevity.PigeonsUnavailable, pigeons("eagle 1 1", "").Status, "no file")

	require.NoError(t, os.WriteFile(path, []byte(`{"version":1,"players":[
		{"name":"Eagle 1-1","home":{"name":"Ramstein","kind":"airfield","lat":40.6,"lon":30.1}},
		{"name":"Uzi 1-1","home":{"name":"CV-59 Forrestal","kind":"ship","lat":40.1,"lon":31.0}},
		{"name":"Dodge 1-1","home":{"name":"Sembach","kind":"airfield","lat":40.2,"lon":30.1,"lost":true}}],
		"places":[
		{"name":"Ramstein","kind":"airfield","side":2,"lat":40.6,"lon":30.1},
		{"name":"Sembach","kind":"airfield","side":1,"lat":40.2,"lon":30.1},
		{"name":"CV-59 Forrestal","kind":"ship","side":2,"lat":40.1,"lon":31.0}]}`), 0o600))

	for _, test := range []struct {
		callsign, destination string
		status                brevity.PigeonsStatus
		name, lost            string
	}{
		{"eagle 1 1", "", brevity.PigeonsHome, "Ramstein", ""},
		{"eagle 1 1", "forrestal", brevity.PigeonsHome, "Forrestal", ""},
		{"eagle 1 1", "mother", brevity.PigeonsNoHomePlate, "", ""},
		{"eagle 1 1", "banana", brevity.PigeonsUnknownDestination, "", ""},
		{"uzi 1 1", "", brevity.PigeonsHome, "Forrestal", ""},
		{"uzi 1 1", "mother", brevity.PigeonsHome, "Forrestal", ""},
		{"dodge 1 1", "", brevity.PigeonsDivert, "Ramstein", "Sembach"},
		{"viper 1 1", "", brevity.PigeonsNoHomePlate, "", ""},
		{"ford 9 9", "", brevity.PigeonsNegativeContact, "", ""},
	} {
		response := pigeons(test.callsign, test.destination)
		assert.Equal(t, test.status, response.Status, "%s %s", test.callsign, test.destination)
		assert.Equal(t, test.name, response.Name)
		assert.Equal(t, test.lost, response.LostHomePlate)
		assert.Equal(t, test.name != "", response.Vector != nil)
	}
	assert.InDelta(t, 30, pigeons("eagle 1 1", "").Vector.Range().NauticalMiles(), 1)
	assert.True(t, pigeons("eagle 1 1", "").Vector.Bearing().IsMagnetic())

	h.ctrl.HandleDivert(h.ctx, &brevity.DivertRequest{Callsign: "viper 1 1"})
	response, ok := h.expectResponse(t).(brevity.PigeonsResponse)
	require.True(t, ok)
	assert.Equal(t, brevity.PigeonsDivert, response.Status)
	assert.Equal(t, "Ramstein", response.Name)
	assert.False(t, response.IsShortRunway)
}

func TestDivert_HelipadReportedAsAirfield(t *testing.T) {
	t.Parallel()
	h := newControllerTestHarness(t, nil)
	path := filepath.Join(t.TempDir(), "state.json")
	h.ctrl.SetMissionStateFile(path)
	h.insertAircraft(t, "Cyclops 1-2", "F-100D", coalitions.Blue, playerPoint)
	h.insertAircraft(t, "Dodge 1-1", "AH-64D_BLK_II", coalitions.Blue, playerPoint)
	divert := func(callsign string) brevity.PigeonsResponse {
		h.ctrl.HandleDivert(h.ctx, &brevity.DivertRequest{Callsign: callsign})
		response, ok := h.expectResponse(t).(brevity.PigeonsResponse)
		require.True(t, ok)
		require.Equal(t, brevity.PigeonsDivert, response.Status)
		return response
	}
	const pad = `{"name":"H FRG 04","kind":"airfield","side":2,"lat":40.15,"lon":30.1,"runway":0}`
	require.NoError(t, os.WriteFile(path, []byte(`{"version":1,"players":[],"places":[`+pad+`,
		{"name":"Fritzlar","kind":"airfield","side":2,"lat":40.3,"lon":30.1,"runway":882},
		{"name":"Hamburg","kind":"airfield","side":2,"lat":40.6,"lon":30.1,"runway":2949}]}`), 0o600))
	assert.Equal(t, "Hamburg", divert("cyclops 1 2").Name)
	assert.Equal(t, "H FRG 04", divert("dodge 1 1").Name)

	require.NoError(t, os.WriteFile(path, []byte(`{"version":1,"players":[],"places":[`+pad+`,
		{"name":"Fritzlar","kind":"airfield","side":2,"lat":40.3,"lon":30.1,"runway":882}]}`), 0o600))
	response := divert("cyclops 1 2")
	assert.Equal(t, "Fritzlar", response.Name)
	assert.True(t, response.IsShortRunway)
}
