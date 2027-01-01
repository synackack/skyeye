// Package pronunciation respells words just before they are spoken, because an English voice mangles many foreign place
// names. What is shown and what is understood stays as it is.
package pronunciation

import (
	"errors"
	"fmt"
	"os"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/rs/zerolog/log"
)

// Words maps a word as it is written to a spelling that sounds right. The capitals count.
type Words map[string]string

var (
	tableRe   = regexp.MustCompile(`(?ms)^W\.names\s*=\s*\{(.*?)^\}`)
	entryRe   = regexp.MustCompile(`(\w+)\s*=\s*"([^"]*)"`)
	commentRe = regexp.MustCompile(`(?m)--.*$`)
	wordRe    = regexp.MustCompile(`\p{L}+`)
	badRe     = regexp.MustCompile(`\bBad (\p{Lu}\p{Ll})`)
	umlauts   = strings.NewReplacer("ä", "a", "ö", "o", "ü", "u", "Ä", "A", "Ö", "O", "Ü", "U", "ß", "ss")
)

// Load reads the place names from a VoiceWords.lua file, the list that the voices inside the mission use. It is read as
// text and never run. Only its table W.names is used.
func Load(path string) (Words, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read pronunciation file: %w", err)
	}
	table := tableRe.FindStringSubmatch(string(data))
	if table == nil {
		return nil, errors.New("pronunciation file has no table W.names")
	}
	words := Words{}
	for _, entry := range entryRe.FindAllStringSubmatch(commentRe.ReplaceAllString(table[1], ""), -1) {
		words[entry[1]] = entry[2]
	}
	return words, nil
}

// Respell returns the text with every known word in the spelling that sounds right.
func (w Words) Respell(text string) string {
	if len(w) == 0 {
		return text
	}
	text = badRe.ReplaceAllString(text, "Baht $1") // Bad Hersfeld
	return wordRe.ReplaceAllStringFunc(text, func(word string) string {
		if spelling, ok := w[umlauts.Replace(word)]; ok {
			return spelling
		}
		return word
	})
}

// File is a VoiceWords.lua file that is read again when it changes. The zero value changes no text.
type File struct {
	path     string
	lock     sync.Mutex
	modified time.Time
	words    Words
}

// NewFile returns a list of words that follows the given file. The path may be empty.
func NewFile(path string) *File {
	return &File{path: path}
}

// Respell returns the text with every word in the file in the spelling that sounds right. If the file can't be read, the
// last version of it counts.
func (f *File) Respell(text string) string {
	if f.path == "" {
		return text
	}
	f.lock.Lock()
	defer f.lock.Unlock()
	info, err := os.Stat(f.path)
	if err != nil {
		log.Warn().Err(err).Msg("can't find the pronunciation file")
	} else if !info.ModTime().Equal(f.modified) {
		f.modified = info.ModTime()
		words, err := Load(f.path)
		if err != nil {
			log.Warn().Err(err).Msg("can't use the pronunciation file")
		} else {
			f.words = words
			log.Info().Int("count", len(words)).Msg("loaded the pronunciation of place names")
		}
	}
	return f.words.Respell(text)
}
