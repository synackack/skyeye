package composer

import (
	"testing"

	"github.com/dharmab/skyeye/pkg/bearings"
	"github.com/dharmab/skyeye/pkg/brevity"
	"github.com/martinlindhe/unit"
	"github.com/stretchr/testify/assert"
)

func TestComposeThreatCheckInResponse(t *testing.T) {
	t.Parallel()
	c := &Composer{Callsign: "Darkstar"}
	response := c.ComposeThreatCheckInResponse(brevity.ThreatCheckInResponse{
		Callsign: "viper 1 1",
		Location: brevity.NewBullseye(bearings.NewMagneticBearing(270*unit.Degree), 30*unit.NauticalMile),
		Range:    40 * unit.NauticalMile,
	})
	assert.Equal(t, "VIPER 1 1, DARKSTAR, contact, alpha check bullseye 270/30. Threat range 40.", response.Subtitle)
	assert.Equal(t, "VIPER 1 1, DARKSTAR, contact, alpha check bullseye 2 7 0, 30. Threat range 40.", response.Speech)
}

func TestComposeCheckOutResponse(t *testing.T) {
	t.Parallel()
	c := &Composer{Callsign: "Darkstar"}
	assert.Equal(t, "VIPER 1 1, DARKSTAR, roger.", c.ComposeCheckOutResponse(brevity.CheckOutResponse{Callsign: "viper 1 1"}).Speech)
}

func TestComposePigeonsResponse(t *testing.T) {
	t.Parallel()
	c := &Composer{Callsign: "Darkstar"}
	vector := brevity.NewVector(bearings.NewMagneticBearing(65*unit.Degree), 85*unit.NauticalMile)
	for _, test := range []struct {
		response brevity.PigeonsResponse
		expected string
	}{
		{brevity.PigeonsResponse{Status: brevity.PigeonsHome, Name: "Ramstein", Vector: vector}, "VIPER 1 1, pigeons Ramstein 0 6 5, 85."},
		{brevity.PigeonsResponse{Status: brevity.PigeonsDivert, Name: "Hahn", Vector: vector}, "VIPER 1 1, divert Hahn, 0 6 5, 85."},
		{brevity.PigeonsResponse{Status: brevity.PigeonsDivert, Name: "Hahn", Vector: vector, LostHomePlate: "Sembach"}, "VIPER 1 1, negative Sembach. Divert Hahn, 0 6 5, 85."},
		{brevity.PigeonsResponse{Status: brevity.PigeonsDivert, Name: "Hahn", Vector: vector, IsShortRunway: true}, "VIPER 1 1, divert Hahn, 0 6 5, 85. Caution, short runway."},
		{brevity.PigeonsResponse{Status: brevity.PigeonsNoDivert, LostHomePlate: "Sembach"}, "VIPER 1 1, negative Sembach. No divert field."},
		{brevity.PigeonsResponse{Status: brevity.PigeonsNoDivert}, "VIPER 1 1, unable, no divert field."},
		{brevity.PigeonsResponse{Status: brevity.PigeonsNoHomePlate}, "VIPER 1 1, unable, no home plate."},
		{brevity.PigeonsResponse{Status: brevity.PigeonsUnknownDestination}, "VIPER 1 1, unable, say again destination."},
		{brevity.PigeonsResponse{Status: brevity.PigeonsNegativeContact}, "VIPER 1 1, negative contact."},
		{brevity.PigeonsResponse{}, "VIPER 1 1, unable."},
	} {
		test.response.Callsign = "viper 1 1"
		assert.Equal(t, test.expected, c.ComposePigeonsResponse(test.response).Speech)
	}
}
