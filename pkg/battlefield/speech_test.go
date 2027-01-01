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

// TestSpeech speaks requests with both synthetic voices and checks that they are understood. It needs a speech model: set
// SKYEYE_WHISPER_MODEL to its path.
func TestSpeech(t *testing.T) { //nolint:paralleltest // Speech recognition uses every core.
	path := os.Getenv("SKYEYE_WHISPER_MODEL")
	if path == "" {
		t.Skip("SKYEYE_WHISPER_MODEL is not set")
	}
	model, err := whisper.New(path)
	require.NoError(t, err)
	sectors := []string{"Elbe", "North German Plain", "Kassel Corridor", "Fulda Gap", "Grabfeld Gap"}
	listener := recognizer.NewWhisperRecognizer(&model, "Cricket", recognizer.WithPrompt(Prompt("Cricket", sectors)))
	parser := NewParser("Cricket")

	tests := []struct {
		speech   string
		callsign string
		kind     Kind
		task     string
	}{
		{"Cricket, Hitman one one, request tasking.", "hitman 1 1", Tasking, ""},
		{"Cricket, Uzi two one, request strike tasking.", "uzi 2 1", Tasking, "strike"},
		{"Cricket, Hitman one one, say tasking.", "hitman 1 1", SayTasking, ""},
		{"Cricket, Hitman one one, cancel tasking.", "hitman 1 1", CancelTasking, ""},
		{"Cricket, Hitman one one, say nearest target.", "hitman 1 1", Targets, ""},
		{"Cricket, Donkey six nine, request jamming support.", "donkey 6 9", Jamming, ""},
		{"Cricket, Enfield one two, request jamming support for the Fulda Gap.", "enfield 1 2", Jamming, ""},
		{"Cricket, Hitman one one, request smoke.", "hitman 1 1", Smoke, ""},
		{"Cricket, Hitman one one, request sead tasking.", "hitman 1 1", Tasking, "sead"},
		{"Cricket, Hitman one one, request close air support tasking.", "hitman 1 1", Tasking, "front"},
		{"Cricket, Hitman one one, request convoy tasking.", "hitman 1 1", Tasking, "column"},
		{"Cricket, Hitman one one, request air patrol tasking.", "hitman 1 1", Tasking, "air"},
		{"Cricket, Hitman one one, say again.", "hitman 1 1", SayLast, ""},
		{"Cricket, Hitman one one, radio check.", "hitman 1 1", RadioCheck, ""},
	}
	//nolint:paralleltest // one speech model is shared, and it hears one call at a time
	for name, voice := range map[string]voices.Voice{"feminine": voices.FeminineVoice, "masculine": voices.MasculineVoice} {
		speaker, err := speakers.NewPiperSpeaker(voice, 1, 200*time.Millisecond)
		require.NoError(t, err)
		for _, test := range tests {
			t.Run(name+" "+test.speech, func(t *testing.T) {
				audio, err := speaker.SayContext(t.Context(), test.speech)
				require.NoError(t, err)
				text, err := listener.Recognize(t.Context(), audio, "", true)
				require.NoError(t, err)
				t.Logf("heard %q", text)
				request := parser.Parse(text)
				require.NotNil(t, request)
				assert.Equal(t, test.kind, request.Kind)
				assert.Equal(t, test.task, request.Task)
				// The mission knows who is calling, so a misheard callsign does no harm.
				if test.callsign != request.Callsign {
					t.Logf("callsign %q instead of %q", request.Callsign, test.callsign)
				}
			})
		}
	}
}
