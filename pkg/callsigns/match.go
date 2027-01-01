package callsigns

import (
	"slices"
	"strings"
	"unicode"

	fuzz "github.com/hbollon/go-edlib"
)

const (
	// spellingThreshold is the similarity in spelling from which two callsigns can be the same (0.0-1.0).
	spellingThreshold = 0.63
	// soundThreshold is the same for the sound of their words. It only counts if the digits are equal.
	soundThreshold = 0.75
	// minSoundLength is the number of consonants from which the sound of a word says enough. Too many short words sound alike.
	minSoundLength = 3
	// ambiguityMargin is how much better the best callsign must be than the next one. Otherwise nobody is chosen, because
	// a pilot must not get another pilot's answer.
	ambiguityMargin = 0.05
	// speakerMargin is how much better another callsign must be than that of the pilot who is talking.
	speakerMargin = 0.15
)

// Match finds the callsign that a pilot meant, among the callsigns of the pilots who are there. All callsigns must have
// gone through [ParsePilotCallsign]. The speaker is the callsign of the pilot who made the call, or empty if it is not
// known. It is enough to understand a badly heard call, but a pilot can still use somebody else's callsign.
func Match(heard string, present []string, speaker string) (string, bool) {
	if slices.Contains(present, heard) {
		return heard, true
	}
	var best string
	var bestScore, nextScore, speakerScore float32
	for _, callsign := range present {
		score := likeness(heard, callsign)
		if callsign == speaker {
			speakerScore = score
		}
		switch {
		case score > bestScore:
			best, bestScore, nextScore = callsign, score, bestScore
		case score > nextScore:
			nextScore = score
		}
	}
	isClear := bestScore > 0 && bestScore-nextScore >= ambiguityMargin
	if speaker != "" && slices.Contains(present, speaker) {
		if isClear && bestScore-speakerScore >= speakerMargin {
			return best, true
		}
		// The digits are those of somebody else, so the speaker may have used that callsign. Better ask again.
		if !hasDigitsOf(heard, []string{speaker}) && speakerScore == 0 && hasDigitsOf(heard, present) {
			return "", false
		}
		return speaker, true
	}
	return best, isClear
}

// hasDigitsOf returns true if the callsign has the same digits as one of the others.
func hasDigitsOf(callsign string, others []string) bool {
	_, digits := split(callsign)
	return digits != "" && slices.ContainsFunc(others, func(other string) bool {
		_, otherDigits := split(other)
		return digits == otherDigits
	})
}

// IsAlike returns true if the two callsigns can be the same, one of them misheard.
func IsAlike(a, b string) bool {
	return a == b || likeness(a, b) > 0
}

// likeness returns how alike two callsigns are in spelling and sound, or zero if they can't be the same.
func likeness(a, b string) float32 {
	aWords, aDigits := split(a)
	bWords, bDigits := split(b)
	if !isPartOf(aDigits, bDigits) && !isPartOf(bDigits, aDigits) {
		return 0
	}
	spelling := similarity(a, b)
	aSound, bSound := soundOf(aWords), soundOf(bWords)
	sound := similarity(aSound, bSound)
	soundsAlike := aDigits != "" && aDigits == bDigits && min(len(aSound), len(bSound)) >= minSoundLength && sound >= soundThreshold
	if spelling < spellingThreshold && !soundsAlike {
		return 0
	}
	return (spelling + sound) / 2
}

// isPartOf returns true if digits are missing at the start or the end of the part, or if it is complete.
func isPartOf(part, whole string) bool {
	return strings.HasPrefix(whole, part) || strings.HasSuffix(whole, part)
}

func similarity(a, b string) float32 {
	v, err := fuzz.StringsSimilarity(a, b, fuzz.Levenshtein)
	if err != nil {
		return 0
	}
	return v
}

// split separates the letters of a callsign from its digits.
func split(callsign string) (letters, digits string) {
	var l, d strings.Builder
	for _, r := range callsign {
		switch {
		case unicode.IsDigit(r):
			d.WriteRune(r)
		case unicode.IsLetter(r):
			l.WriteRune(r)
		}
	}
	return l.String(), d.String()
}

// spellings are groups of letters that stand for one sound.
var spellings = strings.NewReplacer(
	"sch", "x", "tch", "x", "sh", "x", "ch", "x", "ph", "f", "gh", "", "ck", "k", "th", "t", "dge", "x", "wh", "", "qu", "k",
	"ce", "se", "ci", "si", "cy", "sy", "x", "ks",
)

// sounds are the consonants, those that are easily confused with each other under one letter. Vowels differ most between
// accents, so they are left out.
var sounds = map[rune]rune{
	'b': 'p', 'p': 'p', 'd': 't', 't': 't', 'g': 'k', 'k': 'k', 'c': 'k', 'q': 'k', 'f': 'f', 'v': 'f', 's': 's', 'z': 's',
	'x': 'x', 'j': 'x', 'l': 'l', 'm': 'm', 'n': 'n', 'r': 'r',
}

// soundOf returns roughly how a word sounds: its consonants, after an "a" if it starts with a vowel. "Sickle", "cycle",
// "sequel" and "SQL" all become "skl".
func soundOf(word string) string {
	letters := []rune(spellings.Replace(word))
	var b strings.Builder
	var last rune
	for i, r := range letters {
		sound, ok := sounds[r]
		switch {
		case !ok && i == 0:
			sound = 'a'
		case !ok:
			last = 0
			continue
		// Many accents have no R unless a vowel follows.
		case r == 'r' && (i+1 >= len(letters) || !strings.ContainsRune("aeiouy", letters[i+1])):
			last = 0
			continue
		}
		if sound != last {
			b.WriteRune(sound)
		}
		last = sound
	}
	return b.String()
}
