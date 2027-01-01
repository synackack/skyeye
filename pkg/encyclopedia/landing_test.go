package encyclopedia

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGetLanding(t *testing.T) {
	t.Parallel()
	for _, test := range []struct {
		expected Landing
		names    []string
	}{
		{fastJet, []string{"F-100D", "F-104G", "F111C", "MiG-21Bis", "MiG-19P", "SU22", "Tu_128M", "E-3A"}},
		{jet, []string{"F-15C", "F-15ESE", "F-16C_50", "F-4E-45MC", "F-5E-3", "F-5E-3_FC", "M-2000C", "Mirage-F1EE", "MiG-29A", "MiG-29 Fulcrum", "no such type"}},
		{navalJet, []string{"F-14A-135-GR-Early", "F-14B", "F-14BU", "FA-18C_hornet", "A-4E-C"}},
		{earlyJet, []string{"F-86F Sabre", "F-86F_FC", "MiG-15bis", "MiG-15bis_FC"}},
		{trainer, []string{"L-39ZA", "L-39C", "C-101CC", "C-101EB", "MB-339A", "Hawk"}},
		{ruggedJet, []string{"A-10A", "A-10C", "A-10C_2", "Su-25", "Su-25T"}},
		{viggen, []string{"AJS37"}},
		{harrier, []string{"AV8BNA"}},
		{airlifter, []string{"C-130J-30"}},
		{warbird, []string{"P-51D-30-NA", "P-47D-40", "SpitfireLFMkIX", "MosquitoFBMkVI"}},
		{corsair, []string{"F4U-1D"}},
		{Landing{IsHelicopter: true}, []string{"AH-64D_BLK_II", "UH-1H", "CH-47Fbl1", "Mi-24P", "Mi-8MT", "SA342M", "SA342L", "SA342Minigun", "SA342Mistral", "Ka-50", "Ka-50_3", "OH58D"}},
	} {
		for _, name := range test.names {
			assert.Equal(t, test.expected, GetLanding(name), name)
		}
	}
}
