package missionstate

import (
	"testing"

	"github.com/dharmab/skyeye/pkg/coalitions"
	"github.com/dharmab/skyeye/pkg/encyclopedia"
	"github.com/paulmach/orb"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// divertSample has the runway lengths that DCS reports for the Germany map. Places are in order of distance from the origin.
const divertSample = `{"version":1,"players":[],"places":[
 {"name":"H FRG 04","kind":"airfield","side":2,"lat":53.50,"lon":10.5,"runway":0},
 {"name":"FARP London","kind":"farp","side":2,"lat":53.45,"lon":10.5},
 {"name":"Fulda","kind":"airfield","side":2,"lat":53.40,"lon":10.5,"runway":576},
 {"name":"Fritzlar","kind":"airfield","side":2,"lat":53.35,"lon":10.5,"runway":882},
 {"name":"Ahlhorn Highway Strip","kind":"airfield","side":2,"lat":53.30,"lon":10.5,"runway":2366},
 {"name":"Mendig","kind":"airfield","side":2,"lat":53.25,"lon":10.5,"runway":1604},
 {"name":"Wittstock","kind":"airfield","side":1,"lat":53.24,"lon":10.5,"runway":2500},
 {"name":"Wunstorf","kind":"airfield","side":2,"lat":53.20,"lon":10.5,"runway":1817},
 {"name":"LHA-1 Tarawa","kind":"ship","side":2,"lat":53.17,"lon":10.5},
 {"name":"CVN-69 Dwight D. Eisenhower","kind":"ship","side":2,"lat":53.15,"lon":10.5},
 {"name":"Hamburg","kind":"airfield","side":2,"lat":53.10,"lon":10.5,"runway":2949}]}`

var divertOrigin = orb.Point{10.5, 53.51}

func TestDivert(t *testing.T) {
	t.Parallel()
	state, err := Load(writeState(t, divertSample, 0))
	require.NoError(t, err)
	// Each place is taken away after it was given, so that the next one shows.
	for aircraft, expected := range map[string][]string{
		"F-100D":        {"Hamburg"},
		"F-104G":        {"Hamburg"},
		"F-15C":         {"Wunstorf", "Hamburg"},
		"F-14B":         {"Wunstorf", "CVN-69 Dwight D. Eisenhower", "Hamburg"},
		"F-86F Sabre":   {"Mendig", "Wunstorf", "Hamburg"},
		"L-39ZA":        {"Mendig", "Wunstorf", "Hamburg"},
		"A-10C_2":       {"Ahlhorn Highway Strip", "Mendig", "Wunstorf", "Hamburg"},
		"AJS37":         {"Fritzlar", "Ahlhorn Highway Strip", "Mendig", "Wunstorf", "Hamburg"},
		"AV8BNA":        {"Fulda", "Fritzlar", "Ahlhorn Highway Strip", "Mendig", "Wunstorf", "LHA-1 Tarawa", "CVN-69 Dwight D. Eisenhower", "Hamburg"},
		"AH-64D_BLK_II": {"H FRG 04", "FARP London", "Fulda"},
	} {
		left := &State{Places: append([]Place{}, state.Places...)}
		for _, name := range expected {
			place, isShort, ok := left.Divert(divertOrigin, coalitions.Blue, encyclopedia.GetLanding(aircraft))
			require.True(t, ok)
			assert.False(t, isShort)
			require.Equal(t, name, place.Name, aircraft)
			for i := range left.Places {
				if left.Places[i].Name == name {
					left.Places[i].Coalition = coalitions.Red
				}
			}
		}
	}
}

func TestDivert_NothingSuitable(t *testing.T) {
	t.Parallel()
	state, err := Load(writeState(t, divertSample, 0))
	require.NoError(t, err)
	landing := encyclopedia.GetLanding("F-100D")
	state.Places = state.Places[:4]
	place, isShort, ok := state.Divert(divertOrigin, coalitions.Blue, landing)
	require.True(t, ok)
	assert.True(t, isShort)
	assert.Equal(t, "Fritzlar", place.Name, "the longest runway")
	state.Places = state.Places[:2]
	_, _, ok = state.Divert(divertOrigin, coalitions.Blue, landing)
	assert.False(t, ok, "helipads only")
}

func TestDivert_OldMissionScript(t *testing.T) {
	t.Parallel()
	state := &State{Places: []Place{
		{Name: "H FRG 04", Kind: Airfield, Coalition: coalitions.Blue, Latitude: 53.5, Longitude: 10.5},
		{Name: "Hamburg", Kind: Airfield, Coalition: coalitions.Blue, Latitude: 53.1, Longitude: 10.5},
	}}
	place, isShort, ok := state.Divert(divertOrigin, coalitions.Blue, encyclopedia.GetLanding("F-100D"))
	require.True(t, ok)
	assert.False(t, isShort)
	assert.Equal(t, "Hamburg", place.Name)
}
