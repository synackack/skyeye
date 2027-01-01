package battlefield

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var facNames = []string{"Lobo", "Boxer", "Swamp", "Gator", "Bison", "Beaver"}

func TestFACsParse(t *testing.T) {
	t.Parallel()
	tests := []struct {
		text string
		// own is true for a call on a forward air controller's own frequency.
		own      bool
		callsign string
		call     string
	}{
		{"Cricket, Hitman 1-1, request nine-line.", false, "hitman 1 1", FACRequest},
		{"Cricket, Hitman 1-1, requesting 9-line", false, "hitman 1 1", FACRequest},
		{"Cricket, Hitman 1-1, request forward air controller", false, "hitman 1 1", FACRequest},
		{"Cricket, Hitman 1-1, checking in for TIC tasking.", false, "hitman 1 1", FACCheckIn},
		{"Cricket, Hitman 1-1, checking in for kick.", false, "hitman 1 1", FACCheckIn},
		{"Cricket, Hitman 1-1, checking out.", false, "hitman 1 1", FACCheckOut},
		{"Boxer, Uzi 2-1, ready for nine-line.", false, "uzi 2 1", FACReady},
		{"Boxer, Uzi 1-9, nine-line.", false, "uzi 1 9", FACReady},
		{"Swap, Uzi 2-1, in from the south", false, "uzi 2 1", FACIn},

		{"Lobo, Hitman 1-1, checking in.", true, "hitman 1 1", FACCheckIn},
		{"Lobo, Hitman one one, checking in with you, flight of two A-10s.", true, "hitman 1 1", FACCheckIn},
		{"Bobo, Hitman 1-1, checking in", true, "hitman 1 1", FACCheckIn},
		{"Dicing, Hitman 1-1, checking in", true, "hitman 1 1", FACCheckIn},
		{"Wamp, Uzi 2-1, in from the south", false, "uzi 2 1", FACIn},
		{"Hitman 1-1 checking in", true, "hitman 1 1", FACCheckIn},
		{"Gator, Hitman 1-1, ready for nine-line.", true, "hitman 1 1", FACReady},
		{"Hitman 1-1, ready for 9 line", true, "hitman 1 1", FACReady},
		{"Hitman 1-1, copy, ready for nine line", true, "hitman 1 1", FACReady},
		{"Hitman 1-1, request next target", true, "hitman 1 1", FACReady},
		{"Hitman 1-1, ready to copy", true, "hitman 1 1", FACReady},
		{"Gator, Hitman 1-1, say again nine-line", true, "hitman 1 1", FACAgain},
		{"Gator, Hitman 1-1, say again line 6", true, "hitman 1 1", FACAgain},
		{"Gator, Hitman 1-1, good copy.", true, "hitman 1 1", FACCopy},
		{"Hitman 1-1, elevation 3-3-0, November Bravo 1-2-3-0-6-7, south 1500.", true, "hitman 1 1", FACCopy},
		{"Hitman 1-1, roger, will call IP inbound.", true, "hitman 1 1", FACCopy},
		{"Hitman 1-1, wilco", true, "hitman 1 1", FACCopy},
		{"Hitman 1-1, IP inbound.", true, "hitman 1 1", FACIP},
		{"Hitman 1-1 is departing the IP", true, "hitman 1 1", FACIP},
		{"Bison, Hitman 1-1, leaving the IP.", true, "hitman 1 1", FACIP},
		{"Hitman 1-1, in from the north.", true, "hitman 1 1", FACIn},
		{"Hitman 1-1 is in hot", true, "hitman 1 1", FACIn},
		{"Hitman 1-1's in, heading 0-4-5", true, "", FACIn},
		{"Hitman 1-1, in.", true, "hitman 1 1", FACIn},
		{"Hitman 1-1, tally target, in from the west", true, "hitman 1 1", FACIn},
		{"Hitman 1-1, rolling in", true, "hitman 1 1", FACIn},
		{"Hitman 1-1, off target.", true, "hitman 1 1", FACOff},
		{"Hitman 1-1 is off, egressing north", true, "hitman 1 1", FACOff},
		{"Hitman 1-1, off north", true, "hitman 1 1", FACOff},
		{"Hitman 1-1, tally target", true, "hitman 1 1", FACTally},
		{"Hitman 1-1, contact the smoke", true, "hitman 1 1", FACTally},
		{"Hitman 1-1, target in sight", true, "hitman 1 1", FACTally},
		{"Hitman 1-1, no joy.", true, "hitman 1 1", FACNoJoy},
		{"Hitman 1-1, negative contact", true, "hitman 1 1", FACNoJoy},
		{"Hitman 1-1, request smoke", true, "hitman 1 1", FACSmoke},
		{"Beaver, Hitman 1-1, say again SALTA", true, "hitman 1 1", FACSALTA},
		{"Beaver, Hitman 1-1, say again", true, "hitman 1 1", FACLast},
		{"Beaver, Hitman 1-1, radio check", true, "hitman 1 1", FACRadioCheck},
		{"Hitman 1-1, aborting", true, "hitman 1 1", FACAbort},
		{"Hitman 1-1, off dry", true, "hitman 1 1", FACAbort},
		{"Hitman 1-1, Winchester, checking out.", true, "hitman 1 1", FACCheckOut},
		{"Hitman 1-1, bingo fuel, RTB", true, "hitman 1 1", FACCheckOut},
		{"Beaver, Hitman 1-1, nice weather today", true, "", FACUnknown},
		{"Beaver.", true, "", FACUnknown},
	}
	facs := NewFACs("Cricket", facNames)
	for _, test := range tests {
		t.Run(test.text, func(t *testing.T) {
			t.Parallel()
			request := facs.Parse(test.text, test.own)
			require.NotNil(t, request)
			assert.Equal(t, FAC, request.Kind)
			assert.Equal(t, test.call, request.Task)
			if test.callsign != "" {
				assert.Equal(t, test.callsign, request.Callsign)
			}
		})
	}
}

func TestFACsParseIgnores(t *testing.T) {
	t.Parallel()
	facs := NewFACs("Cricket", facNames)
	// Everything that the other controller answers himself stays his.
	for _, text := range []string{
		"Cricket, Hitman one one, request tasking.",
		"Cricket, Uzi 21, request close air support tasking",
		"Cricket, Hitman 11, request smoke on the nearest target",
		"Cricket, Hitman 11, radio check",
		"Cricket, Hitman 11, say again",
		"Hitman 1-1, in from the north",
		"Darkstar, Hitman 1-1, checking in",
		"Trickers, Hitman 1-1, nice shot",
		FACPrompt(facNames),
		Prompt("Cricket", nil),
	} {
		assert.Nil(t, facs.Parse(text, false), text)
	}
	for _, text := range []string{
		"",
		"[BLANK_AUDIO]",
		"Two, you are clear of me",
		"Nice shot, two",
		"Hitman 1-2, in position",
		"Lobo, Hitman 1-1, standby",
		FACPrompt(facNames),
	} {
		assert.Nil(t, facs.Parse(text, true), text)
	}
}
