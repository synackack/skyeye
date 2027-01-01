package pronunciation

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const file = `local W = {}
W.words = { BRAA = "brah" }
W.names = {
	Giebelstadt = "Gheebel schtaht", Kothen = "Kertun", -- Old = "older"
	Baden = "Bahden", egress = "eegress",
}
W.phrases = {
	{ "M%-2000C", "Mirage 2000" },
}
`

func TestRespell(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "VoiceWords.lua")
	require.NoError(t, os.WriteFile(path, []byte(file), 0o600))
	words, err := Load(path)
	require.NoError(t, err)
	assert.Len(t, words, 4)
	for text, expected := range map[string]string{
		"sickle 7 1, pigeons Giebelstadt 0 9 0, 30.": "sickle 7 1, pigeons Gheebel schtaht 0 9 0, 30.",
		"divert Köthen, 2 7 0":                       "divert Kertun, 2 7 0",
		"Baden-Baden, Badenia":                       "Bahden-Bahden, Badenia",
		"Bad Hersfeld, bad weather, Bad.":            "Baht Hersfeld, bad weather, Bad.",
		"BRAA Fulda":                                 "BRAA Fulda",
	} {
		assert.Equal(t, expected, words.Respell(text))
	}
	assert.Equal(t, "Bad Hersfeld", Words(nil).Respell("Bad Hersfeld"))
}

func TestLoadInvalid(t *testing.T) {
	t.Parallel()
	_, err := Load(filepath.Join(t.TempDir(), "missing.lua"))
	require.Error(t, err)
	path := filepath.Join(t.TempDir(), "other.lua")
	require.NoError(t, os.WriteFile(path, []byte("return {}"), 0o600))
	_, err = Load(path)
	require.Error(t, err)
}

func TestFile(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "VoiceWords.lua")
	words := NewFile(path)
	assert.Equal(t, "Baden", words.Respell("Baden"), "the file is missing")
	require.NoError(t, os.WriteFile(path, []byte(file), 0o600))
	assert.Equal(t, "Bahden", words.Respell("Baden"))
	require.NoError(t, os.WriteFile(path, []byte("W.names = {\n\tBaden = \"Bahdun\",\n}\n"), 0o600))
	require.NoError(t, os.Chtimes(path, time.Time{}, time.Now().Add(time.Minute)))
	assert.Equal(t, "Bahdun", words.Respell("Baden"))
	require.NoError(t, os.Remove(path))
	assert.Equal(t, "Bahdun", words.Respell("Baden"))
	assert.Equal(t, "Baden", NewFile("").Respell("Baden"))
}
