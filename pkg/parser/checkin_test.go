package parser

import (
	"testing"

	"github.com/dharmab/skyeye/pkg/brevity"
	"github.com/martinlindhe/unit"
	"github.com/stretchr/testify/require"
)

func TestParserCheckIn(t *testing.T) {
	t.Parallel()
	testCases := []parserTestCase{
		{
			text:     "anyface Baron91 checking in.",
			expected: &brevity.CheckInRequest{Callsign: "baron 9 1"},
		},
		{
			text:     "anyface, Mako, 1-1, check in.",
			expected: &brevity.CheckInRequest{Callsign: "mako 1 1"},
		},
		{
			text:     "anyface, FANG21, CHICKEN",
			expected: &brevity.CheckInRequest{Callsign: "fang 2 1"},
		},
		{
			text:     "anyface, Ford 1-1, checking in.",
			expected: &brevity.CheckInRequest{Callsign: "ford 1 1"},
		},
		{
			text:     "anyface, Eagle 1-1, check-in.",
			expected: &brevity.CheckInRequest{Callsign: "eagle 1 1"},
		},
		{
			text:     "anyface, Eagle 1-1, checking in as fragged.",
			expected: &brevity.CheckInRequest{Callsign: "eagle 1 1"},
		},
		{
			text:     "anyface, Eagle 1-4, check in, 40 miles.",
			expected: &brevity.CheckInRequest{Callsign: "eagle 1 4", Range: 40 * unit.NauticalMile},
		},
		{
			text:     "anyface, Eagle 1-4, check in forty miles.",
			expected: &brevity.CheckInRequest{Callsign: "eagle 1 4", Range: 40 * unit.NauticalMile},
		},
		{
			text:     "anyface, Eagle 1-4, check in, four zero miles.",
			expected: &brevity.CheckInRequest{Callsign: "eagle 1 4", Range: 40 * unit.NauticalMile},
		},
		{
			text:     "anyface, Eagle 1-4, checking in, threat range 35.",
			expected: &brevity.CheckInRequest{Callsign: "eagle 1 4", Range: 35 * unit.NauticalMile},
		},
		{
			text:     "anyface, Eagle 1-4, check in 50",
			expected: &brevity.CheckInRequest{Callsign: "eagle 1 4", Range: 50 * unit.NauticalMile},
		},
		{
			text:     "anyface, Eagle 1-4, checking in with 2 by F-15C, 60 miles",
			expected: &brevity.CheckInRequest{Callsign: "eagle 1 4", Range: 60 * unit.NauticalMile},
		},
		{
			text:     "anyface, Eagle 1-4, checking in with 2 by F-15C",
			expected: &brevity.CheckInRequest{Callsign: "eagle 1 4"},
		},
		{
			text: "anyface, Eagle 1-1, checking in as fragged, request alpha check bullseye.",
			expected: &brevity.CheckInRequest{
				Callsign: "eagle 1 1",
				FollowUp: &brevity.AlphaCheckRequest{Callsign: "eagle 1 1"},
			},
		},
		{
			text: "ANYFACE, HORNET 1, CHECKING IN AS FRAGGED, REQUEST ALPHA CHECK DEPOT",
			expected: &brevity.CheckInRequest{
				Callsign: "hornet 1",
				FollowUp: &brevity.AlphaCheckRequest{Callsign: "hornet 1"},
			},
		},
		{
			text: "anyface, Eagle 1-1, checking in, 40 miles, request picture.",
			expected: &brevity.CheckInRequest{
				Callsign: "eagle 1 1",
				Range:    40 * unit.NauticalMile,
				FollowUp: &brevity.PictureRequest{Callsign: "eagle 1 1"},
			},
		},
	}

	runParserTestCases(t, New(TestCallsign, []string{}, true), testCases, func(t *testing.T, test parserTestCase, request any) {
		t.Helper()
		require.Equal(t, test.expected, request)
	})
}

func TestParserRadioCheckIsNotCheckIn(t *testing.T) {
	t.Parallel()
	p := New(TestCallsign, []string{}, true)
	require.Equal(t, &brevity.RadioCheckRequest{Callsign: "eagle 1 1"}, p.Parse("anyface, Eagle 1-1, radio check in the blind"))
}

func TestParserCheckOut(t *testing.T) {
	t.Parallel()
	expected := &brevity.CheckOutRequest{Callsign: "eagle 1 1"}
	testCases := []parserTestCase{
		{text: "anyface, Eagle 1-1, check out.", expected: expected},
		{text: "anyface, Eagle 1-1, checking out.", expected: expected},
		{text: "anyface, Eagle 1-1, checkout", expected: expected},
		{text: "anyface, Eagle 1-1, checking out, RTB.", expected: expected},
	}
	runParserTestCases(t, New(TestCallsign, []string{}, true), testCases, func(t *testing.T, test parserTestCase, request any) {
		t.Helper()
		require.Equal(t, test.expected, request)
	})
}

func TestParserPigeonsAndDivert(t *testing.T) {
	t.Parallel()
	pigeons := func(destination string) any {
		return &brevity.PigeonsRequest{Callsign: "eagle 1 1", Destination: destination}
	}
	divert := &brevity.DivertRequest{Callsign: "eagle 1 1"}
	testCases := []parserTestCase{
		{text: "anyface, Eagle 1-1, pigeons.", expected: pigeons("")},
		{text: "anyface, Eagle 1-1, request pigeons.", expected: pigeons("")},
		{text: "anyface, Eagle 1-1, say pigeons to home plate, please.", expected: pigeons("")},
		{text: "anyface, Eagle 1-1, pidgins.", expected: pigeons("")},
		{text: "anyface, Eagle 1-1, pigeon's", expected: pigeons("")},
		{text: "anyface, Eagle 1-1, pigeons to mother.", expected: pigeons("mother")},
		{text: "anyface, Eagle 1-1, pigeons to the Roosevelt.", expected: pigeons("roosevelt")},
		{text: "anyface, Eagle 1-1, request divert.", expected: divert},
		{text: "anyface, Eagle 1-1, divert", expected: divert},
		{text: "anyface, Eagle 1-1, request a BRT.", expected: divert},
		{text: "anyface, Eagle 1-1, requests 'DIVERCT'", expected: divert},
		{text: "anyface, Eagle 1-1, requesting nearest divert field", expected: divert},
	}
	runParserTestCases(t, New(TestCallsign, []string{}, true), testCases, func(t *testing.T, test parserTestCase, request any) {
		t.Helper()
		require.Equal(t, test.expected, request)
	})
}
