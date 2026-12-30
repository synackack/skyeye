package missionstate

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/dharmab/skyeye/pkg/coalitions"
	"github.com/paulmach/orb"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const sample = `{"version":1,
"players":[
 {"name":"Eagle 1-1 | Reaper","home":{"name":"Ramstein","kind":"airfield","lat":49.4,"lon":7.6}},
 {"name":"Uzi 1-1","home":{"name":"CVN-71 Theodore Roosevelt","kind":"ship","lat":54.0,"lon":7.0}},
 {"name":"Dodge 1-1","home":{"name":"Hahn","kind":"airfield","lat":49.9,"lon":7.2,"lost":true}}],
"places":[
 {"name":"Ramstein","kind":"airfield","side":2,"lat":49.4,"lon":7.6},
 {"name":"Bitburg","kind":"airfield","side":2,"lat":49.9,"lon":6.5},
 {"name":"Wittstock","kind":"airfield","side":1,"lat":53.2,"lon":12.5},
 {"name":"FARP London","kind":"farp","side":2,"lat":49.41,"lon":7.7},
 {"name":"CV-59 Forrestal","kind":"ship","side":2,"lat":54.1,"lon":7.1},
 {"name":"CVN-71 Theodore Roosevelt","kind":"ship","side":2,"lat":54.0,"lon":7.0}]}`

func writeState(t *testing.T, content string, age time.Duration) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "state.json")
	require.NoError(t, os.WriteFile(path, []byte(content), 0o600))
	modified := time.Now().Add(-age)
	require.NoError(t, os.Chtimes(path, modified, modified))
	return path
}

func loadSample(t *testing.T) *State {
	t.Helper()
	state, err := Load(writeState(t, sample, 0))
	require.NoError(t, err)
	return state
}

func TestLoad_Errors(t *testing.T) {
	t.Parallel()
	_, err := Load(filepath.Join(t.TempDir(), "missing.json"))
	require.Error(t, err)
	_, err = Load(writeState(t, sample, 5*time.Minute))
	require.Error(t, err, "old data must not be used")
	_, err = Load(writeState(t, `{"version":1,"play`, 0))
	require.Error(t, err)
	_, err = Load(writeState(t, `{"version":2}`, 0))
	require.Error(t, err)
}

func TestHome(t *testing.T) {
	t.Parallel()
	state := loadSample(t)
	home, ok := state.Home("Eagle 1-1 | Reaper")
	require.True(t, ok)
	assert.Equal(t, "Ramstein", home.SpokenName())
	assert.Equal(t, orb.Point{7.6, 49.4}, home.Point())
	assert.False(t, home.Lost)
	home, ok = state.Home("Dodge 1-1")
	require.True(t, ok)
	assert.True(t, home.Lost)
	_, ok = state.Home("Nobody")
	assert.False(t, ok)
}

func TestSpokenName(t *testing.T) {
	t.Parallel()
	for name, expected := range map[string]string{
		"CVN-71 Theodore Roosevelt":          "Roosevelt",
		"CV-59 Forrestal":                    "Forrestal",
		"LHA-1 Tarawa":                       "Tarawa",
		"CVN-74 John C. Stennis":             "Stennis",
		"CV 1143.5 Admiral Kuznetsov (2017)": "Kuznetsov",
	} {
		assert.Equal(t, expected, Place{Name: name, Kind: Ship}.SpokenName())
	}
	assert.Equal(t, "Spangdahlem Air Base", Place{Name: "Spangdahlem Air Base", Kind: Airfield}.SpokenName())
}

func TestFind(t *testing.T) {
	t.Parallel()
	state := loadSample(t)
	for text, expected := range map[string]string{
		"roosevelt":          "Roosevelt",
		"rosevelt":           "Roosevelt",
		"theodore roosevelt": "Roosevelt",
		"forestall":          "Forrestal",
		"ramstein":           "Ramstein",
		"ram stein":          "Ramstein",
	} {
		place, ok := state.Find(text, coalitions.Blue)
		require.True(t, ok, text)
		assert.Equal(t, expected, place.SpokenName())
	}
	for _, text := range []string{"wittstock", "banana", ""} {
		_, ok := state.Find(text, coalitions.Blue)
		assert.False(t, ok, text)
	}
}

func TestNearestField(t *testing.T) {
	t.Parallel()
	state := loadSample(t)
	near := orb.Point{7.7, 49.41}
	place, ok := state.NearestField(near, coalitions.Blue, false)
	require.True(t, ok)
	assert.Equal(t, "Ramstein", place.Name)
	place, ok = state.NearestField(near, coalitions.Blue, true)
	require.True(t, ok)
	assert.Equal(t, "FARP London", place.Name)
	_, ok = (&State{}).NearestField(near, coalitions.Blue, true)
	assert.False(t, ok)
}
