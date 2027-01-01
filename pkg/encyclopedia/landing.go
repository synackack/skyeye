package encyclopedia

import (
	"strings"

	"github.com/dharmab/skyeye/pkg/brevity"
	"github.com/martinlindhe/unit"
)

// Landing describes where an aircraft can land.
type Landing struct {
	// Runway is the shortest runway for a landing with a margin, at a normal landing weight and on a dry runway. It is zero for
	// helicopters, which need no runway.
	Runway unit.Length
	// IsHelicopter is true if the aircraft can use helipads and the decks of all carriers and amphibious assault ships.
	IsHelicopter bool
	// HighwayStrips is true if the aircraft can use a stretch of highway.
	HighwayStrips bool
	// Carriers is true if the aircraft can land on an aircraft carrier.
	Carriers bool
	// AssaultShips is true if the aircraft can land on an amphibious assault ship or a small carrier without arresting gear.
	AssaultShips bool
}

var (
	fastJet   = Landing{Runway: 2000 * unit.Meter}
	jet       = Landing{Runway: 1800 * unit.Meter}
	navalJet  = Landing{Runway: 1800 * unit.Meter, Carriers: true}
	earlyJet  = Landing{Runway: 1500 * unit.Meter}
	trainer   = Landing{Runway: 1200 * unit.Meter}
	ruggedJet = Landing{Runway: 1200 * unit.Meter, HighwayStrips: true}
	viggen    = Landing{Runway: 800 * unit.Meter, HighwayStrips: true}
	harrier   = Landing{Runway: 500 * unit.Meter, HighwayStrips: true, Carriers: true, AssaultShips: true}
	airlifter = Landing{Runway: 1000 * unit.Meter, HighwayStrips: true}
	warbird   = Landing{Runway: 600 * unit.Meter, HighwayStrips: true}
	navalProp = Landing{Runway: 1200 * unit.Meter, Carriers: true}
	corsair   = Landing{Runway: 600 * unit.Meter, HighwayStrips: true, Carriers: true}
)

// landings maps the start of an ACMI name, as written by landingKey, to where that aircraft can land. The longest match counts.
// Airplanes that are not listed are treated as ordinary jets.
var landings = map[string]Landing{
	// High landing speed
	"F100": fastJet, "F104": fastJet, "F105": fastJet, "F111": fastJet, "F117": fastJet,
	"MIG19": fastJet, "MIG21": fastJet, "MIG23": fastJet, "MIG25": fastJet, "MIG27": fastJet, "MIG31": fastJet,
	"SU17": fastJet, "SU22": fastJet, "SU24": fastJet, "TU": fastJet, "B52": fastJet, "B1B": fastJet, "B58": fastJet,
	"E3": fastJet, "KC135": fastJet, "KC10": fastJet, "IL76": fastJet, "IL78": fastJet, "A50": fastJet,
	// Carrier aircraft
	"F14": navalJet, "FA18": navalJet, "F18": navalJet, "A4": navalJet, "A6": navalJet, "EA6": navalJet, "A7": navalJet,
	"S3": navalJet, "T45": navalJet, "F8": navalJet, "SU33": navalJet, "MIG29K": navalJet,
	"E2": navalProp, "C2": navalProp, "F4U": corsair,
	// Older and lighter jets
	"F86": earlyJet, "MIG15": earlyJet, "MIG17": earlyJet,
	"L39": trainer, "C101": trainer, "MB339": trainer, "HAWK": trainer, "T38": jet,
	// Made for short or rough fields
	"A10": ruggedJet, "SU25": ruggedJet, "AJS": viggen, "AV8": harrier, "HARRIER": harrier,
	"C130": airlifter, "KC130": airlifter, "C47": airlifter, "C17": airlifter, "AN26": airlifter, "AN30": airlifter,
	"OV10": warbird, "MQ": airlifter, "RQ": airlifter,
	// Propeller fighters
	"P51": warbird, "TF51": warbird, "P47": warbird, "SPITFIRE": warbird, "MOSQUITO": warbird, "BF109": warbird, "FW190": warbird,
	"I16": warbird, "LA7": warbird, "YAK52": warbird, "A20": airlifter, "B17": airlifter, "CHRISTEN": warbird,
}

func landingKey(acmiName string) string {
	return strings.Map(func(r rune) rune {
		if r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' {
			return r
		}
		return -1
	}, strings.ToUpper(acmiName))
}

// GetLanding returns where the aircraft with the given ACMI name can land.
func GetLanding(acmiName string) Landing {
	if data, ok := GetAircraftData(acmiName); ok && data.Category() == brevity.RotaryWing {
		return Landing{IsHelicopter: true}
	}
	key := landingKey(acmiName)
	best, landing := "", jet
	for prefix, candidate := range landings {
		if len(prefix) > len(best) && strings.HasPrefix(key, prefix) {
			best, landing = prefix, candidate
		}
	}
	return landing
}
