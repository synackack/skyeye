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
		{"'CRICKET', HITMAN 1-1. 'JECTING IN FOR TIC'", false, "hitman 1 1", FACCheckIn},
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
		// Attack helicopters
		{"Hitman 1-1, ready for five line.", true, "hitman 1 1", FACReady},
		{"Hitman 1-1, ready for 5-line.", true, "hitman 1 1", FACReady},
		{"Hitman 1-5, request five-line.", true, "hitman 1 5", FACReady},
		{"Cricket, Hitman 1-1, request five-line.", false, "hitman 1 1", FACRequest},
		{"Hitman 1-1, say again five line.", true, "hitman 1 1", FACAgain},
		{"Hitman 1-1, good copy, engaging.", true, "hitman 1 1", FACCopy},
		{"Hitman 1-1, engaging.", true, "hitman 1 1", FACCopy},
		{"Hitman 1-1, tally, engaging.", true, "hitman 1 1", FACTally},
		{"Hitman 1-1, in from the battle position.", true, "hitman 1 1", FACIn},
		{"Hitman 1-1 and from the battle position.", true, "hitman 1 1", FACIn},
		{"Hitman 1-1, leaving the battle position.", true, "hitman 1 1", FACIP},
		{"Hitman 1-1, off.", true, "hitman 1 1", FACOff},
		{"Hitman 1-1, off, request BDA.", true, "hitman 1 1", FACOff},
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
		{"Lobo, Hitman 1-1, laser on.", true, "hitman 1 1", FACLaserOn},
		{"Hitman 1-1, request laser", true, "hitman 1 1", FACLaserOn},
		{"Hitman 1-1, start lasing", true, "hitman 1 1", FACLaserOn},
		{"Hitman 1-1, cease laser", true, "hitman 1 1", FACLaserOff},
		{"Hitman 1-1 'SEAS LASER'.", true, "hitman 1 1", FACLaserOff},
		{"Hitman 11, ALLEVATION 180 feet, November Bravo 123 067.", true, "hitman 1 1", FACCopy},
		{"Bison, Hitman 1-1, 'SAY AGAIN SOLDIER'.", true, "hitman 1 1", FACSALTA},
		{"OXA, Uzi 2-1, ready for 9-line.", false, "uzi 2 1", FACReady},
		{"Hitman 1-1 'SEASE LASER'", true, "hitman 1 1", FACLaserOff},
		{"'GATOR' 'HITMAN-11' 'MY COAD IS 1688'.", true, "hitman 1 1", FACLaserCode},
		{"Hitman 1-1, IP in band", true, "hitman 1 1", FACIP},
		{"Hitman 1-1, laser off", true, "hitman 1 1", FACLaserOff},
		{"Hitman 1-1, laser code 1-6-8-8.", true, "hitman 1 1", FACLaserCode},
		{"Hitman 1-1, my code is 1511", true, "hitman 1 1", FACLaserCode},
		{"Lobo, Hitman 1-1, code 1, 5, 1, 1", true, "hitman 1 1", FACLaserCode},
		{"Hitman 1-1, negative laser", true, "hitman 1 1", FACNoJoy},
		{"Hitman 1-1, elevation 3-3-0, November Bravo 1-2-3-0-6-7, laser code 1688.", true, "hitman 1 1", FACCopy},
		{"Hitman 1-1, see laser.", true, "hitman 1 1", FACLaserOff},
		{"'ITMAN 1-1' 'LATER ON'", true, "itman 1 1", FACLaserOn},
		{"Boxer, Hitman 1 1. Request later.", true, "hitman 1 1", FACLaserOn},
		{"Boxer, 'HITMAN 11' 'REQUEST BLASER'", true, "hitman 1 1", FACLaserOn},
		{"HITMAN 11, NIGATIVE LAZER.", true, "hitman 1 1", FACNoJoy},
		{"'HITMAN 11' 'NEGATIVE LAVER'", true, "hitman 1 1", FACNoJoy},
		{"Hitman 1-1, stop lasing.", true, "hitman 1 1", FACLaserOff},
		{"Lobo, Hitman 1-1, turn off the laser", true, "hitman 1 1", FACLaserOff},
		{"Hitman 1-1, laser on target", true, "hitman 1 1", FACLaserOn},
		{"Hitman 1-1, ready for laser", true, "hitman 1 1", FACLaserOn},
		{"Hitman 1-1, laser code 16-88", true, "hitman 1 1", FACLaserCode},
		{"Hitman 1-1, laser code 1911", true, "hitman 1 1", FACLaserCode},
		{"Hitman 1-1, say again laser code", true, "hitman 1 1", FACLaserCode},
		{"Hitman 1-1, new code 1-7-8-8", true, "hitman 1 1", FACLaserCode},
		{"Hitman 1-1, copy, laser code 1688", true, "hitman 1 1", FACCopy},
		{"Hitman 1-1, in from the north, laser on.", true, "hitman 1 1", FACIn},
		{"Hitman 1-1, laser on, in hot.", true, "hitman 1 1", FACIn},
		{"Hitman 1-1, off target, cease laser.", true, "hitman 1 1", FACOff},
		{"Hitman 1-1, checking in, laser code 1511", true, "hitman 1 1", FACCheckIn},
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

// Pilots also talk to each other on a controller's frequency. None of this is a call about the controller's laser.
func TestFACsParseLaserTalk(t *testing.T) {
	t.Parallel()
	facs := NewFACs("Cricket", facNames)
	for _, text := range []string{
		"Two, start your engines.", "I see the laser spot on the tank.", "Did you see that?", "My laser is on.", "Lead, my laser on the left tank.",
		"Two, start your turn now.", "Stop, that is a friendly.", "See you on the ground.", "See you at the tanker, two.", "See you later on.", "We can do that later on.", "What's the code for the gate?",
		"Squawk code 1652.", "My transponder code is 1511.", "I am self lasing this one.", "Two has two laser guided bombs left.", "Check your laser range finder.",
		"My fuel is 4.2.", "Turn your lights off.", "Start the clock.", "Can you see my smoke?", "I have no laser on this jet.", "Two, lasing.",
		"Code word is 1 5.", "My heading 1-6-8, 8 miles.", "Hitman 1-2, stop your climb at 15.", "Uzi 2-2, see two tanks moving.", "He's got a laser pod.",
		"Hitman 1-2, my master arm is on", "Cold in the cockpit, 1511 local time.", "It is 1688 feet to the tree line.",
	} {
		request := facs.Parse(text, true)
		if request != nil {
			assert.NotContains(t, []string{FACLaserOn, FACLaserOff, FACLaserCode}, request.Task, text)
		}
	}
}

// The laser words must not change how ordinary talk on a controller's frequency is understood.
func TestFACsParseStaysQuiet(t *testing.T) {
	t.Parallel()
	facs := NewFACs("Cricket", facNames)
	for _, text := range []string{
		"Two, start your engines.", "Did you see that?", "Stop, that is a friendly.", "See you on the ground.", "Start the clock.",
		"My fuel is 4.2.", "What's the code for the gate?", "Two, lasing.", "He's got a laser pod.",
	} {
		assert.Nil(t, facs.Parse(text, true), text)
	}
}
