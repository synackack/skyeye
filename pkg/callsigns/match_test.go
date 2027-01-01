package callsigns

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestMatch(t *testing.T) {
	t.Parallel()
	flight := []string{"sickle 7 1", "sickle 7 2", "hitman 1 1", "hitman 1 2", "uzi 2 1", "reaper"}
	testCases := []struct {
		name     string
		heard    string
		present  []string
		speaker  string
		expected string
	}{
		{"exact", "sickle 7 1", flight, "", "sickle 7 1"},
		{"sound SQL", "sql 7 1", flight, "", "sickle 7 1"},
		{"sound cycle", "cycle 7 1", flight, "", "sickle 7 1"},
		{"sound sequel", "sequel 7 2", flight, "", "sickle 7 2"},
		{"sound sycl", "sycl 7 1", flight, "", "sickle 7 1"},
		{"sound seagull", "seagull 7 1", flight, "", "sickle 7 1"},
		{"two words", "sick all 7 1", flight, "", "sickle 7 1"},
		{"spelling", "pickle 7 1", flight, "", "sickle 7 1"},
		{"spelling without digits", "reapers", flight, "", "reaper"},

		// Nobody gets the answer of another pilot.
		{"digits of nobody", "sickle 7 3", flight, "", ""},
		{"digits of another flight", "sql 1 1", flight, "", ""},
		{"digit missing, two fit", "sickle 7", flight, "", ""},
		{"digit missing, one fits", "sickle 7", []string{"sickle 7 1", "hitman 1 1"}, "", "sickle 7 1"},
		{"two sound the same", "sql 7 1", []string{"sickle 7 1", "skull 7 1"}, "", ""},
		{"spelling decides", "scull 7 1", []string{"sickle 7 1", "skull 7 1"}, "", "skull 7 1"},
		{"sound decides", "cycle 7 1", []string{"sickle 7 1", "cyclone 7 1"}, "", "sickle 7 1"},
		{"close neighbor", "cyclone 7 1", []string{"sickle 7 1", "cyclone 7 1"}, "sickle 7 1", "cyclone 7 1"},
		{"short words need spelling", "fob 7 1", []string{"viper 7 1"}, "", ""},
		{"nobody like it", "yellow 1 3", flight, "", ""},
		{"nobody there", "sickle 7 1", nil, "", ""},

		// The radio tells who is talking.
		{"speaker, nothing alike", "pico 7 1", flight, "sickle 7 1", "sickle 7 1"},
		{"speaker, wrong digits", "pilot 7 7", flight, "sickle 7 1", "sickle 7 1"},
		{"speaker, two sound the same", "sql 7 1", []string{"sickle 7 1", "skull 7 1"}, "skull 7 1", "skull 7 1"},
		{"speaker uses another callsign", "hitman 1 2", flight, "sickle 7 1", "hitman 1 2"},
		{"speaker uses another callsign, misheard", "hit men 1 2", flight, "sickle 7 1", "hitman 1 2"},
		{"speaker uses another callsign, nothing alike", "statement 1 2", flight, "sickle 7 1", ""},
		{"speaker is not there", "sql 7 1", flight, "viper 1 1", "sickle 7 1"},
		{"speaker is not there, nothing alike", "pico 7 1", flight, "viper 1 1", ""},
	}
	for _, test := range testCases {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			actual, ok := Match(test.heard, test.present, test.speaker)
			assert.Equal(t, test.expected != "", ok)
			if ok {
				assert.Equal(t, test.expected, actual)
			}
		})
	}
}

func TestSoundOf(t *testing.T) {
	t.Parallel()
	for word, sound := range map[string]string{
		"sickle": "skl", "cycle": "skl", "sql": "skl", "sequel": "skl", "circle": "skl", "eagle": "akl", "": "",
		"phoenix": "fnks", "gator": "kt", "raven": "rfn", "hammer": "am",
	} {
		assert.Equal(t, sound, soundOf(word), word)
	}
}
