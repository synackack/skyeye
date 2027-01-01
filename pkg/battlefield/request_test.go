package battlefield

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParse(t *testing.T) {
	t.Parallel()
	tests := []struct {
		text     string
		callsign string
		kind     Kind
		task     string
	}{
		{"Cricket, Hitman one one, request tasking.", "hitman 1 1", Tasking, ""},
		{"Cricket, Hitman 1-1, request tasking", "hitman 1 1", Tasking, ""},
		{"Cricket, Hitman 11 requesting a task, over", "hitman 1 1", Tasking, ""},
		{"Cricket Hitman 11, ready for tasking.", "hitman 1 1", Tasking, ""},
		{"Crickett, Uzi 2 1 request tasking, strike", "uzi 2 1", Tasking, "strike"},
		{"Crick it, Uzi 21, request SEAD tasking.", "uzi 2 1", Tasking, "sead"},
		{"Cricket, Hitman 1-1, request, see tasking.", "hitman 1 1", Tasking, "sead"},
		{"Cricket, Uzi 21, request tasking air defenses", "uzi 2 1", Tasking, "sead"},
		{"Cricket, Uzi 21, request close air support tasking", "uzi 2 1", Tasking, "front"},
		{"Cricket, Uzi 21, request convoy tasking", "uzi 2 1", Tasking, "column"},
		{"Cricket, Uzi 21, request air patrol", "uzi 2 1", Tasking, "air"},
		{"Cricket, Uzi 21, request tasking, supplies", "uzi 2 1", Tasking, "haul"},
		{"Cricket, Uzi 21, say tasking", "uzi 2 1", SayTasking, ""},
		{"Cricket, Uzi 21, say again my tasking", "uzi 2 1", SayTasking, ""},
		{"Cricket, Uzi 21, cancel tasking", "uzi 2 1", CancelTasking, ""},
		{"Cricket, Hitman one one, say nearest target.", "hitman 1 1", Targets, ""},
		{"Cricket, Hitman 1-1, nearest targets", "hitman 1 1", Targets, ""},
		{"Cricket, Hitman one one, request jamming support.", "hitman 1 1", Jamming, ""},
		{"Cricket, Hitman 11, request jamming for the Elbe", "hitman 1 1", Jamming, ""},
		{"Cricket, Hitman 11, request music", "hitman 1 1", Jamming, ""},
		{"Cricket, Hitman 11, request smoke on the nearest target", "hitman 1 1", Smoke, ""},
		{"Cricket, Hitman 11, radio check", "hitman 1 1", RadioCheck, ""},
		{"Cricket, Hitman 11, how do you read?", "hitman 1 1", RadioCheck, ""},
		{"Cricket, Hitman 11, say again", "hitman 1 1", SayLast, ""},
		{"Cricket, Hitman 11, request a pizza", "hitman 1 1", SayAgain, ""},
		{"Cricket, Hitman 11", "hitman 1 1", SayAgain, ""},
		{"Cricket, request tasking", "", Tasking, ""},
		{"'TRICKISH', HITMAN 1-1, REQUEST SMOKE.", "hitman 1 1", Smoke, ""},
		{"TRICKERS, HITMAN 1-1, RADIO CHECK.", "hitman 1 1", RadioCheck, ""},
		{"Cricket, Hitman 1-1, say nearest tagbit.", "hitman 1 1", Targets, ""},
		{"Crickett, Hitman 1-1, sanguris target.", "hitman 1 1", Targets, ""},
		{"Cricket, Hitman 1-1, say nearest tanker.", "hitman 1 1", SayAgain, ""},
		{"Cricket.", "", SayAgain, ""},
	}
	parser := NewParser("Cricket")
	for _, test := range tests {
		t.Run(test.text, func(t *testing.T) {
			t.Parallel()
			request := parser.Parse(test.text)
			require.NotNil(t, request)
			assert.Equal(t, test.callsign, request.Callsign)
			assert.Equal(t, test.kind, request.Kind)
			assert.Equal(t, test.task, request.Task)
		})
	}
}

func TestParseArgs(t *testing.T) {
	t.Parallel()
	request := NewParser("Cricket").Parse("Cricket, Hitman 1-1, request jamming support for the Fulda Gap.")
	require.NotNil(t, request)
	assert.Equal(t, "request jamming support for the fulda gap", request.Args)
}

func TestParseIgnores(t *testing.T) {
	t.Parallel()
	for _, text := range []string{
		"",
		"[BLANK_AUDIO]",
		"Darkstar, Hitman 1-1, request picture",
		"Hitman 1-1, Cricket, new tasking. Strike the depot.",
		"All stations, Cricket. A column is leaving Gotha.",
		"Two, request tasking from Cricket",
		"Cricket, Hitman 1-1, roger.",
		"Cricket, wilco, thanks",
		"Trickers, Hitman 1-1, nice shot",
		"Tricky, request smoke",
		"Darkstar, Hitman 1-1, radio check",
		Prompt("Cricket", []string{"Elbe", "Fulda"}),
	} {
		t.Run(text, func(t *testing.T) {
			t.Parallel()
			assert.Nil(t, NewParser("Cricket").Parse(text))
		})
	}
}

func TestCorrectCallsign(t *testing.T) {
	t.Parallel()
	for _, test := range []struct{ heard, player, expected string }{
		{"sql 7 1", "Sickle 71 | Someone", "sickle 7 1"},
		{"sickle 7 1", "Sickle 71", "sickle 7 1"},
		{"hitman 1 1", "Sickle 71", "hitman 1 1"}, // the callsign of the aircraft, not of the player
		{"", "Sickle 71", ""},
		{"sickle 7 1", "", "sickle 7 1"},
	} {
		request := &Request{Callsign: test.heard}
		request.CorrectCallsign(test.player)
		assert.Equal(t, test.expected, request.Callsign)
	}
}
