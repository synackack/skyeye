package missionstate

import (
	"slices"
	"strings"

	"github.com/dharmab/skyeye/pkg/coalitions"
	"github.com/dharmab/skyeye/pkg/encyclopedia"
	"github.com/dharmab/skyeye/pkg/spatial"
	"github.com/martinlindhe/unit"
	"github.com/paulmach/orb"
)

// highwayStrips are the airfields of the Germany map that are a stretch of highway. DCS reports them as ordinary airfields, and
// some are as long as the runway of an air base.
var highwayStrips = []string{"Adelsheim", "Ahlhorn Highway Strip", "Perwenitz", "Sittensen", "Sprendlingen", "Thurland", "Zollschen"}

// Divert returns the coalition's nearest place where the aircraft can land. If there is none, it returns the airfield with the
// longest runway, and isShort is true.
func (s *State) Divert(origin orb.Point, coalition coalitions.Coalition, landing encyclopedia.Landing) (place Place, isShort bool, ok bool) {
	var nearestDistance unit.Length
	var longest Place
	for _, candidate := range s.Places {
		if candidate.Coalition != coalition {
			continue
		}
		if candidate.runwayMeters() > longest.runwayMeters() {
			longest = candidate
		}
		if !candidate.isSuitable(landing) {
			continue
		}
		if distance := spatial.Distance(origin, candidate.Point()); !ok || distance < nearestDistance {
			place, nearestDistance, ok = candidate, distance, true
		}
	}
	if !ok && longest.runwayMeters() > 0 {
		return longest, true, true
	}
	return place, false, ok
}

func (p Place) runwayMeters() float64 {
	if p.Kind != Airfield || p.Runway == nil {
		return 0
	}
	return *p.Runway
}

func (p Place) isSuitable(landing encyclopedia.Landing) bool {
	switch p.Kind {
	case FARP:
		return landing.IsHelicopter
	case Ship:
		return p.isCarrier() && (landing.Carriers || landing.IsHelicopter) ||
			p.isAssaultShip() && (landing.AssaultShips || landing.IsHelicopter)
	case Airfield:
		if landing.IsHelicopter {
			return true
		}
		if slices.Contains(highwayStrips, p.Name) && !landing.HighwayStrips {
			return false
		}
		if p.Runway == nil {
			// An older mission script doesn't write the length. The names of the Germany map's helipads start with "H ".
			return !strings.HasPrefix(p.Name, "H ")
		}
		return p.runwayMeters() >= landing.Runway.Meters()
	}
	return false
}

// isCarrier returns true for an aircraft carrier with arresting gear, e.g. "CVN-69 Dwight D. Eisenhower".
func (p Place) isCarrier() bool {
	return strings.HasPrefix(p.Name, "CV")
}

// isAssaultShip returns true for a ship with a flight deck but no arresting gear, e.g. "LHA-1 Tarawa".
func (p Place) isAssaultShip() bool {
	return strings.HasPrefix(p.Name, "LHA") || strings.HasPrefix(p.Name, "LHD") || strings.HasSuffix(p.Name, "Invincible")
}
