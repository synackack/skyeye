package recognizer

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestInitialPrompt(t *testing.T) {
	t.Parallel()
	own := &recognizerOptions{prompt: "Lobo."}
	assert.Equal(t, "Lobo.", own.initialPrompt("Cricket", ""))
	assert.Equal(t, "Lobo. Pilot: Sickle 7 1.", own.initialPrompt("Cricket", "[CLAN] Sickle 71 | Someone"))
	assert.Equal(t, "Lobo. Pilot: Jeff.", own.initialPrompt("Cricket", "Jeff"))
	assert.Equal(t, "Lobo.", own.initialPrompt("Cricket", strings.Repeat("long ", 10)))

	gci := &recognizerOptions{}
	assert.True(t, strings.HasPrefix(gci.initialPrompt("Darkstar", "Sickle 71"), prompt("Darkstar", nil)))
	assert.True(t, strings.HasSuffix(gci.initialPrompt("Darkstar", "Sickle 71"), " Pilot: Sickle 7 1."))
}
