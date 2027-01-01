package radar

import (
	"testing"

	"github.com/dharmab/skyeye/pkg/coalitions"
	"github.com/dharmab/skyeye/pkg/trackfiles"
	"github.com/stretchr/testify/assert"
)

// TestReportingNames checks that Eastern aircraft are spoken of by their NATO reporting names. Some of them come from mods.
func TestReportingNames(t *testing.T) {
	t.Parallel()
	for acmiName, name := range map[string]string{
		"MiG-15bis": "Fagot", "MiG-15bis FC": "Fagot", "MiG-19P": "Farmer", "MiG-21Bis": "Fishbed", "MiG-23MLD": "Flogger",
		"MiG-25PD": "Foxbat", "MiG-25RBT": "Foxbat", "MiG-27K": "Flogger", "MiG-29A": "Fulcrum", "MiG-29 Fulcrum": "Fulcrum",
		"MiG-31": "Foxhound", "Su-17M4": "Fitter", "Su-24M": "Fencer", "Su-24MR": "Fencer", "Su-25": "Frogfoot",
		"Su-25T": "Frogfoot", "Su-25TM": "Frogfoot", "Su-27": "Flanker", "Yak-28PP": "Brewer", "Tu-16": "Badger",
		"Tu-22M3": "Backfire", "Tu-95MS": "Bear", "Tu-128": "Fiddler", "Tu-128M": "Fiddler", "Tu_128M": "Fiddler",
		"An-26B": "Curl", "IL-76MD": "Candid", "IL-78M": "Midas", "A-50": "Mainstay", "Mi-8MT": "Hip", "Mi-24P": "Hind",
		"Mi-24V": "Hind", "Mi-26": "Halo", "Mi-28N": "Havoc", "Ka-50": "Hokum", "Ka-50_3": "Hokum", "KA-27": "Helix",
	} {
		g := &group{contacts: []*trackfiles.Trackfile{trackfiles.New(trackfiles.Labels{ID: 1, Coalition: coalitions.Red, ACMIName: acmiName})}}
		assert.Equal(t, []string{name}, g.Platforms(), acmiName)
	}
}
