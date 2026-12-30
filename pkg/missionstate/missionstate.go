// Package missionstate reads facts about the running mission which are not part of the Tacview telemetry: where each player
// took off, and which airfields and ships each coalition holds. A script in the mission writes them to a JSON file.
package missionstate

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/dharmab/skyeye/pkg/coalitions"
	"github.com/dharmab/skyeye/pkg/spatial"
	"github.com/hbollon/go-edlib"
	"github.com/martinlindhe/unit"
	"github.com/paulmach/orb"
)

const (
	// formatVersion is the version of the file format that this package reads.
	formatVersion = 1
	// maxAge is the age at which the file is too old to use. The mission script writes it every few seconds.
	maxAge = time.Minute
	// similarityThreshold is the minimum similarity between a spoken name and the name of a place.
	similarityThreshold = 0.7
)

// Kind is the kind of a place.
type Kind string

const (
	// Airfield has a runway.
	Airfield Kind = "airfield"
	// FARP is a helicopter base.
	FARP Kind = "farp"
	// Ship is a ship that aircraft can land on.
	Ship Kind = "ship"
)

// Place is an airfield, helicopter base or ship.
type Place struct {
	Name      string               `json:"name"`
	Kind      Kind                 `json:"kind"`
	Coalition coalitions.Coalition `json:"side"`
	Latitude  float64              `json:"lat"`
	Longitude float64              `json:"lon"`
	// Lost is true if this is a player's home plate and it was captured or destroyed.
	Lost bool `json:"lost"`
}

// Point returns the location of the place.
func (p Place) Point() orb.Point {
	return orb.Point{p.Longitude, p.Latitude}
}

// SpokenName returns the name to say on the radio. Ships go by the last word of their name, e.g. "Roosevelt" for "CVN-71
// Theodore Roosevelt".
func (p Place) SpokenName() string {
	name, _, _ := strings.Cut(p.Name, "(")
	fields := strings.Fields(name)
	if p.Kind == Ship && len(fields) > 0 {
		return fields[len(fields)-1]
	}
	return strings.TrimSpace(name)
}

type player struct {
	Name string `json:"name"`
	Home Place  `json:"home"`
}

// State is a snapshot of the mission.
type State struct {
	Version int      `json:"version"`
	Players []player `json:"players"`
	Places  []Place  `json:"places"`
}

// Load reads the state from the given file. It returns an error if the file is missing, incomplete or old.
func Load(path string) (*State, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, fmt.Errorf("failed to find mission state: %w", err)
	}
	if age := time.Since(info.ModTime()); age > maxAge {
		return nil, fmt.Errorf("mission state is too old: %s", age.Round(time.Second))
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read mission state: %w", err)
	}
	state := &State{}
	if err := json.Unmarshal(data, state); err != nil {
		return nil, fmt.Errorf("failed to parse mission state: %w", err)
	}
	if state.Version != formatVersion {
		return nil, fmt.Errorf("unsupported mission state version %d", state.Version)
	}
	return state, nil
}

// Home returns the place where the named player last took off.
func (s *State) Home(playerName string) (Place, bool) {
	for _, p := range s.Players {
		if p.Name == playerName {
			return p.Home, true
		}
	}
	return Place{}, false
}

// Find returns the coalition's place whose name best matches the given text.
func (s *State) Find(text string, coalition coalitions.Coalition) (Place, bool) {
	var best Place
	var bestSimilarity float32
	for _, place := range s.Places {
		if place.Coalition != coalition {
			continue
		}
		for _, name := range []string{place.SpokenName(), place.Name} {
			if similarity := similarity(text, name); similarity > bestSimilarity {
				best, bestSimilarity = place, similarity
			}
		}
	}
	return best, bestSimilarity >= similarityThreshold
}

func similarity(a, b string) float32 {
	normalize := func(s string) string {
		return strings.ToLower(strings.ReplaceAll(s, " ", ""))
	}
	v, err := edlib.StringsSimilarity(normalize(a), normalize(b), edlib.Levenshtein)
	if err != nil {
		return 0
	}
	return v
}

// NearestField returns the coalition's nearest airfield. Helicopters can also use helicopter bases.
func (s *State) NearestField(origin orb.Point, coalition coalitions.Coalition, isHelicopter bool) (Place, bool) {
	var nearest Place
	var nearestDistance unit.Length
	found := false
	for _, place := range s.Places {
		isUsable := place.Kind == Airfield || place.Kind == FARP && isHelicopter
		if place.Coalition != coalition || !isUsable {
			continue
		}
		distance := spatial.Distance(origin, place.Point())
		if !found || distance < nearestDistance {
			nearest, nearestDistance, found = place, distance, true
		}
	}
	return nearest, found
}
