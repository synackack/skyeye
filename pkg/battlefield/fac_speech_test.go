package battlefield

import (
	"os"
	"testing"
	"time"

	"github.com/ggerganov/whisper.cpp/bindings/go/pkg/whisper"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/dharmab/skyeye/pkg/recognizer"
	"github.com/dharmab/skyeye/pkg/synthesizer/speakers"
	"github.com/dharmab/skyeye/pkg/synthesizer/voices"
)

// TestFACSpeech speaks calls to forward air controllers, like [TestSpeech].
func TestFACSpeech(t *testing.T) { //nolint:paralleltest // Speech recognition uses every core.
	path := os.Getenv("SKYEYE_WHISPER_MODEL")
	if path == "" {
		t.Skip("SKYEYE_WHISPER_MODEL is not set")
	}
	model, err := whisper.New(path)
	require.NoError(t, err)
	cricket := recognizer.NewWhisperRecognizer(&model, "Cricket", recognizer.WithPrompt(Prompt("Cricket", []string{"Elbe", "Fulda Gap"})))
	own := recognizer.NewWhisperRecognizer(&model, "Cricket", recognizer.WithPrompt(FACPrompt(facNames)))
	facs := NewFACs("Cricket", facNames)
	tests := []struct {
		speech string
		own    bool
		call   string
	}{
		{"Cricket, Hitman one one, request nine line.", false, FACRequest},
		{"Cricket, Hitman one one, checking in for tick.", false, FACCheckIn},
		{"Boxer, Uzi two one, ready for nine line.", false, FACReady},
		{"Swamp, Uzi two one, in from the south.", false, FACIn},
		{"Lobo, Hitman one one, checking in.", true, FACCheckIn},
		{"Gator, Hitman one one, ready for nine line.", true, FACReady},
		{"Hitman one one, good copy.", true, FACCopy},
		{"Hitman one one, elevation one eight zero feet, November Bravo one two three, zero six seven.", true, FACCopy},
		{"Hitman one one, I P inbound.", true, FACIP},
		{"Hitman one one, in from the north.", true, FACIn},
		{"Hitman one one, off north.", true, FACOff},
		{"Hitman one one, tally target.", true, FACTally},
		{"Hitman one one, no joy.", true, FACNoJoy},
		{"Hitman one one, request smoke.", true, FACSmoke},
		{"Beaver, Hitman one one, say again nine line.", true, FACAgain},
		{"Bison, Hitman one one, say again salta.", true, FACSALTA},
		{"Hitman one one, aborting.", true, FACAbort},
		{"Lobo, Hitman one one, laser on.", true, FACLaserOn},
		{"Hitman one one, cease laser.", true, FACLaserOff},
		{"Hitman one one, laser code one five one one.", true, FACLaserCode},
		{"Gator, Hitman one one, my code is one six eight eight.", true, FACLaserCode},
		{"Lobo, Hitman one one, checking out.", true, FACCheckOut},
		{"Swamp, Hitman one one, radio check.", true, FACRadioCheck},
	}
	//nolint:paralleltest // one speech model is shared, and it hears one call at a time
	for name, voice := range map[string]voices.Voice{"feminine": voices.FeminineVoice, "masculine": voices.MasculineVoice} {
		speaker, err := speakers.NewPiperSpeaker(voice, 1, 200*time.Millisecond)
		require.NoError(t, err)
		for _, test := range tests {
			t.Run(name+" "+test.speech, func(t *testing.T) {
				audio, err := speaker.SayContext(t.Context(), test.speech)
				require.NoError(t, err)
				ears := cricket
				if test.own {
					ears = own
				}
				text, err := ears.Recognize(t.Context(), audio, "", true)
				require.NoError(t, err)
				t.Logf("heard %q", text)
				request := facs.Parse(text, test.own)
				require.NotNil(t, request)
				assert.Equal(t, test.call, request.Task)
			})
		}
	}
}
